package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type actionItem struct {
	cmd   string
	label string
}

type actionsMenu struct {
	title  string
	items  []actionItem
	cursor int
}

type qualityMenu struct {
	levels []string
	cursor int
}

var qualityPresets = []string{"360", "480", "720", "1080", "1440", "2160", "best"}

func (m *Model) displayKey(cmd string) string {
	name := m.key(cmd)
	switch {
	case name == "enter", name == "tab", name == "space", name == "esc", name == "backspace", name == "delete":
		return strings.ToUpper(name[:1]) + name[1:]
	case name == "shift+tab":
		return "Shift+Tab"
	case name == "alt+left":
		return "Alt+←"
	case name == "alt+right":
		return "Alt+→"
	case name == "left":
		return "←"
	case name == "right":
		return "→"
	case name == "up":
		return "↑"
	case name == "down":
		return "↓"
	case strings.HasPrefix(name, "ctrl+") && len(name) == 6:
		return "Ctrl+" + strings.ToUpper(name[5:])
	case len(name) >= 2 && name[0] == 'f' && name[1] >= '1' && name[1] <= '9':
		return strings.ToUpper(name)
	default:
		return name
	}
}

func (m *Model) actionLabel(cmd string) string {
	switch cmd {
	case "enter":
		if m.tab == TabSubscriptions {
			return m.str.open
		}
		if v, ok := m.selectedVideo(); ok && v.IsPlaylist {
			return m.str.open
		}
	case "b":
		if len(m.chosen.items) > 0 {
			return m.str.batchBookmark
		}
	case "esc":
		if len(m.chosen.items) > 0 {
			return m.str.cancel
		}
	}
	return m.str.actions[cmd]
}

func (m *Model) contextActions() (string, []actionItem) {
	add := func(cmds ...string) []actionItem {
		items := make([]actionItem, 0, len(cmds))
		for _, cmd := range cmds {
			items = append(items, actionItem{cmd: cmd, label: m.actionLabel(cmd)})
		}
		return items
	}
	if n := len(m.chosen.items); n > 0 {
		return fmt.Sprintf(m.str.selectedFmt, n), add("a", "b", "d", "esc")
	}
	if m.tab == TabSubscriptions {
		if m.currentLen() == 0 {
			return "", nil
		}
		sub := m.subscriptions[m.cursors[m.tab]]
		title := clean(sub.ChannelName)
		if title == "" {
			title = m.str.actionsTitle
		}
		return title, add("enter", "x", "r")
	}
	v, ok := m.selectedVideo()
	if !ok {
		return "", nil
	}
	title := m.str.actionsTitle
	if clean(v.Title) != "" {
		title = m.str.actionsTitle + " · " + truncate(v.Title, 32)
	}
	if v.IsPlaylist {
		cmds := []string{"enter", "A", "y"}
		if v.ChannelID != "" {
			cmds = append(cmds, "c", "S")
		}
		return title, add(cmds...)
	}
	cmds := []string{"enter", "a"}
	if m.tab == TabQueue {
		if m.cursors[TabQueue] > 0 {
			cmds = append(cmds, "K")
		}
		if m.cursors[TabQueue]+1 < len(m.queueItems) {
			cmds = append(cmds, "J")
		}
		cmds = append(cmds, "x")
	}
	cmds = append(cmds, "b", "d", "y")
	if m.playerState.Active {
		cmds = append(cmds, "Y")
	}
	if v.ChannelID != "" {
		cmds = append(cmds, "c", "S")
	}
	cmds = append(cmds, "i", "C")
	if m.tab == TabPlaylist && len(m.playlist.Items) > 0 {
		cmds = append(cmds, "A")
	}
	cmds = append(cmds, "R")
	return title, add(cmds...)
}

func (m *Model) openActions() {
	title, items := m.contextActions()
	if len(items) == 0 {
		return
	}
	m.actions = &actionsMenu{title: title, items: items}
}

func (m *Model) actionsBox() (box rect, start, count int) {
	menu := m.actions
	count = min(len(menu.items), max(1, min(14, m.height-6)))
	start = max(0, min(menu.cursor-count/2, len(menu.items)-count))
	w := min(58, m.width)
	h := min(m.height, count+4)
	box = rect{(m.width - w) / 2, (m.height - h) / 2, w, h}
	return box, start, count
}

