package core

import "testing"

func TestFFIRoundtripEmptyInputs(t *testing.T) {
	items, err := Search("", "", 10, true, "")
	if err != nil {
		t.Fatalf("empty search returned error: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected 0 items, got %d", len(items))
	}

	rssItems, err := FetchRSS([]string{}, "")
	if err != nil {
		t.Fatalf("empty rss returned error: %v", err)
	}
	if len(rssItems) != 0 {
		t.Fatalf("expected 0 rss items, got %d", len(rssItems))
	}

	segs, err := FetchSponsorBlock("", nil, "")
	if err != nil {
		t.Fatalf("empty sponsorblock returned error: %v", err)
	}
	if len(segs) != 0 {
		t.Fatalf("expected 0 segments, got %d", len(segs))
	}

	art, err := RenderPreview("", "k", "", 10, 5, "ansi", "")
	if err != nil {
		t.Fatalf("empty preview returned error: %v", err)
	}
	if art.Display != "" || art.Transmit != "" {
		t.Fatalf("expected empty preview, got %+v", art)
	}
}

func TestEmptySearchPage(t *testing.T) {
	page, err := SearchPage("", "", "", true, "")
	if err != nil || len(page.Items) != 0 || page.Continuation != "" {
		t.Fatalf("unexpected empty search page %+v, error %v", page, err)
	}
}

func TestFFIRejectsTruncation(t *testing.T) {
	if _, err := SearchPage("\x00discarded", "", "", false, ""); err == nil {
		t.Fatal("truncated search")
	}
	if _, err := ResolveChannel("UC01234567890123456789_-\x00extra", ""); err == nil {
		t.Fatal("truncated channel")
	}
	if _, err := RenderPreview("invalid", "", "", ^uint32(0), ^uint32(0), "ansi", ""); err == nil {
		t.Fatal("oversized preview accepted")
	}
	if items, err := FetchRSS(nil, ""); err != nil || len(items) != 0 {
		t.Fatal(items, err)
	}
}

func TestConcurrentFFI(t *testing.T) {
	for range 8 {
		t.Run("roundtrip", func(t *testing.T) {
			t.Parallel()
			for range 100 {
				const id = "UC01234567890123456789_-"
				if got, err := ResolveChannel(id, ""); err != nil || got != id {
					t.Fatal(got, err)
				}
				if _, err := ResolveChannel("UCbad", ""); err == nil {
					t.Fatal("expected error")
				}
				if page, err := SearchPage("", "", "", true, ""); err != nil || len(page.Items) != 0 {
					t.Fatal(page, err)
				}
			}
		})
	}
}
