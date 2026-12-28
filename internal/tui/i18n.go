package tui

type uiStrings struct {
	selectedFmt      string
	historyEnd       string
	searchCleared    string
	copied           string
	clipboardSent    string
	savedFmt         string
	saveError        string
	queueChanged     string
	sidebarDeferred  string
	sidebarOff       string
	progress         string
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
	emptyQueue       string
	emptyDownloads   string
	selectVideo      string
	loadingPreview   string
	subBadge         string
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
	queueWord        string
	playerStoppedBar string
	shortTabs        [tabCount]string
	filters          [7]string
	actions          map[string]string
	headings         [4]string
	states           [4]string
	info             string
	title            string
	channel          string
	time             string
	date             string
	audio            string
	help             string
	commands         string
	noResults        string
	previewError     string
	volume           string
	hidden           string
	hintSearch       string
	helpHint         string
	loaded           string
	emptySubs        string
	noFeed           string
	apply            string
	close            string
	open             string
	cancel           string
	batchBookmark    string
	actionsTitle     string
	actionsHint      string
	qualityTitle     string
	qualityHint      string
	helpSearchHint   string
}

func getStrings(lang string) uiStrings {
	if lang == "ru" {
		return uiStrings{
			selectedFmt:     "Выбрано %d",
			historyEnd:      "Нет переходов",
			searchCleared:   "История поиска очищена",
			copied:          "Ссылка скопирована",
			clipboardSent:   "Ссылка отправлена в терминал (OSC 52)",
			queueChanged:    "Очередь изменилась. Проверь выбор и повтори действие.",
			sidebarDeferred: "Боковая панель появится при ширине от %d и высоте списка от %d",
			sidebarOff:      "Боковая панель выключена",
			progress:        "Прогресс",
			info:            "Информация",
			title:           "Название",
			channel:         "Канал",
			time:            "Время",
			date:            "Дата",
			audio:           "АУДИО",
			help:            "Справка",
			commands:        "Команды",
			noResults:       "Ничего не найдено",
			previewError:    "Превью недоступно",
			volume:          "Громк.",
			hidden:          "Shorts скрыты",
			hintSearch:      "↑/↓ История   Enter Найти   Esc Отмена",
			helpHint:        "j/k Прокрутка   / Поиск   ? / Esc Закрыть",
			helpSearchHint:  "↑/↓ Прокрутка   Enter Готово   Esc Сброс",
			loaded:          "Настройки обновлены",
			savedFmt:        "Сохранено · тема %s · компоновка %s",
			saveError:       "Ошибка сохранения",
			emptySubs:       "Подписок пока нет",
			noFeed:          "Новых видео пока нет",
			apply:           "Применить",
			close:           "Закрыть",
			open:            "Открыть",
			cancel:          "Отмена",
			batchBookmark:   "В закладки",
			actionsTitle:    "Действия",
			actionsHint:     "↑↓ выбор · Enter выполнить · Esc закрыть",
			qualityTitle:    "Качество видео",
			qualityHint:     "↑↓ выбор · Enter применить · Esc закрыть",
			shortTabs:       [tabCount]string{"Поиск", "Лента", "Ист.", "Закл.", "Оч.", "Загр.", "Подп.", "Пл."},
			filters:         [7]string{"Релевантность", "Дата", "Просмотры", "Длинные", "Средние", "Короткие", "Плейлисты"},
			states:          [4]string{"Ожидание", "Загрузка", "Готово", "Ошибка"},
			headings:        [4]string{"Навигация", "Видео", "Плеер", "Интерфейс"},
			actions: map[string]string{
				"alt+left":  "Назад",
				"alt+right": "Вперёд",
				"v":         "Выделить",
				"V":         "Выделить все видео",
				"esc":       "Снять выделение",
				"y":         "Копировать ссылку",
				"Y":         "Ссылка с текущей позиции",
				"<":         "Медленнее",
				">":         "Быстрее",
				"backspace": "Обычная скорость",
				"j":         "Вниз",
				"k":         "Вверх",
				"g":         "В начало",
				"G":         "В конец",
				"/":         "Поиск",
				"tab":       "Следующая вкладка",
				"shift+tab": "Предыдущая вкладка",
				"L":         "Загрузить ещё",
				"r":         "Обновить",
				"f":         "Фильтр",
				"H":         "Shorts",
				"enter":     "Играть",
				"a":         "В очередь",
				"A":         "Весь плейлист в очередь",
				"J":         "Ниже в очереди",
				"K":         "Выше в очереди",
				"x":         "Удалить / отписаться",
				"b":         "Закладка",
				"S":         "Подписка",
				"c":         "Канал",
				"d":         "Скачать",
				"i":         "Описание",
				"C":         "Главы",
				"space":     "Пауза / продолжить",
				"[":         "Назад 10 с",
				"]":         "Вперёд 10 с",
				"+":         "Громче",
				"-":         "Тише",
				"n":         "Следующее",
				"s":         "Стоп",
				"Q":         "Качество",
				"R":         "Выбрать качество",
				"T":         "Дорожки",
				"m":         "Аудио / видео",
				"w":         "Действия",
				":":         "Команды",
				"\\":        "Боковая панель",
				"p":         "Обложка",
				"?":         "Справка",
				"q":         "Выход",
			},

			tabs:             [tabCount]string{"Поиск", "Лента", "История", "Закладки", "Очередь", "Загрузки", "Подписки", "Плейлист"},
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
			queueWord:        "Очередь",
			playerStoppedBar: "Плеер остановлен",
		}
	}

	return uiStrings{
		selectedFmt:     "Selected %d",
		historyEnd:      "No more pages",
		searchCleared:   "Search history cleared",
		copied:          "Link copied",
		clipboardSent:   "Link sent to terminal (OSC 52)",
		queueChanged:    "Queue changed. Check the selection and try again.",
		sidebarDeferred: "Sidebar needs %d columns and %d rows in the list area",
		sidebarOff:      "Sidebar disabled",
		progress:        "Progress",
		info:            "Info",
		title:           "Title",
		channel:         "Channel",
		time:            "Time",
		date:            "Date",
		audio:           "AUDIO",
		help:            "Help",
		commands:        "Commands",
		noResults:       "No matches",
		previewError:    "Preview unavailable",
		volume:          "Vol",
		hidden:          "Shorts hidden",
		hintSearch:      "↑/↓ History   Enter Search   Esc Cancel",
		helpHint:        "j/k Scroll   / Search   ? / Esc Close",
		helpSearchHint:  "↑/↓ Scroll   Enter Done   Esc Clear",
		loaded:          "Settings reloaded",
		savedFmt:        "Saved · theme %s · layout %s",
		saveError:       "Save failed",
		emptySubs:       "No subscriptions yet",
		noFeed:          "No recent videos",
		apply:           "Apply",
		close:           "Close",
		open:            "Open",
		cancel:          "Cancel",
		batchBookmark:   "Bookmark",
		actionsTitle:    "Actions",
		actionsHint:     "↑↓ move · Enter run · Esc close",
		qualityTitle:    "Video quality",
		qualityHint:     "↑↓ move · Enter apply · Esc close",
		shortTabs:       [tabCount]string{"Search", "Feed", "Hist.", "Saved", "Queue", "DL", "Subs", "List"},
		filters:         [7]string{"Relevance", "Date", "Views", "Long", "Medium", "Short", "Playlists"},
		states:          [4]string{"Wait", "Running", "Done", "Error"},
		headings:        [4]string{"Navigation", "Video", "Player", "Interface"},
		actions: map[string]string{
			"alt+left":  "Back",
			"alt+right": "Forward",
			"v":         "Select",
			"V":         "Select all videos",
			"esc":       "Clear selection",
			"y":         "Copy link",
			"Y":         "Copy playing link at current time",
			"<":         "Slower",
			">":         "Faster",
			"backspace": "Normal speed",
			"j":         "Down",
			"k":         "Up",
			"g":         "First",
			"G":         "Last",
			"/":         "Search",
			"tab":       "Next tab",
			"shift+tab": "Previous tab",
			"L":         "Load more",
			"r":         "Refresh",
			"f":         "Filter",
			"H":         "Shorts",
			"enter":     "Play",
			"a":         "Queue",
			"A":         "Queue playlist",
			"J":         "Move down in queue",
			"K":         "Move up in queue",
			"x":         "Remove / unsubscribe",
			"b":         "Bookmark",
			"S":         "Subscribe",
			"c":         "Channel",
			"d":         "Download",
			"i":         "Description",
			"C":         "Chapters",
			"space":     "Pause / resume",
			"[":         "Back 10s",
			"]":         "Forward 10s",
			"+":         "Volume up",
			"-":         "Volume down",
			"n":         "Next",
			"s":         "Stop",
			"Q":         "Quality",
			"R":         "Choose quality",
			"T":         "Tracks",
			"m":         "Audio / video",
			"w":         "Actions",
			":":         "Commands",
			"\\":        "Sidebar",
			"p":         "Preview",
			"?":         "Help",
			"q":         "Quit",
		},

		tabs:             [tabCount]string{"Search", "Feed", "History", "Bookmarks", "Queue", "Downloads", "Subscriptions", "Playlist"},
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
		queueWord:        "Queue",
		playerStoppedBar: "Stopped",
	}
}
