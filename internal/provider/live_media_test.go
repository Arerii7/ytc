package provider

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Arerii7/ytc/internal/config"
)

func TestLivePlaylist(t *testing.T) {
	if os.Getenv("YTC_TEST_YOUTUBE") == "" {
		t.Skip("live YouTube test")
	}
	cfg := config.Default()
	cfg.SearchBackend = "rust"
	p := New(cfg)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	page, _, err := p.SearchPage(ctx, "go programming tutorial", "playlists", "", false)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("results", len(page.Items))
	for _, v := range page.Items {
		if !v.IsPlaylist {
			continue
		}
		t.Log(v.Title, v.URL)
		list, err := p.Playlist(ctx, v.URL)
		if err != nil {
			t.Fatal(err)
		}
		t.Log(list.Title, len(list.Items))
		details, err := p.Details(ctx, list.Items[0])
		if err != nil {
			t.Fatal(err)
		}
		t.Log("description bytes", len(details.Description), "chapters", len(details.Chapters))
		return
	}
	t.Fatal("no playlists")
}
