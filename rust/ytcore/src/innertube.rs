use serde::{Deserialize, Serialize};
use serde_json::{json, Value};
use std::collections::HashMap;
use std::io::Read;
use std::sync::{Mutex, OnceLock};
use std::time::Duration;

const MAX_JSON_BYTES: u64 = 16 * 1024 * 1024;
static AGENT_CACHE: OnceLock<Mutex<HashMap<(String, u64), ureq::Agent>>> = OnceLock::new();

#[derive(Debug, Clone, Default, Serialize, Deserialize, PartialEq)]
pub struct VideoItem {
    pub id: String,
    pub title: String,
    pub channel: String,
    pub channel_id: String,
    pub duration: String,
    pub duration_sec: i64,
    pub views: String,
    pub published: String,
    pub thumbnail: String,
    pub url: String,
    pub is_live: bool,
    pub is_short: bool,
    #[serde(default)]
    pub is_playlist: bool,
}

pub fn build_agent(proxy: Option<&str>, timeout_secs: u64) -> Result<ureq::Agent, String> {
    let proxy_key = proxy.map(str::trim).unwrap_or("").to_string();
    let cache = AGENT_CACHE.get_or_init(|| Mutex::new(HashMap::new()));
    if let Some(agent) = cache
        .lock()
        .unwrap_or_else(|e| e.into_inner())
        .get(&(proxy_key.clone(), timeout_secs))
        .cloned()
    {
        return Ok(agent);
    }

    let mut builder = ureq::AgentBuilder::new()
        .timeout(Duration::from_secs(timeout_secs))
        .timeout_connect(Duration::from_secs(timeout_secs.min(10)))
        .timeout_read(Duration::from_secs(timeout_secs))
        .timeout_write(Duration::from_secs(timeout_secs))
        .user_agent("Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36");

    if !proxy_key.is_empty() {
        let proxy_cfg =
            ureq::Proxy::new(&proxy_key).map_err(|e| format!("invalid proxy URL: {e}"))?;
        builder = builder.proxy(proxy_cfg);
    }

    let agent = builder.build();
    let mut guard = cache.lock().unwrap_or_else(|e| e.into_inner());
    if guard.len() >= 8 {
        guard.clear();
    }
    guard.insert((proxy_key, timeout_secs), agent.clone());
    Ok(agent)
}

fn filter_to_params(filter: &str) -> Option<&'static str> {
    match filter.trim().to_lowercase().as_str() {
        "date" | "upload_date" | "newest" => Some("CAI%3D"),
        "views" | "view_count" => Some("CAM%3D"),
        "playlists" => Some("EgIQAw%3D%3D"),
        "short" => Some("EgQQARgB"),
        "medium" => Some("EgQQARgD"),
        "long" => Some("EgQQARgC"),
        "today" => Some("EgIIAg%3D%3D"),
        "week" => Some("EgIIAw%3D%3D"),
        "month" => Some("EgIIBA%3D%3D"),
        _ => None,
    }
}

#[derive(Default, Serialize)]
pub struct SearchPage {
    pub items: Vec<VideoItem>,
    pub continuation: Option<String>,
}

const CLIENT_VERSION: &str = "2.20261201.00.00";

fn request_body() -> Value {
    json!({
        "context": {
            "client": {
                "clientName": "WEB",
                "clientVersion": CLIENT_VERSION,
                "hl": "en",
                "gl": "US"
            }
        }
    })
}

fn search_body(query: &str, filter: &str, continuation: &str) -> Value {
    let mut body = request_body();
    if continuation.is_empty() {
        body["query"] = json!(query.trim());
        if let Some(params) = filter_to_params(filter) {
            body["params"] = json!(params);
        }
    } else {
        body["continuation"] = json!(continuation);
    }
    body
}

