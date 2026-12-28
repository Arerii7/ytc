package tui

import tea "github.com/charmbracelet/bubbletea"

func (m *Model) mouse(e tea.MouseMsg) (tea.Model, tea.Cmd) {
	if !m.ui.Mouse || m.commands != nil {
		return m, nil
	}
	l := m.geometry()
	if m.searchMode {
		if e.Action != tea.MouseActionPress || e.Button != tea.MouseButtonLeft || !l.list.inside(e.X, e.Y) {
			return m, nil
		}
		m.searchMode = false
		m.input.Blur()
	}
	if e.Button == tea.MouseButtonWheelDown || e.Button == tea.MouseButtonWheelUp {
		k := tea.KeyMsg{Type: tea.KeyDown}
		if e.Button == tea.MouseButtonWheelUp {
			k.Type = tea.KeyUp
		}
		switch {
		case m.actions != nil:
			return m.actionsKey(k)
		case m.qualityMenu != nil:
			return m.qualityKey(k)
		case m.showHelp:
			return m.helpKey(k)
		case m.tracks != nil:
			return m.handleTrackKey(k)
		case m.details != nil:
			if l.info.inside(e.X, e.Y) {
				return m.handleDetailKey(k)
			}
		case l.list.inside(e.X, e.Y):
			return m.navigate(k.String())
		}
		return m, nil
	}
	if e.Action == tea.MouseActionPress && e.Button == tea.MouseButtonRight {
		if m.actions != nil {
			m.actions = nil
			return m, nil
		}
		if m.qualityMenu != nil || m.showHelp || m.tracks != nil || m.details != nil {
			return m, nil
		}
		if l.rows.inside(e.X, e.Y) {
			if len(m.chosen.items) > 0 {
				m.openActions()
				return m, nil
			}
			i := (e.Y - l.rows.y) / l.rowHeight
			if i < l.visibleRows() && i+m.offsets[m.tab] < m.currentLen() {
				m.cursors[m.tab] = i + m.offsets[m.tab]
				m.openActions()
				return m, m.schedulePreviewCmd()
			}
		}
		return m, nil
	}
	if e.Action != tea.MouseActionPress || e.Button != tea.MouseButtonLeft || m.showHelp {
		return m, nil
	}
	if m.actions != nil {
		box, start, count := m.actionsBox()
		if !box.inside(e.X, e.Y) {
			m.actions = nil
			return m, nil
		}
		i := e.Y - (box.y + l.border)
		if i >= 0 && i < count && start+i < len(m.actions.items) {
			m.actions.cursor = start + i
			return m.actionsKey(tea.KeyMsg{Type: tea.KeyEnter})
		}
		return m, nil
	}
	if m.qualityMenu != nil {
		box, start, count := m.qualityBox()
		if !box.inside(e.X, e.Y) {
			m.qualityMenu = nil
			return m, nil
		}
		i := e.Y - (box.y + l.border)
		if i >= 0 && i < count && start+i < len(m.qualityMenu.levels) {
			m.qualityMenu.cursor = start + i
			return m.qualityKey(tea.KeyMsg{Type: tea.KeyEnter})
		}
		return m, nil
	}
	if m.tracks != nil {
		menu := m.tracks
		count := min(len(menu.groups[menu.tab]), max(1, min(12, m.height-8)))
		y := (m.height-min(m.height, max(1, count)+6))/2 + l.border
		w := min(68, m.width-2)
		if e.Y == y && e.X >= (m.width-w)/2 && e.X < (m.width+w)/2 {
			menu.tab = 0
			if e.X >= (m.width-w)/2+l.border+width(m.str.trackTabs[0])+1 {
				menu.tab = 1
			}
		}
		return m, nil
	}
	if _, bar := m.timeline(l); m.ctrl != nil && bar.inside(e.X, e.Y) && (l.hints || !m.hasStatus()) {
		target := float64(e.X-bar.x) * m.playerState.Duration / float64(bar.w-1)
		if err := m.ctrl.SeekTimeline(m.playerState.PlaybackID, target); err != nil {
			m.notify(m.playerError(err))
		}
		return m, nil
	}
	if m.details != nil {
		p := m.details
		if p.chapters && l.info.inset(l.border).inside(e.X, e.Y) {
			n := m.detailRows()
			start := max(0, min(p.chapter-n/2, len(p.data.Chapters)-n))
			i := e.Y - l.info.y - l.border - 3
			if i >= 0 && i < n && start+i < len(p.data.Chapters) {
				p.chapter = start + i
			}
		}
		return m, nil
	}
	for _, a := range m.tabAreas(l) {
		if a.inside(e.X, e.Y) {
			return m.switchTab(a.tab)
		}
	}
	if l.rows.inside(e.X, e.Y) {
		i := (e.Y - l.rows.y) / l.rowHeight
		if i < l.visibleRows() && i+m.offsets[m.tab] < m.currentLen() {
			m.cursors[m.tab] = i + m.offsets[m.tab]
			return m, tea.Batch(m.schedulePreviewCmd(), m.atListEndCmd())
		}
	}
	if l.header > 1 && e.Y == 1 {
		return m.navigate("/")
	}
	return m, nil
}
