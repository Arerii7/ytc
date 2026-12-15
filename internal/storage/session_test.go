package storage

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Arerii7/ytc/internal/models"
)

func TestUpgradeAndSessionData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "existing.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	a := models.VideoItem{ID: "a", Title: "Видео", URL: "https://youtu.be/a"}
	b := models.VideoItem{ID: "b", DurationSec: 100, IsLive: true, Views: "2K"}
	if err := db.RecordWatch(a, 43); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ToggleBookmark(a); err != nil {
		t.Fatal(err)
	}
	// Reproduce the pre-0.4 schema in this temporary database.
	if _, err := db.db.Exec("DROP TABLE search_history; DROP TABLE play_queue"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if pos, err := db.GetPosition("a"); err != nil || pos != 43 {
		t.Fatal(pos, err)
	}
	if added, err := db.AddBookmarks([]models.VideoItem{a, b, b}); err != nil || added != 1 {
		t.Fatal(added, err)
	}
	if list, err := db.ListBookmarks(); err != nil || len(list) != 2 {
		t.Fatal(list, err)
	}
	for i := range 105 {
		if err := db.RecordSearch(fmt.Sprint(i)); err != nil {
			t.Fatal(err)
		}
	}
	for _, q := range []string{" 42 ", "новый", "https://example.invalid/?token=test", ""} {
		if err := db.RecordSearch(q); err != nil {
			t.Fatal(err)
		}
	}
	queue := []models.VideoItem{a, b, a}
	if err := db.SaveQueue(queue); err != nil {
		t.Fatal(err)
	}
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if q, err := other.LoadQueue(); err != nil || !slices.Equal(q, queue) {
		t.Fatal(q, err)
	}
	list, err := other.RecentSearches()
	if err != nil || len(list) != 100 || list[0] != "новый" || list[1] != "42" || list[2] != "104" || slices.Contains(list[2:], "42") {
		t.Fatal(list, err)
	}
	if err := db.ClearSearches(); err != nil {
		t.Fatal(err)
	}
	if list, err := other.RecentSearches(); err != nil || len(list) != 0 {
		t.Fatal(list, err)
	}
	if err := db.SaveQueue(nil); err != nil {
		t.Fatal(err)
	}
	if q, err := other.LoadQueue(); err != nil || len(q) != 0 {
		t.Fatal(q, err)
	}
}
