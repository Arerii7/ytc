package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/core"
	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/player"
	"github.com/Arerii7/ytc/internal/provider"
	"github.com/Arerii7/ytc/internal/storage"
)

type Tab int

const (
	TabSearch Tab = iota
	TabFeed
	TabHistory
	TabBookmarks
	TabQueue
	TabDownloads
	TabSubscriptions
	TabPlaylist
	tabCount
)

var searchFilters = []string{"relevance", "date", "views", "long", "medium", "short", "playlists"}

type Options struct {
	InitialQuery string
	InitialTab   Tab
}

type searchDoneMsg struct {
	seq     int
	more    bool
	page    models.SearchPage
	backend string
	err     error
}

type feedDoneMsg struct {
	seq   int
	items []models.VideoItem
	err   error
}

type channelDoneMsg struct {
	seq     int
	channel string
	items   []models.VideoItem
	err     error
}

type previewDoneMsg struct {
	epoch    int
	videoID  string
	transmit string
	art      string
}

type previewDebounceMsg struct {
	seq int
}

type playerTickMsg time.Time

type downloadUpdateMsg struct {
	id       string
	status   models.DownloadStatus
	progress float64
	path     string
	err      string
}

type Model struct {
	cfg      config.Config
	str      uiStrings
	store    *storage.Store
	prov     *provider.Provider
	ctrl     *player.Controller
	cacheDir string

	width  int
	height int

	tab             Tab
	searchMode      bool
	showHelp        bool
	tracks          *trackMenu
	details         *detailPanel
	cachedVideo     string
	cachedDetails   models.VideoDetails
	playlist        models.Playlist
	pendingPlaylist *playlistRequest
	audioOnly       bool
	hideShorts      bool
	filterIdx       int

	input   textinput.Model
	spinner spinner.Model
	loading bool
	status  string

	// Tab data + cursors
	searchItems   []models.VideoItem
	searchSeq     int
	remaining     models.SearchPage
	loadingMore   bool
	feedItems     []models.VideoItem
	subscriptions []models.Subscription
	feedSeq       int
	loadingFeed   bool
	histEntries   []models.HistoryEntry
	bookmarks     []models.VideoItem
	queueItems    []models.VideoItem
	downloads     []models.DownloadTask
	ctx           context.Context
	cancel        context.CancelFunc
	dlWG          sync.WaitGroup
	dlMu          sync.Mutex
	dlUpdates     chan downloadUpdateMsg

	cursors [tabCount]int
	offsets [tabCount]int

	// Preview cache in memory
	previews       map[string]string
	previewPending string
	previewEpoch   int
	previewSeq     int

	playerState   models.PlayerState
	lastPlayerErr string
	usedKitty     bool
	initQuery     string
}

func NewModel(cfg config.Config, store *storage.Store, prov *provider.Provider, ctrl *player.Controller, opts Options) *Model {
	str := getStrings(config.ResolveLanguage(cfg.Language))

	ti := textinput.New()
	ti.Placeholder = str.searchHint
	ti.CharLimit = 2048
	ti.Width = 50
	if opts.InitialQuery != "" {
		ti.SetValue(opts.InitialQuery)
	}

	sp := spinner.New()
	sp.Spinner = spinner.Dot

	ctx, cancel := context.WithCancel(context.Background())
	m := &Model{
		ctx:        ctx,
		cancel:     cancel,
		cfg:        cfg,
		str:        str,
		store:      store,
		prov:       prov,
		ctrl:       ctrl,
		cacheDir:   filepath.Join(config.CacheDir(), "thumbs"),
		tab:        opts.InitialTab,
		audioOnly:  cfg.AudioOnly,
		hideShorts: cfg.HideShorts,
		input:      ti,
		spinner:    sp,
		previews:   make(map[string]string),
		dlUpdates:  make(chan downloadUpdateMsg, 32),
		initQuery:  opts.InitialQuery,
		status:     str.startupStatus,
	}

	m.reloadLocalTabs()
	m.reloadSubscriptions()
	return m
}

