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
