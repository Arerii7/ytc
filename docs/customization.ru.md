# Настройка ytc

[English](customization.md) | **Русский** · [← Назад к README](../README.ru.md)

Для смены темы или макета откройте [палитру команд](#палитра-команд). Для постоянной настройки воспроизведения используйте [config.toml](#параметры-программы), для изменения клавиш — [keymap.toml](#назначение-клавиш).

---

## Файлы конфигурации

По умолчанию ytc ищет настройки в `~/.config/ytc/`. Если задана переменная `XDG_CONFIG_HOME`, программа использует `$XDG_CONFIG_HOME/ytc/`. При запуске с `--config` дополнительные файлы ищутся рядом с указанным файлом.

```text
~/.config/ytc/
├── config.toml          # Основные настройки + переопределения [ui]
├── keymap.toml          # Свои горячие клавиши
├── themes/              # Свои темы (*.toml)
│   └── berry.toml
└── layouts/             # Свои макеты (*.toml)
    └── ultrawide.toml
```

Локальные файлы в `themes/` и `layouts/` переопределяют встроенные пресеты с тем же именем.

### Полезные CLI-команды

```bash
ytc --list-themes                                 # список встроенных и локальных тем
ytc --list-layouts                                # список встроенных и локальных макетов
ytc --theme catppuccin-mocha --layout dashboard   # переопределить тему и макет на запуск
ytc --config ~/.config/ytc/work.toml --check-config
ytc --print-default-config                        # вывести базовый config.toml
```

> [!TIP]
> После изменений запустите `ytc --check-config`. Для проверки отдельного файла используйте `ytc --config путь/к/config.toml --check-config`.

---

## Палитра команд

Нажмите `Esc`, затем `:`. Начните вводить название команды и подтвердите выбор клавишей `Enter`.

* `↑` / `↓` (или `Tab` / `Shift+Tab`) перемещают курсор по командам.
* При выборе строки `theme <имя>` интерфейс показывает новые цвета. Нажмите `Esc`, чтобы вернуть прежнюю тему.
* Ввод текста фильтрует список без учёта регистра.

| Команда | Действие |
| :--- | :--- |
| `theme <name>` | Сменить тему для текущей сессии |
| `layout <name>` | Сменить макет для текущей сессии |
| `save` | Сохранить активные `theme` и `layout` в `config.toml` (сохраняет комментарии, форматирование, симлинки и остальные поля) |
| `reload` | Перечитать UI-настройки, язык и `keymap.toml` без остановки `mpv` |
| `toggle sidebar` | Переключить навигацию между `top` и `sidebar` (клавиша `\`) |
| `toggle preview` | Показать или скрыть превью обложек (клавиша `p`) |
| `toggle hints` | Показать или скрыть контекстные подсказки клавиш внизу |
| `toggle mouse` | Включить / выключить мышь (клики, скролл и кликабельный прогресс-бар) |
| `clear-searches` | Очистить локальную историю запросов |
| `help` | Открыть прокручиваемую справку (`?`) |
| `quit` | Корректно выйти из `ytc` |

---

## Встроенные темы и макеты

### Темы (8 встроенных)

| Тема | Стиль |
| :--- | :--- |
| `ytc` | Базовая тёмная тема с коралловым акцентом YouTube |
| `catppuccin-mocha` | Тёплая пастельная тёмная (Catppuccin Mocha) |
| `tokyo-night` | Глубокий индиго и неоновые акценты (Tokyo Night) |
| `gruvbox-dark` | Тёплая ретро-палитра (Gruvbox Dark) |
| `nord` | Холодная арктическая палитра (Nord) |
| `rose-pine` | Тёмная тема с розовыми акцентами |
| `light` | Контрастная светлая тема |
| `terminal` | Нативная 16-цветная палитра терминала |

Переменная окружения `NO_COLOR=1` полностью отключает цвета интерфейса.

### Макеты (5 встроенных)

| Макет | Описание |
| :--- | :--- |
| `native` | Вкладки сверху, таблица с роликами и превью справа |
| `dashboard` | Боковая панель слева + двухстрочные карточки видео |
| `cinema` | Двухстрочные карточки + увеличенное превью (`48%` ширины, до `80` колонок) |
| `power` | Очередь в боковой панели и индикатор воспроизведения из блоков |
| `minimal` | Минималистичный режим без рамок и заголовков таблицы |

> [!NOTE]
> Боковая панель автоматически сворачивается на окнах уже `118` колонок (или ниже `12` строк рабочей области), а панель превью скрывается на окнах уже `80` колонок.

---

## Параметры программы

Добавьте нужные строки в существующий `config.toml`. Общие параметры должны стоять до первой секции, например `[ui]`. Если секция уже есть, измените её на месте. Явно заданные параметры интерфейса имеют приоритет над макетом.

- `language` задаёт язык интерфейса. `audio_language` задаёт предпочтительный язык аудиодорожки.
- `quality`, `video_codec` и `audio_language` действуют при просмотре и скачивании. Если подходящей дорожки или кодека нет, ytc пробует доступные варианты. При `stream_protocol = "https"` выбор ограничен HTTPS.
- Для `download_dir` указывайте абсолютный путь. Символ `~` в TOML не раскрывается. Если пропустить параметр, файлы попадут в `Videos/ytc` внутри домашнего каталога.
- Чтобы включить мышь, задайте `mouse = true` в `[ui]`. Команда `:reload` перечитывает настройки интерфейса, язык и клавиши. После изменения параметров воспроизведения перезапустите ytc.

```toml
language = "auto"              # "auto" | "en" | "ru"
quality = "1080"               # "best" или высота, например "720p", "1080", "1440"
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

## Свои темы и макеты

### Создание своей темы

Создайте `~/.config/ytc/themes/berry.toml`. Можно унаследовать любую встроенную или локальную тему и поменять только нужные цвета (`#RRGGBB` или ANSI `0`–`255`).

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

### Создание своего макета

Создайте файл `~/.config/ytc/layouts/ultrawide.toml`. В нём используются параметры интерфейса без префикса `ui.`.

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

## Назначение клавиш

Создайте `keymap.toml` рядом с `config.toml`. Укажите только изменённые действия. Каждый список заменяет стандартные клавиши действия. Например, чтобы сохранить `:` и добавить `F2`, укажите обе клавиши. Клавиши `1`–`8`, `esc` и `ctrl+c` зарезервированы. Одна клавиша не может выполнять два действия.

```toml
[video]
bookmark = ["B"]
download = ["D"]

[interface]
command_palette = [":", "f2"]
toggle_sidebar = ["\\"]
```

<details>
<summary>Все назначения по умолчанию</summary>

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
