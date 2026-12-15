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
