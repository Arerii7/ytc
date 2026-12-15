pub mod innertube;
pub mod preview;
pub mod rss;
pub mod sponsorblock;

use serde::Serialize;
use std::ffi::{CStr, CString};
use std::os::raw::c_char;
use std::panic::{catch_unwind, AssertUnwindSafe};

#[derive(Serialize)]
struct FfiEnvelope<T: Serialize> {
    ok: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    data: Option<T>,
    #[serde(skip_serializing_if = "Option::is_none")]
    error: Option<String>,
}

unsafe fn cstr_to_string(ptr: *const c_char) -> String {
    if ptr.is_null() {
        return String::new();
    }
    CStr::from_ptr(ptr).to_string_lossy().into_owned()
}

fn to_c_json<T: Serialize>(res: Result<T, String>) -> *mut c_char {
    let env = match res {
        Ok(data) => FfiEnvelope {
            ok: true,
            data: Some(data),
            error: None,
        },
        Err(err) => FfiEnvelope {
            ok: false,
            data: None,
            error: Some(err),
        },
    };
    let json = serde_json::to_string(&env)
        .unwrap_or_else(|_| "{\"ok\":false,\"error\":\"serialization failed\"}".to_string());
    CString::new(json)
        .unwrap_or_else(|_| CString::new("{\"ok\":false,\"error\":\"nul byte\"}").unwrap())
        .into_raw()
}

fn guard_ffi<T: Serialize, F: FnOnce() -> Result<T, String>>(f: F) -> *mut c_char {
    match catch_unwind(AssertUnwindSafe(|| to_c_json(f()))) {
        Ok(ptr) => ptr,
        Err(_) => to_c_json::<T>(Err("panic inside ytcore".to_string())),
    }
}

/// Search for videos and return up to the requested limit.
///
/// # Safety
/// Each pointer must be null or refer to a readable, immutable, NUL-terminated
/// string for the duration of the call. Free the result with [`ytcore_free_string`].
#[no_mangle]
pub unsafe extern "C" fn ytcore_search(
    query: *const c_char,
    filter: *const c_char,
    limit: i32,
    hide_shorts: i32,
    proxy: *const c_char,
) -> *mut c_char {
    guard_ffi(|| {
        let q = cstr_to_string(query);
        let f = cstr_to_string(filter);
        let p = cstr_to_string(proxy);
        let lim = if limit <= 0 { 25 } else { limit as usize };
        let mut page = innertube::search_page(&q, &f, "", hide_shorts != 0, Some(&p))?;
        page.items.truncate(lim);
        Ok(page.items)
    })
}

/// Fetch a search page and its continuation token.
///
/// # Safety
/// Each pointer must be null or refer to a readable, immutable, NUL-terminated
/// string for the duration of the call. Free the result with [`ytcore_free_string`].
#[no_mangle]
pub unsafe extern "C" fn ytcore_search_page(
    query: *const c_char,
    filter: *const c_char,
    continuation: *const c_char,
    hide_shorts: i32,
    proxy: *const c_char,
) -> *mut c_char {
    guard_ffi(|| {
        innertube::search_page(
            &cstr_to_string(query),
            &cstr_to_string(filter),
            &cstr_to_string(continuation),
            hide_shorts != 0,
            Some(&cstr_to_string(proxy)),
        )
    })
}

/// Resolve a channel URL, ID or handle.
///
/// # Safety
/// Each pointer must be null or refer to a readable, immutable, NUL-terminated
/// string for the duration of the call. Free the result with [`ytcore_free_string`].
#[no_mangle]
pub unsafe extern "C" fn ytcore_resolve_channel(
    input: *const c_char,
    proxy: *const c_char,
) -> *mut c_char {
    guard_ffi(|| innertube::resolve_channel(&cstr_to_string(input), Some(&cstr_to_string(proxy))))
}

/// Fetch recent videos for the supplied channel IDs.
///
/// # Safety
/// Each pointer must be null or refer to a readable, immutable, NUL-terminated
/// string for the duration of the call. Free the result with [`ytcore_free_string`].
#[no_mangle]
pub unsafe extern "C" fn ytcore_fetch_rss(
    channel_ids_json: *const c_char,
    proxy: *const c_char,
) -> *mut c_char {
    guard_ffi(|| {
        let raw = cstr_to_string(channel_ids_json);
        let p = cstr_to_string(proxy);
        let ids: Vec<String> =
            serde_json::from_str(&raw).map_err(|e| format!("invalid channel_ids json: {e}"))?;
        rss::fetch_rss_feeds(&ids, Some(p.as_str()))
    })
}

/// Fetch SponsorBlock segments for a video.
///
/// # Safety
/// Each pointer must be null or refer to a readable, immutable, NUL-terminated
/// string for the duration of the call. Free the result with [`ytcore_free_string`].
#[no_mangle]
pub unsafe extern "C" fn ytcore_sponsorblock(
    video_id: *const c_char,
    categories_json: *const c_char,
    proxy: *const c_char,
) -> *mut c_char {
    guard_ffi(|| {
        let vid = cstr_to_string(video_id);
        let raw_cats = cstr_to_string(categories_json);
        let p = cstr_to_string(proxy);
        let cats: Vec<String> = if raw_cats.trim().is_empty() {
            Vec::new()
        } else {
            serde_json::from_str(&raw_cats).unwrap_or_default()
        };
        sponsorblock::fetch_segments(&vid, &cats, Some(p.as_str()))
    })
}

/// Render a thumbnail for the requested terminal protocol.
///
/// # Safety
/// Each pointer must be null or refer to a readable, immutable, NUL-terminated
/// string for the duration of the call. Free the result with [`ytcore_free_string`].
#[no_mangle]
pub unsafe extern "C" fn ytcore_render_preview(
    url: *const c_char,
    cache_key: *const c_char,
    cache_dir: *const c_char,
    width: u32,
    height: u32,
    protocol: *const c_char,
    proxy: *const c_char,
) -> *mut c_char {
    guard_ffi(|| {
        let u = cstr_to_string(url);
        let k = cstr_to_string(cache_key);
        let d = cstr_to_string(cache_dir);
        let proto = cstr_to_string(protocol);
        let p = cstr_to_string(proxy);
        preview::render_preview_from_url(&u, &k, &d, width, height, &proto, Some(p.as_str()))
    })
}

/// Release a response allocated by ytcore.
///
/// # Safety
/// Pass null or an unchanged pointer returned by ytcore. The allocation
/// must still be owned by the caller and must never be used again.
#[no_mangle]
pub unsafe extern "C" fn ytcore_free_string(ptr: *mut c_char) {
    if !ptr.is_null() {
        drop(CString::from_raw(ptr));
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn serialization_panic_returns_owned_error() {
        struct Broken;
        impl Serialize for Broken {
            fn serialize<S: serde::Serializer>(&self, _: S) -> Result<S::Ok, S::Error> {
                panic!("serializer failed")
            }
        }
        let ptr = guard_ffi(|| Ok(Broken));
        assert!(!ptr.is_null());
        unsafe {
            let response = cstr_to_string(ptr);
            ytcore_free_string(ptr);
            ytcore_free_string(std::ptr::null_mut());
            assert!(response.contains("panic inside ytcore"));
        }
    }
}
