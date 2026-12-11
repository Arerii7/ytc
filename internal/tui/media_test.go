package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/provider"
)

func TestPlaylistAndDetails(t *testing.T) {
	bin := t.TempDir()
	script := `#!/bin/sh
case "$*" in
    *--flat-playlist*"https://www.youtube.com/playlist?list=PLdemo")
        echo '{"title":"Demo","entries":[{"id":"abc","title":"First","url":"https://youtube.com/watch?v=abc&list=PLdemo"},{"id":"hidden","availability":"private"},{"id":"def","title":"Second"}]}';;
    *--no-playlist*"https://www.youtube.com/watch?v=abc")
        echo '{"description":"First line\nSecond line","chapters":[{"title":"Intro","start_time":0},{"title":"Basics","start_time":62.5}]}';;
    *) exit 2;;
esac`
	if err := os.WriteFile(filepath.Join(bin, "yt-dlp"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	cfg := config.Default()
	cfg.SearchLimit = 1
	cfg.PreviewProtocol = "none"
	m := NewModel(cfg, nil, provider.New(cfg), nil, Options{})
	m.width, m.height = 110, 28
	m.searchItems = []models.VideoItem{{ID: "vid"}, {ID: "PLdemo", Title: "Demo", IsPlaylist: true, URL: "https://www.youtube.com/playlist?list=PLdemo"}}
	m.cursors[TabSearch] = 1
	key := func(k tea.KeyType) tea.Cmd { _, cmd := m.Update(tea.KeyMsg{Type: k}); return cmd }
	run := func(cmd tea.Cmd) {
		t.Helper()
		if cmd == nil {
			t.Fatal("missing command")
		}
		m.Update(cmd())
	}
	run(key(tea.KeyEnter))
	if m.tab != TabPlaylist || m.currentLen() != 2 || m.playlist.Items[0].URL != "https://www.youtube.com/watch?v=abc" {
		t.Fatal(m.View())
	}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	run(cmd)
	if !strings.Contains(m.View(), "Second line") {
		t.Fatal(m.View())
	}
	key(tea.KeyTab)
	key(tea.KeyDown)
	if m.details.chapter != 1 || !strings.Contains(m.View(), "1:02 Basics") || m.cursors[TabPlaylist] != 0 {
		t.Fatal(m.View())
	}
	key(tea.KeyEsc)
	m.width = 60
	if cmd := m.openDetails(true); cmd != nil || !strings.Contains(m.View(), "Intro") {
		t.Fatal("expected cached chapters on narrow terminal")
	}
	key(tea.KeyEsc)
	m.switchTab(TabSearch)
	if m.cursors[TabSearch] != 1 || m.currentLen() != 2 {
		t.Fatal("lost original search")
	}
	run(m.doSearchCmd("https://youtu.be/abc?list=PLdemo&index=2"))
	if m.tab != TabPlaylist || m.playlist.Title != "Demo" {
		t.Fatal("URL did not open playlist")
	}
}
