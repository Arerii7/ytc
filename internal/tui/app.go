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
	Settings      *config.Settings
	Theme, Layout string
	InitialQuery  string
	InitialTab    Tab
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
	origin  Tab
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
	nav                                   navigation
	chosen                                selection
	dlSlots                               chan struct{}
	ui                                    config.Settings
	styles                                themeStyles
	cliTheme, cliLayout                   string
	commands                              *commandMenu
	actions                               *actionsMenu
	qualityMenu                           *qualityMenu
	helpOffset                            int
	helpSearch                            bool
	helpQuery                             string
	statusUntil                           time.Time
	subscribed, marked                    map[string]bool
	spinnerRunning, initialized, searched bool
	cfg                                   config.Config
	str                                   uiStrings
	store                                 *storage.Store
	prov                                  *provider.Provider
	ctrl                                  *player.Controller
	cacheDir                              string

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
	searchItems    []models.VideoItem
	searchSeq      int
	remaining      models.SearchPage
	loadingMore    bool
	feedItems      []models.VideoItem
	subscriptions  []models.Subscription
	feedSeq        int
	loadingFeed    bool
	libraryVersion storage.LibraryVersion
	histEntries    []models.HistoryEntry
	bookmarks      []models.VideoItem
	queueItems     []models.VideoItem
	downloads      []models.DownloadTask
	ctx            context.Context
	cancel         context.CancelFunc
	dlWG           sync.WaitGroup
	dlMu           sync.Mutex
	dlUpdates      chan downloadUpdateMsg

	rowCache []cachedRow
	cursors  [tabCount]int
	offsets  [tabCount]int

	// Preview cache in memory
	previews       map[string]string
	previewOrder   []string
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
	ti.Prompt = ""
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
		dlSlots:    make(chan struct{}, 2),
		dlUpdates:  make(chan downloadUpdateMsg, 32),
		initQuery:  opts.InitialQuery,
		status:     str.startupStatus,
	}

	m.cliTheme, m.cliLayout = opts.Theme, opts.Layout
	if opts.Settings != nil {
		m.ui = *opts.Settings
	} else {
		m.ui = config.Builtin()
		if cfg.UI != nil || cfg.Path != "" {
			if u, err := cfg.Resolve(opts.Theme, opts.Layout); err == nil {
				m.ui = u
			}
		}
	}
	m.styles = m.themeStyles(m.ui.Colors)
	m.reloadLocalTabs()
	m.reloadSubscriptions()
	return m
}

func (m *Model) Init() tea.Cmd {
	m.spinnerRunning = true
	m.initialized = true
	cmds := []tea.Cmd{
		m.spinner.Tick,
		tickPlayerCmd(),
		waitDownloadCmd(m.ctx, m.dlUpdates),
	}
	if m.initQuery != "" {
		m.tab = TabSearch
		m.loading = true
		m.notify(m.str.searching + m.initQuery)
		m.recordSearch(m.initQuery)
		cmds = append(cmds, m.doSearchCmd(m.initQuery))
	} else if m.tab == TabFeed {
		m.notify(m.str.loadingRSS)
		cmds = append(cmds, m.doFetchFeedCmd())
	} else if m.tab == TabSearch {
		m.beginSearch()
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
		// Preserve the results and continuation when returning from the playlist.
		// In-flight pages and channel results must not take over this request.
		m.searchSeq++
		m.loadingMore = false
		m.loading = false
		cmd := m.openPlaylist(url, false)
		m.pendingPlaylist.fromSearch = true
		return cmd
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
	m.notify(fmt.Sprintf(m.str.foundFmt, len(m.searchItems), backend, m.str.filters[m.filterIdx]))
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
			m.notify(m.str.noMoreResults)
		}
		return nil
	}
	m.loadingMore = true
	m.notify(m.str.loadingMore)
	return m.searchPageCmd("", m.remaining.Continuation)
}

func (m *Model) atListEndCmd() tea.Cmd {
	if m.cursors[m.tab] == m.currentLen()-1 {
		return m.loadMore(false)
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
	m.remember(m.location())
	m.resetPagination()
	origin := m.tab
	seq := m.searchSeq
	prov := m.prov
	hideShorts := m.hideShorts
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(m.ctx, 20*time.Second)
		defer cancel()
		items, err := prov.FetchChannelVideos(ctx, channelID, 25, hideShorts)
		return channelDoneMsg{origin: origin, seq: seq, channel: channelName, items: items, err: err}
	}
}

