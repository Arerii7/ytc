package tui

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Arerii7/ytc/internal/config"
)

func (m *Model) action(key string) string {
	if key == " " {
		key = "space"
	}
	if key == "ctrl+c" || key == "esc" || len(key) == 1 && key[0] >= '1' && key[0] <= '8' {
		return key
	}
	// Explicit bindings, including Cyrillic ones, always win.
	if cmd := m.boundAction(key); cmd != "" {
		return cmd
	}
	if mapped := shortcutKey(key); mapped != key {
		return m.boundAction(mapped)
	}
	return ""
}

func (m *Model) boundAction(key string) string {
	for cmd, keys := range m.ui.Keys {
		if slices.Contains(keys, key) {
			return cmd
		}
	}
	return ""
}

func (m *Model) key(cmd string) string {
	if keys := m.ui.Keys[cmd]; len(keys) > 0 {
		return keys[0]
	}
	return cmd
}

func (m *Model) modal(title string, w int, lines []string) string {
	w = min(w, m.width)
	h := min(m.height, len(lines)+2)
	box := rect{(m.width - w) / 2, (m.height - h) / 2, w, h}
	content := m.panel(box, m.geometry().border, title, true, lines)
	screen := make([]string, m.height)
	for i := range screen {
		screen[i] = spaces(m.width)
	}
	for i, s := range content {
		screen[box.y+i] = spaces(box.x) + s + spaces(m.width-w-box.x)
	}
	return m.screen(screen)
}

func (m *Model) helpRows() []string {
	var rows []string
	last := ""
	group := 0
	for _, b := range config.Bindings {
		name, _, _ := strings.Cut(b.Action, ".")
		if name != last {
			rows = append(rows, m.paint("accent", " "+m.str.headings[group]))
			group++
			last = name
		}
		cmd := b.Command()
		keys := strings.Join(m.ui.Keys[cmd], " / ")
		if cmd == "tab" {
			keys += " / 1–8"
		}
		if cmd == "q" {
			keys += " / ctrl+c"
		}
		rows = append(rows, " "+m.paint("secondary", padRight(keys, min(22, max(6, m.width/3))))+" "+m.str.actions[cmd])
	}
	return rows
}

func (m *Model) renderHelp() string {
	rows := m.helpRows()
	n := max(1, m.height-6)
	start := min(m.helpOffset, max(0, len(rows)-n))
	lines := append(rows[start:min(start+n, len(rows))], "", m.paint("muted", " "+strings.Replace(m.str.helpHint, "?", m.key("?"), 1)))
	return m.modal(fmt.Sprintf("%s  %d/%d", m.str.help, start+1, len(rows)), 72, lines)
}

func (m *Model) helpKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	n := max(1, m.height-6)
	switch shortcutKey(k.String()) {
	case "ctrl+c":
		return m, tea.Quit
	case "j", "down":
		m.helpOffset++
	case "k", "up":
		m.helpOffset--
	case "pgdown", "tab":
		m.helpOffset += n
	case "pgup", "shift+tab":
		m.helpOffset -= n
	case "g":
		m.helpOffset = 0
	case "G":
		m.helpOffset = len(m.helpRows())
	default:
		if m.action(k.String()) == "q" {
			return m, tea.Quit
		}
		m.showHelp = false
		m.helpOffset = 0
	}
	m.helpOffset = max(0, min(m.helpOffset, len(m.helpRows())-n))
	return m, nil
}

type commandMenu struct {
	original themeStyles
	previews map[string]themeStyles
	items    []string
	query    string
	cursor   int
	err      error
}

func (c *commandMenu) matches() []string {
	if c.query == "" {
		return c.items
	}
	matches := c.matchQuery(c.query)
	if len(matches) == 0 {
		if mapped := commandQuery(c.query); mapped != c.query {
			return c.matchQuery(mapped)
		}
	}
	return matches
}

func (c *commandMenu) matchQuery(query string) []string {
	query = strings.ToLower(query)
	var results []string
	for _, item := range c.items {
		if strings.EqualFold(item, query) {
			return []string{item}
		}
		if strings.Contains(strings.ToLower(item), query) {
			results = append(results, item)
		}
	}
	return results
}

func (m *Model) openCommands() (tea.Model, tea.Cmd) {
	c := &commandMenu{original: m.styles, previews: make(map[string]themeStyles)}
	for _, kind := range []string{"themes", "layouts"} {
		for _, name := range m.cfg.Names(kind) {
			c.items = append(c.items, strings.TrimSuffix(kind, "s")+" "+name)
		}
	}
	c.items = append(c.items, "toggle sidebar", "toggle preview", "toggle hints", "toggle mouse", "save", "reload", "clear-searches", "help", "quit")
	m.commands = c
	return m, nil
}

func (m *Model) renderCommands() string {
	c := m.commands
	lines := []string{m.paint("accent", " : "+c.query+m.glyph("▏", "|")), ""}
	items := c.matches()
	n := min(12, max(1, m.height-9))
	start := max(0, min(c.cursor-n/2, len(items)-n))
	for i := start; i < min(start+n, len(items)); i++ {
		label := "   " + items[i]
		if i == c.cursor {
			label = m.paint("selected", padRight(" > "+items[i], min(56, m.width-2)))
		}
		lines = append(lines, label)
	}
	if len(items) == 0 {
		lines = append(lines, m.str.noResults)
	}
	if c.err != nil {
		lines = append(lines, m.paint("error", clean(c.err.Error())))
	}
	lines = append(lines, m.paint("secondary", m.glyph(" ━━━━━━━ ", " ------- "))+m.paint("success", m.glyph(" ✓ ", " + "))+m.paint("warning", m.glyph(" ★ ", " * "))+m.paint("error", " ! "), " Enter "+m.str.apply+"   Esc "+m.str.close)
	return m.modal(m.str.commands, 58, lines)
}

