use crate::innertube::build_agent;
use base64::Engine;
use image::imageops::FilterType;
use image::{DynamicImage, GenericImageView, ImageFormat};
use serde::Serialize;
use std::fs;
use std::io::Cursor;
use std::path::{Path, PathBuf};

const MAX_CACHE_FILES: usize = 250;
const MAX_IMAGE_BYTES: u64 = 5 * 1024 * 1024;
static CACHE_LOCK: std::sync::Mutex<()> = std::sync::Mutex::new(());

// Official Kitty Graphics Protocol Unicode Placeholder combining diacritics (rows/cols 0..29).
const KITTY_DIACRITICS: &[char] = &[
    '\u{0305}', '\u{030D}', '\u{030E}', '\u{0310}', '\u{0312}',
    '\u{033D}', '\u{033E}', '\u{033F}', '\u{0346}', '\u{034A}',
    '\u{034B}', '\u{034C}', '\u{0350}', '\u{0351}', '\u{0352}',
    '\u{0357}', '\u{035B}', '\u{0363}', '\u{0364}', '\u{0365}',
    '\u{0366}', '\u{0367}', '\u{0368}', '\u{0369}', '\u{036A}',
    '\u{036B}', '\u{036C}', '\u{036D}', '\u{036E}', '\u{036F}',
];

#[derive(Debug, Clone, Serialize, PartialEq)]
pub struct PreviewResult {
    pub transmit: String,
    pub display: String,
}

pub fn render_preview_from_url(
    url: &str,
    cache_key: &str,
    cache_dir: &str,
    width: u32,
    height: u32,
    protocol: &str,
    proxy: Option<&str>,
) -> Result<PreviewResult, String> {
    if url.trim().is_empty() || width == 0 || height == 0 {
        return Ok(PreviewResult {
            transmit: String::new(),
            display: String::new(),
        });
    }

    // Bound allocations and cell-to-pixel arithmetic for all FFI callers.
    if width > 512 || height > 256 {
        return Err("preview dimensions too large".into());
    }
    let (bytes, from_cache) = load_or_fetch_bytes(url, cache_key, cache_dir, proxy)?;
    let img = match image::load_from_memory(&bytes) {
        Ok(img) => img,
        Err(_) if from_cache => {
            remove_cached_file(cache_key, cache_dir);
            let fresh = fetch_and_cache_bytes(url, cache_key, cache_dir, proxy)?;
            image::load_from_memory(&fresh)
                .map_err(|e| format!("thumbnail decode failed: {e}"))?
        }
        Err(e) => return Err(format!("thumbnail decode failed: {e}")),
    };
    let cropped = crop_black_bars(&img);

    let proto = resolve_protocol(protocol);
    let img_id = stable_image_id(cache_key);
    Ok(render_image(&cropped, width, height, proto, img_id))
}

fn resolve_protocol(protocol: &str) -> &'static str {
    match protocol.trim().to_lowercase().as_str() {
        "kitty" => "kitty",
        "iterm2" | "iterm" => "iterm2",
        "sixel" => "sixel",
        "ansi" => "ansi",
        "none" | "off" => "none",
        "auto" | "" => detect_terminal_protocol(),
        _ => "ansi",
    }
}

fn detect_terminal_protocol() -> &'static str {
    let term_program = std::env::var("TERM_PROGRAM").unwrap_or_default().to_lowercase();
    let term = std::env::var("TERM").unwrap_or_default().to_lowercase();
    let has_kitty_env = std::env::var("KITTY_WINDOW_ID")
        .map(|v| !v.is_empty())
        .unwrap_or(false);

    if term == "foot" || term.starts_with("foot-") || term_program == "foot" {
        return "sixel";
    }
    if has_kitty_env || term_program.contains("ghostty") || term.contains("kitty") {
        return "kitty";
    }
    if term_program.contains("iterm") {
        return "iterm2";
    }
    "ansi"
}

fn stable_image_id(key: &str) -> u32 {
    let mut hash: u32 = 2166136261;
    for b in key.bytes() {
        hash ^= b as u32;
        hash = hash.wrapping_mul(16777619);
    }
    // Keep within 1..=65000 (non-zero, safe 24-bit RGB foreground ID).
    (hash % 65000) + 1
}

