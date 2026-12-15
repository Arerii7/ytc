package player

import (
	"math"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/provider"
	"github.com/Arerii7/ytc/internal/storage"
)

func TestLocalMPV(t *testing.T) {
	if os.Getenv("YTC_TEST_MPV") == "" {
		t.Skip("set YTC_TEST_MPV=1 to run with local mpv and ffmpeg")
	}
	d := t.TempDir()
	if err := os.WriteFile(d+"/sub.srt", []byte("1\n00:00:01,000 --> 00:00:09,000\nTest\n"), 0600); err != nil {
		t.Fatal(err)
	}
	fixture := exec.Command("ffmpeg", "-v", "error",
		"-f", "lavfi", "-i", "color=size=64x64:duration=20",
		"-f", "lavfi", "-i", "sine=duration=20", "-i", d+"/sub.srt",
		"-map", "0", "-map", "1", "-map", "1", "-map", "2",
		"-c:v", "mpeg4", d+"/test.mkv")
	if out, err := fixture.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	cfg := config.Default()
	cfg.ExtraMpvArgs = []string{"--no-config", "--vo=null", "--ao=null", "--pause=yes"}
	cfg.SponsorBlock = false
	cfg.VideoCodec, cfg.AudioLanguage, cfg.StreamProtocol = "h264", "ru", "https"
	c := NewController(cfg, nil)
	defer c.Close()
	if err := c.Play(models.VideoItem{ID: "test", URL: d + "/test.mkv"}, false, false); err != nil {
		t.Fatal(err)
	}
	wait := func(check func() bool) {
		t.Helper()
		for range 150 {
			if check() {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("timeout %+v", c.State())
	}
	wait(func() bool { _, err := c.Tracks(); return err == nil && c.State().Paused })
	if err := c.Seek(8); err != nil {
		t.Fatal(err)
	}
	wait(func() bool { return c.State().Position > 7.9 })
	list, err := c.Tracks()
	if err != nil {
		t.Fatal(err)
	}
	property := func(name string) any {
		t.Helper()
		c.mu.Lock()
		defer c.mu.Unlock()
		value, err := c.sendCommandLocked("get_property", name)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	for _, step := range []struct {
		delta int
		want  float64
	}{{1, 1.25}, {-1, 1}, {-1, .75}, {0, 1}} {
		if _, err := c.AdjustSpeed(step.delta); err != nil {
			t.Fatal(err)
		}
		wait(func() bool { return property("speed") == step.want && c.State().Speed == step.want })
	}
	wait(func() bool { return property("seeking") == false })
	pos := property("time-pos").(float64)
	t.Log("before switching", pos)
	for _, track := range []Track{{ID: 2, Type: "audio"}, {ID: 1, Type: "sub"}, {Type: "sub"}} {
		if err := c.SelectTrack(list, track); err != nil {
			t.Fatal(err)
		}
		wait(func() bool {
			current, err := c.Tracks()
			if err != nil {
				return false
			}
			for _, item := range current.Tracks {
				if item.Type == track.Type && item.Selected {
					return item.ID == track.ID
				}
			}
			return track.ID == 0
		})
		if math.Abs(property("time-pos").(float64)-pos) > 0.05 {
			t.Fatal(c.State())
		}
	}
	if err := c.SetQuality("480"); err != nil {
		t.Fatal(err)
	}
	wait(func() bool { _, err := c.Tracks(); return err == nil })
	wait(func() bool {
		return property("seeking") == false && math.Abs(c.State().Position-pos) <= 0.05
	})
	cfg.Quality = "480"
	if format := property("ytdl-format"); format != provider.FormatSelector(cfg, false) {
		t.Fatal(format)
	}
	if after := property("time-pos").(float64); math.Abs(after-pos) > 0.05 {
		t.Fatalf("position changed from %f to %f", pos, after)
	}
	st := c.State()
	if !st.Paused || math.Abs(st.Position-pos) > 0.05 || !st.Active {
		t.Fatal(st)
	}
	for _, step := range []struct {
		id  string
		pos float64
	}{{"test", 3.25}, {"test", 0}, {"other", 11.5}} {
		video := models.VideoItem{ID: step.id, URL: d + "/test.mkv"}
		if err := c.PlayChapter(video, false, step.pos); err != nil {
			t.Fatal(err)
		}
		wait(func() bool {
			st := c.State()
			return st.VideoID == step.id && math.Abs(st.Position-step.pos) < 0.06
		})
	}

	// Replace a pending cold start and queue another item before IPC connects.
	// Only the latest request may open a file or apply a chapter seek.
	c.Stop()
	pending := models.VideoItem{ID: "replaced", URL: d + "/test.mkv"}
	selected := models.VideoItem{ID: "selected", URL: d + "/test.mkv"}
	if err := c.Play(pending, true, false); err != nil {
		t.Fatal(err)
	}
	if err := c.Play(selected, false, false); err != nil {
		t.Fatal(err)
	}
	if err := c.PlayChapter(selected, false, 6.25); err != nil {
		t.Fatal(err)
	}
	if err := c.Enqueue(pending, false); err != nil {
		t.Fatal(err)
	}
	wait(func() bool {
		st := c.State()
		return st.VideoID == "selected" && !st.AudioOnly && st.QueueLen == 1 && st.Paused && math.Abs(st.Position-6.25) < 0.06
	})
	if err := c.Next(); err != nil {
		t.Fatal(err)
	}
	wait(func() bool {
		_, err := c.Tracks()
		st := c.State()
		return err == nil && st.VideoID == "replaced" && st.QueueLen == 0
	})

	c.Close()
	db, err := storage.Open(d + "/library.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.SaveQueue([]models.VideoItem{pending, selected}); err != nil {
		t.Fatal(err)
	}
	restored := NewController(cfg, db)
	defer restored.Close()
	if err := restored.RestoreQueue(); err != nil {
		t.Fatal(err)
	}
	if err := restored.PlayQueued(1, restored.Queue(), false); err != nil {
		t.Fatal(err)
	}
	wait(func() bool {
		_, err := restored.Tracks()
		return err == nil && restored.State().VideoID == selected.ID
	})
	if q, err := db.LoadQueue(); err != nil || len(q) != 1 || q[0] != pending {
		t.Fatal(q, err)
	}
	if err := restored.Next(); err != nil {
		t.Fatal(err)
	}
	wait(func() bool {
		_, err := restored.Tracks()
		return err == nil && restored.State().VideoID == pending.ID
	})
	if q, err := db.LoadQueue(); err != nil || len(q) != 0 {
		t.Fatal(q, err)
	}
}
