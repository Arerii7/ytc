package provider

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Arerii7/ytc/internal/config"
)

func TestFormatSelector(t *testing.T) {
	if got := FormatSelector(config.Config{Quality: "1080"}, false); got != "bestvideo[height<=1080]+bestaudio/best[height<=1080]/best" {
		t.Fatalf("unexpected 1080 selector: %s", got)
	}
	if got := FormatSelector(config.Config{Quality: "720p"}, false); got != "bestvideo[height<=720]+bestaudio/best[height<=720]/best" {
		t.Fatalf("unexpected 720p selector: %s", got)
	}
	if got := FormatSelector(config.Config{Quality: "1080"}, true); got != "bestaudio/best" {
		t.Fatalf("unexpected audio selector: %s", got)
	}
	if got := FormatSelector(config.Config{Quality: "best"}, false); got != "bestvideo+bestaudio/best" {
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

func TestDetectPreviewSupportAndDoctor(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "ghostty")
	t.Setenv("KITTY_WINDOW_ID", "")
	proto, _ := DetectPreviewSupport("auto")
	if !strings.HasPrefix(proto, "kitty") {
		t.Fatalf("expected kitty for ghostty, got %q", proto)
	}

	var buf bytes.Buffer
	_ = RunDoctor(&buf, config.Default())
	out := buf.String()
	if !strings.Contains(out, "ytc doctor") || !strings.Contains(out, "mpv") || !strings.Contains(out, "yt-dlp") {
		t.Fatalf("unexpected doctor output:\n%s", out)
	}
}

func TestPlaylistURL(t *testing.T) {
	for _, raw := range []string{"https://youtube.com/playlist?list=PL_1", "https://youtu.be/abc?list=PL_1", "music.youtube.com/watch?v=foo&list=PL_1&index=2"} {
		if got := PlaylistURL(raw); got != "https://www.youtube.com/playlist?list=PL_1" {
			t.Fatal(raw, got)
		}
	}
	for _, raw := range []string{"https://youtube.com/watch?v=abc", "https://example.com/playlist?list=PL_1", "some playlist"} {
		if PlaylistURL(raw) != "" {
			t.Fatal(raw)
		}
	}
	item, ok := ParseYtdlpJSONLine(`{"id":"PL_1","url":"https://www.youtube.com/playlist?list=PL_1"}`)
	if !ok || !item.IsPlaylist {
		t.Fatal(item)
	}
}

func TestMediaPreferences(t *testing.T) {
	cfg := config.Config{Quality: "720", AudioLanguage: "ru", StreamProtocol: "https"}
	for codec, prefix := range map[string]string{"h264": "avc1", "vp9": "vp9", "av1": "av01"} {
		cfg.VideoCodec = codec
		formats := strings.Split(FormatSelector(cfg, false), "/")
		if len(formats) != 9 || !strings.Contains(formats[0], "^ru(?:-|$)") || strings.Contains(formats[2], "language") {
			t.Fatalf("language preference and fallback: %v", formats)
		}
		for i, choice := range formats {
			if strings.Contains(choice, "[vcodec^="+prefix+"]") != (i < 4) || strings.Count(choice, "[protocol=https]") != 1+strings.Count(choice, "+") {
				t.Fatalf("missing constraints: %s", choice)
			}
		}
	}
	audio := FormatSelector(cfg, true)
	if !strings.HasPrefix(audio, "bestaudio[protocol=https][language") || strings.Contains(audio, "vcodec") || !strings.HasSuffix(audio, "/best[protocol=https]") {
		t.Fatal(audio)
	}
}
