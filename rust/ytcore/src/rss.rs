use crate::innertube::{build_agent, VideoItem};
use quick_xml::events::Event;
use quick_xml::Reader;
use std::collections::HashSet;

pub fn fetch_rss_feeds(channel_ids: &[String], proxy: Option<&str>) -> Result<Vec<VideoItem>, String> {
    let clean_ids: Vec<String> = channel_ids
        .iter()
        .map(|s| s.trim().to_string())
        .filter(|s| !s.is_empty())
        .collect();

    if clean_ids.is_empty() {
        return Ok(Vec::new());
    }

    let agent = build_agent(proxy, 10)?;
    let max_workers = clean_ids.len().min(8);
    let chunk_size = clean_ids.len().div_ceil(max_workers);

    let mut all_items: Vec<VideoItem> = Vec::new();

    std::thread::scope(|s| {
        let mut handles = Vec::new();
        for chunk in clean_ids.chunks(chunk_size) {
            let agent_ref = &agent;
            handles.push(s.spawn(move || {
                let mut local = Vec::new();
                for cid in chunk {
                    let url = format!("https://www.youtube.com/feeds/videos.xml?channel_id={cid}");
                    if let Ok(resp) = agent_ref.get(&url).call() {
                        if let Ok(xml) = resp.into_string() {
                            local.extend(parse_rss_xml(&xml));
                        }
                    }
                }
                local
            }));
        }

        for h in handles {
            if let Ok(items) = h.join() {
                all_items.extend(items);
            }
        }
    });

    // Sort newest first by RFC3339 published date (lexicographic order matches chronological for ISO-8601).
    all_items.sort_by(|a, b| b.published.cmp(&a.published));

    let mut seen = HashSet::new();
    all_items.retain(|item| seen.insert(item.id.clone()));
    Ok(all_items)
}

pub fn parse_rss_xml(xml: &str) -> Vec<VideoItem> {
    let mut reader = Reader::from_str(xml);
    reader.config_mut().trim_text(true);

    let mut buf = Vec::new();
    let mut items = Vec::new();

    let mut in_entry = false;
    let mut in_author = false;
    let mut current_tag = String::new();

    let mut video_id = String::new();
    let mut channel_id = String::new();
    let mut title = String::new();
    let mut author = String::new();
    let mut published = String::new();
    let mut thumbnail = String::new();
    let mut views = String::new();

    loop {
        match reader.read_event_into(&mut buf) {
            Ok(Event::Start(ref e)) => {
                let name = String::from_utf8_lossy(e.name().as_ref()).to_string();
                if name == "entry" {
                    in_entry = true;
                    video_id.clear();
                    channel_id.clear();
                    title.clear();
                    author.clear();
                    published.clear();
                    thumbnail.clear();
                    views.clear();
                } else if in_entry {
                    if name == "author" {
                        in_author = true;
                    }
                    current_tag = name;
                }
            }
            Ok(Event::Empty(ref e)) => {
                if in_entry {
                    let name = String::from_utf8_lossy(e.name().as_ref()).to_string();
                    if name == "media:thumbnail" {
                        for attr in e.attributes().flatten() {
                            if attr.key.as_ref() == b"url" {
                                if let Ok(v) = attr.unescape_value() {
                                    thumbnail = v.into_owned();
                                }
                            }
                        }
                    } else if name == "media:statistics" {
                        for attr in e.attributes().flatten() {
                            if attr.key.as_ref() == b"views" {
                                if let Ok(v) = attr.unescape_value() {
                                    views = format_views(&v);
                                }
                            }
                        }
                    }
                }
            }
            Ok(Event::Text(ref e)) => {
                if in_entry {
                    if let Ok(txt) = e.unescape() {
                        let text = txt.into_owned();
                        match current_tag.as_str() {
                            "yt:videoId" => video_id = text,
                            "yt:channelId" => channel_id = text,
                            "title" if !in_author && title.is_empty() => title = text,
                            "name" if in_author => author = text,
                            "published" => published = text,
                            _ => {}
                        }
                    }
                }
            }
            Ok(Event::End(ref e)) => {
                let name = String::from_utf8_lossy(e.name().as_ref()).to_string();
                if name == "author" {
                    in_author = false;
                } else if name == "entry" && in_entry {
                    in_entry = false;
                    if !video_id.is_empty() && !title.is_empty() {
                        let thumb = if thumbnail.is_empty() {
                            format!("https://i.ytimg.com/vi/{video_id}/hqdefault.jpg")
                        } else {
                            thumbnail.clone()
                        };
                        items.push(VideoItem {
                            url: format!("https://www.youtube.com/watch?v={video_id}"),
                            id: video_id.clone(),
                            title: title.clone(),
                            channel: author.clone(),
                            channel_id: channel_id.clone(),
                            duration: String::new(),
                            duration_sec: 0,
                            views: views.clone(),
                            published: published.clone(),
                            thumbnail: thumb,
                            is_live: false,
                            is_short: false,
                            is_playlist: false,
                        });
                    }
                }
                current_tag.clear();
            }
            Ok(Event::Eof) => break,
            Err(_) => break,
            _ => {}
        }
        buf.clear();
    }

    items
}

fn format_views(raw: &str) -> String {
    let Ok(n) = raw.trim().parse::<u64>() else {
        return raw.to_string();
    };
    if n >= 1_000_000 {
        format!("{:.1}M views", n as f64 / 1_000_000.0)
    } else if n >= 1_000 {
        format!("{:.1}K views", n as f64 / 1_000.0)
    } else {
        format!("{n} views")
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_parse_rss_xml() {
        let xml = r#"<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns:yt="http://www.youtube.com/xml/schemas/2015" xmlns:media="http://search.yahoo.com/mrss/" xmlns="http://www.w3.org/2005/Atom">
  <entry>
    <id>yt:video:abc123XYZ</id>
    <yt:videoId>abc123XYZ</yt:videoId>
    <yt:channelId>UCtest001</yt:channelId>
    <title>Rust &amp; Go Hybrid Demo</title>
    <author><name>DevChannel</name></author>
    <published>2026-12-06T12:00:00+00:00</published>
    <media:group>
      <media:thumbnail url="https://i1.ytimg.com/vi/abc123XYZ/hqdefault.jpg" width="480" height="360"/>
      <media:community>
        <media:statistics views="42500"/>
      </media:community>
    </media:group>
  </entry>
</feed>"#;

        let items = parse_rss_xml(xml);
        assert_eq!(items.len(), 1);
        assert_eq!(items[0].id, "abc123XYZ");
        assert_eq!(items[0].channel_id, "UCtest001");
        assert_eq!(items[0].title, "Rust & Go Hybrid Demo");
        assert_eq!(items[0].channel, "DevChannel");
        assert_eq!(items[0].views, "42.5K views");
    }
}
