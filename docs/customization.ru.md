# Руководство по кастомизации и конфигурации

[English](customization.md) | **Русский** · [← Назад к README](../README.ru.md)

`ytc` поддерживает гибкую настройку интерфейса: встроенные темы и пресеты лейаутов, живой предпросмотр через палитру команд (`:`), кастомные раскладки клавиш (`keymap.toml`) и бережную работу с dotfiles/симлинками.

---

## Файлы конфигурации

Вся конфигурация хранится в `~/.config/ytc/` (или `$XDG_CONFIG_HOME/ytc/`, либо рядом с файлом, переданным через `--config`):

```text
~/.config/ytc/
├── config.toml          # Основные настройки + переопределения [ui]
├── keymap.toml          # Кастомные горячие клавиши (опционально)
├── themes/              # Свои темы (*.toml)
│   └── berry.toml
└── layouts/             # Свои лейауты (*.toml)
    └── ultrawide.toml
```

Локальные файлы в `themes/` и `layouts/` переопределяют встроенные пресеты с тем же именем.

### Полезные CLI-команды

```bash
ytc --list-themes                                 # список встроенных и локальных тем
ytc --list-layouts                                # список встроенных и локальных лейаутов
ytc --theme catppuccin-mocha --layout dashboard   # переопределить тему и лейаут на запуск
ytc --config ~/.config/ytc/work.toml --check-config
ytc --print-default-config                        # вывести базовый config.toml
```

> [!TIP]
> После ручного редактирования `config.toml`, тем, лейаутов или `keymap.toml` запускай `ytc --check-config` — он сразу проверит опечатки, неизвестные поля и конфликты клавиш.

---

## Палитра команд (`:`)

Выйди из строки поиска по `Esc` и нажми `:`, чтобы открыть палитру команд:

* `↑` / `↓` (или `Tab` / `Shift+Tab`) перемещают курсор по командам.
* **Живой предпросмотр тем:** при наведении на `theme <имя>` цвета меняются мгновенно без записи на диск; `Esc` возвращает исходную тему.
* Ввод текста фильтрует список без учёта регистра.