func (m *Model) Init() tea.Cmd {
	cmds := []tea.Cmd{
		m.spinner.Tick,
		tickPlayerCmd(),
		waitDownloadCmd(m.ctx, m.dlUpdates),
	}
	if m.initQuery != "" {
		m.loading = true
		m.status = m.str.searching + m.initQuery
		cmds = append(cmds, m.doSearchCmd(m.initQuery))
	} else if m.tab == TabFeed {
		m.status = m.str.loadingRSS
		cmds = append(cmds, m.doFetchFeedCmd())
	} else if m.tab == TabSearch {
		m.searchMode = true
		m.input.Focus()
		cmds = append(cmds, textinput.Blink)
	}
	return tea.Batch(cmds...)
}

func tickPlayerCmd() tea.Cmd {
	return tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg {
		return playerTickMsg(t)
	})
}

// Close stops the workers even if Bubble Tea has stopped consuming events.
// Serialize cancellation with worker registration, never close a producer channel.
func (m *Model) Close() {
	m.dlMu.Lock()
	m.cancel()
	m.dlMu.Unlock()
	m.dlWG.Wait()
}

func waitDownloadCmd(ctx context.Context, ch <-chan downloadUpdateMsg) tea.Cmd {
	return func() tea.Msg {
		select {
		case <-ctx.Done():
			return nil
		case msg := <-ch:
			return msg
		}
	}
}

// Searches and channel lists share the same results pane.
func (m *Model) resetPagination() {
	m.searchSeq++
	m.remaining = models.SearchPage{}
	m.loadingMore = false
}

func (m *Model) doSearchCmd(query string) tea.Cmd {
	if url := provider.PlaylistURL(query); url != "" {
		m.loading = false
		return m.openPlaylist(url, false)
	}
	m.resetPagination()
	return m.searchPageCmd(query, "")
}

func (m *Model) searchPageCmd(query, token string) tea.Cmd {
	seq := m.searchSeq
	filter := searchFilters[m.filterIdx]
	hideShorts := m.hideShorts
	prov := m.prov
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(m.ctx, 20*time.Second)
		defer cancel()
		if ctx.Err() != nil {
			return nil
		}
		page, backend, err := prov.SearchPage(ctx, query, filter, token, hideShorts)
		return searchDoneMsg{seq: seq, more: token != "", page: page, backend: backend, err: err}
	}
}

// A continuation starts after the entire InnerTube response, even when
// search_limit only lets us display part of it at a time.
func (m *Model) appendResults(backend string) {
	n := len(m.remaining.Items)
	if limit := m.cfg.SearchLimit; limit > 0 && n > limit {
		n = limit
	}
	m.searchItems = append(m.searchItems, m.remaining.Items[:n]...)
	m.remaining.Items = m.remaining.Items[n:]
	m.status = fmt.Sprintf(m.str.foundFmt, len(m.searchItems), backend, searchFilters[m.filterIdx])
}

func (m *Model) loadMoreCmd() tea.Cmd {
	return m.loadMore(false)
}

func (m *Model) loadMore(manual bool) tea.Cmd {
	if m.tab != TabSearch || m.loadingMore {
		return nil
	}
	if len(m.remaining.Items) > 0 {
		m.appendResults("rust-innertube")
		return nil
	}
	if m.remaining.Continuation == "" {
		if manual && len(m.searchItems) > 0 {
			m.status = m.str.noMoreResults
		}
		return nil
	}
	m.loadingMore = true
	m.status = m.str.loadingMore
	return m.searchPageCmd("", m.remaining.Continuation)
}

func (m *Model) atListEndCmd() tea.Cmd {
	if m.cursors[m.tab] == m.currentLen()-1 {
		return m.loadMoreCmd()
	}
	return nil
}