// YouTube hqdefault.jpg (480x360) has 45px black letterbox bars top & bottom; trim them cleanly.
fn crop_black_bars(img: &DynamicImage) -> DynamicImage {
    let (w, h) = img.dimensions();
    if w < 100 || h < 80 {
        return img.clone();
    }
    // Only trim 4:3 images where top & bottom 12.5% bands are nearly solid black.
    let ratio = w as f64 / h as f64;
    if ratio > 1.55 {
        return img.clone();
    }

    let rgb = img.to_rgb8();
    let is_black_row = |y: u32| -> bool {
        let step = (w / 16).max(1);
        let mut x = 0;
        while x < w {
            let p = rgb.get_pixel(x, y);
            if p[0] > 18 || p[1] > 18 || p[2] > 18 {
                return false;
            }
            x += step;
        }
        true
    };

    let mut top = 0u32;
    while top < h / 4 && is_black_row(top) {
        top += 1;
    }
    let mut bottom = h;
    while bottom > h * 3 / 4 && is_black_row(bottom - 1) {
        bottom -= 1;
    }

    if top > 4 && bottom > top + h / 2 {
        return img.crop_imm(0, top, w, bottom - top);
    }
    img.clone()
}

fn sanitize_key(key: &str) -> String {
    key.chars()
        .map(|c| if c.is_ascii_alphanumeric() || c == '-' || c == '_' { c } else { '_' })
        .take(64)
        .collect()
}

fn cache_file_path(cache_key: &str, cache_dir: &str) -> Option<PathBuf> {
    if cache_dir.trim().is_empty() || cache_key.trim().is_empty() {
        return None;
    }
    Some(Path::new(cache_dir).join(format!("{}.img", sanitize_key(cache_key))))
}

fn remove_cached_file(cache_key: &str, cache_dir: &str) {
    if let Some(path) = cache_file_path(cache_key, cache_dir) {
        let _guard = CACHE_LOCK.lock().unwrap_or_else(|e| e.into_inner());
        let _ = fs::remove_file(path);
    }
}

fn load_or_fetch_bytes(
    url: &str,
    cache_key: &str,
    cache_dir: &str,
    proxy: Option<&str>,
) -> Result<(Vec<u8>, bool), String> {
    use std::io::Read;
    if let Some(path) = cache_file_path(cache_key, cache_dir) {
        let _guard = CACHE_LOCK.lock().unwrap_or_else(|e| e.into_inner());
        if let Ok(file) = fs::File::open(&path) {
            let mut data = Vec::new();
            if file.take(MAX_IMAGE_BYTES + 1).read_to_end(&mut data).is_ok()
                && !data.is_empty()
                && data.len() as u64 <= MAX_IMAGE_BYTES
            {
                return Ok((data, true));
            }
        }
    }
    Ok((fetch_and_cache_bytes(url, cache_key, cache_dir, proxy)?, false))
}

fn fetch_and_cache_bytes(
    url: &str,
    cache_key: &str,
    cache_dir: &str,
    proxy: Option<&str>,
) -> Result<Vec<u8>, String> {
    use std::io::Read;
    let agent = build_agent(proxy, 10)?;
    let resp = agent
        .get(url)
        .call()
        .map_err(|e| format!("thumbnail fetch failed: {e}"))?;

    let mut data = Vec::with_capacity(64 * 1024);
    resp.into_reader()
        .take(MAX_IMAGE_BYTES + 1)
        .read_to_end(&mut data)
        .map_err(|e| format!("thumbnail read failed: {e}"))?;

    if data.len() as u64 > MAX_IMAGE_BYTES {
        return Err("thumbnail too large".into());
    }
    if let Some(path) = cache_file_path(cache_key, cache_dir) {
        let _guard = CACHE_LOCK.lock().unwrap_or_else(|e| e.into_inner());
        if let Some(parent) = path.parent() {
            let _ = fs::create_dir_all(parent);
            let tmp = parent.join(format!(
                ".{}.{}.tmp",
                sanitize_key(cache_key),
                std::process::id()
            ));
            if fs::write(&tmp, &data).is_ok() {
                if fs::rename(&tmp, &path).is_err() {
                    let _ = fs::remove_file(&tmp);
                }
            } else {
                let _ = fs::remove_file(&tmp);
            }
            prune_cache(parent);
        }
    }

    Ok(data)
}

fn prune_cache(dir: &Path) {
    let Ok(entries) = fs::read_dir(dir) else {
        return;
    };
    let mut files: Vec<(std::time::SystemTime, PathBuf)> = entries
        .flatten()
        .filter_map(|e| {
            let p = e.path();
            if p.extension().and_then(|x| x.to_str()) != Some("img") {
                return None;
            }
            let mtime = e.metadata().ok()?.modified().ok()?;
            Some((mtime, p))
        })
        .collect();

    if files.len() <= MAX_CACHE_FILES {
        return;
    }
    files.sort_by_key(|(t, _)| *t);
    let to_remove = files.len() - MAX_CACHE_FILES;
    for (_, path) in files.into_iter().take(to_remove) {
        let _ = fs::remove_file(path);
    }
}

