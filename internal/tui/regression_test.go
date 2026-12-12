package tui

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/player"
)

func pressRunes(m *Model, s string) {
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
}

func TestRepeatedNotification(t *testing.T) {
	m := sampleModel(t)
	m.ctrl = player.NewController(m.cfg, nil)
	defer m.ctrl.Close()
	for key, want := range map[string]string{"T": m.str.noPlayback, "S": m.str.noChannelID, "L": m.str.noMoreResults} {
		pressRunes(m, key)
		m.statusUntil = time.Now().Add(-time.Second)
		m.Update(playerTickMsg(time.Now()))
		if m.hasStatus() {
			t.Fatalf("%s: idle refresh extended the notification", key)
		}
		pressRunes(m, key)
		if !m.hasStatus() || m.status != want || !strings.Contains(m.View(), want) {
			t.Fatalf("%s: missing repeated notification %q", key, want)
		}
	}
}

func TestInlineImagePosition(t *testing.T) {
	m := sampleModel(t)
	for _, proto := range []string{"sixel", "iterm2", "auto"} {
		m.cfg.PreviewProtocol = proto
		for _, side := range []string{"left", "right"} {
			m.ui.Preview.Position = side
			for _, w := range []int{80, 140} {
				m.width = w
				p := m.geometry().preview
				art := "\x1bPq#0;2;0;0;0~\x1b\\"
				if proto != "sixel" {
					art = fmt.Sprintf("\x1b]1337;File=inline=1;width=%d;height=%d:AAAA\x07", p.w, p.h)
				}
				m.previews["v"] = art
				assertDimensions(t, m)
				screen := strings.Split(m.View(), "\n")
				row := screen[p.y+p.h-1]
				before, _, ok := strings.Cut(row, fmt.Sprintf("\x1b7\x1b[%dA\x1b[%dD", p.h-1, p.w)+art+"\x1b8")
				if !ok || width(before)-p.w != p.x {
					t.Fatalf("%s %s: expected x=%d, got %d: %q", proto, side, p.x, width(before)-p.w, row)
				}
			}
		}
	}
}

func TestSidebarFeedback(t *testing.T) {
	m := sampleModel(t)
	for _, lang := range []string{"en", "ru"} {
		m.str = getStrings(lang)
		m.width, m.height = 100, 30
		pressRunes(m, "\\")
		if m.geometry().side.w != 0 || !m.hasStatus() || !strings.Contains(m.View(), "118") {
			t.Fatal(m.status)
		}
		pressRunes(m, ":")
		pressRunes(m, "toggle sidebar")
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if !m.hasStatus() || m.status != m.str.sidebarOff {
			t.Fatal(m.status)
		}
		m.width, m.height = 140, 10
		pressRunes(m, "\\")
		if m.status != fmt.Sprintf(m.str.sidebarDeferred, sidebarMinWidth, sidebarMinHeight) {
			t.Fatal(m.status)
		}
		m.height = 38
		if m.geometry().side.w == 0 || strings.Contains(m.navigation(m.geometry()), m.tabName(m.tab, false)) {
			t.Fatal("sidebar did not expand cleanly")
		}
		pressRunes(m, "\\")
	}
}

func TestPaletteCaseAndASCII(t *testing.T) {
	m := sampleModel(t)
	m.ui.Icons = "ascii"
	pressRunes(m, ":")
	pressRunes(m, "NoRd")
	if view := m.View(); !strings.Contains(view, "theme nord") || strings.ContainsAny(view, "▏━✓★") {
		t.Fatal(view)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ui.Theme != "nord" || m.commands != nil {
		t.Fatal("mixed case command did not apply")
	}
}

func TestSearchMouseFocus(t *testing.T) {
	m := sampleModel(t)
	m.ui.Mouse = true
	click := func(x, y int) { m.Update(tea.MouseMsg{Button: tea.MouseButtonLeft, X: x, Y: y}) }
	m.height = 2
	click(1, 1)
	if m.searchMode {
		t.Fatal("phantom search field")
	}
	m.height = 24
	click(1, 1)
	if !m.searchMode {
		t.Fatal("search not focused")
	}
	m.input.SetValue("draft")
	r := m.geometry().rows
	click(r.x, r.y+2)
	if m.searchMode || m.input.Focused() || m.input.Value() != "draft" || m.cursors[m.tab] != 2 {
		t.Fatal("list click lost focus, draft or selection")
	}
}

func TestDelayedResultsRespectNavigation(t *testing.T) {
	m := sampleModel(t)
	m.tab = TabBookmarks
	m.Update(searchDoneMsg{seq: m.searchSeq, page: models.SearchPage{Items: []models.VideoItem{{ID: "new"}}}})
	if m.tab != TabBookmarks || m.searchItems[0].ID != "new" {
		t.Fatal("search stole focus")
	}
	m.Update(channelDoneMsg{seq: m.searchSeq, origin: TabSubscriptions, items: []models.VideoItem{{ID: "chan"}}})
	if m.tab != TabBookmarks || m.searchItems[0].ID != "chan" {
		t.Fatal("channel stole focus")
	}
	m.tab = TabSubscriptions
	m.Update(channelDoneMsg{seq: m.searchSeq, origin: TabSubscriptions})
	if m.tab != TabSearch {
		t.Fatal("channel should open in search")
	}
}

func TestSaveCommand(t *testing.T) {
	m := sampleModel(t)
	command := func(s string) {
		pressRunes(m, ":")
		pressRunes(m, s)
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	command("theme nord")
	command("layout minimal")
	command("toggle mouse")
	if _, err := os.Stat(m.cfg.Path); !os.IsNotExist(err) {
		t.Fatal("saved session implicitly")
	}
	command("save")
	if m.commands != nil || !m.hasStatus() || !strings.Contains(m.status, "nord") {
		t.Fatal("save failed", m.status, m.commands)
	}
	c, err := config.LoadFile(m.cfg.Path, false)
	if err != nil {
		t.Fatal(err)
	}
	u, err := c.Resolve("", "")
	if err != nil || u.Theme != "nord" || u.Layout != "minimal" || u.Mouse {
		t.Fatal(u, err)
	}
	command("theme light")
	command("reload")
	if m.ui.Theme != "nord" || m.ui.Layout != "minimal" {
		t.Fatal("reload ignored saved UI")
	}
	if err := os.WriteFile(m.cfg.Path, []byte("[ui"), 0600); err != nil {
		t.Fatal(err)
	}
	command("save")
	if m.commands == nil || m.commands.err == nil {
		t.Fatal("missing save error")
	}
	data, err := os.ReadFile(m.cfg.Path)
	if err != nil || string(data) != "[ui" {
		t.Fatal("overwrote broken config")
	}
}