func (m *Model) doFetchFeedCmd() tea.Cmd {
	m.loadingFeed = true
	m.feedSeq++
	seq := m.feedSeq
	store := m.store
	proxy := m.cfg.Proxy
	return func() tea.Msg {
		if m.ctx.Err() != nil {
			return nil
		}
		subs, err := store.ListSubscriptions()
		if err != nil {
			return feedDoneMsg{seq: seq, err: err}
		}
		if len(subs) == 0 {
			return feedDoneMsg{seq: seq, items: nil}
		}
		ids := make([]string, 0, len(subs))
		for _, s := range subs {
			ids = append(ids, s.ChannelID)
		}
		items, err := core.FetchRSS(ids, proxy)
		return feedDoneMsg{seq: seq, items: items, err: err}
	}
}

func (m *Model) doFetchChannelCmd(channelID, channelName string) tea.Cmd {
	m.resetPagination()
	seq := m.searchSeq
	prov := m.prov
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(m.ctx, 20*time.Second)
		defer cancel()
		items, err := prov.FetchChannelVideos(ctx, channelID, 25)
		return channelDoneMsg{seq: seq, channel: channelName, items: items, err: err}
	}
}

func (m *Model) schedulePreviewCmd() tea.Cmd {
	if m.cfg.PreviewProtocol == "none" || m.cfg.PreviewProtocol == "off" {
		return nil
	}
	v, ok := m.selectedVideo()
	if !ok || v.ID == "" || v.Thumbnail == "" {
		return nil
	}
	if _, cached := m.previews[v.ID]; cached {
		return nil
	}
	m.previewSeq++
	seq := m.previewSeq
	return tea.Tick(110*time.Millisecond, func(time.Time) tea.Msg {
		return previewDebounceMsg{seq: seq}
	})
}

func (m *Model) maybeRenderPreviewCmd() tea.Cmd {
	if m.cfg.PreviewProtocol == "none" || m.cfg.PreviewProtocol == "off" {
		return nil
	}
	v, ok := m.selectedVideo()
	if !ok || v.ID == "" || v.Thumbnail == "" {
		return nil
	}
	if _, cached := m.previews[v.ID]; cached || m.previewPending == v.ID {
		return nil
	}
	if m.previewPending != "" {
		// Another preview is currently downloading; previewDoneMsg will catch up.
		return nil
	}

	pw := m.previewWidth()
	ph := m.previewHeight()
	if pw < 8 || ph < 4 {
		return nil
	}

	m.previewPending = v.ID
	epoch := m.previewEpoch
	url := v.Thumbnail
	vid := v.ID
	cacheDir := m.cacheDir
	proto := m.cfg.PreviewProtocol
	proxy := m.cfg.Proxy

	return func() tea.Msg {
		if m.ctx.Err() != nil {
			return nil
		}
		res, err := core.RenderPreview(url, vid, cacheDir, uint32(pw), uint32(ph), proto, proxy)
		if err != nil {
			return previewDoneMsg{epoch: epoch, videoID: vid}
		}
		return previewDoneMsg{epoch: epoch, videoID: vid, transmit: res.Transmit, art: res.Display}
	}
}

func (m *Model) previewWidth() int {
	if m.width < 80 {
		return 0
	}
	rightW := m.width - m.leftPaneWidth() - 6
	if rightW > 48 {
		return 48
	}
	if rightW < 16 {
		return 0
	}
	return rightW
}

func (m *Model) previewHeight() int {
	pw := m.previewWidth()
	// 16:9 aspect ratio for typical ~1:2 terminal cells.
	h := (pw * 9) / 32
	maxH := (m.height - 15)
	if maxH < 6 {
		maxH = 6
	}
	if h > maxH {
		h = maxH
	}
	if h > 16 {
		h = 16
	}
	if h < 5 {
		h = 5
	}
	return h
}

func (m *Model) leftPaneWidth() int {
	if m.width < 80 {
		return m.width - 2
	}
	return (m.width * 60) / 100
}

func (m *Model) invalidateFeed() {
	m.feedSeq++
	m.loadingFeed = false
	m.feedItems = nil
	m.cursors[TabFeed], m.offsets[TabFeed] = 0, 0
}

