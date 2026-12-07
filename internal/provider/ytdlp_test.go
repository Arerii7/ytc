package provider

import "testing"

func TestFormatSelector(t *testing.T) {
	if got := FormatSelector("1080", false); got != "bestvideo[height<=1080]+bestaudio/best[height<=1080]/best" {
		t.Fatalf("unexpected 1080 selector: %s", got)
	}
	if got := FormatSelector("720p", false); got != "bestvideo[height<=720]+bestaudio/best[height<=720]/best" {
		t.Fatalf("unexpected 720p selector: %s", got)
	}
	if got := FormatSelector("1080", true); got != "bestaudio/best" {
		t.Fatalf("unexpected audio selector: %s", got)
	}
	if got := FormatSelector("best", false); got != "bestvideo+bestaudio/best" {
		t.Fatalf("unexpected best selector: %s", got)
	}
}

func TestParseYtdlpJSONLine(t *testing.T) {
	line := `{"id":"abc123def45","title":"Demo","channel":"Chan","channel_id":"UC99","duration":125,"view_count":15000}`
	item, ok := ParseYtdlpJSONLine(line)
	if !ok {
		t.Fatal("expected valid parse")
	}
	if item.Duration != "2:05" || item.Views != "15.0K views" || item.URL != "https://www.youtube.com/watch?v=abc123def45" {
		t.Fatalf("unexpected parsed item: %+v", item)
	}
}
