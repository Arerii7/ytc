package tui

import (
	"fmt"
	"slices"

	"github.com/Arerii7/ytc/internal/models"
)

// A video ID is selected at most once, even in a playlist with duplicates.
type selection struct {
	items []models.VideoItem
	ids   map[string]bool
}

func (m *Model) clearSelection() { m.chosen = selection{} }

func (m *Model) selectVideo(v models.VideoItem) {
	if v.IsPlaylist || v.ID == "" || m.chosen.ids[v.ID] {
		return
	}
	if m.chosen.ids == nil {
		m.chosen.ids = make(map[string]bool)
	}
	m.chosen.ids[v.ID] = true
	m.chosen.items = append(m.chosen.items, v)
}

func (m *Model) toggleSelection(all bool) {
	if m.tab == TabSubscriptions {
		return
	}
	if all {
		for i := 0; i < m.currentLen(); i++ {
			m.selectVideo(m.item(i))
		}
	} else if v, ok := m.selectedVideo(); ok {
		if m.chosen.ids[v.ID] {
			delete(m.chosen.ids, v.ID)
			m.chosen.items = slices.DeleteFunc(m.chosen.items, func(item models.VideoItem) bool { return item.ID == v.ID })
		} else {
			m.selectVideo(v)
		}
	}
	m.notify(fmt.Sprintf(m.str.selectedFmt, len(m.chosen.items)))
}

func (m *Model) batchAction(key string) {
	items := m.chosen.items
	count := len(items)
	switch key {
	case "a":
		if err := m.ctrl.EnqueueMany(items, m.audioOnly); err != nil {
			m.notify(m.str.queueErr + err.Error())
			return
		}
	case "b":
		added, err := m.store.AddBookmarks(items)
		if err != nil {
			m.notify(m.str.bookmarkErr + err.Error())
			return
		}
		count = added
	case "d":
		m.startDownloads(items)
	}
	m.clearSelection()
	m.reloadLocalTabs()
	m.clampCursor()
	m.notify(fmt.Sprintf("%s · %d", m.str.actions[key], count))
}
