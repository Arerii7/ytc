package player

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/models"
)

func TestSlowMPVStartup(t *testing.T) {
	dir := t.TempDir()
	// Simulate an mpv that never opens its socket.
	if err := os.WriteFile(filepath.Join(dir, "mpv"), []byte("#!/bin/sh\nexec /bin/sleep 15\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	c := NewController(config.Default(), nil)
	defer c.Close()
	first := models.VideoItem{ID: "first"}
	second := models.VideoItem{ID: "second"}
	start := time.Now()
	if err := c.Play(first, false, false); err != nil {
		t.Fatal(err)
	}
	idle := c.WaitIdle()
	select {
	case <-idle:
		t.Fatal("idle during startup")
	default:
	}
	if err := c.Enqueue(second, false); err != nil {
		t.Fatal(err)
	}
	if st := c.State(); st.VideoID != "first" || st.QueueLen != 1 || !st.Active {
		t.Fatal(st)
	}
	if err := c.PlayChapter(first, false, 15); err != nil {
		t.Fatal(err)
	}
	if err := c.SetQuality("480"); err != ErrLoading {
		t.Fatalf("quality during load: %v", err)
	}
	if err := c.Next(); err != nil {
		t.Fatal(err)
	}
	if st := c.State(); st.VideoID != "second" || st.QueueLen != 0 {
		t.Fatal(st)
	}
	c.Stop()
	expectIdle(t, idle)
	c.Close()
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("startup blocked input for %v", elapsed)
	}
	if c.State().Active || c.cmd != nil || c.conn != nil {
		t.Fatal("stale playback after stop")
	}
}
