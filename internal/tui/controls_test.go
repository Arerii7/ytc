package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/player"
	"github.com/Arerii7/ytc/internal/storage"
)

func TestActionsMenuKeyboardMouseAndBatch(t *testing.T) {
	m, _ := libraryFixture(t, 0)
	m.str = getStrings("ru")
	m.width, m.height = 120, 35
	m.ui.Mouse = true
	m.searchItems = []models.VideoItem{
		{ID: "v1", Title: "Первый ролик", Channel: "Канал 1", ChannelID: "UC1", URL: "https://youtu.be/v1"},
		{ID: "v2", Title: "Второй ролик", Channel: "Канал 2", ChannelID: "UC2", URL: "https://youtu.be/v2"},
		{ID: "v3", Title: "Третий ролик", Channel: "Канал 3", ChannelID: "UC3", URL: "https://youtu.be/v3"},
		{ID: "v4", Title: "Четвёртый ролик", Channel: "Канал 4", ChannelID: "UC4", URL: "https://youtu.be/v4"},
		{ID: "v5", Title: "Пятый ролик", Channel: "Канал 5", ChannelID: "UC5", URL: "https://youtu.be/v5"},
	}
	m.cursors[TabSearch] = 2

	// Open with Russian 'ц' (maps to 'w') and check all expected video actions.
	pressRunes(m, "ц")
	if m.actions == nil {
		t.Fatal("actions menu did not open on Russian key")
	}
	var cmds []string
	for _, it := range m.actions.items {
		cmds = append(cmds, it.cmd)
	}
	for _, want := range []string{"enter", "a", "b", "d", "y", "c", "i", "C", "R"} {
		if !slices.Contains(cmds, want) {
			t.Fatalf("missing action %q in %v", want, cmds)
		}
	}
	// Closing with Esc keeps cursor on row 2 and executes nothing.
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.actions != nil || m.cursors[TabSearch] != 2 || len(m.bookmarks) != 0 {
		t.Fatalf("escape altered state: actions=%v cursor=%d bookmarks=%d", m.actions, m.cursors[TabSearch], len(m.bookmarks))
	}

	// Right-click on row 1 moves cursor to row 1 and opens menu.
	r := m.geometry().rows
	m.Update(tea.MouseMsg{X: r.x + 2, Y: r.y + 1, Action: tea.MouseActionPress, Button: tea.MouseButtonRight})
	if m.actions == nil || m.cursors[TabSearch] != 1 {
		t.Fatalf("right click failed: actions=%v cursor=%d", m.actions, m.cursors[TabSearch])
	}
	// Click outside modal closes menu without executing anything.
	m.Update(tea.MouseMsg{X: 0, Y: 0, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if m.actions != nil || m.cursors[TabSearch] != 1 || len(m.bookmarks) != 0 {
		t.Fatalf("outside click failed: actions=%v cursor=%d bookmarks=%d", m.actions, m.cursors[TabSearch], len(m.bookmarks))
	}

	// Disable mouse: right click must do nothing.
	m.ui.Mouse = false
	m.Update(tea.MouseMsg{X: r.x + 2, Y: r.y, Action: tea.MouseActionPress, Button: tea.MouseButtonRight})
	if m.actions != nil {
		t.Fatal("right click worked when mouse disabled")
	}

	// Execute bookmark action from menu via keyboard.
	pressRunes(m, "w")
	for i, it := range m.actions.items {
		if it.cmd == "b" {
			m.actions.cursor = i
			break
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.actions != nil || len(m.bookmarks) != 1 || m.bookmarks[0].ID != "v2" {
		t.Fatalf("menu bookmark failed: %+v", m.bookmarks)
	}

	// Multiple selection: actions menu shows count and batch actions.
	pressRunes(m, "V")
	pressRunes(m, "w")
	if m.actions == nil || !strings.Contains(m.actions.title, "Выбрано 5") {
		t.Fatalf("unexpected batch menu: %+v", m.actions)
	}
	view := ansi.Strip(m.View())
	for _, want := range []string{"Выбрано 5", "В очередь", "В закладки", "Скачать", "Отмена"} {
		if !strings.Contains(view, want) {
			t.Fatalf("batch menu missing %q:\n%s", want, view)
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if len(m.chosen.items) != 5 {
		t.Fatal("closing batch actions menu cleared selection")
	}
}

func TestBilingualPaletteAndSpeedSearch(t *testing.T) {
	m, _ := libraryFixture(t, 0)
	m.width, m.height = 120, 35
	m.searchItems = []models.VideoItem{{ID: "v1", Title: "Demo", ChannelID: "UC1"}}

	for _, lang := range []string{"ru", "en"} {
		m.str = getStrings(lang)
		// Open palette with Ctrl+P.
		m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
		if m.commands == nil {
			t.Fatalf("Ctrl+P did not open palette (%s)", lang)
		}
		for _, query := range []string{"скорость", "speed", "crjhjcnm"} {
			m.commands.query = query
			entries := m.commands.matchedEntries()
			var actions []string
			for _, e := range entries {
				if e.action != "" {
					actions = append(actions, e.action)
				}
			}
			for _, want := range []string{"<", ">", "backspace"} {
				if !slices.Contains(actions, want) {
					t.Fatalf("lang=%s query=%q missing %q in %v", lang, query, want, actions)
				}
			}
		}
		// Theme preview still works and Esc cancels it.
		m.commands.query = "theme nord"
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		if m.commands != nil || m.ui.Theme != "ytc" {
			t.Fatalf("theme preview cancel failed: %v %s", m.commands, m.ui.Theme)
		}
	}

	// Execute quality command from palette.
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	pressRunes(m, "quality 720p")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.commands != nil || m.cfg.Quality != "720" {
		t.Fatalf("palette quality failed: commands=%v quality=%s", m.commands, m.cfg.Quality)
	}
}

func TestContextualAndNarrowHints(t *testing.T) {
	m := sampleModel(t)
	m.str = getStrings("ru")
	m.width, m.height = 120, 35
	m.searchItems = []models.VideoItem{
		{ID: "1"}, {ID: "2"}, {ID: "3"}, {ID: "4"}, {ID: "5"},
	}

	// Select 5 videos -> exact batch hint bar.
	pressRunes(m, "V")
	got := ansi.Strip(m.hints())
	want := "Выбрано 5   a В очередь   b В закладки   d Скачать   Esc Отмена"
	if got != want {
		t.Fatalf("batch hints:\n got: %q\nwant: %q", got, want)
	}
	m.clearSelection()

	// Queue tab with >1 item shows J/K hints.
	m.tab = TabQueue
	m.queueItems = []models.VideoItem{{ID: "1"}, {ID: "2"}}
	queueHints := ansi.Strip(m.hints())
	if !strings.Contains(queueHints, "J ") || !strings.Contains(queueHints, "K ") || !strings.Contains(queueHints, "? Справка") {
		t.Fatalf("queue hints missing J/K/help: %q", queueHints)
	}

	// Narrow window preserves most important action + help shortcut.
	m.tab = TabSearch
	m.width = 40
	narrow := ansi.Strip(m.hints())
	if !strings.Contains(narrow, "Enter Играть") || !strings.Contains(narrow, "? Справка") {
		t.Fatalf("narrow hints missing primary action or help: %q", narrow)
	}
	if width(narrow) > m.width-1 {
		t.Fatalf("narrow hints overflow width %d: %d (%q)", m.width-1, width(narrow), narrow)
	}
}

func TestQualityMenuAndCycle(t *testing.T) {
	m := sampleModel(t)
	m.cfg.Quality = "1080"

	// Open quality list with Russian 'К' (maps to 'R').
	pressRunes(m, "К")
	if m.qualityMenu == nil {
		t.Fatal("quality menu did not open on Russian К")
	}
	if m.qualityMenu.levels[m.qualityMenu.cursor] != "1080" {
		t.Fatalf("initial quality cursor=%s, want 1080", m.qualityMenu.levels[m.qualityMenu.cursor])
	}
	// Move up to 720 and apply.
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.qualityMenu != nil || m.cfg.Quality != "720" {
		t.Fatalf("quality selection failed: menu=%v quality=%s", m.qualityMenu, m.cfg.Quality)
	}
	// Regular Q cycling still works.
	pressRunes(m, "Q")
	if m.cfg.Quality != "1080" {
		t.Fatalf("Q cycle failed: quality=%s", m.cfg.Quality)
	}
	// Open and cancel with Esc leaves quality unchanged.
	pressRunes(m, "R")
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.qualityMenu != nil || m.cfg.Quality != "1080" {
		t.Fatalf("Esc changed quality: menu=%v quality=%s", m.qualityMenu, m.cfg.Quality)
	}
}

func TestHelpSearchAndF1(t *testing.T) {
	m := sampleModel(t)
	m.str = getStrings("ru")
	m.width, m.height = 100, 30

	// Open help with F1.
	m.Update(tea.KeyMsg{Type: tea.KeyF1})
	if !m.showHelp {
		t.Fatal("F1 did not open help")
	}
	// Start search in help with Russian '.' (maps to '/').
	pressRunes(m, ".")
	if !m.helpSearch {
		t.Fatal("Russian '.' did not start help search")
	}
	// Type 'скорость' (including letters that are normally shortcuts).
	for _, r := range "скорость" {
		pressRunes(m, string(r))
	}
	if !m.showHelp || !m.helpSearch || m.helpQuery != "скорость" {
		t.Fatalf("help search input broken: show=%v search=%v query=%q", m.showHelp, m.helpSearch, m.helpQuery)
	}
	view := ansi.Strip(m.View())
	for _, want := range []string{"Медленнее", "Быстрее", "Обычная скорость"} {
		if !strings.Contains(view, want) {
			t.Fatalf("help search missing %q:\n%s", want, view)
		}
	}
	// Enter finishes typing while keeping filter.
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.helpSearch || m.helpQuery != "скорость" {
		t.Fatalf("enter in help search: search=%v query=%q", m.helpSearch, m.helpQuery)
	}
	// First Esc clears filter, second Esc closes help.
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if !m.showHelp || m.helpQuery != "" {
		t.Fatalf("first Esc: show=%v query=%q", m.showHelp, m.helpQuery)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.showHelp {
		t.Fatal("second Esc did not close help")
	}
}

func TestQueueReorderAndDeleteKeyInTUI(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "ytc.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.Default()
	cfg.PreviewProtocol = "none"
	ctrl := player.NewController(cfg, db)
	defer ctrl.Close()
	if err := ctrl.RestoreQueue(); err != nil {
		t.Fatal(err)
	}
	// Seed queue directly in DB and reload so RestoreQueue does not start mpv.
	seed := []models.VideoItem{
		{ID: "q1", Title: "One"},
		{ID: "q2", Title: "Two"},
		{ID: "q3", Title: "Three"},
	}
	if err := db.SaveQueue(seed); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.RestoreQueue(); err != nil {
		t.Fatal(err)
	}

	m := NewModel(cfg, db, nil, ctrl, Options{InitialTab: TabQueue})
	defer m.Close()
	m.width, m.height = 100, 30

	// Move first item down with J and Russian 'О'.
	pressRunes(m, "J")
	if m.cursors[TabQueue] != 1 || m.queueItems[1].ID != "q1" {
		t.Fatalf("J move down failed: cursor=%d items=%v", m.cursors[TabQueue], m.queueItems)
	}
	pressRunes(m, "О")
	if m.cursors[TabQueue] != 2 || m.queueItems[2].ID != "q1" {
		t.Fatalf("Russian О move down failed: cursor=%d items=%v", m.cursors[TabQueue], m.queueItems)
	}
	// Move back up with Russian 'Л' (maps to K).
	pressRunes(m, "Л")
	if m.cursors[TabQueue] != 1 || m.queueItems[1].ID != "q1" {
		t.Fatalf("Russian Л move up failed: cursor=%d items=%v", m.cursors[TabQueue], m.queueItems)
	}
	// Verify persisted order in SQLite.
	saved, err := db.LoadQueue()
	if err != nil || len(saved) != 3 || saved[0].ID != "q2" || saved[1].ID != "q1" || saved[2].ID != "q3" {
		t.Fatalf("persisted queue mismatch: %v (%v)", saved, err)
	}

	// Delete key removes current item from queue.
	m.Update(tea.KeyMsg{Type: tea.KeyDelete})
	if len(m.queueItems) != 2 || m.queueItems[0].ID != "q2" || m.queueItems[1].ID != "q3" {
		t.Fatalf("Delete failed on queue: %v", m.queueItems)
	}
}

func TestCustomKeymapReflectedEverywhereAndNoInputHijack(t *testing.T) {
	m := sampleModel(t)
	m.str = getStrings("ru")
	if err := os.WriteFile(filepath.Join(m.cfg.Dir(), "keymap.toml"), []byte(`
[video]
bookmark = ["B"]

[interface]
actions = ["o"]
help = ["f1"]
`), 0600); err != nil {
		t.Fatal(err)
	}
	u, err := m.cfg.Resolve("", "")
	if err != nil {
		t.Fatal(err)
	}
	m.apply(u)

	// Custom key opens actions menu and shows rebound bookmark key 'B'.
	pressRunes(m, "o")
	if m.actions == nil {
		t.Fatal("rebound actions key 'o' did not open menu")
	}
	menuView := ansi.Strip(m.View())
	if !strings.Contains(menuView, "Закладка") || !strings.Contains(menuView, " B ") {
		t.Fatalf("rebound key missing in actions menu:\n%s", menuView)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Hints show rebound F1 and B.
	hintView := ansi.Strip(m.hints())
	if !strings.Contains(hintView, "F1 Справка") || !strings.Contains(hintView, "B Закладка") {
		t.Fatalf("rebound keys missing in hints: %q", hintView)
	}

	// Help reflects rebound keys and finds them by search.
	m.Update(tea.KeyMsg{Type: tea.KeyF1})
	m.helpQuery = "f1"
	helpView := ansi.Strip(m.View())
	if !strings.Contains(helpView, "Справка") {
		t.Fatalf("rebound key missing in help:\n%s", helpView)
	}
	m.closeHelp()

	// Additional keys map cleanly and never hijack search input.
	if m.action("left") != "[" || m.action("right") != "]" || m.action("delete") != "x" || m.action("ctrl+p") != ":" || m.action("=") != "+" || m.action("backspace") != "backspace" || m.action(".") != "/" {
		t.Fatal("additional shortcut mappings broken")
	}
	pressRunes(m, ".")
	if !m.searchMode {
		t.Fatal("Russian '.' did not open search")
	}
	pressRunes(m, "ab")
	m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	pressRunes(m, "x")
	if m.input.Value() != "axb" {
		t.Fatalf("left arrow hijacked search input: %q", m.input.Value())
	}
}
