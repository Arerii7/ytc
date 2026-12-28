package provider

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/models"
)

func TestDownloadReportsCause(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PATH", d)
	cfg := config.Default()
	cfg.DownloadDir = d
	cfg.Proxy = "http://user:private@localhost"
	p := New(cfg)
	v := models.VideoItem{URL: "https://example.invalid/video"}
	if _, err := p.Download(context.Background(), v, false, nil); err == nil || !strings.Contains(err.Error(), "yt-dlp") {
		t.Fatalf("missing executable: %v", err)
	}
	script := `#!/bin/sh
echo '[download] 42.0%'
printf 'ERROR: \033[31mAccess denied\033[0m http://user:private@localhost https://example.invalid/?token=private\n' >&2
echo 'trailing output'
exit 1
`
	if err := os.WriteFile(filepath.Join(d, "yt-dlp"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	var progress float64
	_, err := p.Download(context.Background(), v, false, func(pct float64) { progress = pct })
	if progress != 42 || err == nil || !strings.Contains(err.Error(), "Access denied") || strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), "\x1b") {
		t.Fatalf("progress %.1f, error %v", progress, err)
	}
}

func TestDownloadTrailingSlashAndLongLine(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PATH", d)
	outFile := filepath.Join(d, "video.mkv")
	// Emit a >70KiB line before the final path to verify scanner buffer >64KiB.
	script := "#!/bin/sh\n" +
		"printf 'INFO: %075000d\\n' 0\n" +
		"echo '[download] 100.0%'\n" +
		"echo '" + outFile + "'\n"
	if err := os.WriteFile(filepath.Join(d, "yt-dlp"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.DownloadDir = d + string(os.PathSeparator)
	p := New(cfg)
	got, err := p.Download(context.Background(), models.VideoItem{URL: "https://example.invalid/v"}, false, nil)
	if err != nil || got != outFile {
		t.Fatalf("got=%q err=%v, want %q", got, err, outFile)
	}
}
