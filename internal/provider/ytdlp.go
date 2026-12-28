package provider

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

	"github.com/charmbracelet/x/ansi"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/core"
	"github.com/Arerii7/ytc/internal/models"
)

var diagnosticURL = regexp.MustCompile(`(?i)(https?|socks[45]h?)://[^[:space:]]+`)

// Keep a bounded, single-line diagnostic. URLs may include proxy passwords
// or signed query parameters and must not end up in the downloads tab.
func downloadDiagnostic(line, proxy string) string {
	line = ansi.Strip(line)
	if proxy != "" {
		line = strings.ReplaceAll(line, proxy, "[proxy]")
	}
	line = diagnosticURL.ReplaceAllString(line, "[URL]")
	line = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, line)
	line = strings.TrimSpace(strings.TrimPrefix(line, "ERROR:"))
	if runes := []rune(line); len(runes) > 400 {
		return string(runes[:399]) + "…"
	}
	return line
}

var progressRegex = regexp.MustCompile(`\[download\]\s+(\d+(?:\.\d+)?)%`)

type Provider struct {
	mu  sync.RWMutex
	cfg config.Config
}

func New(cfg config.Config) *Provider {
	return &Provider{cfg: cfg}
}

func (p *Provider) SetQuality(q string) {
	p.mu.Lock()
	p.cfg.Quality = q
	p.mu.Unlock()
}

func (p *Provider) format(audioOnly bool) string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return FormatSelector(p.cfg, audioOnly)
}

func CheckDependencies() error {
	var missing []string
	for _, bin := range []string{"mpv", "yt-dlp"} {
		if _, err := exec.LookPath(bin); err != nil {
			missing = append(missing, bin)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing dependencies: %s (install via your package manager)", strings.Join(missing, ", "))
	}
	return nil
}

func FormatSelector(cfg config.Config, audioOnly bool) string {
	protocol := ""
	if cfg.StreamProtocol == "https" {
		protocol = "[protocol=https]"
	}
	audio, combined := "bestaudio"+protocol, "best"+protocol
	video := "bestvideo" + protocol
	height := ""
	q := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(cfg.Quality)), "p")
	if q != "" && q != "best" {
		n, err := strconv.Atoi(q)
		if err != nil || n <= 0 {
			n = 1080
		}
		height = fmt.Sprintf("[height<=%d]", n)
	}

	language := ""
	if lang := cfg.AudioLanguage; lang != "" && lang != "auto" {
		language = "[language~='(?i)^" + lang + "(?:-|$)']"
	}
	var choices []string
	if audioOnly {
		if language != "" {
			choices = append(choices, audio+language, combined+language)
		}
		choices = append(choices, audio, combined)
	} else {
		// Relax the codec only after trying both split and muxed formats.
		// Every alternative retains the requested transport and audio preference.
		addVideo := func(codec string) {
			v, b := video+codec+height, combined+codec+height
			if language != "" {
				choices = append(choices, v+"+"+audio+language, b+language)
			}
			choices = append(choices, v+"+"+audio, b)
		}
		if codec := map[string]string{"h264": "avc1", "vp9": "vp9", "av1": "av01"}[cfg.VideoCodec]; codec != "" {
			addVideo("[vcodec^=" + codec + "]")
		}
		addVideo("")
		if height != "" {
			choices = append(choices, combined)
		}
	}
	return strings.Join(choices, "/")
}

func (p *Provider) baseYtdlpArgs() []string {
	var args []string
	if p.cfg.CookiesFromBrowser != "" {
		args = append(args, "--cookies-from-browser", p.cfg.CookiesFromBrowser)
	}
	if p.cfg.Proxy != "" {
		args = append(args, "--proxy", p.cfg.Proxy)
	}
	return args
}

func (p *Provider) SearchPage(ctx context.Context, query, filter, continuation string, hideShorts bool) (models.SearchPage, string, error) {
	backend := strings.ToLower(strings.TrimSpace(p.cfg.SearchBackend))
	if continuation != "" || backend != "yt-dlp" {
		page, err := core.SearchPage(query, filter, continuation, hideShorts, p.cfg.Proxy)
		// Falling back on a continuation would fetch the first page again.
		if continuation != "" || backend == "rust" || (err == nil && (len(page.Items) > 0 || page.Continuation != "")) {
			return page, "rust-innertube", err
		}
	}

	items, err := p.searchYtdlp(ctx, query, filter, p.cfg.SearchLimit, hideShorts)
	return models.SearchPage{Items: items}, "yt-dlp", err
}

