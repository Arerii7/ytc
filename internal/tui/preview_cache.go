package tui

import "slices"

const previewLimit = 128

// Oldest first. Moving a hit copies at most 127 string headers, never the
// image bytes. Repeated reads of the selected thumbnail cost one lookup.
func (m *Model) cachedPreview(id string) (string, bool) {
	art, ok := m.previews[id]
	if ok && len(m.previewOrder) > 0 && m.previewOrder[len(m.previewOrder)-1] != id {
		if i := slices.Index(m.previewOrder, id); i >= 0 {
			copy(m.previewOrder[i:], m.previewOrder[i+1:])
			m.previewOrder[len(m.previewOrder)-1] = id
		}
	}
	return art, ok
}

func (m *Model) cachePreview(id, art string) {
	if _, ok := m.cachedPreview(id); !ok {
		if len(m.previewOrder) == previewLimit {
			delete(m.previews, m.previewOrder[0])
			m.previewOrder = slices.Delete(m.previewOrder, 0, 1)
		}
		m.previewOrder = append(m.previewOrder, id)
	}
	m.previews[id] = art
}

func (m *Model) clearPreviews() {
	clear(m.previews)
	m.previewOrder = nil
}
