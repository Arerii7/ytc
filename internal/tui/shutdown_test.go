package tui

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/provider"
)

func TestCloseStopsDownloadListener(t *testing.T) {
	m := NewModel(config.Default(), nil, nil, nil, Options{})
	listen := waitDownloadCmd(m.ctx, m.dlUpdates)
	done := make(chan any, 1)
	go func() { done <- listen() }()
	m.Close()
	select {
	case msg := <-done:
		if msg != nil {
			t.Fatalf("unexpected message %v", msg)
		}
	case <-time.After(time.Second):
		t.Fatal("listener blocked after Close")
	}
}

func TestDownloadShutdown(t *testing.T) {
	for _, test := range []struct{ name, script string }{
		{"blockedSuccess", "exit 0"},
		{"blockedFailure", "exit 1"},
		{"childHoldingPipe", "/bin/sleep 15 & wait"},
	} {
		t.Run(test.name, func(t *testing.T) {
			bin := t.TempDir()
			ready := filepath.Join(bin, "ready")
			t.Setenv("YTC_READY", ready)
			t.Setenv("PATH", bin)
			script := "#!/bin/sh\necho '[download] 50.0%'\n: > \"$YTC_READY\"\n" + test.script + "\n"
			if err := os.WriteFile(filepath.Join(bin, "yt-dlp"), []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			cfg := config.Default()
			cfg.DownloadDir = bin
			m := NewModel(cfg, nil, provider.New(cfg), nil, Options{})
			for range cap(m.dlUpdates) {
				m.dlUpdates <- downloadUpdateMsg{}
			}
			m.startDownload(models.VideoItem{ID: "first", URL: "test"})
			deadline := time.Now().Add(2 * time.Second)
			for {
				if _, err := os.Stat(ready); err == nil {
					break
				}
				if time.Now().After(deadline) {
					m.Close()
					t.Fatal("worker never started")
				}
				time.Sleep(time.Millisecond)
			}
			done := make(chan struct{})
			go func() {
				var group sync.WaitGroup
				for range 4 {
					group.Go(m.Close)
				}
				group.Wait()
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(3 * time.Second):
				t.Fatal("shutdown blocked with full download channel")
			}
			m.startDownload(models.VideoItem{ID: "late"})
			if len(m.downloads) != 1 {
				t.Fatal("new download after close")
			}
		})
	}
}

func TestPreviewFailureDoesNotLoop(t *testing.T) {
	cfg := config.Default()
	cfg.PreviewProtocol = "ansi"
	m := NewModel(cfg, nil, nil, nil, Options{})
	defer m.Close()
	m.width, m.height = 110, 30
	m.searchItems = []models.VideoItem{{ID: "vid", Thumbnail: "broken"}}
	m.previewPending = "vid"
	if _, cmd := m.Update(previewDoneMsg{videoID: "vid"}); cmd != nil {
		t.Fatal("failed preview immediately retried")
	}
	if _, cmd := m.Update(tea.WindowSizeMsg{Width: 111, Height: 30}); cmd == nil {
		t.Fatal("expected new preview after resize")
	}
	epoch := m.previewEpoch
	for w := 112; w < 150; w++ {
		if _, cmd := m.Update(tea.WindowSizeMsg{Width: w, Height: 30}); cmd != nil {
			t.Fatal("overlapping previews")
		}
	}
	_, cmd := m.Update(previewDoneMsg{epoch: epoch, videoID: "vid", art: "stale"})
	if cmd == nil || m.previewPending != "vid" || m.previews["vid"] != "" {
		t.Fatal("stale render replaced new preview")
	}
}

func TestBatchDownload(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	if err := os.WriteFile(filepath.Join(bin, "yt-dlp"), []byte("#!/bin/sh\nfor url do :; done\necho \"$url\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.DownloadDir = bin
	m := NewModel(cfg, nil, provider.New(cfg), nil, Options{})
	defer m.Close()
	var items []models.VideoItem
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		items = append(items, models.VideoItem{ID: id, URL: filepath.Join(bin, id)})
	}
	m.startDownloads(items)
	for remaining := len(items); remaining > 0; {
		select {
		case msg := <-m.dlUpdates:
			m.Update(msg)
			if msg.status == models.DownloadFailed {
				t.Fatal(msg.err)
			}
			if msg.status == models.DownloadDone {
				remaining--
			}
		case <-time.After(3 * time.Second):
			t.Fatal("batch stalled")
		}
	}
	for i, row := range m.downloads {
		if row.Video != items[i] || row.Status != models.DownloadDone || row.FilePath != items[i].URL {
			t.Fatal(row)
		}
	}
}
