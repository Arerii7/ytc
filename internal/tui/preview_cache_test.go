package tui

import (
	"strconv"
	"testing"
)

func TestPreviewCacheEviction(t *testing.T) {
	m := &Model{previews: make(map[string]string)}
	for i := range previewLimit {
		m.cachePreview(strconv.Itoa(i), "image")
	}
	m.cachedPreview("0")
	m.cachePreview("new", "")
	if _, ok := m.cachedPreview("1"); ok {
		t.Fatal("oldest entry retained")
	}
	if img, ok := m.cachedPreview("0"); !ok || img != "image" {
		t.Fatal("recent entry lost")
	}
	if img, ok := m.cachedPreview("new"); !ok || img != "" {
		t.Fatal("negative cache lost")
	}
	m.cachePreview("new", "retry")
	if len(m.previews) != previewLimit || len(m.previewOrder) != previewLimit || m.previews["new"] != "retry" {
		t.Fatal("update changed cache size")
	}
	m.clearPreviews()
	if len(m.previews) != 0 || len(m.previewOrder) != 0 {
		t.Fatal("stale entries after resize")
	}
}
