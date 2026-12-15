package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Arerii7/ytc/internal/models"
)

func TestNavigationRestoresResults(t *testing.T) {
	m := sampleModel(t)
	m.input.SetValue("before")
	m.cursors[TabSearch] = 40
	m.offsets[TabSearch] = 20
	m.filterIdx = 2
	m.remaining = models.SearchPage{Continuation: "next"}
	m.doFetchChannelCmd("id", "Channel")
	m.Update(channelDoneMsg{origin: TabSearch, seq: m.searchSeq, items: []models.VideoItem{{ID: "channel"}}})
	key := func(k tea.KeyType) { m.Update(tea.KeyMsg{Type: k, Alt: true}) }
	key(tea.KeyLeft)
	if len(m.searchItems) != 60 || m.cursors[TabSearch] != 40 || m.offsets[TabSearch] != 20 || m.remaining.Continuation != "next" {
		t.Fatal("lost search viewport")
	}
	key(tea.KeyRight)
	if m.searchItems[0].ID != "channel" {
		t.Fatal("lost channel")
	}
	m.navigate("/")
	m.input.SetValue("new")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	oldSeq := m.searchSeq
	key(tea.KeyLeft)
	m.Update(searchDoneMsg{seq: oldSeq, page: models.SearchPage{Items: []models.VideoItem{{ID: "late"}}}})
	if m.input.Value() != "before" || m.searchItems[0].ID != "channel" {
		t.Fatal("stale request replaced restored results")
	}
	m.switchTab(TabBookmarks)
	key(tea.KeyLeft)
	m.switchTab(TabHistory)
	key(tea.KeyRight)
	if m.tab != TabHistory {
		t.Fatal("new navigation retained forward history")
	}
}

func TestSearchRecallAndSelection(t *testing.T) {
	m, _ := libraryFixture(t, 0)
	m.recordSearch("first")
	m.recordSearch("второй")
	m.navigate("/")
	m.input.SetValue("draft")
	for _, s := range []struct {
		k    tea.KeyType
		want string
	}{{tea.KeyUp, "второй"}, {tea.KeyUp, "first"}, {tea.KeyDown, "второй"}, {tea.KeyDown, "draft"}} {
		m.Update(tea.KeyMsg{Type: s.k})
		if m.input.Value() != s.want {
			t.Fatal(m.input.Value(), s.want)
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	pressRunes(m, ":")
	pressRunes(m, "clear-searches")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if q, err := m.store.RecentSearches(); err != nil || len(q) != 0 {
		t.Fatal(q, err)
	}
	m.searchItems = []models.VideoItem{{ID: "x", Title: "one"}, {ID: "list", IsPlaylist: true}, {ID: "y", Title: "two"}, {ID: "x"}}
	pressRunes(m, "м")
	if !m.chosen.ids["x"] || !strings.Contains(m.View(), "✓") {
		t.Fatal("selection missing")
	}
	pressRunes(m, "V")
	if len(m.chosen.items) != 2 {
		t.Fatal(m.chosen)
	}
	pressRunes(m, "b")
	if len(m.bookmarks) != 2 || len(m.chosen.items) != 0 {
		t.Fatal(m.bookmarks)
	}
	pressRunes(m, "V")
	pressRunes(m, "b")
	if len(m.bookmarks) != 2 {
		t.Fatal("batch removed existing bookmarks")
	}
	pressRunes(m, "v")
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if len(m.chosen.items) != 0 {
		t.Fatal("escape kept selection")
	}
}

func TestClipboardAndTimestamp(t *testing.T) {
	raw := "https://www.youtube.com/watch?v=abc&start=2&t=3#t=4"
	if got := linkAt(raw, 62); got != "https://www.youtube.com/watch?t=62s&v=abc" {
		t.Fatal(got)
	}
	if linkAt("file:///tmp/x", 0) != "" || linkAt(raw, -1) != raw {
		t.Fatal("unexpected URL handling")
	}
	dir := t.TempDir()
	t.Setenv("WAYLAND_DISPLAY", "test")
	t.Setenv("DISPLAY", "")
	t.Setenv("PATH", dir)
	t.Setenv("OUT", filepath.Join(dir, "out"))
	if err := os.WriteFile(filepath.Join(dir, "wl-copy"), []byte("#!/bin/sh\n/bin/cat > \"$OUT\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	m := sampleModel(t)
	m.searchItems[0].URL = raw
	_, cmd := m.navigate("y")
	if msg := cmd().(clipboardMsg); msg.fallback != "" {
		t.Fatal(msg)
	}
	if data, err := os.ReadFile(os.Getenv("OUT")); err != nil || string(data) != raw {
		t.Fatal(string(data), err)
	}
	t.Setenv("WAYLAND_DISPLAY", "")
	if msg := cmd().(clipboardMsg); !strings.HasPrefix(msg.fallback, "\x1b]52;") {
		t.Fatal("missing OSC 52 fallback")
	}
}