pub fn render_image(img: &DynamicImage, width: u32, height: u32, protocol: &str, img_id: u32) -> PreviewResult {
    match protocol {
        "none" => PreviewResult {
            transmit: String::new(),
            display: String::new(),
        },
        "kitty" => render_kitty_unicode_placeholder(img, width, height, img_id),
        "iterm2" => PreviewResult {
            transmit: String::new(),
            display: render_iterm2(img, width, height),
        },
        "sixel" => PreviewResult {
            transmit: String::new(),
            display: render_sixel(img, width, height),
        },
        _ => PreviewResult {
            transmit: String::new(),
            display: render_ansi_halfblocks(img, width, height),
        },
    }
}

pub fn render_ansi_halfblocks(img: &DynamicImage, cols: u32, rows: u32) -> String {
    let target_w = cols.max(2);
    let target_h = (rows.max(1)) * 2;

    let (src_w, src_h) = img.dimensions();
    let scale = (target_w as f64 / src_w.max(1) as f64)
        .min(target_h as f64 / src_h.max(1) as f64);
    let new_w = ((src_w as f64 * scale).round() as u32).clamp(2, target_w);
    let mut new_h = ((src_h as f64 * scale).round() as u32).clamp(2, target_h);
    if !new_h.is_multiple_of(2) {
        new_h = (new_h + 1).min(target_h);
    }

    let resized = img.resize_exact(new_w, new_h, FilterType::Lanczos3).to_rgb8();
    let mut out = String::with_capacity((new_w * (new_h / 2) * 28) as usize);

    for y in (0..new_h).step_by(2) {
        if y > 0 {
            out.push('\n');
        }
        for x in 0..new_w {
            let top = resized.get_pixel(x, y);
            let bot = if y + 1 < new_h {
                resized.get_pixel(x, y + 1)
            } else {
                top
            };
            out.push_str(&format!(
                "\x1b[38;2;{};{};{};48;2;{};{};{}m▀",
                top[0], top[1], top[2], bot[0], bot[1], bot[2]
            ));
        }
        out.push_str("\x1b[0m");
    }

    out
}

fn encode_png_base64(img: &DynamicImage, max_w: u32, max_h: u32) -> Option<String> {
    let resized = img.resize(max_w, max_h, FilterType::Lanczos3);
    let mut buf = Cursor::new(Vec::new());
    resized.write_to(&mut buf, ImageFormat::Png).ok()?;
    Some(base64::engine::general_purpose::STANDARD.encode(buf.into_inner()))
}

// Kitty Graphics Protocol with Unicode Placeholders (U=1):
// Crisp native HD PNG in Ghostty/Kitty while keeping TUI layout/borders 100% intact.
fn render_kitty_unicode_placeholder(img: &DynamicImage, cols: u32, rows: u32, img_id: u32) -> PreviewResult {
    let c = cols.clamp(4, 80);
    let r = rows.clamp(2, KITTY_DIACRITICS.len() as u32);

    // High pixel density (~16x32 px per terminal cell) for sharp thumbnails on HiDPI displays.
    let Some(b64) = encode_png_base64(img, c * 16, r * 32) else {
        return PreviewResult {
            transmit: String::new(),
            display: String::new(),
        };
    };

    let id = img_id.max(1);
    let bytes = b64.as_bytes();
    let chunk_size = 4096;
    let mut transmit = String::with_capacity(bytes.len() + 256);

    for (idx, chunk) in bytes.chunks(chunk_size).enumerate() {
        let more = if (idx + 1) * chunk_size < bytes.len() { 1 } else { 0 };
        let chunk_str = std::str::from_utf8(chunk).unwrap_or_default();
        if idx == 0 {
            transmit.push_str(&format!(
                "\x1b_Ga=T,U=1,q=2,f=100,i={id},c={c},r={r},m={more};{chunk_str}\x1b\\"
            ));
        } else {
            transmit.push_str(&format!("\x1b_Gm={more};{chunk_str}\x1b\\"));
        }
    }

    let cr = (id >> 16) & 0xff;
    let cg = (id >> 8) & 0xff;
    let cb = id & 0xff;
    let fg = format!("\x1b[38;2;{cr};{cg};{cb}m");

    let mut display = String::with_capacity((c * r * 8) as usize);
    for row in 0..r {
        if row > 0 {
            display.push('\n');
        }
        let row_d = KITTY_DIACRITICS[row as usize];
        display.push_str(&fg);
        // First cell sets row + col=0; subsequent cells with the same row diacritic auto-increment col.
        display.push('\u{10EEEE}');
        display.push(row_d);
        display.push(KITTY_DIACRITICS[0]);
        for _ in 1..c {
            display.push('\u{10EEEE}');
            display.push(row_d);
        }
        display.push_str("\x1b[39m");
    }

    PreviewResult { transmit, display }
}

