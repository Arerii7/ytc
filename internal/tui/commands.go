package tui

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Arerii7/ytc/internal/config"
)

var (
	ruStrings = getStrings("ru")
	enStrings = getStrings("en")
)

var actionKeywords = map[string]string{
	"alt+left":  "назад история back history",
	"alt+right": "вперёд история forward history",
	"v":         "выделить выбрать select mark",
	"V":         "выделить все выбрать select all batch",
	"esc":       "отмена снять выделение cancel clear selection",
	"y":         "копировать ссылку url link copy",
	"Y":         "копировать ссылку таймкод позиция timestamp copy link",
	"<":         "скорость замедление медленнее speed slower slow",
	">":         "скорость ускорение быстрее speed faster fast",
	"backspace": "скорость сброс обычная нормальная 1x speed reset normal",
	"/":         "поиск найти search find",
	"L":         "загрузить ещё пагинация load more",
	"r":         "обновить перезагрузить refresh reload rss",
	"f":         "фильтр сортировка filter sort",
	"H":         "shorts шортсы короткие",
	"enter":     "играть воспроизвести открыть play open",
	"a":         "очередь добавить queue enqueue",
	"A":         "плейлист очередь playlist queue all",
	"J":         "очередь ниже вниз переместить queue move down",
	"K":         "очередь выше вверх переместить queue move up",
	"x":         "удалить убрать отписаться remove delete unsubscribe",
	"b":         "закладка избранное bookmark",
	"S":         "подписка подписаться отписаться subscribe channel",
	"c":         "канал открыть channel",
	"d":         "скачать загрузить download",
	"i":         "описание информация description info details",
	"C":         "главы таймкоды chapters",
	"space":     "пауза продолжить воспроизведение pause resume toggle",
	"[":         "перемотка назад seek backward rewind",
	"]":         "перемотка вперёд seek forward",
	"+":         "громкость громче звук volume up louder",
	"-":         "громкость тише звук volume down quieter",
	"n":         "следующее очередь next track",
	"s":         "стоп остановить плеер stop playback",
	"Q":         "качество разрешение цикл quality resolution cycle",
	"R":         "качество разрешение выбрать список quality resolution menu choose",
	"T":         "дорожки аудио субтитры озвучка tracks audio subtitles",
	"m":         "аудио видео режим audio video mode",
	"w":         "действия меню контекст actions menu",
	":":         "палитра команд команды command palette",
	"\\":        "боковая панель сайдбар sidebar",
	"p":         "превью обложка картинка preview thumbnail",
	"?":         "справка помощь клавиши help shortcuts",
	"q":         "выход закрыть quit exit",
}

func (m *Model) actionSearchText(cmd, bindingName string) string {
	var parts []string
	if bindingName != "" {
		parts = append(parts, bindingName)
	}
	if s := ruStrings.actions[cmd]; s != "" {
		parts = append(parts, s)
	}
	if s := enStrings.actions[cmd]; s != "" {
		parts = append(parts, s)
	}
	if kw := actionKeywords[cmd]; kw != "" {
		parts = append(parts, kw)
	}
	if keys := m.ui.Keys[cmd]; len(keys) > 0 {
		parts = append(parts, strings.Join(keys, " "))
	}
	if dk := m.displayKey(cmd); dk != "" {
		parts = append(parts, dk)
	}
	return strings.ToLower(strings.Join(parts, " "))
}

func queryVariants(query string) []string {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil
	}
	variants := []string{strings.ToLower(q)}
	if mapped := strings.ToLower(commandQuery(q)); mapped != variants[0] {
		variants = append(variants, mapped)
	}
	if mapped := strings.ToLower(russianQuery(q)); !slices.Contains(variants, mapped) {
		variants = append(variants, mapped)
	}
	return variants
}

