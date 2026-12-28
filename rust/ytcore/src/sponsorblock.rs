use crate::innertube::build_agent;
use serde::{Deserialize, Serialize};
use std::io::Read;

const MAX_SB_BYTES: u64 = 2 * 1024 * 1024;

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct SponsorSegment {
    pub start: f64,
    pub end: f64,
    pub category: String,
}

#[derive(Debug, Deserialize)]
struct RawSegment {
    segment: [f64; 2],
    category: String,
}

pub fn fetch_segments(
    video_id: &str,
    categories: &[String],
    proxy: Option<&str>,
) -> Result<Vec<SponsorSegment>, String> {
    let vid = video_id.trim();
    if vid.is_empty() {
        return Ok(Vec::new());
    }

    let cats: Vec<String> = if categories.is_empty() {
        vec![
            "sponsor".into(),
            "selfpromo".into(),
            "interaction".into(),
            "intro".into(),
            "outro".into(),
        ]
    } else {
        categories.to_vec()
    };

    let cats_json = serde_json::to_string(&cats).unwrap_or_else(|_| "[\"sponsor\"]".into());
    let encoded_cats = percent_encode(&cats_json);
    let url = format!(
        "https://sponsor.ajay.app/api/skipSegments?videoID={vid}&categories={encoded_cats}"
    );

    let agent = build_agent(proxy, 6)?;
    match agent.get(&url).call() {
        Ok(resp) => {
            let mut raw = Vec::new();
            resp.into_reader()
                .take(MAX_SB_BYTES + 1)
                .read_to_end(&mut raw)
                .map_err(|e| format!("sponsorblock read failed: {e}"))?;
            if raw.len() as u64 > MAX_SB_BYTES {
                return Err("sponsorblock response too large".into());
            }
            let body = String::from_utf8_lossy(&raw);
            parse_and_merge_segments(&body)
        }
        Err(ureq::Error::Status(404, _)) => Ok(Vec::new()),
        Err(e) => Err(format!("sponsorblock request failed: {e}")),
    }
}

pub fn parse_and_merge_segments(raw_json: &str) -> Result<Vec<SponsorSegment>, String> {
    let raw: Vec<RawSegment> =
        serde_json::from_str(raw_json).map_err(|e| format!("sponsorblock parse failed: {e}"))?;

    let mut segs: Vec<SponsorSegment> = raw
        .into_iter()
        .filter(|r| r.segment[1] > r.segment[0])
        .map(|r| SponsorSegment {
            start: r.segment[0],
            end: r.segment[1],
            category: r.category,
        })
        .collect();

    segs.sort_by(|a, b| a.start.total_cmp(&b.start));

    let mut merged: Vec<SponsorSegment> = Vec::with_capacity(segs.len());
    for seg in segs {
        if let Some(last) = merged.last_mut() {
            if seg.start <= last.end + 0.5 {
                if seg.end > last.end {
                    last.end = seg.end;
                }
                continue;
            }
        }
        merged.push(seg);
    }

    Ok(merged)
}

fn percent_encode(s: &str) -> String {
    let mut out = String::with_capacity(s.len() * 2);
    for b in s.bytes() {
        match b {
            b'A'..=b'Z' | b'a'..=b'z' | b'0'..=b'9' | b'-' | b'_' | b'.' | b'~' => {
                out.push(b as char);
            }
            _ => out.push_str(&format!("%{:02X}", b)),
        }
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_parse_and_merge_segments() {
        let json = r#"[
            {"segment": [30.0, 45.0], "category": "sponsor"},
            {"segment": [10.0, 20.0], "category": "intro"},
            {"segment": [44.8, 60.0], "category": "selfpromo"}
        ]"#;

        let merged = parse_and_merge_segments(json).unwrap();
        assert_eq!(merged.len(), 2);
        assert_eq!(merged[0].start, 10.0);
        assert_eq!(merged[0].end, 20.0);
        assert_eq!(merged[1].start, 30.0);
        assert_eq!(merged[1].end, 60.0);
    }
}
