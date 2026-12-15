package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/storage"
)

func libraryFixture(t testing.TB, count int) (*Model, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	db, err := storage.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for i := range count {
		v := models.VideoItem{ID: fmt.Sprint(i), Title: "Example title", Channel: "Channel", Duration: "24:36", URL: "https://example.invalid"}
		if _, err := db.ToggleBookmark(v); err != nil {
			t.Fatal(err)
		}
		if err := db.RecordWatch(v, 10); err != nil {
			t.Fatal(err)
		}
	}
	cfg := config.Default()
	cfg.Path = filepath.Join(dir, "config.toml")
	m := NewModel(cfg, db, nil, nil, Options{})
	t.Cleanup(m.Close)
	m.width, m.height = 140, 38
	return m, path
}

func BenchmarkIdlePlayerTick(b *testing.B) {
	m, _ := libraryFixture(b, 100)
	for b.Loop() {
		m.Update(playerTickMsg{})
	}
}

func BenchmarkThemePreview(b *testing.B) {
	m := sampleModel(b)
	m.openCommands()
	downKey, upKey := tea.KeyMsg{Type: tea.KeyDown}, tea.KeyMsg{Type: tea.KeyUp}
	for b.Loop() {
		m.commandKey(downKey)
		m.commandKey(upKey)
	}
}

func TestLibraryRefresh(t *testing.T) {
	m, path := libraryFixture(t, 1)
	tick := func() { m.Update(playerTickMsg{}) }
	history, bookmark := &m.histEntries[0], &m.bookmarks[0]
	tick()
	if &m.histEntries[0] != history || &m.bookmarks[0] != bookmark {
		t.Fatal("idle tick replaced library slices")
	}
	if err := m.store.UpdatePosition("0", 42); err != nil {
		t.Fatal(err)
	}
	tick()
	if m.histEntries[0].PositionSec != 42 || &m.bookmarks[0] != bookmark {
		t.Fatal("position update should refresh history only")
	}
	history = &m.histEntries[0]
	if _, err := m.store.ToggleBookmark(*bookmark); err != nil {
		t.Fatal(err)
	}
	tick()
	if len(m.bookmarks) != 0 || m.marked["0"] || &m.histEntries[0] != history {
		t.Fatal("bookmark update should refresh bookmarks only")
	}

	other, err := storage.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if _, err := other.ToggleBookmark(*bookmark); err != nil {
		t.Fatal(err)
	}
	if err := other.UpdatePosition("0", 55); err != nil {
		t.Fatal(err)
	}
	tick()
	if !m.marked["0"] || m.histEntries[0].PositionSec != 55 {
		t.Fatal("missed external changes")
	}
}

func TestThemePreviewIsolation(t *testing.T) {
	m := sampleModel(t)
	dir := m.cfg.Dir()
	if err := os.MkdirAll(filepath.Join(dir, "themes"), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(file, data string) {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("themes/local.toml", "inherits='nord'")
	write("keymap.toml", "[video]\nbookmark=['j']")
	pressRunes(m, ":")
	pressRunes(m, "theme local")
	if m.commands.err != nil || m.commands.previews["local"] == nil || m.ui.Theme != "ytc" {
		t.Fatal("preview reloaded unrelated settings or modified active theme")
	}
	write("themes/local.toml", "inherits='local'")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.commands == nil || m.commands.err == nil || m.ui.Theme != "ytc" {
		t.Fatal("applied stale theme after invalid edit")
	}
	write("themes/local.toml", "inherits='nord'")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.commands != nil || m.ui.Theme != "local" || m.key("b") != "b" {
		t.Fatal("theme did not apply independently of keymap")
	}
}

// Exercise cursor movement, scrolling, and fresh pages with distinct titles.
func BenchmarkListNavigation(b *testing.B) {
	for _, mode := range []string{"cursor", "scroll", "page"} {
		b.Run(mode, func(b *testing.B) {
			m := sampleModel(b)
			for i := range m.searchItems {
				m.searchItems[i].Title = fmt.Sprintf("%d. %s", i, m.searchItems[i].Title)
			}
			visible := m.visibleRows()
			n := 0
			for b.Loop() {
				n++
				switch mode {
				case "cursor":
					m.cursors[TabSearch] = n % visible
				case "scroll":
					m.offsets[TabSearch] = n % (len(m.searchItems) - visible + 1)
					m.cursors[TabSearch] = m.offsets[TabSearch] + visible - 1
				case "page":
					m.offsets[TabSearch] = (n % 2) * visible
					m.cursors[TabSearch] = m.offsets[TabSearch]
				}
				_ = m.View()
			}
		})
	}
}

func TestVisibleRowCache(t *testing.T) {
	m := sampleModel(t)
	for i := range m.searchItems {
		m.searchItems[i].ID = fmt.Sprint(i)
		m.searchItems[i].Title = fmt.Sprintf("%d %s", i, m.searchItems[i].Title)
	}
	check := func() {
		t.Helper()
		cached := m.View()
		if len(m.rowCache) > m.visibleRows() {
			t.Fatal("cache exceeds viewport")
		}
		m.rowCache = nil
		if cached != m.View() {
			t.Fatal("stale row after changing list state")
		}
	}
	check()
	m.cursors[TabSearch] = 2
	m.searchItems[1].Title = "Changed title"
	m.marked = map[string]bool{"3": true}
	m.playerState.VideoID = "4"
	check()
	m.offsets[TabSearch] = 3
	m.cursors[TabSearch] = 5
	check()
	m.width -= 6
	check()
	m.tab = TabDownloads
	check()
	m.downloads[0].Progress = 87
	check()
	m.downloads[0].Status = models.DownloadFailed
	check()
	u, err := m.cfg.Resolve("nord", "")
	if err != nil {
		t.Fatal(err)
	}
	m.apply(u)
	if len(m.rowCache) != 0 {
		t.Fatal("theme change kept rendered rows")
	}
	check()
}
