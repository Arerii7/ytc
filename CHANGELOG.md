# Changelog

## v0.4.0

- Go back and forward through searches, channels, playlists and tabs. Returning restores the previous results and scroll position.
- Recall recent queries with the arrow keys in search. Clear local query history with `:clear-searches`.
- Select multiple videos to queue, bookmark or download. Downloads run two at a time.
- Copy video links and share the current playback position. Adjust playback speed from the keyboard.
- Restore upcoming videos in order without autoplay. SQLite adds the queue and search history tables on startup.
- Use shortcuts with the standard Russian keyboard layout and keep typing search queries in the active language.
- Choose a preferred video codec and audio language. Stream selection supports automatic and HTTPS modes. SABR support has been removed.
- Improve mpv startup, download diagnostics and preview caching. Detect Sixel support in foot.

See the [English](README.md#keybindings) or [Russian](README.ru.md#горячие-клавиши) shortcut guide. If a custom key conflicts with a new default, rebind either action in `keymap.toml` and run `ytc --check-config`.