| Команда | Действие |
| :--- | :--- |
| `theme <name>` | Сменить тему для текущей сессии |
| `layout <name>` | Сменить лейаут для текущей сессии |
| `save` | Сохранить активные `theme` и `layout` в `config.toml` (сохраняет комментарии, форматирование, симлинки и остальные поля) |
| `reload` | Перечитать UI-настройки, язык и `keymap.toml` без остановки `mpv` |
| `toggle sidebar` | Переключить навигацию между `top` и `sidebar` (клавиша `\`) |
| `toggle preview` | Показать или скрыть превью обложек (клавиша `p`) |
| `toggle hints` | Показать или скрыть контекстные подсказки клавиш внизу |
| `toggle mouse` | Включить / выключить мышь (клики, скролл и кликабельный прогресс-бар) |
| `help` | Открыть прокручиваемую справку (`?`) |
| `quit` | Корректно выйти из `ytc` |

---

## Встроенные темы и лейауты

### Темы (8 встроенных)

| Тема | Стиль |
| :--- | :--- |
| `ytc` | Базовая тёмная тема с коралловым акцентом YouTube |
| `catppuccin-mocha` | Тёплая пастельная тёмная (Catppuccin Mocha) |
| `tokyo-night` | Глубокий индиго и неоновые акценты (Tokyo Night) |
| `gruvbox-dark` | Тёплая ретро-палитра (Gruvbox Dark) |
| `nord` | Холодная арктическая палитра (Nord) |
| `rose-pine` | Мягкий тёмный (Rosé Pine) |
| `light` | Контрастная светлая тема |
| `terminal` | Нативная 16-цветная палитра твоего терминала |

Переменная окружения `NO_COLOR=1` полностью отключает цвета интерфейса.

### Лейауты (5 встроенных)

| Лейаут | Описание |
| :--- | :--- |
| `native` | Классический сплит: верхняя панель вкладок, таблица, инспектор с превью справа |
| `dashboard` | Боковая панель слева + двухстрочные карточки видео |
| `cinema` | Двухстрочные карточки + увеличенное превью (`48%` ширины, до `80` колонок) |
| `power` | Боковая панель с живым списком очереди + блочный прогресс-бар |
| `minimal` | Минималистичный режим без рамок и заголовков таблицы |

> [!NOTE]
> Боковая панель автоматически сворачивается на окнах уже `118` колонок (или ниже `12` строк рабочей области), а панель превью скрывается на окнах уже `80` колонок.

---

## Полный справочник `[ui]` (`config.toml`)

Старые файлы `config.toml` полностью совместимы. Явные опции в `[ui]` и его подсекциях переопределяют выбранный лейаут.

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
theme = "ytc"                  # встроенная или локальная themes/<имя>.toml
layout = "native"              # встроенный или локальный layouts/<имя>.toml
transparent = true             # false — заливать фон цветом темы
borders = "rounded"            # "rounded" | "square" | "none"
icons = "unicode"              # "unicode" | "ascii"
mouse = false                  # клики, колесо прокрутки и кликабельный прогресс-бар
animations = true              # анимация спиннера при загрузке

[ui.navigation]
position = "top"               # "top" | "sidebar" | "auto"
show_numbers = true
show_counts = true
show_logo = true
show_queue = false             # показывать очередь воспроизведения в сайдбаре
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

## Свои темы и лейауты

### Создание своей темы

Создай `~/.config/ytc/themes/berry.toml`. Можно унаследовать любую встроенную или локальную тему и поменять только нужные цвета (`#RRGGBB` или ANSI `0`–`255`):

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

* **Обязательные роли палитры (если нет `inherits`):** `background`, `foreground`, `muted`, `accent`, `secondary`, `border`, `selection_bg`, `selection_fg`, `success`, `warning`, `error`.
* **Опциональные роли компонентов:** `border_focused`, `progress_filled`, `progress_empty`, `playing`, `bookmark`.

### Создание своего лейаута

Создай `~/.config/ytc/layouts/ultrawide.toml`, используя секции `[ui]` **без** префикса `ui.`:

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

## Свои горячие клавиши (`keymap.toml`)

Создай `~/.config/ytc/keymap.toml` рядом с `config.toml`, чтобы переназначить любую клавишу режима навигации. Клавиши `1`–`8`, `Esc` и `Ctrl+C` зарезервированы; конфликты клавиш отклоняются при проверке.

```toml
[video]
bookmark = ["B"]
download = ["D"]

[interface]
command_palette = [":", "f2"]
toggle_sidebar = ["\\"]
```

<details>
<summary><b>Полный список доступных действий (см. <code>internal/config/keys.go</code>)</b></summary>

| Группа | Действия | По умолчанию |
| :--- | :--- | :--- |
| `[navigation]` | `down`, `up`, `first`, `last`, `search`, `next_tab`, `previous_tab`, `more`, `refresh`, `filter`, `shorts` | `j`/`down`, `k`/`up`, `g`, `G`, `/`, `tab`, `shift+tab`, `L`, `r`, `f`, `H` |
| `[video]` | `play`, `enqueue`, `enqueue_all`, `remove`, `bookmark`, `subscribe`, `channel`, `download`, `description`, `chapters` | `enter`, `a`, `A`, `x`, `b`, `S`, `c`, `d`, `i`, `C` |
| `[player]` | `pause`, `seek_backward`, `seek_forward`, `volume_up`, `volume_down`, `next`, `stop`, `quality`, `tracks`, `mode` | `space`, `[`, `]`, `+`/`=`, `-`, `n`, `s`, `Q`, `T`, `m` |
| `[interface]` | `command_palette`, `toggle_sidebar`, `toggle_preview`, `help`, `quit` | `:`, `\`, `p`, `?`, `q` |

</details>