type ytdlpFlatEntry struct {
	Availability string  `json:"availability"`
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Channel      string  `json:"channel"`
	Uploader     string  `json:"uploader"`
	ChannelID    string  `json:"channel_id"`
	Duration     float64 `json:"duration"`
	DurationStr  string  `json:"duration_string"`
	ViewCount    int64   `json:"view_count"`
	UploadDate   string  `json:"upload_date"`
	Thumbnail    string  `json:"thumbnail"`
	URL          string  `json:"url"`
	WebpageURL   string  `json:"webpage_url"`
	IsLive       bool    `json:"is_live"`
}

func (p *Provider) searchYtdlp(ctx context.Context, query, filter string, limit int, hideShorts bool) ([]models.VideoItem, error) {
	target := fmt.Sprintf("ytsearch%d:%s", limit, query)
	if filter == "playlists" {
		target = "https://www.youtube.com/results?sp=EgIQAw%3D%3D&search_query=" + url.QueryEscape(query)
	}
	args := append(p.baseYtdlpArgs(), "--flat-playlist", "--playlist-end", strconv.Itoa(limit), "--dump-json", "--no-warnings", target)
	return p.runFlatList(ctx, args, hideShorts)
}

func (p *Provider) FetchChannelVideos(ctx context.Context, channelID string, limit int, hideShorts bool) ([]models.VideoItem, error) {
	if limit <= 0 {
		limit = 20
	}
	url := fmt.Sprintf("https://www.youtube.com/channel/%s/videos", channelID)
	args := append(p.baseYtdlpArgs(), "--flat-playlist", "--playlist-end", strconv.Itoa(limit), "--dump-json", "--no-warnings", url)
	return p.runFlatList(ctx, args, hideShorts)
}

func (p *Provider) ResolveURL(ctx context.Context, rawURL string) (models.VideoItem, error) {
	args := append(p.baseYtdlpArgs(), "--no-playlist", "--dump-json", "--no-warnings", "--", rawURL)
	items, err := p.runFlatList(ctx, args, false)
	if err != nil {
		return models.VideoItem{}, err
	}
	if len(items) == 0 {
		return models.VideoItem{}, fmt.Errorf("failed to resolve metadata for %s", rawURL)
	}
	return items[0], nil
}

// yt-dlp may spawn ffmpeg with inherited pipes. Cancelling just the
// parent leaves the scanner blocked until the last writer exits.
func ytdlpCommand(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "yt-dlp", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if err == syscall.ESRCH {
			return os.ErrProcessDone
		}
		return err
	}
	cmd.WaitDelay = 2 * time.Second
	return cmd
}

func waitYtdlp(cmd *exec.Cmd, scanner *bufio.Scanner) error {
	if err := scanner.Err(); err != nil {
		// A writer blocked on an unread oversized line cannot exit on its own.
		_ = cmd.Cancel()
		_ = cmd.Wait()
		return err
	}
	return cmd.Wait()
}

func (p *Provider) runFlatList(ctx context.Context, args []string, hideShorts bool) ([]models.VideoItem, error) {
	cmd := ytdlpCommand(ctx, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	stopClose := context.AfterFunc(ctx, func() { _ = stdout.Close() })
	defer stopClose()
	var items []models.VideoItem
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 256*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		item, ok := ParseYtdlpJSONLine(line)
		if !ok {
			continue
		}
		if hideShorts && item.IsShort {
			continue
		}
		items = append(items, item)
	}
	if err := waitYtdlp(cmd, scanner); err != nil && len(items) == 0 {
		return nil, fmt.Errorf("yt-dlp failed: %w", err)
	}
	return items, nil
}

func ParseYtdlpJSONLine(line string) (models.VideoItem, bool) {
	var e ytdlpFlatEntry
	if err := json.Unmarshal([]byte(line), &e); err != nil || e.ID == "" {
		return models.VideoItem{}, false
	}
	return e.videoItem(), true
}