func (m *Model) commandKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	c := m.commands
	switch k.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.styles = c.original
		m.commands = nil
		return m, nil
	case "up", "shift+tab":
		c.cursor--
	case "down", "tab":
		c.cursor++
	case "backspace", "ctrl+h":
		if r := []rune(c.query); len(r) > 0 {
			c.query = string(r[:len(r)-1])
		}
		c.cursor = 0
	case "enter":
		items := c.matches()
		if len(items) == 0 {
			return m, nil
		}
		item := items[c.cursor]
		m.styles = c.original
		verb, arg, _ := strings.Cut(item, " ")
		var next config.Settings
		var err error
		switch verb {
		case "theme":
			next = m.ui
			next.Theme = arg
			next.Colors, err = m.cfg.ThemeColors(arg)
		case "layout":
			next, err = m.cfg.Resolve(m.ui.Theme, arg)
		case "clear-searches":
			if m.store != nil {
				if err := m.store.ClearSearches(); err != nil {
					c.err = err
					return m, nil
				}
			}
			m.nav.queries = nil
			m.nav.queryIndex = 0
			m.commands = nil
			m.notify(m.str.searchCleared)
			return m, nil
		case "save":
			if err := m.cfg.SaveAppearance(m.ui.Theme, m.ui.Layout); err != nil {
				c.err = fmt.Errorf("%s %w", m.str.saveError, err)
				return m, nil
			}
			m.cfg.UI = maps.Clone(m.cfg.UI)
			if m.cfg.UI == nil {
				m.cfg.UI = map[string]any{}
			}
			m.cfg.UI["theme"], m.cfg.UI["layout"] = m.ui.Theme, m.ui.Layout
			m.commands = nil
			m.notify(fmt.Sprintf(m.str.savedFmt, m.ui.Theme, m.ui.Layout))
			return m, nil
		case "reload":
			var cfg config.Config
			path := m.cfg.Path
			if path == "" {
				path = config.ConfigPath()
			}
			cfg, err = config.LoadFile(path, false)
			if err == nil {
				next, err = cfg.Resolve(m.cliTheme, m.cliLayout)
			}
			if err == nil {
				m.cfg.UI = cfg.UI
				m.str = getStrings(config.ResolveLanguage(cfg.Language))
				m.input.Placeholder = m.str.searchHint
				m.input.Width = max(1, m.width-10-width(next.Keys["/"][0]))
				m.notify(m.str.loaded)
			}
		case "toggle":
			m.commands = nil
			return m.toggle(arg)
		case "help":
			m.commands = nil
			return m.navigate("?")
		case "quit":
			return m, tea.Quit
		}
		if err != nil {
			c.err = err
			return m, nil
		}
		m.commands = nil
		return m.apply(next)
	default:
		if k.Type == tea.KeyRunes || k.Type == tea.KeySpace {
			c.query += clean(string(k.Runes))
			if k.Type == tea.KeySpace && len(k.Runes) == 0 {
				c.query += " "
			}
			c.cursor = 0
		}
	}
	items := c.matches()
	c.cursor = max(0, min(c.cursor, len(items)-1))
	m.styles = c.original
	c.err = nil
	if len(items) > 0 && strings.HasPrefix(items[c.cursor], "theme ") {
		name := strings.TrimPrefix(items[c.cursor], "theme ")
		// Cache only successful previews for the lifetime of the menu.
		// Enter reads the file again so edits and errors are not hidden.
		if c.previews[name] == nil {
			colors, err := m.cfg.ThemeColors(name)
			if err != nil {
				c.err = err
				return m, nil
			}
			c.previews[name] = m.themeStyles(colors)
		}
		m.styles = c.previews[name]
	}
	return m, nil
}

func (m *Model) toggle(what string) (tea.Model, tea.Cmd) {
	u := m.ui
	switch what {
	case "sidebar":
		if u.Navigation.Position == "top" {
			u.Navigation.Position = "sidebar"
		} else {
			u.Navigation.Position = "top"
		}
	case "preview":
		u.Preview.Enabled = !u.Preview.Enabled
	case "hints":
		u.Status.ShowHints = !u.Status.ShowHints
	case "mouse":
		u.Mouse = !u.Mouse
	}
	model, cmd := m.apply(u)
	if what == "sidebar" && m.geometry().side.w == 0 {
		if u.Navigation.Position == "top" {
			m.notify(m.str.sidebarOff)
		} else {
			m.notify(fmt.Sprintf(m.str.sidebarDeferred, sidebarMinWidth, sidebarMinHeight))
		}
	}
	return model, cmd
}

func (m *Model) apply(u config.Settings) (tea.Model, tea.Cmd) {
	before := m.geometry().preview
	mouse := m.ui.Mouse
	m.ui = u
	m.rowCache = nil
	m.styles = m.themeStyles(m.ui.Colors)
	m.clampCursor()
	m.clampDetails()
	var cmds []tea.Cmd
	if before != m.geometry().preview {
		m.previewEpoch++
		m.clearPreviews()
		cmds = append(cmds, m.maybeRenderPreviewCmd())
	}
	if mouse != u.Mouse {
		if u.Mouse {
			cmds = append(cmds, tea.EnableMouseCellMotion)
		} else {
			cmds = append(cmds, tea.DisableMouse)
		}
	}
	return m, tea.Batch(cmds...)
}
