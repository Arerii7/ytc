package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/player"
)

func TestQualityCycleAndIdleTracks(t *testing.T) {
	cfg := config.Default()
	cfg.Quality = "360p"
	ctrl := player.NewController(cfg, nil)
	defer ctrl.Close()
	m := NewModel(cfg, nil, nil, ctrl, Options{})
	for _, want := range []string{"480p", "720p", "1080p", "best", "360p"} {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Q'}})
		if got := qualityLabel(m.cfg.Quality); got != want {
			t.Fatalf("got %s, want %s", got, want)
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'T'}})
	if m.tracks != nil || m.status != m.str.noPlayback {
		t.Fatalf("idle tracks: %s", m.status)
	}
}

func TestTrackMenu(t *testing.T) {
	m := NewModel(config.Default(), nil, nil, nil, Options{})
	m.width, m.height = 80, 24
	m.tracks = newTrackMenu(player.TrackList{Tracks: []player.Track{
		{ID: 1, Type: "video"},
		{ID: 1, Type: "audio", Lang: "en"},
		{ID: 3, Type: "audio", Lang: "ru", Selected: true},
		{ID: 5, Type: "sub", Title: "English", Selected: true},
	}})
	if !strings.Contains(m.View(), "✓ #3  ru") || m.tracks.cursors[0] != 1 {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.tab != TabSearch || m.tracks.tab != 1 || !strings.Contains(m.View(), "✓ #5  English") {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.tracks.cursors[1] != 0 || m.tracks.groups[1][0].ID != 0 || m.tracks.groups[1][0].Selected {
		t.Fatal("expected subtitles off option")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.tracks != nil {
		t.Fatal("menu still open")
	}
}