fn post(endpoint: &str, body: Value, proxy: Option<&str>) -> Result<Value, String> {
    let agent = build_agent(proxy, 15)?;
    let resp = agent
        .post(&format!(
            "https://www.youtube.com/youtubei/v1/{endpoint}?prettyPrint=false"
        ))
        .set("Content-Type", "application/json")
        .set("Origin", "https://www.youtube.com")
        .set("Accept-Language", "en-US,en;q=0.9")
        .set("X-YouTube-Client-Name", "1")
        .set("X-YouTube-Client-Version", CLIENT_VERSION)
        .send_json(body)
        .map_err(|e| format!("innertube {endpoint} request failed: {e}"))?;

    let mut raw = Vec::new();
    resp.into_reader()
        .take(MAX_JSON_BYTES + 1)
        .read_to_end(&mut raw)
        .map_err(|e| format!("innertube {endpoint} read failed: {e}"))?;
    if raw.len() as u64 > MAX_JSON_BYTES {
        return Err(format!("innertube {endpoint} response too large"));
    }
    serde_json::from_slice(&raw)
        .map_err(|e| format!("innertube {endpoint} json parse failed: {e}"))
}

fn channel_id(id: &str) -> Result<String, String> {
    if id.starts_with("UC")
        && id.len() == 24
        && id
            .bytes()
            .all(|b| b.is_ascii_alphanumeric() || matches!(b, b'_' | b'-'))
    {
        Ok(id.to_owned())
    } else {
        Err("invalid YouTube channel ID".into())
    }
}

fn resolved_id(response: &Value) -> Result<String, String> {
    let id = response
        .pointer("/endpoint/browseEndpoint/browseId")
        .and_then(Value::as_str)
        .ok_or("YouTube did not return a channel")?;
    channel_id(id)
}

pub fn resolve_channel(input: &str, proxy: Option<&str>) -> Result<String, String> {
    let input = input.trim();
    if input.starts_with("UC") {
        return channel_id(input);
    }
    let raw = if input.starts_with('@') {
        format!("https://www.youtube.com/{input}")
    } else if !input.contains("://") {
        format!("https://{input}")
    } else {
        input.to_owned()
    };
    let url = url::Url::parse(&raw).map_err(|_| "invalid channel URL")?;
    if !matches!(url.scheme(), "http" | "https")
        || !matches!(
            url.host_str(),
            Some("youtube.com" | "www.youtube.com" | "m.youtube.com" | "music.youtube.com")
        )
    {
        return Err("expected a YouTube channel URL or @handle".into());
    }
    let mut parts = url.path().trim_matches('/').split('/');
    let first = parts.next().unwrap_or_default();
    let second = parts.next().unwrap_or_default();
    let path = match first {
        "channel" => return channel_id(second),
        "feeds" if second == "videos.xml" => {
            let (_, id) = url
                .query_pairs()
                .find(|(k, _)| k == "channel_id")
                .ok_or("missing channel_id")?;
            return channel_id(&id);
        }
        "c" | "user" if !second.is_empty() => format!("{first}/{second}"),
        handle if handle.starts_with('@') && handle.len() > 1 => handle.to_owned(),
        _ => return Err("expected /channel/ID, /user/name, /c/name or @handle".into()),
    };
    let mut body = request_body();
    body["url"] = json!(format!("https://www.youtube.com/{path}"));
    resolved_id(&post("navigation/resolve_url", body, proxy)?)
}

pub fn search_page(
    query: &str,
    filter: &str,
    continuation: &str,
    hide_shorts: bool,
    proxy: Option<&str>,
) -> Result<SearchPage, String> {
    if query.trim().is_empty() && continuation.is_empty() {
        return Ok(SearchPage::default());
    }

    let root = post("search", search_body(query, filter, continuation), proxy)?;
    Ok(SearchPage {
        items: parse_search_response(&root, 0, hide_shorts),
        continuation: search_continuation(&root).map(str::to_owned),
    })
}

// Only follow the main result list, never a nested shelf or sidebar.
fn search_continuation(root: &Value) -> Option<&str> {
    fn token(list: &Value) -> Option<&str> {
        list.as_array()?.iter().rev().find_map(|item| {
            item.pointer("/continuationItemRenderer/continuationEndpoint/continuationCommand/token")
                .and_then(Value::as_str)
                .filter(|s| !s.is_empty())
        })
    }

    let initial = root
        .pointer(
            "/contents/twoColumnSearchResultsRenderer/primaryContents/sectionListRenderer/contents",
        )
        .or_else(|| root.pointer("/contents/sectionListRenderer/contents"));
    initial.and_then(token).or_else(|| {
        ["onResponseReceivedCommands", "onResponseReceivedActions"]
            .iter()
            .filter_map(|key| root[*key].as_array())
            .flatten()
            .find_map(|cmd| token(&cmd["appendContinuationItemsAction"]["continuationItems"]))
    })
}

