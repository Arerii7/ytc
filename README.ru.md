<div align="center">

# ytc

**Быстрый терминальный клиент для YouTube — Go TUI + Rust-ядро в одном бинарнике.**

[![Release](https://img.shields.io/github/v/release/Arerii7/ytc?style=flat-square&color=f38ba8)](https://github.com/Arerii7/ytc/releases)
[![Go + Rust](https://img.shields.io/badge/Go_%2B_Rust-single_binary-00ADD8?style=flat-square&logo=go&logoColor=white)](#архитектура)
[![License: MIT](https://img.shields.io/badge/License-MIT-f5a97f.svg?style=flat-square)](LICENSE)

[English](README.md) | **Русский**

[Возможности](#возможности) · [Установка](#установка) · [Использование](#использование) · [Терминалы](#поддержка-превью-в-терминалах) · [Клавиши](#горячие-клавиши) · [FAQ](#faq)

<br>

![Скриншот ytc в Ghostty](screenshots/preview.png)

</div>

---

## Возможности

* **Быстрый нативный поиск без API-ключей** — прямой поиск через YouTube InnerTube JSON на Rust (`ytcore`) с автоматическим fallback на `yt-dlp`.
* **HD-превью обложек в терминале** — автоматически определяет **Ghostty** и **Kitty** и рендерит чёткие PNG-обложки прямо внутри рамки TUI через Kitty Graphics Protocol с Unicode Placeholders (`U=1`), с автообрезкой чёрных полос 4:3 и дисковым кэшем. В остальных терминалах использует truecolor ANSI half-blocks, Sixel или iTerm2.
* **Постоянный контроллер `mpv` по JSON IPC** — событийное подключение (`observe_property`) для одного окна плеера: очередь воспроизведения, пауза/перемотка/громкость из терминала и автоматическое продолжение с сохранённого таймкода.
* **Встроенный SponsorBlock** — загрузка и объединение сегментов на Rust с автопропуском через `mpv` IPC.
* **Локальные RSS-подписки** — параллельный опрос RSS-лент каналов YouTube на Rust без аккаунта Google и API-ключей.
* **Локальная БД SQLite** — история просмотров с точными таймкодами, закладки и подписки.
* **Фоновый менеджер загрузок** — скачивание видео и аудио через `yt-dlp` с прогрессом в реальном времени.
* **Быстрые режимы в стиле `ani-cli` и `--doctor`** — мгновенный поиск из аргументов, прямые ссылки, аудио-режим, продолжение последнего ролика (`ytc -c`) и встроенная диагностика системы (`ytc --doctor`).

## Установка

### 1. Зависимости для работы

Обязательно: `mpv`, `yt-dlp`. Рекомендуется: `deno` (для JS-челленджей YouTube) и `ffmpeg` (для склейки скачанных видео 1080p+).

```bash
# Arch Linux
sudo pacman -S --needed mpv yt-dlp ffmpeg deno
```

### 2. Быстрая установка (готовый бинарник для Linux x86_64)

```bash
mkdir -p ~/.local/bin
curl -fL "https://github.com/Arerii7/ytc/releases/latest/download/ytc-linux-amd64" -o ~/.local/bin/ytc
chmod +x ~/.local/bin/ytc
ytc --doctor
```

### 3. Сборка из исходников (Linux и macOS)

Зависимости для сборки: `go`, `rust` (`cargo`), `gcc` (на Linux также `binutils`/`objcopy`).

```bash
git clone https://github.com/Arerii7/ytc.git
cd ytc
make build      # собирает Rust libytcore.a и единый бинарник ./ytc
make test       # запускает тесты Rust и Go
make install    # устанавливает в ~/.local/bin/ytc
```

## Поддержка превью в терминалах

| Терминал | Режим `auto` | Качество | Примечание |
| :--- | :--- | :--- | :--- |
| **Ghostty** | Kitty `U=1` | HD пиксели | Работает из коробки |
| **Kitty** | Kitty `U=1` | HD пиксели | Работает из коробки |
| **WezTerm / Foot / Konsole** | ANSI half-blocks | Блоки / Sixel | Попробуй `--preview sixel` или Ghostty/Kitty для HD |
| **iTerm2** | iTerm2 inline | HD пиксели | Определяется автоматически на macOS |
| **Alacritty / tmux / SSH** | ANSI half-blocks | Truecolor-блоки | Работает везде; `--preview none` отключает обложки |

## Использование

```bash
ytc                          # открыть интерактивный TUI
ytc "linux terminal"         # открыть TUI и сразу выполнить поиск
ytc -s                       # сразу открыть ленту подписок (RSS)
ytc -a "lofi hip hop"        # запуск в режиме только аудио
ytc -q 720 "rust tutorial"   # задать качество видео (best, 1080, 720, 480, 360)
ytc -c                       # продолжить последнее видео с сохранённого места
ytc "https://youtu.be/..."   # сразу воспроизвести ссылку (YouTube и сайты yt-dlp)
ytc --doctor                 # проверить зависимости и поддержку превью
```

### Описание, главы и плейлисты

Нажми `i` для описания или `C` для глав выбранного видео. В правой панели `Tab` меняет раздел, `↑` / `↓` прокручивают текст или выбирают главу, `Enter` переходит к главе через mpv, `Esc` возвращает к списку. Если играет другое видео, выбранное откроется с нужной главы.

Плейлист можно открыть из командной строки, вставить ссылку в поиск или нажать `Enter` на плейлисте в результатах. Фильтр `playlists` доступен по `f`. Ссылки на видео с параметром `list` открывают весь плейлист.

```bash
ytc "https://www.youtube.com/playlist?list=PLRAV69dS1uWQGDQoBYMZWKjzuhCaOnBpa"
```

На вкладке `8` нажми `a`, чтобы добавить один ролик, или `A`, чтобы добавить все доступные видео по порядку. Если плеер свободен, первый ролик запустится сразу. Вкладка `1` сохраняет результаты поиска.

### Локальные подписки

```bash
ytc --import subscriptions.csv
ytc --import subscriptions.opml
ytc --subscribe @YouTube
ytc --subscribe "https://www.youtube.com/channel/UCBR8-60-B28hp2BmDPdntcQ"
```

Импорт объединяет подписки по ID канала и сохраняет существующие названия. Поддерживаются CSV из YouTube Takeout и OPML из NewPipe или FreeTube. Для готовых ID сеть не нужна. Для `@handle`, `/c/` и `/user/` используется InnerTube. Во вкладке `7` нажми `Enter`, чтобы открыть канал, или `x`, чтобы отписаться.

### Флаги CLI

| Флаг | Описание |
| :--- | :--- |
| `-a` | Режим только аудио |
| `-c` | Продолжить последнее просмотренное видео с сохранённого таймкода |
| `--import <файл>` | Импортировать подписки из CSV или OPML |
| `--subscribe <канал>` | Добавить канал по URL, ID или `@handle` |
| `-s` | Открыть сразу вкладку подписок (RSS) |
| `-q <качество>` | Качество видео (`best`, `1080`, `720`, `480`, `360`) |
| `--lang <язык>` | Язык интерфейса (`auto`, `en`, `ru`) |
| `--no-shorts` / `--shorts` | Скрыть или показывать YouTube Shorts |
| `--preview <протокол>` | Протокол превью (`auto`, `kitty`, `ansi`, `sixel`, `iterm2`, `none`) |
| `--cookies <браузер>` | Передать cookies из браузера в `yt-dlp` (например, `firefox`, `chromium`) |
| `--proxy <url>` | HTTP/SOCKS прокси |
| `--doctor` | Проверить зависимости, поддержку превью и пути конфига/БД |
| `--version` | Показать версию и пути конфига/БД/кэша |

## Горячие клавиши

| Клавиша | Действие |
| :--- | :--- |
| `/` | Перейти в строку поиска (`Enter` — искать, `Esc` — назад) |
| `j` / `k` (`↑` / `↓`), `g` / `G` | Навигация по списку / в начало или конец |
| `i` / `C` | Описание / главы выбранного видео |
| `A` | Добавить весь плейлист в очередь |
| `L` | Загрузить ещё результаты InnerTube (автоматически в конце списка) |
| `Tab` / `Shift+Tab` / `1`–`8` | Переключение вкладок (`Search`, `Feed`, `History`, `Bookmarks`, `Queue`, `Downloads`, `Subscriptions`, `Playlist`) |
| `Enter` | Воспроизвести видео (автоматически продолжает с сохранённой секунды) |
| `a` | Добавить выбранное видео в очередь воспроизведения |
| `x` | Удалить из очереди или отписаться во вкладке «Подписки» |
| `b` | Добавить / убрать из закладок |
| `S` | Подписаться / отписаться на канал выбранного видео |
| `c` | Открыть список видео канала выбранного ролика |
| `d` | Скачать выбранное видео (учитывает режим видео/аудио) |
| `f` | Переключить фильтр поиска (`relevance`, `date`, `views`, `long`, `medium`, `short`, `playlists`) |
| `H` | Показать / скрыть Shorts |
| `r` | Обновить текущую вкладку (перезагрузить RSS-ленту) |
| `Q` | Сменить качество (360p / 480p / 720p / 1080p / best) |
| `T` | Выбрать аудиодорожку или субтитры (Tab вкладка · ↑↓ выбор · Enter применить · Esc закрыть) |
| `Space` | Пауза / продолжить воспроизведение |
| `[` / `]` | Перемотка -10с / +10с |
| `-` / `+` | Громкость -5 / +5 |
| `m` | Переключить режим Видео / Только аудио |
| `n` / `s` | Следующее видео из очереди / остановить воспроизведение |
| `?` | Открыть / закрыть справку |
| `q` / `Ctrl+C` | Выход (сохраняет таймкод, закрывает `mpv`, удаляет IPC-сокет) |

## Конфигурация

Создаётся автоматически при первом запуске в `~/.config/ytc/config.toml` (поддерживает переменные `XDG_*`):

```toml
language = "auto"              # "auto" (по системной локали), "en" или "ru"
quality = "1080"
audio_only = false
hide_shorts = true
search_limit = 25
search_backend = "auto"        # "auto" (Rust InnerTube + fallback yt-dlp), "rust" или "yt-dlp"
preview_protocol = "auto"      # "auto", "kitty", "ansi", "sixel", "iterm2", "none"
sponsorblock = true
sponsorblock_categories = ["sponsor", "selfpromo", "interaction", "intro", "outro"]
cookies_from_browser = ""
proxy = ""
download_dir = "~/Videos/ytc"
extra_mpv_args = []
```

База данных и кэш обложек хранятся в `~/.local/share/ytc/ytc.db` и `~/.cache/ytc/thumbs/`.

## Архитектура

Rust-модуль компилируется в статическую библиотеку (`libytcore.a`) и линкуется прямо в Go-бинарник через `cgo`, давая на выходе один исполняемый файл:

* **Rust (`rust/ytcore`)** — критичное к скорости и парсингу ядро: поиск по YouTube InnerTube, параллельный парсер RSS-лент, клиент SponsorBlock и декодирование/масштабирование/рендер обложек (`image`, `ureq`, `quick-xml`).
* **Go (`cmd/ytc`, `internal/...`)** — CLI-флаги, TUI на Bubble Tea / Lip Gloss, событийный контроллер `mpv` по JSON IPC, SQLite-хранилище, TOML-конфиг и интеграция с `yt-dlp`.

## FAQ

<details>
<summary><b>Видео не открывается или сразу закрывается?</b></summary>

1. Запусти `ytc --doctor`, чтобы проверить `mpv`, `yt-dlp` и `deno`.
2. Обнови `yt-dlp` до последней версии — YouTube регулярно меняет формат потоков.
3. При ошибке `mpv` точная причина выводится в нижней статусной строке TUI.

</details>

<details>
<summary><b>Обложки выглядят пиксельными (квадратиками)?</b></summary>

Твой терминал использует универсальный ANSI-режим. Для чётких HD-обложек прямо внутри TUI запускай `ytc` в **Ghostty** или **Kitty** (определяются автоматически через Kitty Graphics Protocol `U=1`) — проверить можно через `ytc --doctor`.

</details>

<details>
<summary><b>Как смотреть видео 18+ или обойти проверку «подтвердите, что вы не бот»?</b></summary>

Передай cookies из браузера: `ytc --cookies firefox` (или пропиши `cookies_from_browser = "firefox"` в `~/.config/ytc/config.toml`).

</details>

<details>
<summary><b>Как работают подписки без входа в Google?</b></summary>

Нажми `S` на любом ролике — канал сохранится в локальной SQLite. Вкладка `2:Feed` параллельно опрашивает официальные RSS-ленты каналов на Rust: быстро, приватно и без API-ключей.

</details>

## Лицензия

Проект распространяется под лицензией [MIT](LICENSE).
