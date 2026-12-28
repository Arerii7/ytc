package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (m *Model) View() string {
	if m.width <= 0 || m.height <= 0 {
		return m.str.initMsg
	}
	if m.tracks != nil {
		return m.renderTrackMenu()
	}
	if m.qualityMenu != nil {
		return m.renderQualityMenu()
	}
	if m.actions != nil {
		return m.renderActionsMenu()
	}
	if m.commands != nil {
		return m.renderCommands()
	}
	if m.showHelp {
		return m.renderHelp()
	}
	l := m.geometry()
	out := make([]string, m.height)
	if l.header > 0 {
		out[0] = m.navigation(l)
	}
	if l.header > 1 {
		out[1] = m.searchLine()
	}
	side := m.sidebar(l)
	list := m.listPanel(l)
	info := m.inspector(l)
	if l.info.x < l.list.x {
		list, info = info, list
	}
	for i := 0; i < m.height-l.header-l.footer; i++ {
		var sidebar, left, right string
		if i < len(side) {
			sidebar = side[i]
		}
		if i < len(list) {
			left = list[i]
		}
		if i < len(info) {
			right = info[i]
		}
		out[l.header+i] = sidebar + left + right
	}
	copy(out[m.height-l.footer:], m.footer(l))
	return m.screen(out)
}

func (m *Model) tabName(t Tab, short bool) string {
	name := m.str.tabs[t]
	if short {
		name = m.str.shortTabs[t]
	}
	if m.ui.Navigation.ShowNumbers {
		name = fmt.Sprintf("%d %s", t+1, name)
	}
	return name
}

func (m *Model) count(t Tab) int {
	return [tabCount]int{len(m.searchItems), len(m.feedItems), len(m.histEntries), len(m.bookmarks), len(m.queueItems), len(m.downloads), len(m.subscriptions), len(m.playlist.Items)}[t]
}

type tabArea struct {
	rect
	tab   Tab
	label string
}

func (m *Model) tabAreas(l layout) []tabArea {
	n := m.ui.Navigation
	if l.side.w > 0 {
		areas := []tabArea{}
		for t := Tab(0); t < tabCount; t++ {
			w := l.side.w - 2*l.border
			name := " " + m.tabName(t, false)
			if t == m.tab {
				name = m.glyph("▸", ">") + m.tabName(t, false)
			}
			if n.ShowCounts {
				name = apart(name, fmt.Sprint(m.count(t))+" ", w)
			}
			areas = append(areas, tabArea{rect{l.border, l.side.y + l.border + int(t), w, 1}, t, fit(name, w)})
		}
		return areas
	}
	start := 0
	if n.Compact == "always" {
		start = 2
	}
	for mode := start; mode < 5; mode++ {
		x := 0
		if n.ShowLogo && mode < 4 {
			x = 6
		}
		var areas []tabArea
		for t := Tab(0); t < tabCount; t++ {
			if mode == 4 && m.tab != t {
				continue
			}
			label := m.tabName(t, mode >= 2 && n.Compact != "never")
			if n.ShowCounts && mode == 0 && m.count(t) > 0 {
				label += fmt.Sprintf(" %d", m.count(t))
			}
			if t == m.tab {
				label = "[" + label + "]"
			} else if mode < 3 {
				label = " " + label + " "

			}
			w := width(label)
			areas = append(areas, tabArea{rect{x, 0, w, 1}, t, label})
			x += w + 1
		}
		if x-1 <= m.width || mode == 4 {
			return areas
		}
	}
	return nil
}

func (m *Model) navigation(l layout) string {
	line := ""
	if l.side.w > 0 {
		line = " " + m.hint(":") + "   " + m.hint("?")
	} else {
		for _, a := range m.tabAreas(l) {
			if a.x == 6 && line == "" {
				line = m.paint("accent", " ytc")
			}
			role := "muted"
			if a.tab == m.tab {
				role = "active"
			}
			line += spaces(a.x-width(line)) + m.paint(role, a.label)
		}
	}
	mode := qualityLabel(m.cfg.Quality)
	if m.audioOnly {
		mode = m.str.audio
	}
	if width(line)+width(mode)+3 <= m.width {
		line = apart(line, m.paint("secondary", mode+" "), m.width)
	}
	return fit(line, m.width)
}

func (m *Model) searchLine() string {
	role := "muted"
	if m.searchMode {
		role = "accent"
	}
	prefix := m.paint(role, " "+m.key("/")+" ")
	hint := ""
	if m.busy() {
		hint = m.spinner.View() + " "
		if !m.ui.Animations {
			hint = "... "
		}
	}
	if m.searchMode {
		return apart(prefix+m.input.View(), hint, m.width)
	}
	label := m.input.Value()
	if label == "" {
		label = m.str.actions["/"]
	}
	if m.tab == TabPlaylist && len(m.playlist.Items) > 0 {
		label = m.playlist.Title
		hint += m.hint("A") + " "
	}
	if m.tab == TabSearch && m.width >= 50 {
		hint += m.str.filters[m.filterIdx] + " "
		if m.hideShorts && m.width >= 70 {
			hint += " · " + m.str.hidden + " "
		}
	}
	return apart(prefix+m.paint("foreground", clean(label)), m.paint("muted", hint), m.width)
}