pub fn parse_search_response(root: &Value, limit: usize, hide_shorts: bool) -> Vec<VideoItem> {
    let mut items = Vec::new();
    let mut seen = std::collections::HashSet::new();
    collect_video_renderers(root, &mut items, &mut seen, limit, hide_shorts);
    items
}

fn collect_video_renderers(
    val: &Value,
    out: &mut Vec<VideoItem>,
    seen: &mut std::collections::HashSet<String>,
    limit: usize,
    hide_shorts: bool,
) {
    if limit > 0 && out.len() >= limit {
        return;
    }

    match val {
        Value::Object(map) => {
            if let Some(item) = parse_playlist(val) {
                if seen.insert(item.id.clone()) {
                    out.push(item);
                }
                return;
            }
            if let Some(vr) = map.get("videoRenderer") {
                if let Some(item) = parse_video_renderer(vr) {
                    let skip = hide_shorts && item.is_short;
                    if !skip && seen.insert(item.id.clone()) {
                        out.push(item);
                    }
                }
                return;
            }
            for child in map.values() {
                collect_video_renderers(child, out, seen, limit, hide_shorts);
                if limit > 0 && out.len() >= limit {
                    return;
                }
            }
        }
        Value::Array(arr) => {
            for child in arr {
                collect_video_renderers(child, out, seen, limit, hide_shorts);
                if limit > 0 && out.len() >= limit {
                    return;
                }
            }
        }
        _ => {}
    }
}

fn parse_playlist(value: &Value) -> Option<VideoItem> {
    let (id, title, thumbnail, channel) = if let Some(p) = value.get("playlistRenderer") {
        (
            p["playlistId"].as_str()?,
            extract_text(p.get("title")),
            p.pointer("/thumbnails/0/thumbnails"),
            extract_text(p.get("shortBylineText").or_else(|| p.get("longBylineText"))),
        )
    } else {
        let p = value.get("lockupViewModel")?;
        if p["contentType"] != "LOCKUP_CONTENT_TYPE_PLAYLIST" {
            return None;
        }
        let metadata = &p["metadata"]["lockupMetadataViewModel"];
        (
            p["contentId"].as_str()?,
            metadata["title"]["content"].as_str()?.to_owned(),
            p.pointer("/contentImage/collectionThumbnailViewModel/primaryThumbnail/thumbnailViewModel/image/sources"),
            metadata.pointer("/metadata/contentMetadataViewModel/metadataRows/0/metadataParts/0/text/content")
                .and_then(Value::as_str).unwrap_or_default().to_owned(),
        )
    };
    if id.is_empty() || title.is_empty() {
        return None;
    }
    Some(VideoItem {
        id: id.to_owned(),
        title,
        channel,
        url: format!("https://www.youtube.com/playlist?list={id}"),
        thumbnail: thumbnail
            .and_then(Value::as_array)
            .and_then(|images| images.last())
            .and_then(|image| image["url"].as_str())
            .unwrap_or_default()
            .to_owned(),
        is_playlist: true,
        ..Default::default()
    })
}

fn extract_text(val: Option<&Value>) -> String {
    let Some(v) = val else {
        return String::new();
    };
    if let Some(s) = v.get("simpleText").and_then(Value::as_str) {
        return s.to_string();
    }
    if let Some(runs) = v.get("runs").and_then(Value::as_array) {
        let mut s = String::new();
        for r in runs {
            if let Some(t) = r.get("text").and_then(Value::as_str) {
                s.push_str(t);
            }
        }
        return s;
    }
    String::new()
}

pub fn parse_duration_seconds(dur: &str) -> i64 {
    let clean = dur.trim();
    if clean.is_empty() || clean.eq_ignore_ascii_case("live") {
        return 0;
    }
    let parts: Vec<&str> = clean.split(':').collect();
    if parts.is_empty() || parts.len() > 3 {
        return 0;
    }
    let mut total: i64 = 0;
    for part in parts {
        let Ok(n) = part.trim().parse::<i64>() else {
            return 0;
        };
        total = total * 60 + n;
    }
    total
}

