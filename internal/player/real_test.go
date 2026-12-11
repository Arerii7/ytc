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
	if format := property("ytdl-format"); format != provider.FormatSelector("480", false) {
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
}
