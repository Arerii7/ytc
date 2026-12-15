package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/provider"
)

// Search results and playlists are replaced, not edited. Cap the results
// slice so a later page append cannot overwrite a forward history entry.
type location struct {
	tab                  Tab
	cursors, offsets     [tabCount]int
	query                string
	filter               int
	hideShorts, searched bool
	results              []models.VideoItem
	remaining            models.SearchPage
	playlist             models.Playlist
}

type navigation struct {
	back, forward []location
	beforeEdit    string
	queries       []string
	queryIndex    int
	draft         string
}

func (m *Model) location() location {
	return location{tab: m.tab, cursors: m.cursors, offsets: m.offsets, query: m.input.Value(),
		filter: m.filterIdx, hideShorts: m.hideShorts, searched: m.searched,
		results: m.searchItems[:len(m.searchItems):len(m.searchItems)], remaining: m.remaining, playlist: m.playlist}
}

func pushLocation(stack []location, l location) []location {
	const limit = 32
	if len(stack) == limit {
		copy(stack, stack[1:])
		stack = stack[:limit-1]
	}
	return append(stack, l)
}

func (m *Model) remember(l location) {
	m.nav.back = pushLocation(m.nav.back, l)
	m.nav.forward = nil
	m.clearSelection()
}

func (m *Model) travel(forward bool) tea.Cmd {
	src, dst := &m.nav.back, &m.nav.forward
	if forward {
		src, dst = dst, src
	}
	if len(*src) == 0 {
		m.notify(m.str.historyEnd)
		return nil
	}
	if !m.loading && m.pendingPlaylist == nil {
		*dst = pushLocation(*dst, m.location())
	}
	i := len(*src) - 1
	l := (*src)[i]
	(*src)[i] = location{}
	*src = (*src)[:i]
	if req := m.pendingPlaylist; req != nil {
		req.cancel()
		m.pendingPlaylist = nil
	}
	m.resetPagination()
	m.loading = false
	m.clearSelection()
	m.tab, m.cursors, m.offsets = l.tab, l.cursors, l.offsets
	m.input.SetValue(l.query)
	m.filterIdx, m.hideShorts, m.searched = l.filter, l.hideShorts, l.searched
	m.searchItems, m.remaining, m.playlist = l.results, l.remaining, l.playlist
	m.reloadLocalTabs()
	m.clampCursor()
	m.notify("")
	return m.schedulePreviewCmd()
}

func (m *Model) beginSearch() {
	m.nav.beforeEdit = m.input.Value()
	m.nav.queries = nil
	m.nav.queryIndex = 0
	m.searchMode = true
	m.input.Focus()
}

func (m *Model) recallSearch(older bool) {
	n := &m.nav
	if m.store == nil {
		return
	}
	if n.queries == nil {
		queries, err := m.store.RecentSearches()
		if err != nil {
			m.notify(err.Error())
			return
		}
		n.queries = queries
	}
	if n.queryIndex == 0 {
		n.draft = m.input.Value()
	}
	if older {
		n.queryIndex = min(n.queryIndex+1, len(n.queries))
	} else {
		n.queryIndex = max(0, n.queryIndex-1)
	}
	q := n.draft
	if n.queryIndex > 0 {
		q = n.queries[n.queryIndex-1]
	}
	m.input.SetValue(q)
	m.input.CursorEnd()
}

func (m *Model) recordSearch(q string) {
	if m.store != nil && provider.PlaylistURL(q) == "" {
		if err := m.store.RecordSearch(q); err != nil {
			m.notify(err.Error())
		}
	}
}