func (m *Model) reloadSubscriptions() {
	if m.store != nil && m.tab == TabSubscriptions {
		subs, err := m.store.ListSubscriptions()
		if err != nil {
			m.status = m.str.subErr + err.Error()
		} else {
			m.subscriptions = subs
		}
		m.clampCursor()
	}
}

func (m *Model) reloadLocalTabs() {
	if m.store != nil {
		if h, err := m.store.ListHistory(100); err == nil {
			m.histEntries = h
		}
		if b, err := m.store.ListBookmarks(); err == nil {
			m.bookmarks = b
		}
	}
	if m.ctrl != nil {
		m.queueItems = m.ctrl.Queue()
		m.playerState = m.ctrl.State()
	}
}

func (m *Model) currentLen() int {
	switch m.tab {
	case TabPlaylist:
		return len(m.playlist.Items)
	case TabSearch:
		return len(m.searchItems)
	case TabFeed:
		return len(m.feedItems)
	case TabHistory:
		return len(m.histEntries)
	case TabBookmarks:
		return len(m.bookmarks)
	case TabQueue:
		return len(m.queueItems)
	case TabSubscriptions:
		return len(m.subscriptions)
	case TabDownloads:
		return len(m.downloads)
	default:
		return 0
	}
}

func (m *Model) selectedVideo() (models.VideoItem, bool) {
	idx := m.cursors[m.tab]
	if idx < 0 || idx >= m.currentLen() {
		return models.VideoItem{}, false
	}
	switch m.tab {
	case TabPlaylist:
		return m.playlist.Items[idx], true
	case TabSearch:
		return m.searchItems[idx], true
	case TabFeed:
		return m.feedItems[idx], true
	case TabHistory:
		return m.histEntries[idx].Video, true
	case TabBookmarks:
		return m.bookmarks[idx], true
	case TabQueue:
		return m.queueItems[idx], true
	case TabDownloads:
		return m.downloads[idx].Video, true
	default:
		return models.VideoItem{}, false
	}
}

func (m *Model) clampCursor() {
	n := m.currentLen()
	if n == 0 {
		m.cursors[m.tab] = 0
		m.offsets[m.tab] = 0
		return
	}
	if m.cursors[m.tab] >= n {
		m.cursors[m.tab] = n - 1
	}
	if m.cursors[m.tab] < 0 {
		m.cursors[m.tab] = 0
	}
	vis := m.visibleRows()
	if vis < 1 {
		vis = 1
	}
	if m.cursors[m.tab] < m.offsets[m.tab] {
		m.offsets[m.tab] = m.cursors[m.tab]
	}
	if m.cursors[m.tab] >= m.offsets[m.tab]+vis {
		m.offsets[m.tab] = m.cursors[m.tab] - vis + 1
	}
}

func (m *Model) visibleRows() int {
	h := m.height - 10
	if h < 4 {
		return 4
	}
	return h
}

