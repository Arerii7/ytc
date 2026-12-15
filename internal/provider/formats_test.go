package provider

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Arerii7/ytc/internal/config"
)

// Use the installed selector parser without contacting YouTube, loading
// user plugins or downloading media.
func TestYtdlpFormatSelection(t *testing.T) {
	if _, err := exec.LookPath("yt-dlp"); err != nil {
		t.Skip("yt-dlp unavailable")
	}
	const metadata = `{"title":"Test","id":"1234","extractor":"test","extractor_key":"Test","webpage_url":"https://example.invalid/watch","formats":[
 {"format_id":"h264","ext":"mp4","url":"https://example.invalid/v1","vcodec":"avc1.4d401f","acodec":"none","height":720},
 {"format_id":"av1","ext":"mp4","url":"https://example.invalid/v2","vcodec":"av01","acodec":"none","height":1080},
 {"format_id":"ru","ext":"m4a","url":"https://example.invalid/a1","vcodec":"none","acodec":"mp4a","language":"ru-RU","abr":64},
 {"format_id":"en","ext":"m4a","url":"https://example.invalid/a2","vcodec":"none","acodec":"mp4a","language":"en","abr":128}]}`
	path := filepath.Join(t.TempDir(), "info.json")
	if err := os.WriteFile(path, []byte(metadata), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Quality = "best"
	cfg.AudioLanguage = "ru"
	check := func(selector, want string) {
		t.Helper()
		cmd := exec.Command("yt-dlp", "--ignore-config", "--no-plugin-dirs", "--simulate", "--load-info-json", path, "--print", "format_id", "-f", selector)
		out, err := cmd.Output()
		if err != nil || strings.TrimSpace(string(out)) != want {
			if e, ok := err.(*exec.ExitError); ok {
				t.Log(string(e.Stderr))
			}
			t.Fatalf("selector %q returned %q (%v), want %q", selector, out, err, want)
		}
	}
	check(FormatSelector(cfg, false), "av1+ru")
	check(FormatSelector(cfg, true), "ru")
	cfg.StreamProtocol = "https"
	cfg.VideoCodec = "h264"
	check(FormatSelector(cfg, false), "h264+ru")
	cfg.VideoCodec = "vp9"
	check(FormatSelector(cfg, false), "av1+ru")
	cfg.Quality = "720"
	check(FormatSelector(cfg, false), "h264+ru")
	cfg.VideoCodec = "h264"
	cfg.AudioLanguage = "de"
	check(FormatSelector(cfg, false), "h264+en")
}
