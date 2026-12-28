package storage

import (
	"path/filepath"
	"testing"

	"github.com/Arerii7/ytc/internal/models"
)

func TestStoreCRUD(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	v := models.VideoItem{
		ID:          "vid001",
		Title:       "Go + Rust TUI",
		Channel:     "TestChan",
		ChannelID:   "UCtest001",
		Duration:    "12:34",
		DurationSec: 754,
		URL:         "https://www.youtube.com/watch?v=vid001",
	}

	if err := st.RecordWatch(v, 120.5); err != nil {
		t.Fatalf("record watch: %v", err)
	}
	pos, err := st.GetPosition("vid001")
	if err != nil || pos != 120.5 {
		t.Fatalf("expected pos 120.5, got %v (err=%v)", pos, err)
	}

	if err := st.UpdatePosition("vid001", 300.0); err != nil {
		t.Fatalf("update position: %v", err)
	}
	last, err := st.LastWatched()
	if err != nil || last == nil || last.PositionSec != 300.0 {
		t.Fatalf("unexpected last watched: %+v (err=%v)", last, err)
	}

	subbed, err := st.ToggleSubscription("UCtest001", "TestChan")
	if err != nil || !subbed || !st.IsSubscribed("UCtest001") {
		t.Fatalf("subscribe failed: subbed=%v err=%v", subbed, err)
	}
	subs, err := st.ListSubscriptions()
	if err != nil || len(subs) != 1 {
		t.Fatalf("expected 1 subscription, got %d (err=%v)", len(subs), err)
	}

	marked, err := st.ToggleBookmark(v)
	if err != nil || !marked {
		t.Fatalf("bookmark add failed: %v %v", marked, err)
	}
	bms, err := st.ListBookmarks()
	if err != nil || len(bms) != 1 || bms[0].ID != "vid001" {
		t.Fatalf("unexpected bookmarks: %+v %v", bms, err)
	}

	var timeout int
	if err := st.db.QueryRow("PRAGMA busy_timeout").Scan(&timeout); err != nil || timeout < 5000 {
		t.Fatalf("busy_timeout=%d err=%v", timeout, err)
	}
}
