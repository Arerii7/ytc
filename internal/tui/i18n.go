package tui

type uiStrings struct {
	tabs             [tabCount]string
	initMsg          string
	searchHint       string
	startupStatus    string
	searching        string
	loadingRSS       string
	searchErr        string
	loadingMore      string
	noMoreResults    string
	foundFmt         string
	rssErr           string
	noSubs           string
	feedUpdatedFmt   string
	chanErr          string
	chanLoadedFmt    string
	dlStarted        string
	dlDone           string
	dlErr            string
	mpvErr           string
	queueErr         string
	queued           string
	queueRemoved     string
	bookmarkErr      string
	bookmarkAdded    string
	bookmarkRemoved  string
	noChannelID      string
	subErr           string
	subAdded         string
	subRemoved       string
	loadingChan      string
	quality          string
	trackTabs        [2]string
	subOff           string
	trackHint        string
	noTracks         string
	noPlayback       string
	waitPlayback     string
	modeAudio        string
	modeVideoFmt     string
	filterSet        string
	shortsHidden     string
	shortsShown      string
	refreshingRSS    string
	refreshed        string
	nextErr          string
	stopped          string
	playerErr        string
	emptySearch      string
	emptyFeed        string
	emptyHistory     string
	emptyBookmarks   string
	subHint          string
	emptyQueue       string
	emptyDownloads   string
	selectVideo      string
	loadingPreview   string
	subBadge         string
	labelChannel     string
	labelDuration    string
	labelViews       string
	labelDate        string
	labelStatus      string
	description      string
	chapters         string
	noChapters       string
	noDescription    string
	fetchDetails     string
	detailHint       string
	playlist         string
	emptyPlaylist    string
	openingPlaylist  string
	playlistErr      string
	playlistHint     string
	queueAll         string
	actionHint       string
	queueWord        string
	playerStoppedBar string
	helpText         string
}

