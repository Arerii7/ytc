package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/player"
)

func sampleModel(t testing.TB) *Model {
	c := config.Default()
	c.Path = filepath.Join(t.TempDir(), "config.toml")
	m := NewModel(c, nil, nil, nil, Options{})
	t.Cleanup(m.Close)
	m.width, m.height = 140, 38
	v := models.VideoItem{ID: "v", Title: "Кириллица 日本語 中文 한국어 🚀 👨‍👩‍👧‍👦 é ❤️ " + strings.Repeat("long", 30), Channel: "Dreams of Code", Duration: "24:36", Thumbnail: "thumb", Published: "2026-03-12", Views: "125K"}
	for i := 0; i < 60; i++ {
		m.searchItems = append(m.searchItems, v)
	}
	m.playerState = models.PlayerState{Active: true, Title: v.Title, Position: 522, Duration: 1476, Volume: 75, QueueLen: 3}
	m.histEntries = []models.HistoryEntry{{Video: v, PositionSec: 10}}
	m.feedItems = []models.VideoItem{v}
	m.bookmarks = m.feedItems
	m.queueItems = m.feedItems
	m.playlist.Items = m.feedItems
	m.subscriptions = []models.Subscription{{ChannelName: "Test 日本語"}}
	m.downloads = []models.DownloadTask{{Video: v, Status: models.DownloadRunning, Progress: 65}}
	return m
}

func assertDimensions(t *testing.T, m *Model) {
	t.Helper()
	lines := strings.Split(m.View(), "\n")
	if len(lines) != m.height {
		t.Fatalf("%dx%d %s tab %d got %d lines", m.width, m.height, m.ui.Layout, m.tab, len(lines))
	}
	for i, line := range lines {
		if lipgloss.Width(line) != m.width {
			t.Fatalf("%dx%d %s tab %d row %d width %d: %q", m.width, m.height, m.ui.Layout, m.tab, i, lipgloss.Width(line), line)
		}
	}
}

func TestViewExactDimensions(t *testing.T) {
	m := sampleModel(t)
	for _, lang := range []string{"en", "ru"} {
		m.str = getStrings(lang)
		for _, layout := range m.cfg.Names("layouts") {
			u, err := m.cfg.Resolve("", layout)
			if err != nil {
				t.Fatal(err)
			}
			m.apply(u)
			for _, size := range [][2]int{{160, 45}, {140, 38}, {120, 35}, {118, 27}, {110, 28}, {100, 30}, {80, 24}, {79, 24}, {60, 20}, {40, 15}, {30, 10}, {20, 8}, {18, 8}, {1, 1}, {5, 4}, {140, 6}} {
				m.width, m.height = size[0], size[1]
				for tab := Tab(0); tab < tabCount; tab++ {
					m.tab = tab
					assertDimensions(t, m)
				}
				m.tab = TabSearch
				m.searchMode = true
				assertDimensions(t, m)
				m.searchMode = false
				m.showHelp = true
				assertDimensions(t, m)
				m.helpSearch = true
				m.helpQuery = "скорость"
				assertDimensions(t, m)
				m.closeHelp()
				m.openActions()
				assertDimensions(t, m)
				m.actions = nil
				m.openQualityMenu()
				assertDimensions(t, m)
				m.qualityMenu = nil
				m.openCommands()
				assertDimensions(t, m)
				m.commands = nil
				m.tracks = newTrackMenu(player.TrackList{})
				assertDimensions(t, m)
				m.tracks = nil
				m.details = &detailPanel{video: m.searchItems[0], data: models.VideoDetails{Description: m.searchItems[0].Title}}
				assertDimensions(t, m)
				m.details = nil
			}
		}
	}
}

