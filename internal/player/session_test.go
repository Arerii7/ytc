package player

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/storage"
)

func TestSessionQueueAndSpeed(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := NewController(config.Default(), db)
	defer c.Close()
	if err := c.RestoreQueue(); err != nil {
		t.Fatal(err)
	}
	c.current = &models.VideoItem{ID: "playing", URL: "https://youtu.be/playing"}
	c.state.Active = true
	c.state.Position = 123.75
	if link, pos, err := c.CurrentLink(); err != nil || pos != 123 || link != c.current.URL {
		t.Fatal(link, pos, err)
	}
	items := []models.VideoItem{{ID: "1"}, {ID: "2"}, {ID: "1"}}
	if err := c.EnqueueMany(items, false); err != nil {
		t.Fatal(err)
	}
	c.Close()
	next := NewController(config.Default(), db)
	defer next.Close()
	if err := next.RestoreQueue(); err != nil {
		t.Fatal(err)
	}
	if next.State().Active || !slices.Equal(next.Queue(), items) {
		t.Fatal("unexpected autoplay or missing queue")
	}
	extra := models.VideoItem{ID: "3"}
	if err := next.Enqueue(extra, false); err != nil {
		t.Fatal(err)
	}
	items = append(items, extra)
	if next.State().Active || !slices.Equal(next.Queue(), items) {
		t.Fatal("adding a video bypassed the restored queue")
	}
	next.RemoveFromQueue(0)
	if q, err := db.LoadQueue(); err != nil || !slices.Equal(q, items[1:]) {
		t.Fatal(q, err)
	}
	if err := next.PlayQueued(0, items, false); err != ErrQueueChanged {
		t.Fatal("stale snapshot accepted")
	}
	for _, s := range []struct {
		step int
		want float64
	}{{1, 1.25}, {20, 3}, {-20, .25}, {0, 1}} {
		if got, err := next.AdjustSpeed(s.step); err != nil || got != s.want || next.State().Speed != got {
			t.Fatal(got, err)
		}
	}
}

func TestQueueReorderPersistsAcrossRestart(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := NewController(config.Default(), db)
	defer c.Close()
	if err := c.RestoreQueue(); err != nil {
		t.Fatal(err)
	}
	c.current = &models.VideoItem{ID: "playing"}
	c.state.Active = true
	items := []models.VideoItem{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	if err := c.EnqueueMany(items, false); err != nil {
		t.Fatal(err)
	}
	// Boundary no-op: move first item up.
	if pos, err := c.MoveInQueueIfUnchanged(0, -1, c.Queue()); err != nil || pos != 0 {
		t.Fatalf("unexpected boundary move: pos=%d err=%v", pos, err)
	}
	// Move first item down twice: [a, b, c] -> [b, a, c] -> [b, c, a].
	if pos, err := c.MoveInQueueIfUnchanged(0, 1, c.Queue()); err != nil || pos != 1 {
		t.Fatalf("move down 1: pos=%d err=%v", pos, err)
	}
	if pos, err := c.MoveInQueueIfUnchanged(1, 1, c.Queue()); err != nil || pos != 2 {
		t.Fatalf("move down 2: pos=%d err=%v", pos, err)
	}
	// Move last item up: [b, c, a] -> [b, a, c].
	if pos, err := c.MoveInQueueIfUnchanged(2, -1, c.Queue()); err != nil || pos != 1 {
		t.Fatalf("move up: pos=%d err=%v", pos, err)
	}
	// Stale snapshot must be rejected.
	if _, err := c.MoveInQueueIfUnchanged(0, 1, items); err != ErrQueueChanged {
		t.Fatalf("expected ErrQueueChanged, got %v", err)
	}
	c.Close()

	restarted := NewController(config.Default(), db)
	defer restarted.Close()
	if err := restarted.RestoreQueue(); err != nil {
		t.Fatal(err)
	}
	want := []models.VideoItem{{ID: "b"}, {ID: "a"}, {ID: "c"}}
	if !slices.Equal(restarted.Queue(), want) {
		t.Fatalf("restored queue=%v, want %v", restarted.Queue(), want)
	}
}
