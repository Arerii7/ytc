# Changelog

## v0.4.1

- Add a context action menu (`w` or right-click when mouse support is enabled) for the highlighted video, channel, playlist, or multi-selection.
- Expand the command palette (`:` or `Ctrl+P`) with context-aware actions, `quality <level>` commands, and bilingual Russian/English search.
- Add a quality picker modal (`R`), help search (`/` inside `?` / `F1`), and persistent queue reordering (`J` / `K`).
- Make bottom hints adapt to the active tab, selection count, narrow terminal widths, and custom `keymap.toml` bindings.
- Add convenience defaults: `←`/`→` for seeking, `Delete` to remove from queue or unsubscribe, `F1` for help, and `Ctrl+P` for the command palette.
- Harden SQLite locking and transactions, download directory handling (`~/` expansion, long output lines), RSS network error reporting, atomic thumbnail caching, HTTP keep-alive reuse in `ytcore`, and `XDG_RUNTIME_DIR` for mpv IPC sockets.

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