func (m *Model) startDownload(v models.VideoItem) {
	m.dlMu.Lock()
	defer m.dlMu.Unlock()
	ctx := m.ctx
	if ctx.Err() != nil {
		return
	}
	id := fmt.Sprintf("%s-%d", v.ID, time.Now().UnixNano())
	task := models.DownloadTask{
		ID:        id,
		Video:     v,
		AudioOnly: m.audioOnly,
		Status:    models.DownloadRunning,
	}
	m.downloads = append([]models.DownloadTask{task}, m.downloads...)
	m.status = m.str.dlStarted + truncate(v.Title, 42)

	prov := m.prov
	audio := m.audioOnly
	ch := m.dlUpdates
	m.dlWG.Go(func() {
		path, err := prov.Download(ctx, v, audio, func(pct float64) {
			select {
			case ch <- downloadUpdateMsg{id: id, status: models.DownloadRunning, progress: pct}:
			default:
			}
		})
		result := downloadUpdateMsg{id: id, status: models.DownloadDone, progress: 100, path: path}
		if err != nil {
			result = downloadUpdateMsg{id: id, status: models.DownloadFailed, err: err.Error()}
		}
		select {
		case ch <- result:
		case <-ctx.Done():
		}
	})
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width != m.width || msg.Height != m.height {
			m.previewEpoch++
			// The old request still owns the single preview slot until it returns.
			clear(m.previews)
		}
		m.width = msg.Width
		m.height = msg.Height
		if m.width > 20 {
			w := m.width - 18
			if w > 70 {
				w = 70
			}
			m.input.Width = w
		}
		m.clampCursor()
		return m, m.maybeRenderPreviewCmd()

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case playerTickMsg:
		m.reloadLocalTabs()
		if m.playerState.LastError != "" && m.playerState.LastError != m.lastPlayerErr {
			m.lastPlayerErr = m.playerState.LastError
			m.status = m.str.playerErr + m.playerState.LastError
		}
		return m, tickPlayerCmd()

	case detailsMsg:
		if m.details == msg.panel {
			msg.panel.cancel = nil
			msg.panel.data = msg.data
			msg.panel.err = msg.err
			if msg.err == nil {
				m.cachedVideo = msg.panel.video.ID
				m.cachedDetails = msg.data
			}
		}
		return m, nil

	case playlistMsg:
		if msg.request != m.pendingPlaylist {
			return m, nil
		}
		m.pendingPlaylist = nil
		if msg.err != nil {
			m.status = m.str.playlistErr + msg.err.Error()
			return m, nil
		}
		m.playlist = msg.list
		m.cursors[TabPlaylist], m.offsets[TabPlaylist] = 0, 0
		if msg.request.seq == m.searchSeq && m.tab == msg.request.tab && m.details == nil && !m.searchMode && !msg.request.enqueue {
			m.tab = TabPlaylist
		}
		m.status = fmt.Sprintf("%s (%d) · %s", msg.list.Title, len(msg.list.Items), m.str.queueAll)
		if msg.request.enqueue {
			m.enqueuePlaylist()
		}
		return m, m.maybeRenderPreviewCmd()

	case searchDoneMsg:
		if msg.seq != m.searchSeq {
			return m, nil
		}
		if msg.more {
			m.loadingMore = false
		} else {
			m.loading = false
		}
		if msg.err != nil {
			m.status = m.str.searchErr + msg.err.Error()
			return m, nil
		}
		if msg.more {
			if msg.page.Continuation == m.remaining.Continuation {
				msg.page.Continuation = ""
			}
			seen := make(map[string]bool, len(m.searchItems))
			for _, item := range m.searchItems {
				seen[item.ID] = true
			}
			unique := msg.page.Items[:0]
			for _, item := range msg.page.Items {
				if !seen[item.ID] {
					unique = append(unique, item)
					seen[item.ID] = true
				}
			}
			msg.page.Items = unique
		} else {
			m.searchItems = nil
			m.cursors[TabSearch] = 0
			m.offsets[TabSearch] = 0
			m.tab = TabSearch
		}
		m.remaining = msg.page
		m.appendResults(msg.backend)
		return m, m.maybeRenderPreviewCmd()

	case feedDoneMsg:
		if msg.seq != m.feedSeq {
			return m, nil
		}
		m.loadingFeed = false
		if msg.err != nil {
			m.status = m.str.rssErr + msg.err.Error()
			return m, nil
		}
		m.feedItems = msg.items
		m.cursors[TabFeed] = 0
		m.offsets[TabFeed] = 0
		if len(msg.items) == 0 {
			m.status = m.str.noSubs
		} else {
			m.status = fmt.Sprintf(m.str.feedUpdatedFmt, len(msg.items))
		}
		return m, m.maybeRenderPreviewCmd()

	case channelDoneMsg:
		if msg.seq != m.searchSeq {
			return m, nil
		}
		m.loading = false
		if msg.err != nil {
			m.status = m.str.chanErr + msg.err.Error()
			return m, nil
		}
		m.searchItems = msg.items
		m.tab = TabSearch
		m.cursors[TabSearch] = 0
		m.offsets[TabSearch] = 0
		m.status = fmt.Sprintf(m.str.chanLoadedFmt, msg.channel, len(msg.items))
		return m, m.maybeRenderPreviewCmd()

	case previewDebounceMsg:
		if msg.seq != m.previewSeq {
			return m, nil
		}
		return m, m.maybeRenderPreviewCmd()

	case previewDoneMsg:
		if m.previewPending != msg.videoID {
			return m, nil
		}
		m.previewPending = ""
		if msg.epoch != m.previewEpoch {
			return m, m.maybeRenderPreviewCmd()
		}
		if msg.transmit != "" {
			_, _ = os.Stdout.WriteString(msg.transmit)
			m.usedKitty = true
		}
		// Cache failures too: catch-up must not retry the same broken URL forever.
		if len(m.previews) >= 128 {
			clear(m.previews)
		}
		m.previews[msg.videoID] = msg.art
		// If user scrolled to another video while this preview was loading, catch up immediately.
		return m, m.maybeRenderPreviewCmd()

	case downloadUpdateMsg:
		for i := range m.downloads {
			if m.downloads[i].ID == msg.id {
				m.downloads[i].Status = msg.status
				m.downloads[i].Progress = msg.progress
				if msg.path != "" {
					m.downloads[i].FilePath = msg.path
				}
				if msg.err != "" {
					m.downloads[i].Err = msg.err
				}
				if msg.status == models.DownloadDone {
					m.status = m.str.dlDone + filepath.Base(msg.path)
				} else if msg.status == models.DownloadFailed {
					m.status = m.str.dlErr + msg.err
				}
				break
			}
		}
		return m, waitDownloadCmd(m.ctx, m.dlUpdates)

	case tea.KeyMsg:
		if m.details != nil {
			return m.handleDetailKey(msg)
		}
		if m.tracks != nil {
			return m.handleTrackKey(msg)
		}
		if m.searchMode {
			return m.handleSearchKey(msg)
		}
		return m.handleNavKey(msg)
	}

	return m, nil
}