fn render_iterm2(img: &DynamicImage, cols: u32, rows: u32) -> String {
    let Some(b64) = encode_png_base64(img, cols * 16, rows * 32) else {
        return String::new();
    };
    format!("\x1b]1337;File=inline=1;width={cols};height={rows};preserveAspectRatio=1:{b64}\x07")
}

fn render_sixel(img: &DynamicImage, cols: u32, rows: u32) -> String {
    let max_w = (cols * 8).clamp(16, 480);
    let max_h = (rows * 16).clamp(12, 360);
    let resized = img.resize(max_w, max_h, FilterType::Lanczos3).to_rgb8();
    let (w, h) = resized.dimensions();

    let mut out = String::with_capacity((w * h / 2) as usize + 1024);
    out.push_str("\x1bPq");

    for r in 0..4u32 {
        for g in 0..4u32 {
            for b in 0..4u32 {
                let idx = r * 16 + g * 4 + b;
                out.push_str(&format!(
                    "#{idx};2;{};{};{}",
                    r * 100 / 3,
                    g * 100 / 3,
                    b * 100 / 3
                ));
            }
        }
    }

    // Only rows within the current band are read, including the last partial band.
    let mut grid = vec![0u8; (w * 6) as usize];
    for band in (0..h).step_by(6) {
        let mut used = [false; 64];
        for dy in 0..6 {
            let y = band + dy;
            if y >= h {
                break;
            }
            for x in 0..w {
                let p = resized.get_pixel(x, y);
                let idx = ((p[0] >> 6) << 4) | ((p[1] >> 6) << 2) | (p[2] >> 6);
                used[idx as usize] = true;
                grid[(dy * w + x) as usize] = idx;
            }
        }

        let mut first_color = true;
        for color in 0..64u8 {
            if !used[color as usize] {
                continue;
            }
            if !first_color {
                out.push('$');
            }
            first_color = false;
            out.push_str(&format!("#{color}"));
            for x in 0..w {
                let mut bits = 0u8;
                for dy in 0..6 {
                    if band + dy < h && grid[(dy * w + x) as usize] == color {
                        bits |= 1 << dy;
                    }
                }
                out.push((bits + 63) as char);
            }
        }
        out.push('-');
    }

    out.push_str("\x1b\\");
    out
}

#[cfg(test)]
mod tests {
    use super::*;
    use image::{Rgb, RgbImage};

    fn sample_img() -> DynamicImage {
        let mut img = RgbImage::new(160, 120);
        for (x, y, p) in img.enumerate_pixels_mut() {
            *p = Rgb([(x % 255) as u8, (y % 255) as u8, 128]);
        }
        DynamicImage::ImageRgb8(img)
    }

    #[test]
    fn test_render_ansi() {
        let out = render_image(&sample_img(), 10, 4, "ansi", 1);
        assert!(out.transmit.is_empty());
        assert!(out.display.contains('▀'));
        assert!(out.display.contains("\x1b[38;2;"));
    }

    #[test]
    fn test_render_kitty_unicode_placeholder() {
        let out = render_image(&sample_img(), 10, 4, "kitty", 42);
        assert!(out.transmit.starts_with("\x1b_Ga=T,U=1,q=2,f=100,i=42,c=10,r=4,"));
        assert!(out.display.contains('\u{10EEEE}'));
        assert!(out.display.contains("\x1b[38;2;0;0;42m"));
        assert_eq!(out.display.lines().count(), 4);
    }

    #[test]
    fn test_render_iterm_sixel() {
        let img = sample_img();
        assert!(render_image(&img, 10, 4, "iterm2", 1).display.starts_with("\x1b]1337;File="));
        assert!(render_image(&img, 10, 4, "sixel", 1).display.starts_with("\x1bPq"));
    }

    #[test]
    fn test_crop_black_bars() {
        let mut img = RgbImage::new(480, 360);
        for (x, y, p) in img.enumerate_pixels_mut() {
            if !(45..315).contains(&y) {
                *p = Rgb([0, 0, 0]);
            } else {
                *p = Rgb([(x % 255) as u8, 180, 200]);
            }
        }
        let cropped = crop_black_bars(&DynamicImage::ImageRgb8(img));
        assert_eq!(cropped.dimensions(), (480, 270));
    }
}