func (m *Model) schedulePreviewCmd() tea.Cmd {
	if m.previewWidth() == 0 {
		return nil
	}
	v, ok := m.selectedVideo()
	if !ok || v.ID == "" || v.Thumbnail == "" {
		return nil
	}
	if _, cached := m.cachedPreview(v.ID); cached {
		return nil
	}
	m.previewSeq++
	seq := m.previewSeq
	return tea.Tick(time.Duration(m.ui.Preview.DebounceMS)*time.Millisecond, func(time.Time) tea.Msg {
		return previewDebounceMsg{seq: seq}
	})
}

func (m *Model) maybeRenderPreviewCmd() tea.Cmd {
	// An in-flight request owns the slot until previewDoneMsg catches up.
	if m.previewPending != "" {
		return nil
	}
	p := m.geometry().preview
	if p.w == 0 {
		return nil
	}
	v, ok := m.selectedVideo()
	if !ok || v.ID == "" || v.Thumbnail == "" {
		return nil
	}
	if _, cached := m.cachedPreview(v.ID); cached {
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
		res, err := core.RenderPreview(url, vid, cacheDir, uint32(p.w), uint32(p.h), proto, proxy)
		if err != nil {
			return previewDoneMsg{epoch: epoch, videoID: vid}
		}
		return previewDoneMsg{epoch: epoch, videoID: vid, transmit: res.Transmit, art: res.Display}
	}
}

func (m *Model) invalidateFeed() {
	m.feedSeq++
	m.loadingFeed = false
	m.feedItems = nil
	m.cursors[TabFeed], m.offsets[TabFeed] = 0, 0
}

func (m *Model) reloadSubscriptions() {
	if m.store != nil {
		subs, err := m.store.ListSubscriptions()
		if err != nil {
			m.notify(m.str.subErr + err.Error())
		} else {
			m.subscriptions = subs
			m.subscribed = map[string]bool{}
			for _, sub := range subs {
				m.subscribed[sub.ChannelID] = true
			}
		}
		m.clampCursor()
	}
}

func (m *Model) reloadLocalTabs() {
	if m.ctrl != nil {
		m.playerState, m.queueItems = m.ctrl.Snapshot(m.queueItems)
	}
	if m.store == nil {
		return
	}

	// Sample before reading. A concurrent write will then be seen next tick.
	version, err := m.store.LibraryVersion()
	all := err != nil || m.libraryVersion.External == 0 || version.External != m.libraryVersion.External
	if all || version.History != m.libraryVersion.History {
		if h, readErr := m.store.ListHistory(100); readErr == nil {
			m.histEntries = h
		} else {
			err = readErr
		}
	}
	if all || version.Bookmarks != m.libraryVersion.Bookmarks {
		b, readErr := m.store.ListBookmarks()
		if readErr != nil {
			return
		}
		m.bookmarks = b
		m.marked = make(map[string]bool, len(b))
		for _, v := range b {
			m.marked[v.ID] = true
		}
	}
	if err == nil {
		m.libraryVersion = version
	}
}

func (m *Model) currentLen() int {
	return m.count(m.tab)
}

func (m *Model) selectedVideo() (models.VideoItem, bool) {
	idx := m.cursors[m.tab]
	if idx < 0 || idx >= m.currentLen() {
		return models.VideoItem{}, false
	}
	return m.item(idx), m.tab != TabSubscriptions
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
	m.offsets[m.tab] = min(m.offsets[m.tab], max(0, n-vis))
	if m.cursors[m.tab] < m.offsets[m.tab] {
		m.offsets[m.tab] = m.cursors[m.tab]
	}
	if m.cursors[m.tab] >= m.offsets[m.tab]+vis {
		m.offsets[m.tab] = m.cursors[m.tab] - vis + 1
	}
}

func (m *Model) startDownload(v models.VideoItem) {
	m.startDownloads([]models.VideoItem{v})
}

