<div align="center">

# ytc

A terminal YouTube client for Linux and macOS. Videos play in `mpv`. Subscriptions and history stay on your machine.

[![Release](https://img.shields.io/github/v/release/Arerii7/ytc?style=flat-square&color=ff6b78)](https://github.com/Arerii7/ytc/releases)
[![Platform](https://img.shields.io/badge/platform-Linux_%7C_macOS-8bd5a6?style=flat-square)](#installation)
[![License: MIT](https://img.shields.io/badge/License-MIT-a6adc8?style=flat-square)](LICENSE)

**English** | [Русский](README.ru.md)

[Installation](#installation) · [First run](#first-run) · [Keybindings](#keybindings) · [Configuration](docs/customization.md) · [Changelog](CHANGELOG.md)

![ytc search results in Ghostty](screenshots/preview.png)

</div>

Search for videos, browse channels and playlists, listen in audio-only mode or download files. Search and subscriptions work without a Google account or an API key. The feed uses channel RSS feeds. SponsorBlock skips community-marked segments by default.

## Installation

Install `mpv` and `yt-dlp` first. Add `ffmpeg` to merge separate audio and video downloads and `deno` to run JavaScript for YouTube extraction. Choose the command for your system.

```bash
# Arch Linux
sudo pacman -S --needed mpv yt-dlp ffmpeg deno

# Debian / Ubuntu
sudo apt install mpv yt-dlp ffmpeg

# macOS (Homebrew)
brew install mpv yt-dlp ffmpeg deno
```

Then choose the prebuilt binary or build from source.

### Linux x86_64 binary

```bash
mkdir -p "$HOME/.local/bin"
curl -fL https://github.com/Arerii7/ytc/releases/latest/download/ytc-linux-amd64 -o "$HOME/.local/bin/ytc"
chmod +x "$HOME/.local/bin/ytc"
"$HOME/.local/bin/ytc" --doctor
```

This downloads the [latest published release](https://github.com/Arerii7/ytc/releases). This guide covers 0.4.0. If `ytc --version` reports an earlier version, some shortcuts may be unavailable.

### Build from source on Linux or macOS

Install Git, Make, Go 1.26 or later, Rust with Cargo and a C compiler. Linux also needs `objcopy` from `binutils`. The build links the Rust library into the Go executable through cgo.

```bash
git clone https://github.com/Arerii7/ytc.git
cd ytc
make build
./ytc --doctor
make install
```

Run `./ytc` from the project directory to try it before installing. Use `make test` to run the test suites. Both installation methods put ytc in `~/.local/bin`. If your shell cannot find it, add `export PATH="$HOME/.local/bin:$PATH"` to your shell configuration and open a new terminal.

## First run

1. Run `ytc`, type a query and press `Enter`. You can also start with `ytc "history of jazz"`.
2. Use `↑` and `↓` to choose a video. Press `Enter` to open it in mpv.
3. Return to the terminal. Press `Space` to pause, highlight another video and press `a` to queue it, or press `/` to search again.
4. Press `?` for help or `q` to quit. If the search field has focus, press `Esc` first.

### Command line

Put options before the query or URL. Quote URLs, especially when they contain `&`.

```bash
ytc -a "lofi hip hop"                          # search in audio-only mode
ytc -q 720 --codec h264 --audio-lang ru "linux" # prefer 720p, H.264 and Russian audio
ytc -c                                        # resume the last video
ytc "https://youtu.be/VIDEO_ID"               # play directly without the ytc interface
ytc "https://www.youtube.com/playlist?list=PLAYLIST_ID"  # open tab 8
```

Replace `VIDEO_ID` and `PLAYLIST_ID` with your own IDs. A YouTube watch link with a `list` parameter opens the whole playlist. Remove `list` to play just the video. You can also paste playlist URLs into the search field.

<details>
<summary><b>All CLI Flags</b></summary>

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

## Keybindings

Uppercase letters mean `Shift` plus the letter. Shortcuts also work at the same physical positions on a standard Russian keyboard. For example, `о` and `л` move the cursor, `.` opens search and `Ж` opens the command palette. Search text stays in the active layout.

**Tabs** — `1` Search · `2` Feed · `3` History · `4` Bookmarks · `5` Queue · `6` Downloads · `7` Subscriptions · `8` Playlist.

| Navigation | Action |
| --- | --- |
| `Tab` / `Shift+Tab` | Next or previous tab |
| `↑` / `↓` or `k` / `j` | Move up or down |
| `g` / `G` | First or last row |
| `Alt+←` / `Alt+→` | Go back or forward through up to 32 views and restore the cursor position |
| `/` | Focus search |
| `↑` / `↓` in search | Recall queries. Press `↓` past the newest query to restore your draft |
| `f` / `H` / `L` | Cycle filters, toggle Shorts, load more results |
| `r` | Refresh RSS in Feed or reload local library data |
| `:` / `?` / `q` | Command palette, help, quit |
| `p` / `\` | Toggle preview or sidebar |

| Videos and lists | Action |
| --- | --- |
| `Enter` | Play a video or open a channel or playlist |
| `i` / `C` | Description or chapters. In the panel, `Tab` switches sections and `Enter` plays the selected chapter |
| `c` / `S` | Browse the channel or subscribe |
| `a` / `A` | Queue the selection or the entire playlist |
| `b` / `d` | Toggle a bookmark or download a video |
| `x` | Remove from the queue in tab 5 or unsubscribe in tab 7 |
| `v` / `V` / `Esc` | Toggle one selection, select all loaded videos, clear the selection |
| `y` / `Y` | Copy the highlighted link or the playing video's link with a timestamp |

| Player | Action |
| --- | --- |
| `Space` / `s` | Pause or resume, stop |
| `[` / `]` | Seek backward or forward 10 seconds |
| `-` / `+` or `=` | Lower or raise volume by 5 |
| `<` / `>` / `Backspace` | Change speed in 0.25× steps from 0.25× to 3× or reset to 1× |
| `Q` / `T` | Cycle quality, choose audio or subtitle tracks |
| `m` | Toggle audio-only mode for the next playback or download |
| `n` | Play the first queued video |

### Queue and downloads

Mark videos with `v`, then press `a`, `b` or `d`. Each video counts once, even if it appears multiple times. Batch bookmarking keeps existing bookmarks. Up to two downloads run at once. Check progress in tab `6`.

When playback is stopped and the queue is empty, `a` starts the first video immediately. The remaining videos stay in the queue. On the next launch, ytc restores the queue without autoplay. Press `n` or choose a video in tab `5` and press `Enter`. Direct video URLs and `ytc -c` leave the queue untouched.

### Subscriptions

Press `S` on a video or pass a channel URL, `@handle` or ID on the command line. Import subscriptions from a Google Takeout CSV or an OPML file. Imports merge channels by ID and keep existing names.

```bash
ytc --subscribe @YouTube
ytc --subscribe UCBR8-60-B28hp2BmDPdntcQ
ytc --import subscriptions.csv
ytc --import subscriptions.opml
ytc -s
```

Tab `2` shows new videos. Tab `7` lists your channels. Subscriptions are local and do not sync with your YouTube account.

## Settings and data

Try `ytc --theme nord --layout dashboard` for one session. In the interface, press `Esc`, then `:`, select `theme nord` and press `Enter`. Repeat with `layout dashboard`. Run `:save` to keep both choices. The [configuration guide](docs/customization.md) covers mouse controls, language, video quality and keybindings.

| Default path | Contents |
| --- | --- |
| `~/.config/ytc/config.toml` | Application settings |
| `~/.config/ytc/keymap.toml` | Optional custom keybindings |
| `~/.local/share/ytc/ytc.db` | Watch history, playback positions, bookmarks, subscriptions, queue and the last 100 distinct queries |
| `~/.cache/ytc/thumbs/` | Thumbnail cache |
| `~/Videos/ytc/` | Downloads |

XDG environment variables can change these paths. Run `ytc --version` to see your configuration, data and cache paths. The `:clear-searches` command clears search queries and keeps watch history.

## Troubleshooting

| Problem | What to try |
| --- | --- |
| Playback fails | Run `ytc --doctor`, check that mpv is installed and update yt-dlp using its original installation method. For videos that require sign-in, you can pass your browser cookies with `ytc --cookies firefox` |
| Blocky thumbnails | This is ANSI mode. Auto mode selects Kitty Graphics in Ghostty and Kitty, inline images in iTerm2 and Sixel in foot. For broken images, try `ytc --preview ansi` or `ytc --preview none` |
| Copying a link fails | Use `wl-copy` from `wl-clipboard` on Wayland, `xclip` or `xsel` on X11, or `pbcopy` on macOS. The OSC 52 fallback depends on your terminal settings |
| Configuration error | Run `ytc --check-config`. If two actions use the same key, rebind one in `keymap.toml` |

[MIT license](LICENSE)
