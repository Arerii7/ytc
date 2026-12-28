# Configuring ytc

**English** | [Русский](customization.ru.md) · [← Back to README](../README.md)

Use the [command palette](#command-palette) to try a theme or layout. Set playback preferences in [config.toml](#application-settings) and change shortcuts in [keymap.toml](#custom-keybindings).

---

## Configuration Files

ytc looks in `~/.config/ytc/` by default, or `$XDG_CONFIG_HOME/ytc/` when set. With `--config`, ytc looks for additional files next to the specified file.

```text
~/.config/ytc/
├── config.toml          # General settings + [ui] overrides
├── keymap.toml          # Optional custom keybindings
├── themes/              # Optional custom theme presets (*.toml)
│   └── berry.toml
└── layouts/             # Optional custom layout presets (*.toml)
    └── ultrawide.toml
```

Local files in `themes/` and `layouts/` override built-in presets of the same name.

### Useful CLI Commands

```bash
ytc --list-themes                                 # list built-in and local themes
ytc --list-layouts                                # list built-in and local layouts
ytc --theme catppuccin-mocha --layout dashboard   # override for one session
ytc --config ~/.config/ytc/work.toml --check-config
ytc --print-default-config                        # print baseline config.toml
```

> [!TIP]
> Run `ytc --check-config` after editing your config, themes, layouts, or `keymap.toml` to catch typos, unknown keys, or keybinding conflicts immediately.

---

## Command palette

Press `Esc`, then `:`. Start typing a command and press `Enter` to confirm.

* Use `↑` / `↓` (or `Tab` / `Shift+Tab`) to move through commands.
* Highlight `theme <name>` to preview its colors. Press `Esc` to return to the previous theme.
* Type to filter commands (case-insensitive).

| Command | Action |
| :--- | :--- |
| `theme <name>` | Switch theme for the current session |
| `layout <name>` | Switch layout preset for the current session |
| `save` | Persist the active `theme` and `layout` into `config.toml` (preserves comments, formatting, symlinks, and other keys) |
| `reload` | Reload UI settings, language, and `keymap.toml` without stopping `mpv` |
| `toggle sidebar` | Toggle navigation between `top` and `sidebar` (shortcut: `\`) |
| `toggle preview` | Show or hide the thumbnail preview (shortcut: `p`) |
| `toggle hints` | Show or hide contextual footer keybinding hints |
| `toggle mouse` | Enable or disable mouse clicks, scrolling, and clickable timeline |
| `clear-searches` | Clear local search history |
| `help` | Open scrollable help overlay (`?`) |
| `quit` | Quit `ytc` cleanly |

---

## Built-in Themes & Layouts

### Themes (`8` built-in)

| Theme | Style |
| :--- | :--- |
| `ytc` | Default dark theme with YouTube coral accent |
| `catppuccin-mocha` | Warm pastel dark (Catppuccin Mocha) |
| `tokyo-night` | Deep indigo & neon accents (Tokyo Night) |
| `gruvbox-dark` | Retro earthy warm dark (Gruvbox) |
| `nord` | Cool arctic blue-grey palette (Nord) |
| `rose-pine` | Muted pine & rose dark (Rosé Pine) |
| `light` | High-contrast light terminal theme |
| `terminal` | Uses your terminal's native ANSI 16-color palette |

Set `NO_COLOR=1` in your environment to disable all UI colors cleanly.

### Layouts (`5` built-in)

| Layout | Description |
| :--- | :--- |
| `native` | Default split view: top tab bar, table list, right inspector with thumbnail |
| `dashboard` | Collapsible left sidebar + 2-line video cards |
| `cinema` | 2-line video cards + oversized thumbnail inspector (`48%` width, up to `80` cols) |
| `power` | Left sidebar with live playback queue list + block-style progress bar |
| `minimal` | Borderless distraction-free layout without table headers |

> [!NOTE]
> The sidebar automatically collapses below `118` columns (or `12` body rows), and the preview pane hides below `80` columns.

---

## Application settings

Copy individual settings into your existing `config.toml`. Keep general options above the first section, such as `[ui]`. Edit existing sections in place. Explicit UI options override the selected layout.

- `language` sets the interface language. `audio_language` selects a preferred audio track.
- `quality`, `video_codec` and `audio_language` apply to playback and downloads. If a track or codec is unavailable, ytc tries other formats. Setting `stream_protocol = "https"` restricts all choices to HTTPS.
- Use an absolute path for `download_dir`. ytc does not expand `~` in TOML. Omit the setting to use `Videos/ytc` under your home directory.
- Set `mouse = true` in `[ui]` to enable mouse input. Run `:reload` to reload interface settings, language and shortcuts. Restart ytc after changing playback settings.

```toml
language = "auto"              # "auto" | "en" | "ru"
quality = "1080"               # "best" or a height such as "720p", "1080", "1440"
video_codec = "auto"           # "auto" | "h264" | "vp9" | "av1"
audio_language = "auto"        # "auto" | "ru" | "en" | "pt-BR" ...
stream_protocol = "auto"       # "auto" | "https"
audio_only = false
hide_shorts = true
search_limit = 25
search_backend = "auto"        # "auto" | "rust" | "yt-dlp"
preview_protocol = "auto"      # "auto" | "kitty" | "ansi" | "sixel" | "iterm2" | "none"
sponsorblock = true
sponsorblock_categories = ["sponsor", "selfpromo", "interaction", "intro", "outro"]
cookies_from_browser = ""
proxy = ""
# download_dir = "/home/alex/Videos/ytc"
extra_mpv_args = []

[ui]
theme = "ytc"                  # built-in or local themes/<name>.toml
layout = "native"              # built-in or local layouts/<name>.toml
transparent = true             # set false to paint the theme's background color
borders = "rounded"            # "rounded" | "square" | "none"
icons = "unicode"              # "unicode" | "ascii"
mouse = false                  # enable mouse selection, scroll, and clickable timeline
animations = true              # enable spinner animation while loading

[ui.navigation]
position = "top"               # "top" | "sidebar" | "auto"
show_numbers = true
show_counts = true
show_logo = true
show_queue = false             # show playback queue inside sidebar
compact = "auto"               # "auto" | "always" | "never"

[ui.list]
style = "table"                # "table" | "cards"
selection = "bar"              # "bar" | "arrow"
show_header = true
show_channel = true
show_duration = true
show_bookmarks = true
show_playing = true
show_scrollbar = true

[ui.preview]
enabled = true
position = "right"             # "right" | "left"
width_percent = 38             # 20..60
max_width = 48                 # 16..80
debounce_ms = 110              # 0..5000
show_metadata = true
show_actions = true

[ui.player]
style = "full"                 # "full" | "compact"
progress_style = "line"        # "line" | "thin" | "blocks" | "ascii"
show_volume = true
show_quality = true
show_queue = true
show_sponsorblock = true
compact = "auto"               # "auto" | "always" | "never"

[ui.status]
show_hints = true
notification_duration_ms = 2500
```

---

## Custom Themes & Layouts

### Creating a Custom Theme

Create `~/.config/ytc/themes/berry.toml`. You can inherit from any built-in or local theme and override only the colors you want (`#RRGGBB` or ANSI `0`–`255`).

```toml
inherits = "catppuccin-mocha"

[palette]
accent = "#FF5577"
secondary = "#89DCEB"

[components]
border_focused = "#FF5577"
progress_filled = "#E8A7FF"
playing = "#A6E3A1"
bookmark = "#F9E2AF"
```

* **Required palette keys (if not inheriting):** `background`, `foreground`, `muted`, `accent`, `secondary`, `border`, `selection_bg`, `selection_fg`, `success`, `warning`, `error`.
* **Optional component keys:** `border_focused`, `progress_filled`, `progress_empty`, `playing`, `bookmark`.

### Creating a Custom Layout

Create `~/.config/ytc/layouts/ultrawide.toml` using `[ui]` options **without** the `ui.` prefix.

```toml
borders = "rounded"

[navigation]
position = "sidebar"
show_queue = true

[list]
style = "cards"

[preview]
position = "right"
width_percent = 45
max_width = 72
```

---

## Custom keybindings

Create `keymap.toml` next to `config.toml`. Include only the actions you want to change. Each list replaces the defaults for that action. To keep `:` and add `F2`, include both. Keys `1`–`8`, `esc` and `ctrl+c` are reserved. Each key can belong to only one action.

```toml
[video]
bookmark = ["B"]
download = ["D"]

[interface]
command_palette = [":", "f2"]
toggle_sidebar = ["\\"]
```

<details>
<summary>All default bindings</summary>

```toml
[navigation]
back = ["alt+left"]
forward = ["alt+right"]
down = ["j", "down"]
up = ["k", "up"]
first = ["g"]
last = ["G"]
search = ["/"]
next_tab = ["tab"]
previous_tab = ["shift+tab"]
more = ["L"]
refresh = ["r"]
filter = ["f"]
shorts = ["H"]

[video]
select = ["v"]
select_all = ["V"]
copy_link = ["y"]
copy_timestamp = ["Y"]
play = ["enter"]
enqueue = ["a"]
enqueue_all = ["A"]
queue_down = ["J"]
queue_up = ["K"]
remove = ["x", "delete"]
bookmark = ["b"]
subscribe = ["S"]
channel = ["c"]
download = ["d"]
description = ["i"]
chapters = ["C"]

[player]
pause = ["space"]
seek_backward = ["[", "left"]
seek_forward = ["]", "right"]
volume_up = ["+", "="]
volume_down = ["-"]
next = ["n"]
stop = ["s"]
quality = ["Q"]
quality_menu = ["R"]
tracks = ["T"]
slower = ["<"]
faster = [">"]
normal_speed = ["backspace"]
mode = ["m"]

[interface]
actions = ["w"]
command_palette = [":", "ctrl+p"]
toggle_sidebar = ["\\"]
toggle_preview = ["p"]
help = ["?", "f1"]
quit = ["q"]
```

</details>
