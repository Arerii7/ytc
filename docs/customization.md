# Customization & Configuration Guide

**English** | [Русский](customization.ru.md) · [← Back to README](../README.md)

`ytc` supports rich UI customization with built-in themes, layout presets, live previews via the command palette (`:`), custom keymaps, and dotfile-friendly configuration files.

---

## Configuration Files

All configuration lives in `~/.config/ytc/` (or `$XDG_CONFIG_HOME/ytc/`, or next to the file passed to `--config`):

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

## Live Command Palette (`:`)

Press `Esc` (if focused in search) and press `:` to open the command palette:

* Use `↑` / `↓` (or `Tab` / `Shift+Tab`) to move through commands.
* **Live theme preview:** highlighting any `theme <name>` item previews its palette immediately without touching disk; `Esc` cancels cleanly.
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

## Full `[ui]` Reference (`config.toml`)

Existing `config.toml` files remain 100% compatible. Explicit options in `[ui]` override the selected layout preset.

```toml
language = "auto"              # "auto" | "en" | "ru"
quality = "1080"               # "best" | "1080" | "720" | "480" | "360"
audio_only = false
hide_shorts = true
search_limit = 25
search_backend = "auto"        # "auto" | "rust" | "yt-dlp"
preview_protocol = "auto"      # "auto" | "kitty" | "ansi" | "sixel" | "iterm2" | "none"
sponsorblock = true
sponsorblock_categories = ["sponsor", "selfpromo", "interaction", "intro", "outro"]
cookies_from_browser = ""
proxy = ""
download_dir = "~/Videos/ytc"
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

Create `~/.config/ytc/themes/berry.toml`. You can inherit from any built-in or local theme and override only the colors you want (`#RRGGBB` or ANSI `0`–`255`):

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

Create `~/.config/ytc/layouts/ultrawide.toml` using `[ui]` options **without** the `ui.` prefix:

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

## Custom Keybindings (`keymap.toml`)

Place `~/.config/ytc/keymap.toml` next to `config.toml` to rebind any navigation-mode shortcut. Reserved keys (`1`–`8`, `esc`, `ctrl+c`) cannot be reassigned, and duplicate bindings are rejected.

```toml
[video]
bookmark = ["B"]
download = ["D"]

[interface]
command_palette = [":", "f2"]
toggle_sidebar = ["\\"]
```

<details>
<summary><b>All available action names (see <code>internal/config/keys.go</code>)</b></summary>

| Group | Action | Default |
| :--- | :--- | :--- |
| `[navigation]` | `down`, `up`, `first`, `last`, `search`, `next_tab`, `previous_tab`, `more`, `refresh`, `filter`, `shorts` | `j`/`down`, `k`/`up`, `g`, `G`, `/`, `tab`, `shift+tab`, `L`, `r`, `f`, `H` |
| `[video]` | `play`, `enqueue`, `enqueue_all`, `remove`, `bookmark`, `subscribe`, `channel`, `download`, `description`, `chapters` | `enter`, `a`, `A`, `x`, `b`, `S`, `c`, `d`, `i`, `C` |
| `[player]` | `pause`, `seek_backward`, `seek_forward`, `volume_up`, `volume_down`, `next`, `stop`, `quality`, `tracks`, `mode` | `space`, `[`, `]`, `+`/`=`, `-`, `n`, `s`, `Q`, `T`, `m` |
| `[interface]` | `command_palette`, `toggle_sidebar`, `toggle_preview`, `help`, `quit` | `:`, `\`, `p`, `?`, `q` |

</details>