func (m *Model) startDownloads(items []models.VideoItem) {
	m.dlMu.Lock()
	defer m.dlMu.Unlock()
	ctx := m.ctx
	if ctx.Err() != nil || len(items) == 0 {
		return
	}
	jobs := make(chan models.DownloadTask, len(items))
	rows := make([]models.DownloadTask, 0, len(items)+len(m.downloads))
	stamp := time.Now().UnixNano()
	for i, v := range items {
		task := models.DownloadTask{
			ID:    fmt.Sprintf("%s-%d-%d", v.ID, stamp, i),
			Video: v, AudioOnly: m.audioOnly, Status: models.DownloadPending,
		}
		rows = append(rows, task)
		jobs <- task
	}
	close(jobs)
	m.downloads = append(rows, m.downloads...)
	if len(items) == 1 {
		m.notify(m.str.dlStarted + truncate(items[0].Title, 42))
	}

	prov, ch := m.prov, m.dlUpdates
	for range min(len(items), cap(m.dlSlots)) {
		m.dlWG.Go(func() {
			select {
			case m.dlSlots <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-m.dlSlots }()
			for job := range jobs {
				if ctx.Err() != nil {
					return
				}
				id, v, audio := job.ID, job.Video, job.AudioOnly
				select {
				case ch <- downloadUpdateMsg{id: id, status: models.DownloadRunning}:
				default:
				}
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
			}
		})
	}
}

// Each notification starts a new display interval, even for identical text.
func (m *Model) notify(text string) {
	m.status = text
	m.statusUntil = time.Now().Add(time.Duration(m.ui.Status.Duration) * time.Millisecond)
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	model, cmd := m.update(msg)
	if m.initialized && m.busy() && m.ui.Animations && !m.spinnerRunning {
		m.spinnerRunning = true
		cmd = tea.Batch(cmd, m.spinner.Tick)
	}
	return model, cmd
}

func (m *Model) canOpenResults(origin Tab) bool {
	return m.tab == origin && !m.searchMode && m.details == nil && m.commands == nil && m.actions == nil && m.qualityMenu == nil && m.tracks == nil && !m.showHelp
}

func (m *Model) busy() bool {
	return m.loading || m.loadingMore || m.loadingFeed || m.pendingPlaylist != nil || m.details != nil && m.details.cancel != nil
}