func (e ytdlpFlatEntry) videoItem() models.VideoItem {
	channel := e.Channel
	if channel == "" {
		channel = e.Uploader
	}
	dur := e.DurationStr
	if dur == "" && e.Duration > 0 {
		dur = FormatDuration(int64(e.Duration))
	}
	if e.IsLive && dur == "" {
		dur = "LIVE"
	}
	url := e.WebpageURL
	if url == "" {
		if strings.HasPrefix(e.URL, "http") {
			url = e.URL
		} else {
			url = "https://www.youtube.com/watch?v=" + e.ID
		}
	}
	thumb := e.Thumbnail
	if thumb == "" && len(e.ID) == 11 {
		thumb = fmt.Sprintf("https://i.ytimg.com/vi/%s/hqdefault.jpg", e.ID)
	}
	playlist := PlaylistURL(url)
	isPlaylist := playlist != "" && strings.Contains(url, "/playlist?")
	if isPlaylist {
		url = playlist
	}
	isShort := strings.Contains(url, "/shorts/")
	return models.VideoItem{
		ID:          e.ID,
		Title:       e.Title,
		Channel:     channel,
		ChannelID:   e.ChannelID,
		Duration:    dur,
		DurationSec: int64(e.Duration),
		Views:       formatViews(e.ViewCount),
		Published:   e.UploadDate,
		Thumbnail:   thumb,
		URL:         url,
		IsLive:      e.IsLive,
		IsShort:     isShort,
		IsPlaylist:  isPlaylist,
	}
}

func (p *Provider) Download(ctx context.Context, video models.VideoItem, audioOnly bool, onProgress func(float64)) (string, error) {
	dir := filepath.Clean(p.cfg.DownloadDir)
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("download directory: %w", err)
	}
	outTpl := filepath.Join(dir, "%(title).120s [%(id)s].%(ext)s")
	args := append(p.baseYtdlpArgs(),
		"--newline",
		"--no-playlist",
		"--progress",
		"--no-warnings",
		"-f", p.format(audioOnly),
		"-o", outTpl,
		"--print", "after_move:filepath",
	)
	if audioOnly {
		args = append(args, "-x", "--audio-format", "opus")
	} else {
		args = append(args, "--merge-output-format", "mkv")
	}
	if p.cfg.SponsorBlock {
		args = append(args, "--sponsorblock-mark", "all")
	}
	args = append(args, "--", video.URL)

	cmd := ytdlpCommand(ctx, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("yt-dlp: %w", err)
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("yt-dlp: %w", err)
	}

	stopClose := context.AfterFunc(ctx, func() { _ = stdout.Close() })
	defer stopClose()
	dirPrefix := dir + string(os.PathSeparator)
	var finalPath, diagnostic, lastLine string
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if m := progressRegex.FindStringSubmatch(line); len(m) == 2 {
			if pct, err := strconv.ParseFloat(m[1], 64); err == nil && onProgress != nil {
				onProgress(pct)
			}
			continue
		}
		if cleaned := filepath.Clean(line); strings.HasPrefix(cleaned, dirPrefix) {
			finalPath = cleaned
		} else if line != "" {
			lastLine = line
			if strings.HasPrefix(line, "ERROR:") {
				diagnostic = line
			}
		}
	}
	if err := waitYtdlp(cmd, scanner); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if diagnostic == "" {
			diagnostic = lastLine
		}
		if detail := downloadDiagnostic(diagnostic, p.cfg.Proxy); detail != "" {
			return "", fmt.Errorf("yt-dlp: %s (%w)", detail, err)
		}
		return "", fmt.Errorf("yt-dlp: %w", err)
	}
	if onProgress != nil {
		onProgress(100)
	}
	return finalPath, nil
}

func FormatDuration(sec int64) string {
	if sec <= 0 {
		return "0:00"
	}
	h := sec / 3600
	m := (sec % 3600) / 60
	s := sec % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

func formatViews(n int64) string {
	if n <= 0 {
		return ""
	}
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM views", float64(n)/1_000_000.0)
	case n >= 1_000:
		return fmt.Sprintf("%.1fK views", float64(n)/1_000.0)
	default:
		return fmt.Sprintf("%d views", n)
	}
}