func (m *Model) sidebar(l layout) []string {
	if l.side.w == 0 {
		return nil
	}
	lines := []string{}
	for _, a := range m.tabAreas(l) {
		role := "foreground"
		if a.tab == m.tab {
			role = "active"
		}
		lines = append(lines, m.paint(role, a.label))
	}
	title := "ytc"
	if !m.ui.Navigation.ShowLogo {
		title = m.str.headings[0]
	}
	if m.ui.Navigation.ShowQueue && l.side.h >= 16 {
		lines = append(lines, "", m.paint("accent", " "+m.str.queueWord))
		for i, v := range m.queueItems {
			if len(lines) >= l.side.h-2*l.border {
				break
			}
			lines = append(lines, fmt.Sprintf(" %d %s", i+1, clean(v.Title)))
		}
	}
	return m.panel(l.side, l.border, title, false, lines)
}

func (m *Model) inspector(l layout) []string {
	r := l.info
	if r.w == 0 {
		return nil
	}
	box := r.inset(l.border)
	w, h := box.w, box.h
	if m.details != nil {
		return m.panel(r, l.border, m.str.info, true, strings.Split(m.renderDetails(w, h), "\n"))
	}
	lines := []string{}
	if m.tab == TabSubscriptions && m.currentLen() > 0 {
		sub := m.subscriptions[m.cursors[m.tab]]
		lines = append(lines, m.paint("accent", clean(sub.ChannelName)), clean(sub.ChannelID), sub.AddedAt.Format("2006-01-02"), "", m.hint("enter")+"   "+m.hint("x"))
	} else if v, ok := m.selectedVideo(); ok {
		p := l.preview
		if p.w > 0 && v.Thumbnail != "" {
			art, loaded := m.cachedPreview(v.ID)
			rows := strings.Split(art, "\n")
			image := make([]string, p.h)
			if art == "" {
				message := m.str.loadingPreview
				if loaded {
					message = m.str.previewError
				}
				image[p.h/2] = center(m.paint("muted", message), w)
			} else if strings.HasPrefix(art, "\x1bPq") || strings.HasPrefix(art, "\x1b]1337;File=") {
				// Inline graphics consume no text cells. Draw after the reserved
				// blank rows so padding cannot paint over the image. Restore the
				// cursor before emitting the panel border.
				dx := p.x - box.x
				move := fmt.Sprintf("\x1b[%dA\x1b[%dD", p.h-1, p.w)
				image[p.h-1] = spaces(dx+p.w) + "\x1b7" + move + art + "\x1b8" + spaces(w-dx-p.w)
			} else if len(rows) <= p.h {
				for i, row := range rows {
					if strings.ContainsRune(row, '\U0010EEEE') {
						if len(rows) == p.h && strings.Count(row, "\U0010EEEE") == p.w {
							image[i] = spaces(p.x-box.x) + row + spaces(w-p.w-(p.x-box.x))
						}
					} else {
						image[i] = center(row, w)
					}
				}
			}
			lines = append(lines, image...)
			lines = append(lines, "")
		}
		for i, s := range strings.Split(ansi.Wrap(clean(v.Title), max(1, w-2), ""), "\n") {
			if i >= 2 {
				break
			}
			lines = append(lines, m.paint("accent", " "+s))
		}
		if m.ui.Preview.ShowMetadata {
			sub := ""
			if m.subscribed[v.ChannelID] {
				sub = m.paint("success", m.str.subBadge)
			}
			lines = append(lines, apart(" "+m.paint("secondary", clean(v.Channel)), sub, w))
			var meta []string
			for _, s := range []string{v.Duration, v.Views, shortDate(v.Published)} {
				if s != "" {
					meta = append(meta, clean(s))
				}
			}
			lines = append(lines, m.paint("muted", " "+strings.Join(meta, " · ")))
			if m.tab == TabDownloads {
				d := m.downloads[m.cursors[m.tab]]
				lines = append(lines, " "+m.downloadLabel(d), clean(d.FilePath), m.paint("error", clean(d.Err)))
			}
		}
		if m.cachedVideo == v.ID && v.ID != "" && m.cachedDetails.Description != "" && len(lines)+4 < h {
			lines = append(lines, "")
			for _, s := range strings.Split(ansi.Wrap(clean(m.cachedDetails.Description), max(1, w-2), ""), "\n") {
				if len(lines) >= h-2 {
					break
				}
				lines = append(lines, " "+s)
			}
		}
		if m.ui.Preview.ShowActions && len(lines) < h {
			for len(lines) < h-1 {
				lines = append(lines, "")
			}
			a, b := "i", "C"
			if v.IsPlaylist {
				a, b = "enter", "A"
			}
			lines = append(lines, " "+m.hint(a)+"  "+m.hint(b))
		}
	} else {
		lines = append(lines, "", center(m.paint("muted", m.str.selectVideo), w))
	}
	return m.panel(r, l.border, m.str.info, false, lines)
}