func (m *Model) renderActionsMenu() string {
	menu := m.actions
	box, start, count := m.actionsBox()
	innerW := max(1, box.w-2*m.geometry().border)
	lines := make([]string, 0, count+2)
	for i := start; i < start+count; i++ {
		item := menu.items[i]
		key := m.displayKey(item.cmd)
		if i == menu.cursor {
			row := apart(" › "+item.label, key+" ", innerW)
			lines = append(lines, m.paint("selected", row))
		} else {
			left := "   " + item.label
			right := m.paint("secondary", key+" ")
			lines = append(lines, apart(left, right, innerW))
		}
	}
	lines = append(lines, "", m.paint("muted", " "+truncate(m.str.actionsHint, max(1, innerW-1))))
	return m.modal(menu.title, box.w, lines)
}

func (m *Model) actionsKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	menu := m.actions
	raw := msg.String()
	if raw == "ctrl+c" {
		return m, tea.Quit
	}
	if raw == "esc" || m.action(raw) == "w" || m.action(raw) == "q" {
		m.actions = nil
		return m, nil
	}
	switch shortcutKey(raw) {
	case "j", "down", "tab":
		if menu.cursor+1 < len(menu.items) {
			menu.cursor++
		} else {
			menu.cursor = 0
		}
	case "k", "up", "shift+tab":
		if menu.cursor > 0 {
			menu.cursor--
		} else {
			menu.cursor = len(menu.items) - 1
		}
	case "g", "home":
		menu.cursor = 0
	case "G", "end":
		menu.cursor = max(0, len(menu.items)-1)
	case "enter":
		if len(menu.items) == 0 {
			m.actions = nil
			return m, nil
		}
		cmd := menu.items[menu.cursor].cmd
		m.actions = nil
		return m.navigate(cmd)
	}
	return m, nil
}

func (m *Model) openQualityMenu() {
	current := strings.TrimSuffix(m.cfg.Quality, "p")
	levels := append([]string(nil), qualityPresets...)
	if current != "" && !slices.Contains(levels, current) {
		levels = append([]string{current}, levels...)
	}
	cursor := max(0, slices.Index(levels, current))
	m.qualityMenu = &qualityMenu{levels: levels, cursor: cursor}
}

func (m *Model) qualityBox() (box rect, start, count int) {
	menu := m.qualityMenu
	count = min(len(menu.levels), max(1, min(12, m.height-6)))
	start = max(0, min(menu.cursor-count/2, len(menu.levels)-count))
	w := min(44, m.width)
	h := min(m.height, count+4)
	box = rect{(m.width - w) / 2, (m.height - h) / 2, w, h}
	return box, start, count
}

func (m *Model) renderQualityMenu() string {
	menu := m.qualityMenu
	box, start, count := m.qualityBox()
	innerW := max(1, box.w-2*m.geometry().border)
	current := strings.TrimSuffix(m.cfg.Quality, "p")
	lines := make([]string, 0, count+2)
	for i := start; i < start+count; i++ {
		q := menu.levels[i]
		marker := "  "
		if q == current {
			marker = m.glyph("✓ ", "* ")
		}
		label := padRight(marker+qualityLabel(q), max(1, innerW-2))
		if i == menu.cursor {
			lines = append(lines, m.paint("selected", "› "+label))
		} else {
			lines = append(lines, "  "+label)
		}
	}
	lines = append(lines, "", m.paint("muted", " "+truncate(m.str.qualityHint, max(1, innerW-1))))
	return m.modal(m.str.qualityTitle, box.w, lines)
}

func (m *Model) qualityKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	menu := m.qualityMenu
	raw := msg.String()
	if raw == "ctrl+c" {
		return m, tea.Quit
	}
	if raw == "esc" || m.action(raw) == "R" || m.action(raw) == "q" {
		m.qualityMenu = nil
		return m, nil
	}
	switch shortcutKey(raw) {
	case "j", "down", "tab":
		if menu.cursor+1 < len(menu.levels) {
			menu.cursor++
		} else {
			menu.cursor = 0
		}
	case "k", "up", "shift+tab":
		if menu.cursor > 0 {
			menu.cursor--
		} else {
			menu.cursor = len(menu.levels) - 1
		}
	case "g", "home":
		menu.cursor = 0
	case "G", "end":
		menu.cursor = max(0, len(menu.levels)-1)
	case "enter":
		if len(menu.levels) > 0 {
			q := menu.levels[menu.cursor]
			m.qualityMenu = nil
			m.setQuality(q)
			return m, nil
		}
		m.qualityMenu = nil
	}
	return m, nil
}