func getStrings(lang string) uiStrings {
	if lang == "ru" {
		return uiStrings{
			tabs:             [tabCount]string{"1:Поиск", "2:Лента", "3:История", "4:Закладки", "5:Очередь", "6:Загрузки", "7:Подписки", "8:Плейлист"},
			subHint:          "Enter открыть канал · x отписаться",
			initMsg:          "Инициализация ytc...",
			searchHint:       "Поиск YouTube (Enter — искать, Esc — назад)...",
			startupStatus:    "Нажми / для поиска, ? для справки",
			searching:        "Поиск: ",
			loadingRSS:       "Загрузка RSS-ленты подписок...",
			searchErr:        "Ошибка поиска: ",
			loadingMore:      "Загрузка следующих результатов…",
			noMoreResults:    "Больше результатов нет",
			foundFmt:         "Найдено %d (%s | фильтр: %s)",
			rssErr:           "Ошибка RSS: ",
			noSubs:           "Подписок нет — нажми S на любом видео, чтобы подписаться на канал",
			feedUpdatedFmt:   "Лента подписок обновлена (%d видео через Rust RSS)",
			chanErr:          "Ошибка канала: ",
			chanLoadedFmt:    "Канал %s: %d видео",
			dlStarted:        "Загрузка начата: ",
			dlDone:           "Скачано: ",
			dlErr:            "Ошибка загрузки: ",
			mpvErr:           "Ошибка mpv: ",
			queueErr:         "Ошибка очереди: ",
			queued:           "В очереди: ",
			queueRemoved:     "Удалено из очереди",
			bookmarkErr:      "Ошибка закладки: ",
			bookmarkAdded:    "★ Добавлено в закладки: ",
			bookmarkRemoved:  "Убрано из закладок: ",
			noChannelID:      "У этого видео нет ID канала",
			subErr:           "Ошибка подписки: ",
			subAdded:         "Подписка оформлена: ",
			subRemoved:       "Отписка от канала: ",
			loadingChan:      "Загрузка канала: ",
			quality:          "Качество",
			trackTabs:        [2]string{"Аудио", "Субтитры"},
			subOff:           "Выключить субтитры",
			trackHint:        "Tab вкладка · ↑↓ выбор · Enter применить · Esc закрыть",
			noTracks:         "Нет дорожек",
			noPlayback:       "Нет активного видео",
			waitPlayback:     "Дождитесь загрузки видео",
			modeAudio:        "Режим: только аудио (AUDIO)",
			modeVideoFmt:     "Режим: видео (%s)",
			filterSet:        "Фильтр поиска: ",
			shortsHidden:     "Shorts скрыты",
			shortsShown:      "Shorts показаны",
			refreshingRSS:    "Обновление RSS-ленты...",
			refreshed:        "Обновлено",
			nextErr:          "Ошибка перехода: ",
			stopped:          "Воспроизведение остановлено",
			playerErr:        "Ошибка плеера: ",
			emptySearch:      "\n  Введи запрос через / и нажми Enter",
			emptyFeed:        "\n  Подписок пока нет.\n  Найди видео и нажми S, чтобы подписаться на канал.",
			emptyHistory:     "\n  История просмотров пуста.",
			emptyBookmarks:   "\n  Закладок нет. Нажми b на любом видео.",
			emptyQueue:       "\n  Очередь пуста. Нажми a, чтобы добавить видео.",
			emptyDownloads:   "\n  Загрузок нет. Нажми d, чтобы скачать видео.",
			selectVideo:      "Выбери видео в списке",
			loadingPreview:   "[загрузка превью...]",
			subBadge:         " [подписан]",
			labelChannel:     "Канал: ",
			labelDuration:    "Длительность: ",
			labelViews:       "Просмотры: ",
			labelDate:        "Дата: ",
			labelStatus:      "Статус: ",
			description:      "Описание",
			chapters:         "Главы",
			noChapters:       "У видео нет глав",
			noDescription:    "Описание отсутствует",
			fetchDetails:     "Загрузка…",
			detailHint:       "Tab ⇄ · Enter ↵ · Esc назад",
			playlist:         "Плейлист",
			emptyPlaylist:    "Вставь ссылку на плейлист в поиск или открой его из результатов.",
			openingPlaylist:  "Загрузка плейлиста… Esc отменить",
			playlistErr:      "Ошибка плейлиста: ",
			playlistHint:     "Enter открыть · A в очередь",
			queueAll:         "A весь плейлист в очередь",
			actionHint:       "i описание · C главы · a очередь",
			queueWord:        "Очередь",
			playerStoppedBar: "■ Плеер остановлен | Space: пауза | [/]: ±10с | m: аудио/видео | f: фильтр | ?: справка",
			helpText: `
  ytc — терминальный YouTube-клиент (Go TUI + Rust ytcore)

  Навигация:
    /                 Поиск YouTube
    j / k  (↑ / ↓)    Вверх / вниз по списку
    g / G             В начало / конец списка
    Tab / 1..8        Переключение вкладок (Search, Feed, History, Bookmarks, Queue, Downloads, Subscriptions, Playlist)

  Действия с видео:
    i / C             Описание / главы (Tab сменить, ↑↓ выбрать, Enter перейти, Esc назад)
    A                 Добавить весь плейлист в очередь
    Enter             Воспроизвести видео, открыть плейлист или канал
    a                 Добавить в очередь воспроизведения
    x                 Удалить из очереди или отписаться во вкладке Подписки
    b                 Добавить / убрать из закладок
    S                 Подписаться / отписаться на канал (RSS-лента)
    c                 Открыть видео канала выбранного ролика
    d                 Скачать видео/аудио в папку загрузок
    L                 Загрузить ещё результаты InnerTube (автоматически в конце списка)
    f                 Сменить фильтр поиска (relevance / date / views / long / medium / short / playlists)
    H                 Показать / скрыть Shorts
    r                 Обновить текущую вкладку (RSS-ленту)

  Управление плеером (mpv IPC):
    Q                 Сменить качество (360p / 480p / 720p / 1080p / best)
    T                 Выбрать аудиодорожку или субтитры
    Space             Пауза / продолжить
    [ / ]             Перемотка -10с / +10с
    - / +             Громкость -5 / +5
    m                 Переключить режим Видео / Только аудио
    n                 Следующее видео из очереди
    s                 Остановить воспроизведение

  q / Ctrl+C          Выход (сохраняет позицию просмотра и закрывает mpv)
  Нажми ? или Esc, чтобы закрыть справку.
`,
		}
	}

	return uiStrings{
		tabs:             [tabCount]string{"1:Search", "2:Feed", "3:History", "4:Bookmarks", "5:Queue", "6:Downloads", "7:Subscriptions", "8:Playlist"},
		subHint:          "Enter open channel · x unsubscribe",
		initMsg:          "Initializing ytc...",
		searchHint:       "Search YouTube (Enter to search, Esc to cancel)...",
		startupStatus:    "Press / to search, ? for help",
		searching:        "Searching: ",
		loadingRSS:       "Loading RSS subscription feed...",
		searchErr:        "Search error: ",
		loadingMore:      "Loading more results…",
		noMoreResults:    "No more results",
		foundFmt:         "Found %d (%s | filter: %s)",
		rssErr:           "RSS error: ",
		noSubs:           "No subscriptions yet — press S on any video to subscribe",
		feedUpdatedFmt:   "Feed updated (%d videos via Rust RSS)",
		chanErr:          "Channel error: ",
		chanLoadedFmt:    "Channel %s: %d videos",
		dlStarted:        "Download started: ",
		dlDone:           "Downloaded: ",
		dlErr:            "Download error: ",
		mpvErr:           "mpv error: ",
		queueErr:         "Queue error: ",
		queued:           "Queued: ",
		queueRemoved:     "Removed from queue",
		bookmarkErr:      "Bookmark error: ",
		bookmarkAdded:    "★ Bookmarked: ",
		bookmarkRemoved:  "Removed bookmark: ",
		noChannelID:      "This video has no channel ID",
		subErr:           "Subscription error: ",
		subAdded:         "Subscribed: ",
		subRemoved:       "Unsubscribed: ",
		loadingChan:      "Loading channel: ",
		quality:          "Quality",
		trackTabs:        [2]string{"Audio", "Subtitles"},
		subOff:           "Subtitles off",
		trackHint:        "Tab switch · ↑↓ move · Enter select · Esc close",
		noTracks:         "No tracks",
		noPlayback:       "No active playback",
		waitPlayback:     "Wait for the video to load",
		modeAudio:        "Mode: audio only (AUDIO)",
		modeVideoFmt:     "Mode: video (%s)",
		filterSet:        "Search filter: ",
		shortsHidden:     "Shorts hidden",
		shortsShown:      "Shorts shown",
		refreshingRSS:    "Refreshing RSS feed...",
		refreshed:        "Refreshed",
		nextErr:          "Next track error: ",
		stopped:          "Playback stopped",
		playerErr:        "Player error: ",
		emptySearch:      "\n  Press / to search YouTube and hit Enter",
		emptyFeed:        "\n  No subscriptions yet.\n  Find a video and press S to subscribe to its channel.",
		emptyHistory:     "\n  Watch history is empty.",
		emptyBookmarks:   "\n  No bookmarks yet. Press b on any video.",
		emptyQueue:       "\n  Queue is empty. Press a to enqueue a video.",
		emptyDownloads:   "\n  No downloads yet. Press d to download a video.",
		selectVideo:      "Select a video from the list",
		loadingPreview:   "[loading preview...]",
		subBadge:         " [subscribed]",
		labelChannel:     "Channel: ",
		labelDuration:    "Duration: ",
		labelViews:       "Views: ",
		labelDate:        "Published: ",
		labelStatus:      "Status: ",
		description:      "Description",
		chapters:         "Chapters",
		noChapters:       "No chapters",
		noDescription:    "No description",
		fetchDetails:     "Loading…",
		detailHint:       "Tab ⇄ · Enter jump · Esc back",
		playlist:         "Playlist",
		emptyPlaylist:    "Paste a playlist URL in search or open a playlist from the results.",
		openingPlaylist:  "Loading playlist… Esc cancel",
		playlistErr:      "Playlist error: ",
		playlistHint:     "Enter open · A queue all",
		queueAll:         "A queue playlist",
		actionHint:       "i description · C chapters · a queue",
		queueWord:        "Queue",
		playerStoppedBar: "■ Stopped | Space: pause | [/]: ±10s | m: audio/video | f: filter | ?: help",
		helpText: `
  ytc — Terminal YouTube client (Go TUI + Rust ytcore)

  Navigation:
    /                 Search YouTube
    j / k  (↑ / ↓)    Move up / down
    g / G             Jump to top / bottom
    Tab / 1..8        Switch tabs (Search, Feed, History, Bookmarks, Queue, Downloads, Subscriptions, Playlist)

  Video actions:
    i / C             Description / chapters (Tab switch, ↑↓ select, Enter jump, Esc back)
    A                 Queue the entire playlist
    Enter             Play video, open playlist or channel
    a                 Add to playback queue
    x                 Remove from queue or unsubscribe in Subscriptions
    b                 Toggle bookmark
    S                 Subscribe / unsubscribe to channel (RSS feed)
    c                 Open selected video's channel
    d                 Download video/audio to download folder
    L                 Load more InnerTube results (automatic at the end of the list)
    f                 Cycle search filter (relevance / date / views / long / medium / short / playlists)
    H                 Toggle Shorts visibility
    r                 Refresh current tab (re-fetch RSS feed)

  Player controls (mpv IPC):
    Q                 Cycle quality (360p / 480p / 720p / 1080p / best)
    T                 Select audio or subtitles
    Space             Pause / resume
    [ / ]             Seek -10s / +10s
    - / +             Volume -5 / +5
    m                 Toggle Video / Audio-only mode
    n                 Next video in queue
    s                 Stop playback

  q / Ctrl+C          Quit (saves watch position and closes mpv)
  Press ? or Esc to close this help.
`,
	}
}
