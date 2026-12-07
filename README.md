# ytc

[![Go + Rust](https://img.shields.io/badge/Go_%2B_Rust-single_binary-00ADD8?style=flat-square&logo=go&logoColor=white)](#architecture)
[![License: MIT](https://img.shields.io/badge/License-MIT-f5a97f.svg?style=flat-square)](LICENSE)

**English** | [Русский](README.ru.md)

A fast, compact terminal YouTube client combining the quick CLI ergonomics of `ani-cli` with a full-featured Bubble Tea TUI — compiled into a single self-contained binary powered by **Go + Rust**.

![ytc preview in Ghostty](screenshots/preview.png)

## Features

* **Fast native search without API keys** — direct YouTube InnerTube JSON search in Rust (`ytcore`) with automatic fallback to `yt-dlp`.
* **HD terminal thumbnails** — auto-detects **Ghostty** and **Kitty** to render crisp native PNG thumbnails inside TUI panes via Kitty Graphics Protocol Unicode Placeholders (`U=1`), with automatic 4:3 letterbox cropping and disk cache. Falls back cleanly to truecolor ANSI half-blocks, Sixel, or iTerm2.
* **Persistent `mpv` IPC controller** — event-driven Unix JSON IPC (`observe_property`) for a single managed player window: playback queue, pause/seek/volume from the terminal, and automatic resume from your exact timestamp.
* **Built-in SponsorBlock** — fetches and merges segments in Rust and skips them automatically over `mpv` IPC.
* **Local RSS subscriptions** — parallel Rust XML fetcher for YouTube channel RSS feeds (no Google account or API key required).
* **SQLite persistence** — watch history with saved timestamps, bookmarks, and local subscriptions.
* **Background downloads** — download video or audio via `yt-dlp` with live progress tracking in the TUI.
* **`ani-cli`-style quick modes** — instant search, direct URL playback, audio-only mode, and one-command resume (`ytc -c`).

## Architecture

`ytc` links a Rust static library (`libytcore.a`) directly into the Go binary via `cgo`, producing a single standalone executable:

* **Rust (`rust/ytcore`)** — performance- and parsing-critical core: YouTube InnerTube search, parallel RSS feed parser, SponsorBlock client, and thumbnail decoding/resizing/rendering (`image`, `ureq`, `quick-xml`).
* **Go (`cmd/ytc`, `internal/...`)** — CLI flags, Bubble Tea / Lip Gloss TUI, event-driven `mpv` JSON IPC controller, pure-Go SQLite storage, TOML config, and `yt-dlp` integration.

## Dependencies

* **Runtime:** `mpv`, `yt-dlp`, `deno` (for YouTube JS challenges), and `ffmpeg` (for muxing 1080p+ downloads)
* **Build:** `go`, `rust` (`cargo`), `gcc` (and `binutils`/`objcopy` on Linux)
* **Platforms:** Linux and macOS

On Arch Linux:
```bash
sudo pacman -S --needed go rust mpv yt-dlp ffmpeg deno
```

## Build & Install

```bash
make build      # builds Rust libytcore.a and links single ./ytc binary
make test       # runs both Rust and Go test suites
make install    # installs to ~/.local/bin/ytc
```

## Usage

```bash
ytc                          # launch interactive TUI
ytc "linux terminal"         # open TUI and search immediately
ytc -s                       # open directly on RSS Subscriptions feed
ytc -a "lofi hip hop"        # start in audio-only mode
ytc -q 720 "rust tutorial"   # override video quality (best, 1080, 720, 480, 360)
ytc -c                       # continue last watched video from saved timestamp
ytc "https://youtu.be/..."   # play a direct URL (YouTube or any yt-dlp site)
```

### CLI Flags

| Flag | Description |
| :--- | :--- |
| `-a` | Audio-only mode |
| `-c` | Continue the last watched video from its saved timestamp |
| `-s` | Start on the Subscriptions RSS feed tab |
| `-q <quality>` | Video quality (`best`, `1080`, `720`, `480`, `360`) |
| `--lang <lang>` | UI language (`auto`, `en`, `ru`) |
| `--no-shorts` / `--shorts` | Hide or show YouTube Shorts |
| `--preview <proto>` | Thumbnail protocol (`auto`, `kitty`, `ansi`, `sixel`, `iterm2`, `none`) |
| `--cookies <browser>` | Pass browser cookies to `yt-dlp` (e.g. `firefox`, `chromium`) |
| `--proxy <url>` | HTTP/SOCKS proxy URL |
| `--version` | Show version and config/data/cache paths |

### Keybindings

| Key | Action |
| :--- | :--- |
| `/` | Focus search bar (`Enter` to search, `Esc` to cancel) |
| `j` / `k` (`↑` / `↓`), `g` / `G` | Move cursor / jump to top or bottom |
| `Tab` / `Shift+Tab` / `1`–`6` | Switch tabs (`Search`, `Feed`, `History`, `Bookmarks`, `Queue`, `Downloads`) |
| `Enter` | Play selected video (auto-resumes saved position) |
| `a` | Add selected video to playback queue |
| `x` | Remove selected item from queue |
| `b` | Toggle bookmark |
| `S` | Subscribe / unsubscribe to selected video's channel |
| `c` | Browse selected video's channel |
| `d` | Download selected video (respects video/audio mode) |
| `f` | Cycle search filter (`relevance`, `date`, `views`, `long`, `medium`, `short`) |
| `H` | Toggle Shorts visibility |
| `r` | Refresh current tab (re-fetches RSS feed) |
| `Space` | Pause / resume playback |
| `[` / `]` | Seek -10s / +10s |
| `-` / `+` | Volume -5 / +5 |
| `m` | Toggle Video / Audio-only mode |
| `n` / `s` | Play next in queue / stop playback |
| `?` | Toggle help overlay |
| `q` / `Ctrl+C` | Quit cleanly (saves position, stops `mpv`, removes IPC socket) |

## Configuration

Created automatically on first run at `~/.config/ytc/config.toml` (respects `XDG_*` variables):

```toml
language = "auto"              # "auto" (follows system locale), "en", or "ru"
quality = "1080"
audio_only = false
hide_shorts = true
search_limit = 25
search_backend = "auto"        # "auto" (Rust InnerTube + yt-dlp fallback), "rust", or "yt-dlp"
preview_protocol = "auto"      # "auto", "kitty", "ansi", "sixel", "iterm2", "none"
sponsorblock = true
sponsorblock_categories = ["sponsor", "selfpromo", "interaction", "intro", "outro"]
cookies_from_browser = ""
proxy = ""
download_dir = "~/Videos/ytc"
extra_mpv_args = []
```

Data and caches are stored in `~/.local/share/ytc/ytc.db` and `~/.cache/ytc/thumbs/`.

## License

This project is licensed under the [MIT License](LICENSE).