func (m *Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width != m.width || msg.Height != m.height {
			m.previewEpoch++
			// The old request still owns the single preview slot until it returns.
			m.clearPreviews()
		}
		m.width = msg.Width
		m.height = msg.Height
		m.input.Width = max(1, m.width-10-width(m.key("/")))
		m.clampDetails()
		m.clampCursor()
		return m, m.maybeRenderPreviewCmd()

	case spinner.TickMsg:
		if !m.busy() || !m.ui.Animations {
			m.spinnerRunning = false
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case playerTickMsg:
		old, _ := m.selectedVideo()
		m.reloadLocalTabs()
		if m.details == nil {
			m.clampCursor()
		}
		if m.playerState.LastError == "" {
			m.lastPlayerErr = ""
		}
		if m.playerState.LastError != "" && m.playerState.LastError != m.lastPlayerErr {
			m.lastPlayerErr = m.playerState.LastError
			m.notify(m.str.playerErr + m.playerState.LastError)
		}
		if v, ok := m.selectedVideo(); ok && v.ID != old.ID {
			return m, tea.Batch(tickPlayerCmd(), m.schedulePreviewCmd())
		}
		return m, tickPlayerCmd()

	case detailsMsg:
		if m.details == msg.panel {
			msg.panel.cancel = nil
			msg.panel.data = msg.data
			m.clampDetails()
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
			m.notify(m.str.playlistErr + msg.err.Error())
			return m, nil
		}
		open := msg.request.seq == m.searchSeq && m.canOpenResults(msg.request.tab) && !msg.request.enqueue
		if open && !msg.request.fromSearch {
			m.remember(m.location())
		}
		if m.tab == TabPlaylist {
			m.clearSelection()
		}
		m.playlist = msg.list
		m.cursors[TabPlaylist], m.offsets[TabPlaylist] = 0, 0
		if open {
			m.tab = TabPlaylist
		}
		m.notify(fmt.Sprintf("%s (%d) · %s", msg.list.Title, len(msg.list.Items), m.key("A")+" "+m.str.actions["A"]))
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
			m.notify(m.str.searchErr + msg.err.Error())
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
			m.searched = true
			if m.tab == TabSearch {
				m.clearSelection()
			}
			m.searchItems = nil
			m.cursors[TabSearch] = 0
			m.offsets[TabSearch] = 0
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
			m.notify(m.str.rssErr + msg.err.Error())
			return m, nil
		}
		if m.tab == TabFeed {
			m.clearSelection()
		}
		m.feedItems = msg.items
		m.cursors[TabFeed] = 0
		m.offsets[TabFeed] = 0
		if len(msg.items) == 0 {
			m.notify(strings.Replace(m.str.noSubs, " S ", " "+m.key("S")+" ", 1))
			if len(m.subscriptions) > 0 {
				m.notify(m.str.noFeed)
			}
		} else {
			m.notify(fmt.Sprintf(m.str.feedUpdatedFmt, len(msg.items)))
		}
		return m, m.maybeRenderPreviewCmd()

	case channelDoneMsg:
		if msg.seq != m.searchSeq {
			return m, nil
		}
		m.loading = false
		if msg.err != nil {
			m.notify(m.str.chanErr + msg.err.Error())
			return m, nil
		}
		m.searched = true
		if m.tab == TabSearch || m.canOpenResults(msg.origin) {
			m.clearSelection()
		}
		m.searchItems = msg.items
		if m.canOpenResults(msg.origin) {
			m.tab = TabSearch
		}
		m.cursors[TabSearch] = 0
		m.offsets[TabSearch] = 0
		m.notify(fmt.Sprintf(m.str.chanLoadedFmt, msg.channel, len(msg.items)))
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
		m.cachePreview(msg.videoID, msg.art)
		// If user scrolled to another video while this preview was loading, catch up immediately.
		return m, m.maybeRenderPreviewCmd()

	case clipboardMsg:
		if msg.fallback != "" {
			if _, err := os.Stdout.WriteString(msg.fallback); err != nil {
				m.notify(err.Error())
			} else {
				m.notify(m.str.clipboardSent)
			}
		} else {
			m.notify(m.str.copied)
		}
		return m, nil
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
					m.notify(m.str.dlDone + filepath.Base(msg.path))
				} else if msg.status == models.DownloadFailed {
					m.notify(m.str.dlErr + msg.err)
				}
				break
			}
		}
		return m, waitDownloadCmd(m.ctx, m.dlUpdates)

	case tea.MouseMsg:
		return m.mouse(msg)
	case tea.KeyMsg:
		if m.commands != nil {
			return m.commandKey(msg)
		}
		if m.actions != nil {
			return m.actionsKey(msg)
		}
		if m.qualityMenu != nil {
			return m.qualityKey(msg)
		}
		if m.showHelp {
			return m.helpKey(msg)
		}
		if m.details != nil {
			return m.handleDetailKey(msg)
		}
		if m.tracks != nil {
			return m.handleTrackKey(msg)
		}
		if m.searchMode {
			return m.handleSearchKey(msg)
		}
		return m.navigate(m.action(msg.String()))
	}

	return m, nil
}

func (m *Model) handleSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "down":
		m.recallSearch(msg.String() == "up")
		return m, nil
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
		prev := m.location()
		prev.query = m.nav.beforeEdit
		if prev.tab != TabSearch || m.searched || len(m.searchItems) > 0 {
			m.remember(prev)
		}
		m.tab = TabSearch
		m.notify(m.str.searching + q)
		m.recordSearch(q)
		return m, m.doSearchCmd(q)
	}
	before := m.input.Value()
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != before {
		m.nav.queryIndex = 0
	}
	return m, cmd
}