func matchesTokens(haystack, query string) bool {
	tokens := strings.Fields(query)
	if len(tokens) == 0 {
		return true
	}
	for _, tok := range tokens {
		if !strings.Contains(haystack, tok) {
			return false
		}
	}
	return true
}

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
	variants := queryVariants(m.helpQuery)
	var rows []string
	var groupRows []string
	last := ""
	group := 0
	keyWidth := min(22, max(6, m.width/3))

	flush := func(heading string) {
		if len(groupRows) == 0 {
			return
		}
		rows = append(rows, m.paint("accent", " "+heading))
		rows = append(rows, groupRows...)
		groupRows = groupRows[:0]
	}

	var currentHeading string
	for _, b := range config.Bindings {
		name, _, _ := strings.Cut(b.Action, ".")
		if name != last {
			flush(currentHeading)
			currentHeading = m.str.headings[group]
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
		if len(variants) > 0 {
			haystack := m.actionSearchText(cmd, b.Action) + " " + strings.ToLower(keys)
			matched := false
			for _, v := range variants {
				if matchesTokens(haystack, v) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		groupRows = append(groupRows, " "+m.paint("secondary", padRight(keys, keyWidth))+" "+m.str.actions[cmd])
	}
	flush(currentHeading)
	if len(rows) == 0 {
		return []string{" " + m.str.noResults}
	}
	return rows
}

func (m *Model) helpPageSize() int {
	if m.helpSearch || m.helpQuery != "" {
		return max(1, m.height-8)
	}
	return max(1, m.height-6)
}

func (m *Model) renderHelp() string {
	rows := m.helpRows()
	n := m.helpPageSize()
	start := min(m.helpOffset, max(0, len(rows)-n))
	var lines []string
	if m.helpSearch {
		lines = append(lines, m.paint("accent", " "+m.key("/")+" "+m.helpQuery+m.glyph("▏", "|")), "")
	} else if m.helpQuery != "" {
		lines = append(lines, m.paint("secondary", " "+m.key("/")+" "+m.helpQuery), "")
	}
	lines = append(lines, rows[start:min(start+n, len(rows))]...)
	hint := strings.NewReplacer("?", m.displayKey("?"), "/", m.displayKey("/")).Replace(m.str.helpHint)
	if m.helpSearch {
		hint = m.str.helpSearchHint
	}
	lines = append(lines, "", m.paint("muted", " "+hint))
	return m.modal(fmt.Sprintf("%s  %d/%d", m.str.help, min(start+1, len(rows)), len(rows)), 72, lines)
}

func (m *Model) closeHelp() {
	m.showHelp = false
	m.helpOffset = 0
	m.helpSearch = false
	m.helpQuery = ""
}

func (m *Model) helpKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	n := m.helpPageSize()
	raw := k.String()
	if m.helpSearch {
		switch raw {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			if m.helpQuery != "" {
				m.helpQuery = ""
				m.helpOffset = 0
			}
			m.helpSearch = false
			return m, nil
		case "enter":
			m.helpSearch = false
			return m, nil
		case "up":
			m.helpOffset--
		case "down":
			m.helpOffset++
		case "pgdown":
			m.helpOffset += n
		case "pgup":
			m.helpOffset -= n
		case "backspace", "ctrl+h":
			if r := []rune(m.helpQuery); len(r) > 0 {
				m.helpQuery = string(r[:len(r)-1])
			}
			m.helpOffset = 0
		default:
			if k.Type == tea.KeyRunes || k.Type == tea.KeySpace {
				m.helpQuery += clean(string(k.Runes))
				if k.Type == tea.KeySpace && len(k.Runes) == 0 {
					m.helpQuery += " "
				}
				m.helpOffset = 0
			}
		}
		m.helpOffset = max(0, min(m.helpOffset, len(m.helpRows())-n))
		return m, nil
	}
	if raw == "ctrl+c" {
		return m, tea.Quit
	}
	if raw == "esc" {
		if m.helpQuery != "" {
			m.helpQuery = ""
			m.helpOffset = 0
			return m, nil
		}
		m.closeHelp()
		return m, nil
	}
	if m.action(raw) == "/" {
		m.helpSearch = true
		return m, nil
	}
	if m.action(raw) == "?" {
		m.closeHelp()
		return m, nil
	}
	switch shortcutKey(raw) {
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
		if m.action(raw) == "q" {
			return m, tea.Quit
		}
		m.closeHelp()
		return m, nil
	}
	m.helpOffset = max(0, min(m.helpOffset, len(m.helpRows())-n))
	return m, nil
}

type paletteEntry struct {
	label  string
	right  string
	cmd    string
	action string
	search string
}

type commandMenu struct {
	original themeStyles
	previews map[string]themeStyles
	entries  []paletteEntry
	query    string
	cursor   int
	err      error
}

func (c *commandMenu) matchedEntries() []paletteEntry {
	if strings.TrimSpace(c.query) == "" {
		return c.entries
	}
	for _, variant := range queryVariants(c.query) {
		if matches := c.matchEntries(variant); len(matches) > 0 {
			return matches
		}
	}
	return nil
}

func (c *commandMenu) matchEntries(query string) []paletteEntry {
	for _, item := range c.entries {
		if strings.EqualFold(item.label, query) || (item.cmd != "" && strings.EqualFold(item.cmd, query)) {
			return []paletteEntry{item}
		}
	}
	var results []paletteEntry
	for _, item := range c.entries {
		if matchesTokens(item.search, query) {
			results = append(results, item)
		}
	}
	return results
}

func (c *commandMenu) matches() []string {
	entries := c.matchedEntries()
	items := make([]string, len(entries))
	for i, e := range entries {
		items[i] = e.label
	}
	return items
}

func (m *Model) openCommands() (tea.Model, tea.Cmd) {
	c := &commandMenu{original: m.styles, previews: make(map[string]themeStyles)}
	addCmd := func(cmd, extra string) {
		c.entries = append(c.entries, paletteEntry{
			label:  cmd,
			cmd:    cmd,
			search: strings.ToLower(cmd + " " + extra),
		})
	}
	for _, name := range m.cfg.Names("themes") {
		addCmd("theme "+name, "тема оформление")
	}
	for _, name := range m.cfg.Names("layouts") {
		addCmd("layout "+name, "макет компоновка интерфейс")
	}
	for _, q := range qualityPresets {
		addCmd("quality "+q, "качество разрешение "+qualityLabel(q))
	}
	addCmd("toggle sidebar", "боковая панель сайдбар переключить")
	addCmd("toggle preview", "превью обложка переключить")
	addCmd("toggle hints", "подсказки переключить")
	addCmd("toggle mouse", "мышь переключить")
	addCmd("save", "сохранить настройки")
	addCmd("reload", "перезагрузить обновить настройки конфиг")
	addCmd("clear-searches", "очистить историю поиска запросы")
	addCmd("help", "справка помощь клавиши")
	addCmd("quit", "выход закрыть")

	seen := map[string]bool{}
	addAction := func(cmd, label string) {
		if cmd == "" || seen[cmd] {
			return
		}
		seen[cmd] = true
		if label == "" {
			label = m.actionLabel(cmd)
		}
		if label == "" {
			return
		}
		bindingName := ""
		for _, b := range config.Bindings {
			if b.Command() == cmd {
				bindingName = b.Action
				break
			}
		}
		c.entries = append(c.entries, paletteEntry{
			label:  label,
			right:  m.displayKey(cmd),
			action: cmd,
			search: strings.ToLower(label) + " " + m.actionSearchText(cmd, bindingName),
		})
	}

	// Context actions for the current selection/row.
	_, ctxActions := m.contextActions()
	for _, item := range ctxActions {
		addAction(item.cmd, item.label)
	}
	if m.tab != TabSubscriptions && m.currentLen() > 0 && len(m.chosen.items) == 0 {
		addAction("v", "")
		addAction("V", "")
	}

	// Navigation actions available in the current view.
	addAction("/", "")
	addAction("alt+left", "")
	addAction("alt+right", "")
	addAction("r", "")
	if m.tab == TabSearch {
		addAction("f", "")
		addAction("H", "")
		if len(m.remaining.Items) > 0 || m.remaining.Continuation != "" {
			addAction("L", "")
		}
	}

	// Playback actions available in the current state.
	if m.playerState.Active {
		for _, cmd := range []string{"space", "[", "]", "+", "-", "s", "T", "Y"} {
			addAction(cmd, "")
		}
	}
	if len(m.queueItems) > 0 {
		addAction("n", "")
	}
	for _, cmd := range []string{"<", ">", "backspace", "Q", "R", "m"} {
		addAction(cmd, "")
	}

	m.commands = c
	return m, nil
}

func (m *Model) renderCommands() string {
	c := m.commands
	w := min(64, m.width)
	innerW := max(1, w-2*m.geometry().border)
	lines := []string{m.paint("accent", " : "+c.query+m.glyph("▏", "|")), ""}
	items := c.matchedEntries()
	n := min(12, max(1, m.height-9))
	start := max(0, min(c.cursor-n/2, len(items)-n))
	for i := start; i < min(start+n, len(items)); i++ {
		item := items[i]
		if i == c.cursor {
			row := " > " + item.label
			if item.right != "" {
				row = apart(row, item.right+" ", innerW)
			} else {
				row = padRight(row, innerW)
			}
			lines = append(lines, m.paint("selected", row))
		} else if item.right != "" {
			lines = append(lines, apart("   "+item.label, m.paint("secondary", item.right+" "), innerW))
		} else {
			lines = append(lines, "   "+item.label)
		}
	}
	if len(items) == 0 {
		lines = append(lines, " "+m.str.noResults)
	}
	if c.err != nil {
		lines = append(lines, m.paint("error", clean(c.err.Error())))
	}
	lines = append(lines, m.paint("secondary", m.glyph(" ━━━━━━━ ", " ------- "))+m.paint("success", m.glyph(" ✓ ", " + "))+m.paint("warning", m.glyph(" ★ ", " * "))+m.paint("error", " ! "), " Enter "+m.str.apply+"   Esc "+m.str.close)
	return m.modal(m.str.commands, w, lines)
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
		items := c.matchedEntries()
		if len(items) == 0 {
			return m, nil
		}
		entry := items[c.cursor]
		m.styles = c.original
		if entry.action != "" {
			m.commands = nil
			return m.navigate(entry.action)
		}
		verb, arg, _ := strings.Cut(entry.cmd, " ")
		var next config.Settings
		var err error
		switch verb {
		case "theme":
			next = m.ui
			next.Theme = arg
			next.Colors, err = m.cfg.ThemeColors(arg)
		case "layout":
			next, err = m.cfg.Resolve(m.ui.Theme, arg)
		case "quality":
			m.commands = nil
			m.setQuality(arg)
			return m, nil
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
				m.cfg.Language = cfg.Language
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
	items := c.matchedEntries()
	c.cursor = max(0, min(c.cursor, len(items)-1))
	m.styles = c.original
	c.err = nil
	if len(items) > 0 && strings.HasPrefix(items[c.cursor].cmd, "theme ") {
		name := strings.TrimPrefix(items[c.cursor].cmd, "theme ")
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
