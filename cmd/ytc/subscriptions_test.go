package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Arerii7/ytc/internal/storage"
)

func TestSubscriptionImport(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.Open(filepath.Join(dir, "ytc.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	const first = "UCabcdefghijklmnopqrstuv"
	const second = "UC01234567890123456789_-"
	path := filepath.Join(dir, "export")
	load := func(content string) error {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		return manageSubscriptions(store, path, "", "")
	}
	csv := "\ufeffИдентификатор канала,URL канала,Название канала\r\n" + first + ",https://www.youtube.com/channel/" + first + ",\"Канал, один\"\r\ninvalid,invalid,invalid\r\n"
	if err := load(csv); err != nil {
		t.Fatal(err)
	}
	opml := `<?xml version="1.0"?><opml><body><outline text="folder">
    <outline text="duplicate" xmlUrl="https://youtube.com/feeds/videos.xml?channel_id=` + first + `"/>
    <outline title="Two &amp; Three" xmlUrl="https://www.youtube.com/feeds/videos.xml?foo=1&amp;channel_id=` + second + `"/>
    <outline htmlUrl="https://youtube.com/channel/` + second + `"/>
    <outline xmlUrl="https://example.com/feeds/videos.xml?channel_id=` + second + `"/>
    </outline></body></opml>`
	for range 2 {
		if err := load(opml); err != nil {
			t.Fatal(err)
		}
	}
	if err := manageSubscriptions(store, "", "https://www.youtube.com/channel/"+first+"/videos", ""); err != nil {
		t.Fatal(err)
	}
	subs, err := store.ListSubscriptions()
	if err != nil || len(subs) != 2 || subs[0].ChannelName != "Two & Three" || subs[1].ChannelName != "Канал, один" {
		t.Fatalf("subscriptions %v, error %v", subs, err)
	}
	if err := load(`<opml><outline xmlUrl="https://youtube.com/channel/UCaaaaaaaaaaaaaaaaaaaaaa"/>`); err == nil || store.IsSubscribed("UCaaaaaaaaaaaaaaaaaaaaaa") {
		t.Fatal("malformed OPML imported")
	}
}