fn parse_video_renderer(vr: &Value) -> Option<VideoItem> {
    let id = vr.get("videoId")?.as_str()?.trim().to_string();
    if id.is_empty() {
        return None;
    }

    let title = extract_text(vr.get("title"));
    if title.is_empty() {
        return None;
    }

    let channel_node = vr.get("ownerText").or_else(|| vr.get("longBylineText"));
    let channel = extract_text(channel_node);
    let channel_id = channel_node
        .and_then(|n| n.get("runs"))
        .and_then(Value::as_array)
        .and_then(|arr| arr.first())
        .and_then(|r| r.pointer("/navigationEndpoint/browseEndpoint/browseId"))
        .and_then(Value::as_str)
        .unwrap_or_default()
        .to_string();

    let mut duration = extract_text(vr.get("lengthText"));
    let is_live = duration.is_empty()
        || vr
            .pointer("/badges")
            .and_then(Value::as_array)
            .map(|badges| {
                badges.iter().any(|b| {
                    b.pointer("/metadataBadgeRenderer/style")
                        .and_then(Value::as_str)
                        .map(|s| s.contains("LIVE"))
                        .unwrap_or(false)
                })
            })
            .unwrap_or(false);

    if is_live && duration.is_empty() {
        duration = "LIVE".to_string();
    }

    let duration_sec = if is_live {
        0
    } else {
        parse_duration_seconds(&duration)
    };

    let nav_url = vr
        .pointer("/navigationEndpoint/commandMetadata/webCommandMetadata/url")
        .and_then(Value::as_str)
        .unwrap_or_default();
    let is_short = nav_url.starts_with("/shorts/")
        || (!is_live
            && duration_sec > 0
            && duration_sec <= 60
            && title.to_lowercase().contains("#short"));

    let views = {
        let short_v = extract_text(vr.get("shortViewCountText"));
        if !short_v.is_empty() {
            short_v
        } else {
            extract_text(vr.get("viewCountText"))
        }
    };

    let published = extract_text(vr.get("publishedTimeText"));

    let thumbnail = vr
        .pointer("/thumbnail/thumbnails")
        .and_then(Value::as_array)
        .and_then(|arr| arr.last())
        .and_then(|t| t.get("url"))
        .and_then(Value::as_str)
        .map(str::to_string)
        .unwrap_or_else(|| format!("https://i.ytimg.com/vi/{id}/hqdefault.jpg"));

    Some(VideoItem {
        url: format!("https://www.youtube.com/watch?v={id}"),
        id,
        title,
        channel,
        channel_id,
        duration,
        duration_sec,
        views,
        published,
        thumbnail,
        is_live,
        is_short,
        is_playlist: false,
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn playlists_in_search() {
        let response = json!([
            {"playlistRenderer":{"playlistId":"PLone","title":{"simpleText":"One"}}},
            {"lockupViewModel":{"contentId":"PLtwo","contentType":"LOCKUP_CONTENT_TYPE_PLAYLIST",
              "metadata":{"lockupMetadataViewModel":{"title":{"content":"Two"}}}}},
            {"playlistRenderer":{"playlistId":"PLone","title":{"simpleText":"Duplicate"}}},
            {"lockupViewModel":{"contentId":"abc","contentType":"LOCKUP_CONTENT_TYPE_VIDEO"}}
        ]);
        let items = parse_search_response(&response, 0, true);
        assert_eq!(items.len(), 2);
        assert!(items.iter().all(|v| v.is_playlist));
        assert_eq!(items[0].title, "One");
        assert_eq!(items[1].url, "https://www.youtube.com/playlist?list=PLtwo");
    }

    #[test]
    fn channel_references() {
        let id = "UC01234567890123456789_-";
        for input in [
            id.to_owned(),
            format!("https://www.youtube.com/channel/{id}/videos"),
            format!("youtube.com/feeds/videos.xml?channel_id={id}&a=b"),
        ] {
            assert_eq!(resolve_channel(&input, None).unwrap(), id);
        }
        for invalid in [
            "@",
            "UCshort",
            "https://youtube.com/watch?v=abc",
            "https://youtube.com.example/@abc",
        ] {
            assert!(resolve_channel(invalid, None).is_err());
        }
        let reply = json!({"endpoint":{"browseEndpoint":{"browseId":id}}});
        assert_eq!(resolved_id(&reply).unwrap(), id);
        assert!(
            resolved_id(&json!({"endpoint":{"browseEndpoint":{"browseId":"FEhome"}}})).is_err()
        );
    }

    #[test]
    fn search_pagination() {
        let first = search_body(" cats ", "date", "");
        assert_eq!(first["query"], "cats");
        assert!(first.get("params").is_some());
        assert!(first.get("continuation").is_none());

        let next = search_body("cats", "date", "next+/=");
        assert_eq!(next["context"], first["context"]);
        assert_eq!(next["continuation"], "next+/=");
        assert!(next.get("query").is_none() && next.get("params").is_none());

        let marker = |token: &str| {
            json!({"continuationItemRenderer": {
                "continuationEndpoint": {"continuationCommand": {"token": token}}
            }})
        };
        let initial = json!({"contents": {"twoColumnSearchResultsRenderer": {
            "primaryContents": {"sectionListRenderer": {"contents": [
                {"itemSectionRenderer": {"contents": [marker("nested")]}},
                marker("next+/=")
            ]}}
        }}});
        assert_eq!(search_continuation(&initial), Some("next+/="));
        let mut response = json!({"onResponseReceivedCommands": [
            {"appendContinuationItemsAction": {"continuationItems": [
                {"itemSectionRenderer": {"contents": [
                    {"videoRenderer": {"videoId": "abc", "title": {"simpleText": "Cat"}}}
                ]}}, marker("last")
            ]}}
        ]});
        assert_eq!(search_continuation(&response), Some("last"));
        assert_eq!(parse_search_response(&response, 0, true)[0].id, "abc");
        response["onResponseReceivedCommands"][0]["appendContinuationItemsAction"]
            ["continuationItems"]
            .as_array_mut()
            .unwrap()
            .pop();
        assert_eq!(search_continuation(&response), None);
    }

    #[test]
    fn test_parse_duration_seconds() {
        assert_eq!(parse_duration_seconds("0:45"), 45);
        assert_eq!(parse_duration_seconds("12:34"), 754);
        assert_eq!(parse_duration_seconds("1:02:03"), 3723);
        assert_eq!(parse_duration_seconds("LIVE"), 0);
        assert_eq!(parse_duration_seconds(""), 0);
    }

    #[test]
    fn test_parse_search_response_and_hide_shorts() {
        let sample = json!({
            "contents": {
                "twoColumnSearchResultsRenderer": {
                    "primaryContents": {
                        "sectionListRenderer": {
                            "contents": [{
                                "itemSectionRenderer": {
                                    "contents": [
                                        {
                                            "videoRenderer": {
                                                "videoId": "dQw4w9WgXcQ",
                                                "title": {"runs": [{"text": "Normal Video"}]},
                                                "ownerText": {"runs": [{"text": "Channel One", "navigationEndpoint": {"browseEndpoint": {"browseId": "UC123"}}}]},
                                                "lengthText": {"simpleText": "10:05"},
                                                "shortViewCountText": {"simpleText": "1.2M views"},
                                                "publishedTimeText": {"simpleText": "2 days ago"},
                                                "thumbnail": {"thumbnails": [{"url": "https://img/hq.jpg"}]}
                                            }
                                        },
                                        {
                                            "videoRenderer": {
                                                "videoId": "short123456",
                                                "title": {"runs": [{"text": "Quick Clip"}]},
                                                "ownerText": {"runs": [{"text": "Shorts Maker"}]},
                                                "lengthText": {"simpleText": "0:30"},
                                                "navigationEndpoint": {"commandMetadata": {"webCommandMetadata": {"url": "/shorts/short123456"}}}
                                            }
                                        }
                                    ]
                                }
                            }]
                        }
                    }
                }
            }
        });

        let all = parse_search_response(&sample, 10, false);
        assert_eq!(all.len(), 2);
        assert_eq!(all[0].id, "dQw4w9WgXcQ");
        assert_eq!(all[0].channel_id, "UC123");
        assert_eq!(all[0].duration_sec, 605);
        assert!(!all[0].is_short);
        assert!(all[1].is_short);

        let no_shorts = parse_search_response(&sample, 10, true);
        assert_eq!(no_shorts.len(), 1);
        assert_eq!(no_shorts[0].id, "dQw4w9WgXcQ");
    }
}
