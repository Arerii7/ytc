<div align="center">

# ytc

**Fast terminal YouTube client — Go TUI + Rust core in a single binary.**

[![Release](https://img.shields.io/github/v/release/Arerii7/ytc?style=flat-square&color=f38ba8)](https://github.com/Arerii7/ytc/releases)
[![Go + Rust](https://img.shields.io/badge/Go_%2B_Rust-single_binary-00ADD8?style=flat-square&logo=go&logoColor=white)](#architecture)
[![License: MIT](https://img.shields.io/badge/License-MIT-f5a97f.svg?style=flat-square)](LICENSE)

**English** | [Русский](README.ru.md)

[Features](#features) · [Install](#installation) · [Usage](#usage) · [Terminals](#terminal-preview-support) · [Keybindings](#keybindings) · [FAQ](#faq)

<br>

![ytc preview in Ghostty](screenshots/preview.png)

</div>

---

## Features

* **Fast native search without API keys** — direct YouTube InnerTube JSON search in Rust (`ytcore`) with automatic fallback to `yt-dlp`.
* **HD terminal thumbnails** — auto-detects **Ghostty** and **Kitty** to render crisp native PNG thumbnails inside TUI panes via Kitty Graphics Protocol Unicode Placeholders (`U=1`), with automatic 4:3 letterbox cropping and disk cache. Falls back cleanly to truecolor ANSI half-blocks, Sixel, or iTerm2.
* **Persistent `mpv` IPC controller** — event-driven Unix JSON IPC (`observe_property`) for a single managed player window: playback queue, pause/seek/volume from the terminal, and automatic resume from your exact timestamp.
* **Built-in SponsorBlock** — fetches and merges segments in Rust and skips them automatically over `mpv` IPC.
* **Local RSS subscriptions** — parallel Rust XML fetcher for YouTube channel RSS feeds (no Google account or API key required).
* **SQLite persistence** — watch history with saved timestamps, bookmarks, and local subscriptions.
* **Background downloads** — download video or audio via `yt-dlp` with live progress tracking in the TUI.
* **`ani-cli`-style quick modes & `--doctor`** — instant search, direct URL playback, audio-only mode, one-command resume (`ytc -c`), and built-in system diagnostics (`ytc --doctor`).

## Installation

### 1. Runtime Dependencies

Required: `mpv`, `yt-dlp`. Recommended: `deno` (for YouTube JS challenges) and `ffmpeg` (for muxing 1080p+ downloads).

```bash
# Arch Linux
sudo pacman -S --needed mpv yt-dlp ffmpeg deno
```

### 2. Quick Install (Linux x86_64 pre-built binary)

```bash
mkdir -p ~/.local/bin
curl -fL "https://github.com/Arerii7/ytc/releases/latest/download/ytc-linux-amd64" -o ~/.local/bin/ytc
chmod +x ~/.local/bin/ytc
ytc --doctor
```

### 3. Build from Source (Linux & macOS)

Build dependencies: `go`, `rust` (`cargo`), `gcc` (plus `binutils`/`objcopy` on Linux).

```bash
git clone https://github.com/Arerii7/ytc.git
cd ytc
make build      # builds Rust libytcore.a and links single ./ytc binary
make test       # runs both Rust and Go test suites
make install    # installs to ~/.local/bin/ytc
```

## Terminal Preview Support

| Terminal | Default (`auto`) | Quality | Notes |
| :--- | :--- | :--- | :--- |
| **Ghostty** | Kitty `U=1` | HD native pixels | Works out of the box |
| **Kitty** | Kitty `U=1` | HD native pixels | Works out of the box |
| **WezTerm / Foot / Konsole** | ANSI half-blocks | Blocky / Sixel | Try `--preview sixel` or switch to Ghostty/Kitty for HD |
| **iTerm2** | iTerm2 inline | HD native pixels | Auto-detected on macOS |
| **Alacritty / tmux / SSH** | ANSI half-blocks | Truecolor blocks | Safe everywhere; `--preview none` disables thumbnails |

## Usage

```bash
ytc                          # launch interactive TUI
ytc "linux terminal"         # open TUI and search immediately
ytc -s                       # open directly on RSS Subscriptions feed
ytc -a "lofi hip hop"        # start in audio-only mode
ytc -q 720 "rust tutorial"   # override video quality (best, 1080, 720, 480, 360)
ytc -c                       # continue last watched video from saved timestamp
ytc "https://youtu.be/..."   # play a direct URL (YouTube or any yt-dlp site)
ytc --doctor                 # verify dependencies and terminal preview support
```

### Descriptions, chapters and playlists

Press `i` for the selected video's description or `C` for chapters. In the right pane, `Tab` switches sections, `↑` / `↓` scroll or select a chapter, `Enter` jumps to it through mpv and `Esc` returns to the list. If another video is playing, the selected video starts at the chapter.

Open a playlist from the command line, paste its URL into search or press `Enter` on a playlist result. Use `f` to cycle to the `playlists` filter. Video links containing a `list` parameter open the whole playlist.

```bash
ytc "https://www.youtube.com/playlist?list=PLRAV69dS1uWQGDQoBYMZWKjzuhCaOnBpa"
```

On tab `8`, press `a` to queue a single video or `A` to queue all available videos in order. When the player is idle, the first video starts immediately. Tab `1` keeps your search results.

### Local subscriptions

```bash
ytc --import subscriptions.csv
ytc --import subscriptions.opml
ytc --subscribe @YouTube
ytc --subscribe "https://www.youtube.com/channel/UCBR8-60-B28hp2BmDPdntcQ"
```

Import merges subscriptions by channel ID and keeps existing names. It accepts YouTube Takeout CSV and NewPipe or FreeTube OPML. Channel IDs work offline. Handles, `/c/` and `/user/` links use InnerTube. In tab `7`, press `Enter` to open a channel or `x` to unsubscribe.

### CLI Flags

| Flag | Description |
| :--- | :--- |
| `-a` | Audio-only mode |
| `-c` | Continue the last watched video from its saved timestamp |
| `--import <file>` | Import subscriptions from CSV or OPML |
| `--subscribe <channel>` | Add a channel by URL, ID or `@handle` |
| `-s` | Start on the Subscriptions RSS feed tab |
| `-q <quality>` | Video quality (`best`, `1080`, `720`, `480`, `360`) |
| `--lang <lang>` | UI language (`auto`, `en`, `ru`) |
| `--no-shorts` / `--shorts` | Hide or show YouTube Shorts |
| `--preview <proto>` | Thumbnail protocol (`auto`, `kitty`, `ansi`, `sixel`, `iterm2`, `none`) |
| `--cookies <browser>` | Pass browser cookies to `yt-dlp` (e.g. `firefox`, `chromium`) |
| `--proxy <url>` | HTTP/SOCKS proxy URL |
| `--doctor` | Check dependencies, terminal preview support, and paths |
| `--version` | Show version and config/data/cache paths |

## Keybindings

| Key | Action |
| :--- | :--- |
| `/` | Focus search bar (`Enter` to search, `Esc` to cancel) |
| `j` / `k` (`↑` / `↓`), `g` / `G` | Move cursor / jump to top or bottom |
| `i` / `C` | Show description / chapters |
| `A` | Queue entire playlist |
| `L` | Load more InnerTube results (automatic at the end of the list) |
| `Tab` / `Shift+Tab` / `1`–`8` | Switch tabs (`Search`, `Feed`, `History`, `Bookmarks`, `Queue`, `Downloads`, `Subscriptions`, `Playlist`) |
| `Enter` | Play selected video (auto-resumes saved position) |
| `a` | Add selected video to playback queue |
| `x` | Remove from queue or unsubscribe in Subscriptions |
| `b` | Toggle bookmark |
| `S` | Subscribe / unsubscribe to selected video's channel |
| `c` | Browse selected video's channel |
| `d` | Download selected video (respects video/audio mode) |
| `f` | Cycle search filter (`relevance`, `date`, `views`, `long`, `medium`, `short`, `playlists`) |
| `H` | Toggle Shorts visibility |
| `r` | Refresh current tab (re-fetches RSS feed) |
| `Q` | Cycle quality (360p / 480p / 720p / 1080p / best) |
| `T` | Select audio or subtitles (Tab switch · ↑↓ move · Enter select · Esc close) |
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

## Architecture

`ytc` links a Rust static library (`libytcore.a`) directly into the Go binary via `cgo`, producing a single standalone executable:

* **Rust (`rust/ytcore`)** — performance- and parsing-critical core: YouTube InnerTube search, parallel RSS feed parser, SponsorBlock client, and thumbnail decoding/resizing/rendering (`image`, `ureq`, `quick-xml`).
* **Go (`cmd/ytc`, `internal/...`)** — CLI flags, Bubble Tea / Lip Gloss TUI, event-driven `mpv` JSON IPC controller, pure-Go SQLite storage, TOML config, and `yt-dlp` integration.

## FAQ

<details>
<summary><b>Video fails to open or closes right away?</b></summary>

1. Run `ytc --doctor` to verify `mpv`, `yt-dlp`, and `deno` are installed.
2. Make sure `yt-dlp` is up to date — YouTube changes stream extraction frequently (`yt-dlp -U` or update via your package manager).
3. If `mpv` hits an error, `ytc` prints the exact reason in the bottom status bar.

</details>

<details>
<summary><b>Thumbnails look blocky / pixelated?</b></summary>

Your terminal is using the universal ANSI half-block fallback. For razor-sharp HD thumbnails inside the TUI, run `ytc` in **Ghostty** or **Kitty** (auto-detected via Kitty Graphics Protocol `U=1`), or check `ytc --doctor`.

</details>

<details>
<summary><b>How do I watch age-restricted videos or bypass bot checks?</b></summary>

Pass browser cookies with `ytc --cookies firefox` (or set `cookies_from_browser = "firefox"` in `~/.config/ytc/config.toml`).

</details>

<details>
<summary><b>How do subscriptions work without a Google account?</b></summary>

Press `S` on any video to subscribe locally in SQLite. The `2:Feed` tab fetches official YouTube channel RSS feeds in parallel using Rust — instant, private, and requires no API keys.

</details>

## License

This project is licensed under the [MIT License](LICENSE).
