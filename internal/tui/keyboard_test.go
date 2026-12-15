package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/player"
)

func TestRussianShortcuts(t *testing.T) {
	m := sampleModel(t)
	for ru, en := range map[string]string{
		"о": "j", "л": "k", "п": "g", "П": "G", "Д": "L", "к": "r", "а": "f", "Р": "H",
		"ф": "a", "Ф": "A", "ч": "x", "и": "b", "Ы": "S", "с": "c", "в": "d", "ш": "i", "С": "C",
		"х": "[", "ъ": "]", "т": "n", "ы": "s", "Й": "Q", "Е": "T", "ь": "m", "Ж": ":", "з": "p", "й": "q", ".": "/", ",": "?",
	} {
		if got := m.action(ru); got != en || m.action(en) != en {
			t.Errorf("%q gives %q, want %q", ru, got, en)
		}
	}
	m.ui.Keys["b"] = []string{"о"}
	m.ui.Keys["j"] = []string{"u", "down"}
	if m.action("о") != "b" || m.action("г") != "j" || m.action("j") != "" || m.action("и") != "" {
		t.Fatal("keymap precedence")
	}
	for _, msg := range []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune("й"), Paste: true},
		{Type: tea.KeyRunes, Runes: []rune("й"), Alt: true},
		{Type: tea.KeyRunes, Runes: []rune("ой")},
	} {
		if m.action(msg.String()) != "" {
			t.Fatalf("unexpected shortcut %q", msg.String())
		}
	}
}

func TestRussianNavigationAndInput(t *testing.T) {
	m := sampleModel(t)
	pressRunes(m, "о")
	if m.cursors[TabSearch] != 1 {
		t.Fatal("cursor did not move")
	}
	pressRunes(m, ",")
	pressRunes(m, "о")
	if !m.showHelp || m.helpOffset != 1 {
		t.Fatal("help navigation")
	}
	pressRunes(m, ",")
	pressRunes(m, ".")
	if !m.searchMode {
		t.Fatal("search shortcut")
	}
	const text = "Привет, мир. ЙЦУКЕН!"
	for _, r := range text {
		pressRunes(m, string(r))
	}
	if m.input.Value() != text {
		t.Fatalf("search changed: %q", m.input.Value())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	pressRunes(m, "Ж")
	if m.commands == nil {
		t.Fatal("command palette")
	}
	pressRunes(m, "ыфму")
	if items := m.commands.matches(); len(items) != 1 || items[0] != "save" {
		t.Fatal(items)
	}
}

func TestRussianModalKeys(t *testing.T) {
	m := sampleModel(t)
	m.details = &detailPanel{chapters: true, data: models.VideoDetails{Chapters: []models.Chapter{{}, {}}}}
	pressRunes(m, "о")
	if m.details.chapter != 1 {
		t.Fatal("chapter selection")
	}
	pressRunes(m, "ш")
	if m.details.chapters {
		t.Fatal("description shortcut")
	}
	pressRunes(m, "й")
	if m.details != nil {
		t.Fatal("close details")
	}
	m.tracks = newTrackMenu(player.TrackList{})
	pressRunes(m, "д")
	if m.tracks.tab != 1 {
		t.Fatal("track navigation")
	}
	pressRunes(m, "Е")
	if m.tracks != nil {
		t.Fatal("close tracks")
	}
}
