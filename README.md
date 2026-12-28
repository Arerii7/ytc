<div align="center">

# ytc

**Fast terminal YouTube client for Linux and macOS.**<br>
Single Go + Rust binary with HD inline thumbnails, persistent `mpv` control, local RSS feeds, and SponsorBlock.

[![Release](https://img.shields.io/github/v/release/Arerii7/ytc?style=flat-square&color=ff6b78)](https://github.com/Arerii7/ytc/releases)
[![Built with Go + Rust](https://img.shields.io/badge/built_with-Go_%2B_Rust-89b4fa?style=flat-square)](#installation)
[![Platform](https://img.shields.io/badge/platform-Linux_%7C_macOS-8bd5a6?style=flat-square)](#installation)
[![License: MIT](https://img.shields.io/badge/license-MIT-a6adc8?style=flat-square)](LICENSE)

**English** · [Русский](README.ru.md)

[Highlights](#highlights) · [Installation](#installation) · [Quick Start](#quick-start) · [Keybindings](#keybindings) · [Customization](#customization-and-data) · [Troubleshooting](#troubleshooting) · [Changelog](CHANGELOG.md)

<br>

![ytc running with tokyo-night theme and dashboard layout](screenshots/preview.png)

<sub><i><code>tokyo-night</code> theme with <code>dashboard</code> layout and Kitty Graphics thumbnails — ships with 8 themes and 5 layout presets.</i></sub>

</div>

## Highlights

<table>
  <tr>
    <td width="50%">
      <b>Single Go + Rust binary</b><br>
      Bubble Tea TUI backed by a Rust core (linked via cgo) for YouTube search, RSS feeds, SponsorBlock, and image decoding.
    </td>
    <td width="50%">
      <b>HD inline thumbnails</b><br>
      Auto-detects Kitty Graphics (Ghostty, Kitty), iTerm2 inline images, Sixel (foot), and truecolor ANSI half-blocks.
    </td>
  </tr>
  <tr>
    <td width="50%">
      <b>Persistent <code>mpv</code> IPC control</b><br>
      Pause, seek, adjust volume or speed (0.25×–3×), switch quality or tracks, and resume timestamps without leaving the terminal.
    </td>
    <td width="50%">
      <b>Local and account-free</b><br>
      No Google login or API key required. History, bookmarks, queue, and channel RSS subscriptions stay in a local SQLite database.
    </td>
  </tr>
  <tr>
    <td width="50%">
      <b>Themes, layouts &amp; keymaps</b><br>
      8 built-in themes, 5 layout presets, live <code>:</code> command palette, mouse controls, and user-defined <code>config.toml</code> / <code>keymap.toml</code>.
    </td>
    <td width="50%">
      <b>Built for daily use</b><br>
      Multi-select batch queue/bookmark/download, chapters panel, SponsorBlock skipping, CSV/OPML import, and Russian layout shortcuts.
    </td>
  </tr>
</table>

## Installation

### 1. Dependencies

Install `mpv` and `yt-dlp`. Add `ffmpeg` to merge separate audio and video downloads and `deno` for YouTube JavaScript extraction.

```bash
# Arch Linux
sudo pacman -S --needed mpv yt-dlp ffmpeg deno

# Debian / Ubuntu
sudo apt install mpv yt-dlp ffmpeg

# Fedora
sudo dnf install mpv yt-dlp ffmpeg

# macOS (Homebrew)
brew install mpv yt-dlp ffmpeg deno
```

### 2. Install `ytc`

#### Linux x86_64 binary

```bash
mkdir -p "$HOME/.local/bin"
curl -fL https://github.com/Arerii7/ytc/releases/latest/download/ytc-linux-amd64 -o "$HOME/.local/bin/ytc"
chmod +x "$HOME/.local/bin/ytc"
"$HOME/.local/bin/ytc" --doctor
```

> [!NOTE]
> Downloads the [latest published release](https://github.com/Arerii7/ytc/releases) into `~/.local/bin`. If `ytc` is not found in your shell, add `export PATH="$HOME/.local/bin:$PATH"` to your shell config and open a new terminal.

<details>
<summary><b>Build from source (Linux &amp; macOS)</b></summary>

Requires Git, Make, Go 1.26+, Rust with Cargo, and a C compiler. Linux also needs `objcopy` from `binutils`. The build links the Rust static library into the Go binary via cgo.

```bash
git clone https://github.com/Arerii7/ytc.git
cd ytc
make build
./ytc --doctor
make install
```

Run `./ytc` from the project directory to test before installing, or `make test` to run the Rust and Go test suites.

</details>

## Quick Start

1. Run `ytc`, type a search query, and press `Enter` — or launch directly with `ytc "history of jazz"`.
2. Move with `↑` / `↓` (or `j` / `k`) and press `Enter` to open the video in `mpv`.
3. Back in the terminal, press `Space` to pause, `a` on another video to queue it, or `/` to start a new search.
4. Press `?` for live help or `q` to quit (press `Esc` first if the search field is focused).

```bash
ytc -a "lofi hip hop"                                    # search in audio-only mode
ytc -q 720 --codec h264 --audio-lang ru "linux"          # prefer 720p, H.264, and Russian audio
ytc -c                                                   # resume the last watched video
ytc -s                                                   # open the RSS subscriptions feed
ytc "https://youtu.be/VIDEO_ID"                          # play directly without the TUI
ytc "https://www.youtube.com/playlist?list=PLAYLIST_ID"  # open playlist in tab 8
```

Put flags before the query or URL and quote URLs containing `&`. A watch URL with a `list` parameter opens the full playlist (remove `list` to play only that video); playlist URLs also work when pasted into the search bar.

<details>
<summary><b>All CLI flags (22 options)</b></summary>

| Flag | Description |
| :--- | :--- |
| `-a` | Audio-only mode |
| `-c` | Continue the last watched video from its saved timestamp |
| `-s` | Start directly on the RSS Subscriptions feed tab |
| `-q <quality>` | Video quality (`best` or a height such as `720p`, `1080`, `1440`) |
| `--codec <codec>` | Video codec (`auto`, `h264`, `vp9`, `av1`) |
| `--audio-lang <lang>` | Preferred audio language (`auto`, `ru`, `en`, `pt-BR`, etc.) |
| `--protocol <protocol>` | Stream protocol (`auto`, `https`) |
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

<details>
<summary><b>Subscriptions &amp; import (RSS, CSV, OPML)</b></summary>

Press `S` on any video to subscribe, or manage channels from the CLI. Imports from Google Takeout CSV or OPML merge channels by ID while keeping existing names.

```bash
ytc --subscribe @YouTube
ytc --subscribe UCBR8-60-B28hp2BmDPdntcQ
ytc --import subscriptions.csv
ytc --import subscriptions.opml
ytc -s
```

Tab `2` shows the RSS feed of new uploads; tab `7` lists your subscribed channels. Subscriptions are stored locally and do not sync with your YouTube account.

</details>

## Keybindings

> [!TIP]
> Uppercase letters mean `Shift` + key. Shortcuts also work at the same physical positions on a standard Russian keyboard (`о`/`л` move the cursor, `.` focuses search, `Ж` opens the command palette) while search typing stays in your active layout.

**Tabs:** `1` Search · `2` Feed · `3` History · `4` Bookmarks · `5` Queue · `6` Downloads · `7` Subscriptions · `8` Playlist

### Essentials

| Key | Action |
| :--- | :--- |
| `↑` / `↓` or `k` / `j` | Move selection up or down |
| `Tab` / `Shift+Tab` | Next or previous tab |
| `/` · `Alt+←` / `Alt+→` | Focus search · navigate view history (up to 32 views) |
| `Enter` | Play video, or open channel / playlist |
| `Space` / `s` | Pause / resume, stop playback |
| `[` / `]` or `←` / `→` · `-` / `+` | Seek ±10 seconds · adjust volume ±5 |
| `a` / `n` | Queue selection · play next queued video |
| `b` / `d` | Toggle bookmark · download video |
| `i` / `C` | Open description or chapters (`Enter` plays chapter) |
| `v` / `V` / `Esc` | Multi-select videos, select all loaded, clear selection |
| `y` / `Y` | Copy highlighted URL · copy playing URL with timestamp |
| `w` / right-click | Context actions menu for the current row or selection |
| `:` / `Ctrl+P` · `?` / `F1` · `q` | Command palette, searchable help, quit |

<details>
<summary><b>Full keybindings reference &amp; queue/batch behavior</b></summary>

| Navigation | Action |
| :--- | :--- |
| `Tab` / `Shift+Tab` | Next or previous tab |
| `↑` / `↓` or `k` / `j` | Move up or down |
| `g` / `G` | First or last row |
| `Alt+←` / `Alt+→` | Go back or forward through up to 32 views and restore cursor position |
| `/` | Focus search |
| `↑` / `↓` in search | Recall past queries (`↓` past the newest query restores your draft) |
| `f` / `H` / `L` | Cycle filters, toggle Shorts, load more results |
| `r` | Refresh RSS in Feed or reload local library data |
| `w` / right-click | Context actions menu |
| `:` / `Ctrl+P` · `?` / `F1` · `q` | Command palette (RU/EN action search), help (`/` to search), quit |
| `p` / `\` | Toggle preview or sidebar |

| Videos and lists | Action |
| :--- | :--- |
| `Enter` | Play a video or open a channel or playlist |
| `i` / `C` | Description or chapters (`Tab` switches sections, `Enter` plays selected chapter) |
| `c` / `S` | Browse the channel or subscribe |
| `a` / `A` | Queue the selection or the entire playlist |
| `J` / `K` | Move a video down or up in the queue (persisted across restarts) |
| `b` / `d` | Toggle a bookmark or download a video |
| `x` / `Delete` | Remove from the queue in tab `5` or unsubscribe in tab `7` |
| `v` / `V` / `Esc` | Toggle one selection, select all loaded videos, clear selection |
| `y` / `Y` | Copy the highlighted link or the playing video's link with a timestamp |

| Player | Action |
| :--- | :--- |
| `Space` / `s` | Pause or resume, stop |
| `[` / `]` or `←` / `→` | Seek backward or forward 10 seconds |
| `-` / `+` or `=` | Lower or raise volume by 5 |
| `<` / `>` / `Backspace` | Change speed in 0.25× steps (0.25× to 3×) or reset to 1× |
| `Q` / `R` / `T` | Cycle quality, open quality picker, choose audio or subtitle tracks |
| `m` | Toggle audio-only mode for the next playback or download |
| `n` | Play the first queued video |

**Queue and batch actions:** Mark videos with `v`, then press `a`, `b`, or `d`. Duplicate entries count once, and batch bookmarking preserves existing bookmarks. Up to two downloads run in parallel (track progress in tab `6`). When playback is stopped and the queue is empty, `a` starts the first video immediately and queues the rest. On the next launch, `ytc` restores the queue without autoplay — press `n` or open tab `5` and press `Enter`. Direct video URLs and `ytc -c` leave the queue untouched.

</details>

## Customization and Data

Try themes and layouts on the fly via flags or the `:` command palette:

```bash
ytc --theme tokyo-night --layout dashboard
ytc --list-themes
ytc --list-layouts
```

<table>
  <tr>
    <td align="center" width="50%">
      <img src="screenshots/nord-native.png" alt="ytc with nord theme and native layout" />
      <br />
      <sub><code>--theme nord --layout native</code></sub>
    </td>
    <td align="center" width="50%">
      <img src="screenshots/catppuccin-minimal.png" alt="ytc with catppuccin-mocha theme and minimal layout" />
      <br />
      <sub><code>--theme catppuccin-mocha --layout minimal</code></sub>
    </td>
  </tr>
</table>

Inside `ytc`, press `Esc`, then `:`, pick `theme nord` or `layout dashboard`, and run `:save` to persist your choice. Built-in themes include `ytc`, `catppuccin-mocha`, `tokyo-night`, `gruvbox-dark`, `nord`, `rose-pine`, `light`, and `terminal`; layouts include `native`, `minimal`, `cinema`, `dashboard`, and `power`.

See the [customization guide](docs/customization.md) for full `config.toml` options, mouse controls, language, quality/codec defaults, custom themes, and `keymap.toml` rebinding.

| Default path | Contents |
| :--- | :--- |
| `~/.config/ytc/config.toml` | Application settings |
| `~/.config/ytc/keymap.toml` | Optional custom keybindings |
| `~/.local/share/ytc/ytc.db` | Watch history, playback positions, bookmarks, subscriptions, queue, and last 100 distinct queries |
| `~/.cache/ytc/thumbs/` | Thumbnail cache |
| `~/Videos/ytc/` | Downloaded media |

Paths respect XDG environment variables — run `ytc --version` to inspect active paths. Run `:clear-searches` inside `ytc` to clear saved search queries without affecting watch history.

## Troubleshooting

| Issue | What to try |
| :--- | :--- |
| Playback fails | Run `ytc --doctor`, verify `mpv` is installed, and update `yt-dlp` via the package manager you used to install it. For age-restricted or sign-in videos, pass browser cookies with `ytc --cookies firefox` |
| Blocky or broken thumbnails | Auto mode picks Kitty Graphics in Ghostty and Kitty, inline images in iTerm2, Sixel in `foot`, and ANSI half-blocks elsewhere. If images render poorly, try `ytc --preview ansi` or `ytc --preview none` |
| Copying a link fails | Install `wl-copy` (`wl-clipboard`) on Wayland, `xclip` or `xsel` on X11, or use built-in `pbcopy` on macOS. The OSC 52 fallback depends on terminal clipboard settings |
| Configuration error | Run `ytc --check-config`. If two actions share the same key, rebind one in `keymap.toml` |

## License

Released under the [MIT License](LICENSE).
