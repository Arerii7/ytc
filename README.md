<div align="center">

# ytc

**Fast, private, customizable terminal YouTube client — Go TUI + Rust core in a single binary.**

[![Release](https://img.shields.io/github/v/release/Arerii7/ytc?style=flat-square&color=ff6b78)](https://github.com/Arerii7/ytc/releases)
[![Go + Rust](https://img.shields.io/badge/Go_%2B_Rust-single_binary-89b4fa?style=flat-square&logo=go&logoColor=white)](#architecture)
[![Platform](https://img.shields.io/badge/platform-Linux_%7C_macOS-8bd5a6?style=flat-square)](#installation)
[![No API Keys](https://img.shields.io/badge/Google_API_Keys-not_required-eac27a?style=flat-square)](#highlights)
[![License: MIT](https://img.shields.io/badge/License-MIT-a6adc8?style=flat-square)](LICENSE)

**English** | [Русский](README.ru.md)

[Highlights](#highlights) · [Themes & Layouts](#themes-layouts--command-palette) · [Install](#installation) · [Usage](#usage) · [Keybindings](#keybindings) · [Docs](docs/customization.md) · [FAQ](#faq)

<br>

![ytc preview in Ghostty](screenshots/preview.png)

</div>

---

## Highlights

`ytc` combines a snappy **Bubble Tea** TUI with a compiled **Rust** core (`libytcore.a` linked via `cgo`) — giving you instant YouTube browsing, HD thumbnails, SponsorBlock, and a persistent `mpv` player with **zero Google accounts, zero API keys, and zero external runtimes**.

* **Native Rust search & pagination** — direct YouTube InnerTube JSON search with continuation tokens, filters (`relevance`, `date`, `views`, `long`, `medium`, `short`, `playlists`), channel browsing, and automatic fallback to `yt-dlp`.
* **Customizable TUI engine** — **8 built-in themes** (Catppuccin, Tokyo Night, Nord, Gruvbox, Rosé Pine, Light, Terminal, YTC), **5 layout presets** (split table, sidebar + cards, cinema, power queue, minimal), live command palette (`:`) with instant theme preview & `:save`, custom `keymap.toml`, and optional mouse + clickable timeline.
* **HD terminal thumbnails** — auto-detects **Ghostty** and **Kitty** for crisp native PNG covers inside TUI panes via Kitty Graphics Protocol (`U=1`) with automatic 4:3 letterbox cropping and disk cache. Also supports **iTerm2**, **Sixel**, and truecolor **ANSI half-blocks**.
* **Persistent `mpv` IPC player** — event-driven Unix JSON IPC for a single managed player window: playback queue, exact-timestamp resume, live quality switching (`Q`), audio/subtitle track picker (`T`), chapter jumping (`C`), and built-in **SponsorBlock** auto-skip.
* **Private local library (SQLite + RSS)** — parallel Rust XML fetcher for YouTube channel RSS feeds, CSV/OPML subscription import (`--import`), `@handle` subscription resolver (`--subscribe`), watch history with progress bars, bookmarks, and background `yt-dlp` downloads.
* **`ani-cli`-style quick modes & `--doctor`** — search from CLI args, play direct URLs or playlists, audio-only mode (`-a`), one-command resume (`ytc -c`), config validation (`--check-config`), and built-in diagnostics (`ytc --doctor`).

---

## Themes, Layouts & Command Palette

Switch themes and layouts on the fly via the command palette (`Esc` → `:`) with **live theme previews** as you scroll, and run `:save` to persist your choice cleanly into `config.toml` without touching comments or symlinks.

| Layout | Style | Best For |
| :--- | :--- | :--- |
| **`native`** *(default)* | Top tabs + table + right inspector | Balanced daily driver |
| **`dashboard`** | Collapsible sidebar + 2-line video cards | Wide terminals & browsing |
| **`cinema`** | 2-line cards + large thumbnail (`48%`, up to `80` cols) | Visual discovery in Ghostty/Kitty |
| **`power`** | Sidebar with live playback queue + block progress bar | Queue & music sessions |
| **`minimal`** | Borderless, no table headers | Maximum density & focus |

**Built-in themes:** `ytc` · `catppuccin-mocha` · `tokyo-night` · `gruvbox-dark` · `nord` · `rose-pine` · `light` · `terminal` *(plus `NO_COLOR` support)*

```bash
ytc --theme catppuccin-mocha --layout dashboard
ytc --theme tokyo-night --layout cinema
ytc --list-themes
ytc --list-layouts
ytc --check-config
```

> [!TIP]
> Want custom themes with `inherits`, custom layouts, mouse support, or custom `keymap.toml` bindings?
> Read the full **[Customization & Configuration Documentation →](docs/customization.md)**

---

## Installation

### 1. Runtime Dependencies

Required: `mpv`, `yt-dlp`. Recommended: `deno` (YouTube JS challenges) and `ffmpeg` (muxing 1080p+ downloads).

```bash
# Arch Linux
sudo pacman -S --needed mpv yt-dlp ffmpeg deno

# Debian / Ubuntu
sudo apt install mpv yt-dlp ffmpeg

# macOS (Homebrew)
brew install mpv yt-dlp ffmpeg deno
```

### 2. Quick Install (Linux `x86_64` pre-built binary)

```bash
mkdir -p ~/.local/bin
curl -fL "https://github.com/Arerii7/ytc/releases/latest/download/ytc-linux-amd64" -o ~/.local/bin/ytc
chmod +x ~/.local/bin/ytc
ytc --doctor
```

> [!NOTE]
> Release checksums (`checksums.txt`) are published alongside every release on the [Releases page](https://github.com/Arerii7/ytc/releases).

### 3. Build from Source (Linux & macOS)

Build dependencies: `go`, `rust` (`cargo`), `gcc` (plus `binutils`/`objcopy` on Linux).

```bash
git clone https://github.com/Arerii7/ytc.git
cd ytc
make build      # compiles Rust libytcore.a and links single ./ytc binary
make test       # runs both Rust and Go test suites
make install    # installs to ~/.local/bin/ytc
```

---

## Terminal Preview Support

| Terminal | Default (`auto`) | Quality | Notes |
| :--- | :--- | :--- | :--- |
| **Ghostty** | Kitty `U=1` | HD native pixels | Works out of the box |
| **Kitty** | Kitty `U=1` | HD native pixels | Works out of the box |
| **iTerm2** | iTerm2 inline | HD native pixels | Auto-detected on macOS |
| **WezTerm / Foot / Konsole** | ANSI half-blocks | Truecolor / Sixel | Try `--preview sixel` or switch to Ghostty/Kitty for HD |
| **Alacritty / tmux / SSH** | ANSI half-blocks | Truecolor blocks | Safe everywhere; `--preview none` disables thumbnails |

---

## Usage

```bash
ytc                          # launch interactive TUI
ytc "linux terminal"         # open TUI and search immediately
ytc -s                       # open directly on RSS Subscriptions feed
ytc -a "lofi hip hop"        # start in audio-only mode
ytc -q 720 "rust tutorial"   # override video quality (best, 1080, 720, 480, 360)
ytc -c                       # continue last watched video from saved timestamp
ytc "https://youtu.be/..."   # play a direct URL (YouTube or any yt-dlp site)
ytc "https://www.youtube.com/playlist?list=..."  # open a playlist in tab 8
ytc --doctor                 # verify dependencies and terminal preview support
```

### Descriptions, Chapters & Playlists

* Press `i` for the selected video's **description** or `C` for **chapters**. Inside the right pane, `Tab` switches sections, `↑`/`↓` scroll or pick a chapter, `Enter` jumps straight to it via `mpv`, and `Esc` returns to the list.
* Open any **playlist** from the CLI, paste its URL into search, or press `Enter` on a playlist search result (`f` → `playlists`). On tab `8:Playlist`, press `a` to queue one video or `A` to queue all available videos in order.

### Local Subscriptions (No Google Account)

```bash
ytc --import subscriptions.csv          # YouTube Takeout CSV
ytc --import subscriptions.opml         # NewPipe / FreeTube OPML
ytc --subscribe @YouTube                # resolve @handle, /c/, /user/, or URL
ytc --subscribe UCBR8-60-B28hp2BmDPdntcQ
```

Import merges by channel ID while keeping existing names. In tab `7:Subscriptions`, press `Enter` to browse a channel or `x` to unsubscribe.

<details>
<summary><b>All CLI Flags</b></summary>

| Flag | Description |
| :--- | :--- |
| `-a` | Audio-only mode |
| `-c` | Continue the last watched video from its saved timestamp |
| `-s` | Start directly on the RSS Subscriptions feed tab |
| `-q <quality>` | Video quality (`best`, `1080`, `720`, `480`, `360`) |
| `--theme <name>` | Override UI theme for this session |
| `--layout <name>` | Override UI layout preset for this session |
| `--list-themes` / `--list-layouts` | List built-in and local themes or layouts |
| `--config <path>` | Use an alternate `config.toml` path |
| `--check-config` | Validate config, presets, and `keymap.toml` |
| `--print-default-config` | Print baseline default `config.toml` |
| `--import <file>` | Import subscriptions from CSV or OPML |
| `--subscribe <channel>` | Subscribe by URL, channel ID, or `@handle` |
| `--lang <lang>` | UI language (`auto`, `en`, `ru`) |
| `--no-shorts` / `--shorts` | Hide or show YouTube Shorts |
| `--preview <proto>` | Thumbnail protocol (`auto`, `kitty`, `ansi`, `sixel`, `iterm2`, `none`) |
| `--cookies <browser>` | Pass browser cookies to `yt-dlp` (e.g. `firefox`, `chromium`) |
| `--proxy <url>` | HTTP/SOCKS proxy URL |
| `--doctor` | Check dependencies, terminal preview support, and paths |
| `--version` | Show version and config/data/cache paths |

</details>

---

## Keybindings

Every navigation shortcut can be customized via `keymap.toml` — see the [Keybindings Docs](docs/customization.md#custom-keybindings-keymaptoml).

| Category | Keys | Action |
| :--- | :--- | :--- |
| **Navigation** | `/` · `j`/`k` (`↑`/`↓`) · `g`/`G` | Search · move cursor · jump to top/bottom |
| | `Tab` / `Shift+Tab` / `1`–`8` | Switch tabs (`Search`, `Feed`, `History`, `Bookmarks`, `Queue`, `Downloads`, `Subscriptions`, `Playlist`) |
| | `L` · `f` · `H` · `r` | Load more results · cycle search filter · toggle Shorts · refresh tab/RSS |
| **Video & Library** | `Enter` · `a` · `A` · `x` | Play / open · enqueue · enqueue playlist · remove from queue / unsubscribe |
| | `i` · `C` · `c` · `b` · `S` · `d` | Description · chapters · browse channel · bookmark · subscribe · download |
| **Player (`mpv`)** | `Space` · `[` / `]` · `-` / `+` | Pause/resume · seek -10s / +10s · volume -5 / +5 |
| | `Q` · `T` · `m` · `n` · `s` | Cycle quality · audio/subtitle tracks · video/audio mode · next · stop |
| **Interface** | `:` · `\` · `p` · `?` · `q` | Command palette · toggle sidebar · toggle preview · scrollable help · quit |

---

## Architecture

`ytc` links a compiled Rust static library (`libytcore.a`) directly into the Go binary via `cgo`, producing a single standalone executable with zero runtime overhead:

```text
┌──────────────────────────────────────────────────────────┐
│                        ytc binary                        │
├─────────────────────────────┬────────────────────────────┤
│  Go (cmd/ytc, internal/...) │   Rust (rust/ytcore)       │
│  • Bubble Tea / Lip Gloss   │   • InnerTube search/pages │
│  • Theme & layout engine    │   • @handle resolver       │
│  • mpv JSON IPC controller  │   • Parallel RSS fetcher   │
│  • SQLite (modernc.org)     │   • SponsorBlock client    │
│  • yt-dlp & TOML config     │   • Kitty/Sixel/ANSI/iTerm │
└─────────────────────────────┴────────────────────────────┘
```

Data and caches follow XDG paths: `~/.config/ytc/config.toml`, `~/.local/share/ytc/ytc.db`, and `~/.cache/ytc/thumbs/`.

---

## Documentation

* **[Customization, Themes, Layouts & Keymaps](docs/customization.md)** *(English)*
* **[Кастомизация, темы, лейауты и горячие клавиши](docs/customization.ru.md)** *(Русский)*
* **[Changelog & Releases](https://github.com/Arerii7/ytc/releases)**

---

## FAQ

<details>
<summary><b>Video fails to open or closes right away?</b></summary>

1. Run `ytc --doctor` to verify `mpv`, `yt-dlp`, and `deno` are installed.
2. Keep `yt-dlp` up to date — YouTube changes stream extraction frequently (`yt-dlp -U` or via your package manager).
3. On playback errors, `ytc` displays the exact `mpv` reason in the bottom status bar.

</details>

<details>
<summary><b>How do I save a theme or layout permanently?</b></summary>

Press `Esc`, then `:` to open the command palette, pick your `theme <name>` and `layout <name>`, and run `:save`. It updates only `ui.theme` and `ui.layout` in `config.toml` while preserving comments, formatting, and symlinks.

</details>

<details>
<summary><b>Thumbnails look blocky / pixelated?</b></summary>

Your terminal is using the universal ANSI half-block fallback. For razor-sharp HD thumbnails inside the TUI, run `ytc` in **Ghostty**, **Kitty**, or **iTerm2** (auto-detected), or try `--preview sixel` in Sixel-capable terminals. Check `ytc --doctor` for details.

</details>

<details>
<summary><b>How do I watch age-restricted videos or bypass bot checks?</b></summary>

Pass browser cookies with `ytc --cookies firefox` (or set `cookies_from_browser = "firefox"` in `~/.config/ytc/config.toml`).

</details>

<details>
<summary><b>How do subscriptions work without a Google account?</b></summary>

Press `S` on any video (or run `ytc --subscribe @handle` / `--import subscriptions.opml`) to save channels locally in SQLite. Tab `2:Feed` polls official YouTube RSS feeds in parallel using Rust — instant, private, and no API keys needed.

</details>

---

## License

This project is licensed under the [MIT License](LICENSE).
