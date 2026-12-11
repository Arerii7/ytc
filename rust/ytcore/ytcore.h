#ifndef YTCORE_H
#define YTCORE_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

/* Inputs are borrowed NUL-terminated strings. Each non-NULL JSON result
 * belongs to the caller. Release it exactly once with ytcore_free_string,
 * never libc free. No input pointers are retained after return. */
char *ytcore_search(const char *query, const char *filter, int32_t limit, int32_t hide_shorts, const char *proxy);
char *ytcore_search_page(const char *query, const char *filter, const char *continuation, int32_t hide_shorts, const char *proxy);
char *ytcore_resolve_channel(const char *input, const char *proxy);
char *ytcore_fetch_rss(const char *channel_ids_json, const char *proxy);
char *ytcore_sponsorblock(const char *video_id, const char *categories_json, const char *proxy);
char *ytcore_render_preview(
    const char *url,
    const char *cache_key,
    const char *cache_dir,
    uint32_t width,
    uint32_t height,
    const char *protocol,
    const char *proxy
);
void ytcore_free_string(char *ptr);

#ifdef __cplusplus
}
#endif

#endif // YTCORE_H
