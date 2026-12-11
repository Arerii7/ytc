package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/player"
	"github.com/Arerii7/ytc/internal/provider"
	"github.com/Arerii7/ytc/internal/storage"
	"github.com/Arerii7/ytc/internal/tui"
)

const version = "0.1.1"

func main() { os.Exit(run()) }

func run() int {
	var (
		flagImport     string
		flagSubscribe  string
		flagAudio      bool
		flagContinue   bool
		flagFeed       bool
		flagQuality    string
		flagLang       string
		flagCookies    string
		flagProxy      string
		flagPreview    string
		flagNoShorts   bool
		flagShowShorts bool
		flagDoctor     bool
		flagVersion    bool
	)

	flag.BoolVar(&flagAudio, "a", false, "audio-only mode")
	flag.BoolVar(&flagContinue, "c", false, "continue the last watched video")
	flag.BoolVar(&flagFeed, "s", false, "open RSS subscriptions feed tab")
	flag.StringVar(&flagQuality, "q", "", "video quality (best, 1080, 720, 480, 360)")
	flag.StringVar(&flagLang, "lang", "", "UI language (auto, en, ru)")
	flag.StringVar(&flagCookies, "cookies", "", "browser for yt-dlp cookies (e.g. firefox, chromium)")
	flag.StringVar(&flagProxy, "proxy", "", "HTTP/SOCKS proxy URL")
	flag.StringVar(&flagPreview, "preview", "", "thumbnail protocol (auto, kitty, ansi, sixel, iterm2, none)")
	flag.BoolVar(&flagNoShorts, "no-shorts", false, "hide YouTube Shorts")
	flag.BoolVar(&flagShowShorts, "shorts", false, "show YouTube Shorts")
	flag.BoolVar(&flagDoctor, "doctor", false, "check dependencies, terminal preview support, and paths")
	flag.BoolVar(&flagVersion, "version", false, "print version and config/data paths")
	flag.StringVar(&flagImport, "import", "", "import subscriptions from YouTube Takeout CSV or OPML")
	flag.StringVar(&flagSubscribe, "subscribe", "", "subscribe to a YouTube channel URL, ID or @handle")
	flag.Parse()

	if flagVersion {
		fmt.Printf("ytc %s\nconfig: %s\ndata:   %s\ncache:  %s\n", version, config.ConfigPath(), config.DataDir(), config.CacheDir())
		return 0
	}

	if flagDoctor {
		cfg, _ := config.Load()
		if flagPreview != "" {
			cfg.PreviewProtocol = flagPreview
		}
		if flagLang != "" {
			cfg.Language = flagLang
		}
		if err := provider.RunDoctor(os.Stdout, cfg); err != nil {
			return 1
		}
		return 0
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Config load error:", err)
		return 1
	}

	if flagAudio {
		cfg.AudioOnly = true
	}
	if flagQuality != "" {
		cfg.Quality = flagQuality
	}
	if flagLang != "" {
		cfg.Language = flagLang
	}
	if flagCookies != "" {
		cfg.CookiesFromBrowser = flagCookies
	}
	if flagProxy != "" {
		cfg.Proxy = flagProxy
	}
	if flagPreview != "" {
		cfg.PreviewProtocol = flagPreview
	}
	if flagNoShorts {
		cfg.HideShorts = true
	}
	if flagShowShorts {
		cfg.HideShorts = false
	}

	dbPath := filepath.Join(config.DataDir(), "ytc.db")
	store, err := storage.Open(dbPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Database error:", err)
		return 1
	}
	defer store.Close()

	if flagImport != "" || flagSubscribe != "" {
		if err := manageSubscriptions(store, flagImport, flagSubscribe, cfg.Proxy); err != nil {
			fmt.Fprintln(os.Stderr, "Subscription error:", err)
			return 1
		}
		return 0
	}

	if err := provider.CheckDependencies(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 1
	}

	prov := provider.New(cfg)
	ctrl := player.NewController(cfg, store)
	defer ctrl.Close()

	// Mode 1: Continue last watched video directly (ani-cli -c style)
	if flagContinue {
		last, err := store.LastWatched()
		if err != nil || last == nil {
			fmt.Fprintln(os.Stderr, "Watch history is empty.")
			return 1
		}
		fmt.Printf("▶ Resuming: %s (at %s)\n", last.Video.Title, provider.FormatDuration(int64(last.PositionSec)))
		if err := ctrl.Play(last.Video, cfg.AudioOnly, true); err != nil {
			fmt.Fprintln(os.Stderr, "Playback error:", err)
			return 1
		}
		waitUntilPlaybackEnds(ctrl)
		return 0
	}

	query := strings.TrimSpace(strings.Join(flag.Args(), " "))

	// Mode 2: Direct URL playback (YouTube or any yt-dlp supported URL)
	if provider.PlaylistURL(query) == "" && (strings.HasPrefix(query, "http://") || strings.HasPrefix(query, "https://")) {
		fmt.Println("Fetching metadata...")
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		v, err := prov.ResolveURL(ctx, query)
		cancel()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			return 1
		}
		fmt.Printf("▶ %s [%s]\n", v.Title, v.Channel)
		if err := ctrl.Play(v, cfg.AudioOnly, true); err != nil {
			fmt.Fprintln(os.Stderr, "Playback error:", err)
			return 1
		}
		waitUntilPlaybackEnds(ctrl)
		return 0
	}

	// Mode 3: Full interactive TUI
	initTab := tui.TabSearch
	if flagFeed {
		initTab = tui.TabFeed
	}
	model := tui.NewModel(cfg, store, prov, ctrl, tui.Options{
		InitialQuery: query,
		InitialTab:   initTab,
	})

	defer model.Close()
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "TUI error:", err)
		return 1
	}
	if model.UsedKitty() {
		// Clean up uploaded Kitty Graphics Protocol images from terminal memory.
		_, _ = os.Stdout.WriteString("\x1b_Ga=d,d=A,q=2\x1b\\")
	}
	return 0
}

func waitUntilPlaybackEnds(ctrl *player.Controller) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case <-sigCh:
	case <-ctrl.WaitIdle():
	}
}
