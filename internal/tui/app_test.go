package tui

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/player"
	"github.com/Arerii7/ytc/internal/provider"
	"github.com/Arerii7/ytc/internal/storage"
)

func TestModelNavigationAndToggles(t *testing.T) {
	cfg := config.Default()
	cfg.PreviewProtocol = "none"
	store, err := storage.Open(filepath.Join(t.TempDir(), "tui.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	ctrl := player.NewController(cfg, store)
	defer ctrl.Close()

	m := NewModel(cfg, store, provider.New(cfg), ctrl, Options{})
	m.width = 120
	m.height = 35
	m.searchMode = false
	m.searchItems = []models.VideoItem{
		{ID: "v1", Title: "First Video", Channel: "ChanA", ChannelID: "UC1", Duration: "5:00", URL: "https://youtu.be/v1"},
		{ID: "v2", Title: "Second Video", Channel: "ChanB", ChannelID: "UC2", Duration: "8:00", URL: "https://youtu.be/v2"},
	}

	// Move down with j
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	if m.cursors[TabSearch] != 1 {
		t.Fatalf("expected cursor 1, got %d", m.cursors[TabSearch])
	}

	// Toggle bookmark with b
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	if len(m.bookmarks) != 1 || m.bookmarks[0].ID != "v2" {
		t.Fatalf("expected bookmark v2, got %+v", m.bookmarks)
	}

	// Toggle subscribe with S
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'S'}})
	if !store.IsSubscribed("UC2") {
		t.Fatalf("expected UC2 subscribed")
	}

	// Toggle audio mode with m
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	if !m.audioOnly {
		t.Fatalf("expected audioOnly true")
	}

	// Render should not panic
	view := m.View()
	if view == "" {
		t.Fatal("expected non-empty view")
	}
}

func TestCyrillicAndEmojiColumnAlignment(t *testing.T) {
	cfg := config.Default()
	cfg.PreviewProtocol = "none"
	m := NewModel(cfg, nil, provider.New(cfg), nil, Options{})
	m.width = 120
	m.height = 35
	m.searchItems = []models.VideoItem{
		{ID: "en", Title: "Short ASCII Title", Channel: "EnglishChan", Duration: "12:34"},
		{ID: "ru", Title: "Очень длинный русский заголовок про терминал и Rust 🚀", Channel: "Русский Канал", Duration: "1:02:03"},
	}

	const rowWidth = 70
	rowEN := ansi.Strip(m.row(0, rowWidth, 1)[0])
	rowRU := ansi.Strip(m.row(1, rowWidth, 1)[0])

	wEN := runewidth.StringWidth(rowEN)
	wRU := runewidth.StringWidth(rowRU)
	if wEN != rowWidth || wRU != rowWidth {
		t.Fatalf("misaligned row display widths: EN=%d RU=%d (want %d)\nEN: %q\nRU: %q", wEN, wRU, rowWidth, rowEN, rowRU)
	}
}

func TestPreviewDebounceAndCatchUp(t *testing.T) {
	cfg := config.Default()
	cfg.PreviewProtocol = "ansi"
	m := NewModel(cfg, nil, provider.New(cfg), nil, Options{})
	m.width = 120
	m.height = 35
	m.searchMode = false
	m.searchItems = []models.VideoItem{
		{ID: "v1", Title: "One", Thumbnail: "https://example.invalid/1.jpg"},
		{ID: "v2", Title: "Two", Thumbnail: "https://example.invalid/2.jpg"},
		{ID: "v3", Title: "Three", Thumbnail: "https://example.invalid/3.jpg"},
	}

	// Rapid scroll increments previewSeq each time.
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	staleSeq := m.previewSeq
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	if m.previewSeq <= staleSeq {
		t.Fatalf("expected previewSeq to increment on scroll")
	}

	// Stale debounce tick must be ignored.
	_, cmd := m.Update(previewDebounceMsg{seq: staleSeq})
	if cmd != nil || m.previewPending != "" {
		t.Fatalf("stale debounce should not start preview")
	}

	// Simulate v1 finishing while cursor is on v3 -> should automatically schedule v3.
	m.previewPending = "v1"
	_, catchUpCmd := m.Update(previewDoneMsg{videoID: "v1", art: "art1"})
	if catchUpCmd == nil || m.previewPending != "v3" {
		t.Fatalf("expected catch-up render for v3, pending=%q cmd=%v", m.previewPending, catchUpCmd != nil)
	}
}

