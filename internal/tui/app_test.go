package tui

import (
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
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
	rowEN := m.formatRow(0, rowWidth)
	rowRU := m.formatRow(1, rowWidth)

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