func (m *Model) handleSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.searchMode = false
		m.input.Blur()
		return m, nil
	case "enter":
		q := strings.TrimSpace(m.input.Value())
		m.searchMode = false
		m.input.Blur()
		if q == "" {
			return m, nil
		}
		m.loading = true
		m.tab = TabSearch
		m.status = m.str.searching + q
		return m, m.doSearchCmd(q)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) handleNavKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.showHelp && msg.String() != "?" && msg.String() != "esc" && msg.String() != "q" && msg.String() != "ctrl+c" {
		m.showHelp = false
		return m, nil
	}

	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "?":
		m.showHelp = !m.showHelp
		return m, nil
	case "esc":
		if !m.showHelp && m.pendingPlaylist != nil {
			m.pendingPlaylist.cancel()
			m.pendingPlaylist = nil
			m.status = ""
		}
		m.showHelp = false
		return m, nil
	case "/":
		m.searchMode = true
		m.input.Focus()
		return m, textinput.Blink

	// Tabs
	case "tab":
		return m.switchTab((m.tab + 1) % tabCount)
	case "shift+tab":
		return m.switchTab((m.tab + tabCount - 1) % tabCount)
	case "1":
		return m.switchTab(TabSearch)
	case "2":
		return m.switchTab(TabFeed)
	case "3":
		return m.switchTab(TabHistory)
	case "4":
		return m.switchTab(TabBookmarks)
	case "5":
		return m.switchTab(TabQueue)
	case "6":
		return m.switchTab(TabDownloads)
	case "7":
		return m.switchTab(TabSubscriptions)
	case "8":
		return m.switchTab(TabPlaylist)

	// List movement
	case "L":
		return m, m.loadMore(true)
	case "j", "down":
		if m.cursors[m.tab] < m.currentLen()-1 {
			m.cursors[m.tab]++
			m.clampCursor()
			return m, tea.Batch(m.schedulePreviewCmd(), m.atListEndCmd())
		}
		return m, m.atListEndCmd()
	case "k", "up":
		if m.cursors[m.tab] > 0 {
			m.cursors[m.tab]--
			m.clampCursor()
			return m, m.schedulePreviewCmd()
		}
	case "g":
		m.cursors[m.tab] = 0
		m.clampCursor()
		return m, m.schedulePreviewCmd()
	case "G":
		if n := m.currentLen(); n > 0 {
			m.cursors[m.tab] = n - 1
			m.clampCursor()
			return m, tea.Batch(m.schedulePreviewCmd(), m.atListEndCmd())
		}

	// Actions on selected video
	case "i", "C":
		return m, m.openDetails(msg.String() == "C")
	case "A":
		if m.tab == TabPlaylist {
			if m.pendingPlaylist != nil {
				m.pendingPlaylist.enqueue = true
			} else {
				m.enqueuePlaylist()
			}
		} else if v, ok := m.selectedVideo(); ok && v.IsPlaylist {
			return m, m.openPlaylist(v.URL, true)
		}
	case "enter":
		if m.tab == TabSubscriptions && m.currentLen() > 0 {
			sub := m.subscriptions[m.cursors[m.tab]]
			m.loading = true
			m.status = m.str.loadingChan + sub.ChannelName
			return m, m.doFetchChannelCmd(sub.ChannelID, sub.ChannelName)
		}
		v, ok := m.selectedVideo()
		if !ok {
			return m, nil
		}
		if v.IsPlaylist {
			return m, m.openPlaylist(v.URL, false)
		}
		if err := m.ctrl.Play(v, m.audioOnly, true); err != nil {
			m.status = m.str.mpvErr + err.Error()
		} else {
			mode := qualityLabel(m.cfg.Quality)
			if m.audioOnly {
				mode = "AUDIO"
			}
			m.status = fmt.Sprintf("▶ [%s] %s", mode, truncate(v.Title, 48))
			m.reloadLocalTabs()
		}
	case "a":
		v, ok := m.selectedVideo()
		if !ok {
			return m, nil
		}
		if v.IsPlaylist {
			return m, m.openPlaylist(v.URL, true)
		}
		if err := m.ctrl.Enqueue(v, m.audioOnly); err != nil {
			m.status = m.str.queueErr + err.Error()
		} else {
			m.reloadLocalTabs()
			m.status = m.str.queued + truncate(v.Title, 45)
		}
	case "x":
		if m.tab == TabSubscriptions && m.currentLen() > 0 {
			sub := m.subscriptions[m.cursors[m.tab]]
			if err := m.store.RemoveSubscription(sub.ChannelID); err != nil {
				m.status = m.str.subErr + err.Error()
				return m, nil
			}
			m.invalidateFeed()
			m.status = m.str.subRemoved + sub.ChannelName
			m.reloadSubscriptions()
		}
		if m.tab == TabQueue && m.currentLen() > 0 {
			m.ctrl.RemoveFromQueue(m.cursors[TabQueue])
			m.reloadLocalTabs()
			m.clampCursor()
			m.status = m.str.queueRemoved
		}
	case "b":
		v, ok := m.selectedVideo()
		if !ok {
			return m, nil
		}
		if v.IsPlaylist {
			m.status = m.str.playlistHint
			return m, nil
		}
		added, err := m.store.ToggleBookmark(v)
		if err != nil {
			m.status = m.str.bookmarkErr + err.Error()
		} else if added {
			m.status = m.str.bookmarkAdded + truncate(v.Title, 42)
		} else {
			m.status = m.str.bookmarkRemoved + truncate(v.Title, 42)
		}
		m.reloadLocalTabs()
		m.clampCursor()
	case "S":
		v, ok := m.selectedVideo()
		if !ok || v.ChannelID == "" {
			m.status = m.str.noChannelID
			return m, nil
		}
		subbed, err := m.store.ToggleSubscription(v.ChannelID, v.Channel)
		if err == nil && m.tab != TabFeed {
			m.invalidateFeed()
		}
		if err != nil {
			m.status = m.str.subErr + err.Error()
		} else if subbed {
			m.status = m.str.subAdded + v.Channel
		} else {
			m.status = m.str.subRemoved + v.Channel
		}
	case "c":
		v, ok := m.selectedVideo()
		if !ok || v.ChannelID == "" {
			m.status = m.str.noChannelID
			return m, nil
		}
		m.loading = true
		m.status = m.str.loadingChan + v.Channel
		return m, m.doFetchChannelCmd(v.ChannelID, v.Channel)
	case "d":
		v, ok := m.selectedVideo()
		if !ok {
			return m, nil
		}
		if v.IsPlaylist {
			m.status = m.str.playlistHint
			return m, nil
		}
		m.startDownload(v)

	// Modes & Filters
	case "m":
		m.audioOnly = !m.audioOnly
		if m.audioOnly {
			m.status = m.str.modeAudio
		} else {
			m.status = fmt.Sprintf(m.str.modeVideoFmt, qualityLabel(m.cfg.Quality))
		}
	case "f":
		m.filterIdx = (m.filterIdx + 1) % len(searchFilters)
		m.status = m.str.filterSet + searchFilters[m.filterIdx]
		if q := strings.TrimSpace(m.input.Value()); q != "" && m.tab == TabSearch {
			m.loading = true
			return m, m.doSearchCmd(q)
		}
	case "H":
		m.hideShorts = !m.hideShorts
		if m.hideShorts {
			m.status = m.str.shortsHidden
		} else {
			m.status = m.str.shortsShown
		}
	case "r":
		if m.tab == TabFeed && m.loadingFeed {
			return m, nil
		}
		if m.tab == TabFeed {
			m.status = m.str.refreshingRSS
			return m, m.doFetchFeedCmd()
		}
		m.status = m.str.refreshed
		m.reloadLocalTabs()
		m.reloadSubscriptions()

		// Player controls
	case "Q":
		quality := nextQuality(m.cfg.Quality)
		if err := m.ctrl.SetQuality(quality); err != nil {
			m.status = m.playerError(err)
		} else {
			m.cfg.Quality = quality
			if m.prov != nil {
				m.prov.SetQuality(quality)
			}
			m.status = m.str.quality + " " + qualityLabel(quality)
		}
	case "T":
		list, err := m.ctrl.Tracks()
		if err != nil {
			m.status = m.playerError(err)
		} else {
			m.tracks = newTrackMenu(list)
		}
	case " ":
		_ = m.ctrl.TogglePause()
		m.playerState = m.ctrl.State()
	case "[":
		_ = m.ctrl.Seek(-10)
	case "]":
		_ = m.ctrl.Seek(10)
	case "-":
		_ = m.ctrl.AdjustVolume(-5)
	case "+", "=":
		_ = m.ctrl.AdjustVolume(5)
	case "n":
		if err := m.ctrl.Next(); err != nil {
			m.status = m.str.nextErr + err.Error()
		} else {
			m.reloadLocalTabs()
		}
	case "s":
		m.ctrl.Stop()
		m.playerState = m.ctrl.State()
		m.status = m.str.stopped
	}

	return m, nil
}

func (m *Model) UsedKitty() bool {
	return m.usedKitty
}

func (m *Model) switchTab(t Tab) (tea.Model, tea.Cmd) {
	m.tab = t
	m.reloadSubscriptions()
	m.reloadLocalTabs()
	m.clampCursor()
	if t == TabFeed && len(m.feedItems) == 0 && !m.loadingFeed {
		m.status = m.str.loadingRSS
		return m, m.doFetchFeedCmd()
	}
	return m, m.maybeRenderPreviewCmd()
}