func TestSearchPagination(t *testing.T) {
	cfg := config.Default()
	cfg.PreviewProtocol = "none"
	cfg.SearchLimit = 2
	m := NewModel(cfg, nil, provider.New(cfg), nil, Options{})
	m.height = 30
	key := func(r rune) tea.Cmd {
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		return cmd
	}
	m.Update(searchDoneMsg{page: models.SearchPage{
		Items:        []models.VideoItem{{ID: "a"}, {ID: "b"}, {ID: "c"}},
		Continuation: "next",
	}})
	if len(m.searchItems) != 2 || key('j') != nil || len(m.searchItems) != 3 || m.searchItems[2].ID != "c" {
		t.Fatal("expected buffered results at the end of the first batch")
	}
	if key('G') == nil || !m.loadingMore || key('L') != nil {
		t.Fatal("expected exactly one request at the end")
	}
	m.Update(searchDoneMsg{more: true, err: context.DeadlineExceeded})
	if m.loadingMore || key('L') == nil {
		t.Fatal("L should retry after failure")
	}
	m.offsets[TabSearch] = 1
	m.tab = TabBookmarks
	m.Update(searchDoneMsg{more: true, page: models.SearchPage{
		Items: []models.VideoItem{{ID: "c"}, {ID: "d"}}, Continuation: "last",
	}})
	if m.tab != TabBookmarks || m.cursors[TabSearch] != 2 || m.offsets[TabSearch] != 1 || key('L') != nil {
		t.Fatal("pagination should preserve navigation and only work in search")
	}
	if len(m.searchItems) != 4 || m.searchItems[3].ID != "d" {
		t.Fatalf("unexpected merged results %v", m.searchItems)
	}
	m.tab = TabSearch
	key('g')
	if key('L') == nil {
		t.Fatal("expected manual loading away from end")
	}
	m.Update(searchDoneMsg{more: true, page: models.SearchPage{Items: []models.VideoItem{{ID: "e"}}}})
	if key('L') != nil || m.loadingMore || len(m.searchItems) != 5 {
		t.Fatal("missing continuation should stop pagination")
	}
}

func TestIgnoreStaleSearchPage(t *testing.T) {
	m := NewModel(config.Default(), nil, nil, nil, Options{})
	m.remaining.Continuation = "old"
	m.loadMore(false)
	stale := searchDoneMsg{seq: m.searchSeq, more: true, page: models.SearchPage{
		Items: []models.VideoItem{{ID: "stale"}}, Continuation: "wrong",
	}}
	m.doSearchCmd("new")
	m.Update(stale)
	if m.loadingMore || m.remaining.Continuation != "" || len(m.searchItems) != 0 {
		t.Fatal("previous page leaked into new search")
	}
}

func TestSubscriptionsTab(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "ytc.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for _, name := range []string{"Alpha", "Beta"} {
		if err := store.AddSubscription("UC"+name, name); err != nil {
			t.Fatal(err)
		}
	}
	m := NewModel(config.Default(), store, nil, nil, Options{})
	m.width, m.height = 80, 24
	key := func(r rune) { m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}) }
	key('7')
	if m.tab != TabSubscriptions || m.currentLen() != 2 || !strings.Contains(m.View(), "Alpha") {
		t.Fatal(m.View())
	}
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil {
		t.Fatal("channel command missing")
	}
	m.feedItems = []models.VideoItem{{ChannelID: "UCBeta"}}
	key('j')
	key('x')
	m.Update(feedDoneMsg{items: []models.VideoItem{{ChannelID: "UCBeta"}}})
	if m.currentLen() != 1 || store.IsSubscribed("UCBeta") || m.cursors[m.tab] != 0 || len(m.feedItems) != 0 {
		t.Fatal("stale subscription or feed")
	}
	key('x')
	key('x')
	if m.currentLen() != 0 {
		t.Fatal("expected empty subscriptions")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.tab != TabPlaylist {
		t.Fatal("expected playlist after subscriptions")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.tab != TabSearch {
		t.Fatal("tab wrap")
	}
}