func (m *Model) navigate(key string) (tea.Model, tea.Cmd) {
	if len(m.chosen.items) > 0 && (key == "a" || key == "b" || key == "d") {
		m.batchAction(key)
		return m, nil
	}
	switch key {
	case "alt+left", "alt+right":
		return m, m.travel(key == "alt+right")
	case "v", "V":
		m.toggleSelection(key == "V")
	case "y", "Y":
		return m, m.copyLink(key == "Y")
	case "<", ">", "backspace":
		if m.ctrl == nil {
			return m, nil
		}
		step := map[string]int{"<": -1, ">": 1}[key]
		speed, err := m.ctrl.AdjustSpeed(step)
		if err != nil {
			m.notify(m.playerError(err))
		} else {
			m.playerState = m.ctrl.State()
			m.notify(fmt.Sprintf("%g×", speed))
		}
	case "w":
		m.openActions()
		return m, nil
	case ":":
		return m.openCommands()
	case "p":
		return m.toggle("preview")
	case "\\":
		return m.toggle("sidebar")
	case "ctrl+c", "q":
		return m, tea.Quit
	case "?":
		m.showHelp = !m.showHelp
		if !m.showHelp {
			m.helpOffset = 0
			m.helpSearch = false
			m.helpQuery = ""
		}
		return m, nil
	case "esc":
		if len(m.chosen.items) > 0 {
			m.clearSelection()
			m.notify("")
			return m, nil
		}
		if !m.showHelp && m.pendingPlaylist != nil {
			m.pendingPlaylist.cancel()
			m.pendingPlaylist = nil
			m.notify("")
		}
		m.showHelp = false
		m.helpOffset = 0
		m.helpSearch = false
		m.helpQuery = ""
		return m, nil
	case "/":
		m.beginSearch()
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
		return m, m.openDetails(key == "C")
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
			m.notify(m.str.loadingChan + sub.ChannelName)
			return m, m.doFetchChannelCmd(sub.ChannelID, sub.ChannelName)
		}
		v, ok := m.selectedVideo()
		if !ok {
			return m, nil
		}
		if v.IsPlaylist {
			return m, m.openPlaylist(v.URL, false)
		}
		var err error
		if m.tab == TabQueue {
			err = m.ctrl.PlayQueued(m.cursors[TabQueue], m.queueItems, m.audioOnly)
			m.reloadLocalTabs()
			m.clampCursor()
		} else {
			err = m.ctrl.Play(v, m.audioOnly, true)
		}
		if err == player.ErrQueueChanged {
			m.notify(m.str.queueChanged)
		} else if err != nil {
			m.notify(m.str.mpvErr + err.Error())
		} else {
			mode := qualityLabel(m.cfg.Quality)
			if m.audioOnly {
				mode = m.str.audio
			}
			m.notify(fmt.Sprintf("▶ [%s] %s", mode, truncate(v.Title, 48)))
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
			m.notify(m.str.queueErr + err.Error())
		} else {
			m.reloadLocalTabs()
			m.notify(m.str.queued + truncate(v.Title, 45))
		}
	case "J", "K":
		if m.tab == TabQueue && m.currentLen() > 1 && m.ctrl != nil {
			delta := 1
			if key == "K" {
				delta = -1
			}
			prev := m.cursors[TabQueue]
			next, err := m.ctrl.MoveInQueueIfUnchanged(prev, delta, m.queueItems)
			m.reloadLocalTabs()
			if err == player.ErrQueueChanged {
				m.clampCursor()
				m.notify(m.str.queueChanged)
				return m, nil
			}
			m.cursors[TabQueue] = next
			m.clampCursor()
			if next != prev {
				return m, m.schedulePreviewCmd()
			}
		}
	case "x":
		if m.tab == TabSubscriptions && m.currentLen() > 0 {
			sub := m.subscriptions[m.cursors[m.tab]]
			if err := m.store.RemoveSubscription(sub.ChannelID); err != nil {
				m.notify(m.str.subErr + err.Error())
				return m, nil
			}
			m.invalidateFeed()
			m.notify(m.str.subRemoved + sub.ChannelName)
			m.reloadSubscriptions()
		}
		if m.tab == TabQueue && m.currentLen() > 0 {
			removed := m.ctrl.RemoveFromQueueIfUnchanged(m.cursors[TabQueue], m.queueItems)
			m.reloadLocalTabs()
			m.clampCursor()
			if removed {
				m.notify(m.str.queueRemoved)
			} else {
				m.notify(m.str.queueChanged)
			}
			return m, m.schedulePreviewCmd()
		}
	case "b":
		v, ok := m.selectedVideo()
		if !ok {
			return m, nil
		}
		if v.IsPlaylist {
			m.notify(m.key("enter") + " " + m.str.open + " · " + m.key("A") + " " + m.str.actions["A"])
			return m, nil
		}
		added, err := m.store.ToggleBookmark(v)
		if err != nil {
			m.notify(m.str.bookmarkErr + err.Error())
		} else if added {
			m.notify(m.str.bookmarkAdded + truncate(v.Title, 42))
		} else {
			m.notify(m.str.bookmarkRemoved + truncate(v.Title, 42))
		}
		m.reloadLocalTabs()
		m.clampCursor()
		return m, m.schedulePreviewCmd()
	case "S":
		v, ok := m.selectedVideo()
		if !ok || v.ChannelID == "" {
			m.notify(m.str.noChannelID)
			return m, nil
		}
		subbed, err := m.store.ToggleSubscription(v.ChannelID, v.Channel)
		if err == nil {
			m.reloadSubscriptions()
		}
		if err == nil && m.tab != TabFeed {
			m.invalidateFeed()
		}
		if err != nil {
			m.notify(m.str.subErr + err.Error())
		} else if subbed {
			m.notify(m.str.subAdded + v.Channel)
		} else {
			m.notify(m.str.subRemoved + v.Channel)
		}
	case "c":
		v, ok := m.selectedVideo()
		if !ok || v.ChannelID == "" {
			m.notify(m.str.noChannelID)
			return m, nil
		}
		m.loading = true
		m.notify(m.str.loadingChan + v.Channel)
		return m, m.doFetchChannelCmd(v.ChannelID, v.Channel)
	case "d":
		v, ok := m.selectedVideo()
		if !ok {
			return m, nil
		}
		if v.IsPlaylist {
			m.notify(m.key("enter") + " " + m.str.open + " · " + m.key("A") + " " + m.str.actions["A"])
			return m, nil
		}
		m.startDownload(v)

	// Modes & Filters
	case "m":
		m.audioOnly = !m.audioOnly
		if m.audioOnly {
			m.notify(m.str.modeAudio)
		} else {
			m.notify(fmt.Sprintf(m.str.modeVideoFmt, qualityLabel(m.cfg.Quality)))
		}
	case "f":
		if m.tab == TabSearch && m.input.Value() != "" {
			m.remember(m.location())
		}
		m.filterIdx = (m.filterIdx + 1) % len(searchFilters)
		m.notify(m.str.filterSet + m.str.filters[m.filterIdx])
		if q := strings.TrimSpace(m.input.Value()); q != "" && m.tab == TabSearch {
			m.loading = true
			return m, m.doSearchCmd(q)
		}
	case "H":
		m.hideShorts = !m.hideShorts
		if m.hideShorts {
			m.notify(m.str.shortsHidden)
		} else {
			m.notify(m.str.shortsShown)
		}
	case "r":
		if m.tab == TabFeed && m.loadingFeed {
			return m, nil
		}
		if m.tab == TabFeed {
			m.notify(m.str.refreshingRSS)
			return m, m.doFetchFeedCmd()
		}
		m.notify(m.str.refreshed)
		m.libraryVersion = storage.LibraryVersion{}
		m.reloadLocalTabs()
		m.reloadSubscriptions()

		// Player controls
	case "Q":
		m.setQuality(nextQuality(m.cfg.Quality))
	case "R":
		m.openQualityMenu()
		return m, nil
	case "T":
		list, err := m.ctrl.Tracks()
		if err != nil {
			m.notify(m.playerError(err))
		} else {
			m.tracks = newTrackMenu(list)
		}
	case "space":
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
			m.notify(m.str.nextErr + err.Error())
		} else {
			m.reloadLocalTabs()
			m.clampCursor()
			return m, m.schedulePreviewCmd()
		}
	case "s":
		m.ctrl.Stop()
		m.playerState = m.ctrl.State()
		m.notify(m.str.stopped)
	}

	return m, nil
}

func (m *Model) UsedKitty() bool {
	return m.usedKitty
}

func (m *Model) switchTab(t Tab) (tea.Model, tea.Cmd) {
	if t != m.tab {
		m.remember(m.location())
	}
	m.tab = t
	if t == TabSubscriptions {
		m.reloadSubscriptions()
	}
	m.reloadLocalTabs()
	m.clampCursor()
	if t == TabFeed && len(m.feedItems) == 0 && !m.loadingFeed {
		m.notify(m.str.loadingRSS)
		return m, m.doFetchFeedCmd()
	}
	return m, m.maybeRenderPreviewCmd()
}