func TestKittyGeometry(t *testing.T) {
	m := sampleModel(t)
	for _, size := range [][4]int{{140, 38, 48, 13}, {80, 24, 26, 7}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		p := m.geometry().preview
		if p.w != size[2] || p.h != size[3] {
			t.Fatal(p)
		}
		var rows []string
		for i := 0; i < p.h; i++ {
			cell := "\U0010EEEE\u0305"
			rows = append(rows, "\x1b[38;2;0;1;2m"+cell+"\u0305"+strings.Repeat(cell, p.w-1)+"\x1b[39m")
		}
		m.previews["v"] = strings.Join(rows, "\n")
		assertDimensions(t, m)
		screen := strings.Split(m.View(), "\n")
		for i, row := range rows {
			left, _, found := strings.Cut(screen[p.y+i], row)
			if !found || lipgloss.Width(left) != p.x {
				t.Fatalf("invalid placeholder row %d: %q", i, screen[p.y+i])
			}
		}
		m.showHelp = true
		if strings.ContainsRune(m.View(), '\U0010EEEE') {
			t.Fatal("image in modal")
		}
		m.showHelp = false
		if !strings.Contains(m.View(), rows[0]) {
			t.Fatal("image not restored")
		}
		epoch := m.previewEpoch
		m.toggle("preview")
		if m.previewEpoch <= epoch || m.previewWidth() != 0 || len(m.previews) > 0 {
			t.Fatal("stale preview")
		}
		m.toggle("preview")
	}
}

func TestPaletteAndBindings(t *testing.T) {
	m := sampleModel(t)
	for _, lang := range []string{"en", "ru"} {
		s := getStrings(lang)
		for _, b := range config.Bindings {
			if s.actions[b.Command()] == "" {
				t.Fatal(lang, b)
			}
		}
	}
	key := func(k string) { m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}) }
	enter := func() { m.Update(tea.KeyMsg{Type: tea.KeyEnter}) }
	key(":")
	key("theme nord")
	assertDimensions(t, m)
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.ui.Theme != "ytc" {
		t.Fatal("preview not cancelled")
	}
	key(":")
	key("theme nord")
	enter()
	if m.ui.Theme != "nord" {
		t.Fatal("not applied")
	}
	key(":")
	key("layout dashboard")
	enter()
	if m.ui.List.Style != "cards" || m.ui.Theme != "nord" {
		t.Fatal(m.ui)
	}
	if err := os.WriteFile(m.cfg.Path, []byte("[ui]\ntheme='light'\nmouse=true"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(m.cfg.Dir(), "keymap.toml"), []byte("[video]\nbookmark=['B']"), 0600); err != nil {
		t.Fatal(err)
	}
	key(":")
	key("reload")
	enter()
	if m.ui.Theme != "light" || m.action("b") != "" || m.action("B") != "b" {
		t.Fatal(m.ui)
	}
	r := m.geometry().rows
	m.Update(tea.MouseMsg{X: r.x, Y: r.y + 2, Button: tea.MouseButtonLeft})
	if m.cursors[TabSearch] != 2 {
		t.Fatal("mouse selection")
	}
}

func BenchmarkView(b *testing.B) {
	m := sampleModel(b)
	b.ResetTimer()
	for b.Loop() {
		_ = m.View()
	}
}

func TestTimelineAndResize(t *testing.T) {
	m := sampleModel(t)
	m.cursors[TabSearch] = 59
	for _, size := range [][2]int{{140, 38}, {80, 24}, {120, 31}, {40, 15}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		if m.offsets[TabSearch]+m.visibleRows() != 60 {
			t.Fatal("cursor outside viewport")
		}
		for _, style := range []string{"line", "thin", "ascii", "blocks"} {
			m.ui.Player.ProgressStyle = style
			for _, paused := range []bool{false, true} {
				m.playerState.Paused = paused
				timeline, area := m.timeline(m.geometry())
				if !strings.Contains(m.View(), timeline) || area.w < 3 {
					t.Fatal(timeline, area)
				}
				assertDimensions(t, m)
			}
		}
	}
	m.playerState.Duration = 0
	if _, area := m.timeline(m.geometry()); area.w != 0 {
		t.Fatal("seek with unknown duration")
	}
}
