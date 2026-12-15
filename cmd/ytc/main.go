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
	"github.com/BurntSushi/toml"
)

const version = "0.4.0"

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
	flag.StringVar(&flagQuality, "q", "", "video quality (best or a positive height, e.g. 720, 1080p, 1440)")
	codec := flag.String("codec", "", "preferred video codec (auto, h264, vp9, av1)")
	audioLang := flag.String("audio-lang", "", "preferred audio language (auto, ru, en, ...)")
	protocol := flag.String("protocol", "", "stream protocol (auto, https)")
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
	path := flag.String("config", "", "path to config.toml")
	theme := flag.String("theme", "", "override UI theme")
	layout := flag.String("layout", "", "override UI layout")
	themes := flag.Bool("list-themes", false, "list built-in and local themes")
	layouts := flag.Bool("list-layouts", false, "list built-in and local layouts")
	check := flag.Bool("check-config", false, "validate configuration and selected presets")
	defaults := flag.Bool("print-default-config", false, "print default configuration")
	flag.Parse()
	if *defaults {
		c := config.Default()
		c.UI = map[string]any{"theme": "ytc", "layout": "native"}
		if err := toml.NewEncoder(os.Stdout).Encode(c); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	create := *path == ""
	if create {
		*path = config.ConfigPath()
	}
	if *themes || *layouts {
		c := config.Config{Path: *path}
		if *themes {
			fmt.Println(strings.Join(c.Names("themes"), "\n"))
		}
		if *layouts {
			fmt.Println(strings.Join(c.Names("layouts"), "\n"))
		}
		return 0
	}

	if flagVersion {
		fmt.Printf("ytc %s\nconfig: %s\ndata:   %s\ncache:  %s\n", version, *path, config.DataDir(), config.CacheDir())
		return 0
	}

	cfg, err := config.LoadFile(*path, create && !*check)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Config %s: %v\n", *path, err)
		return 1
	}

	if flagQuality != "" {
		cfg.Quality = flagQuality
	}
	if flagLang != "" {
		cfg.Language = flagLang
	}
	if flagPreview != "" {
		cfg.PreviewProtocol = flagPreview
	}
	if *codec != "" {
		cfg.VideoCodec = *codec
	}
	if *audioLang != "" {
		cfg.AudioLanguage = *audioLang
	}
	if *protocol != "" {
		cfg.StreamProtocol = *protocol
	}
	if err := cfg.NormalizeMedia(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if *check || flagDoctor {
		if err := config.CheckFile(*path); err != nil {
			fmt.Fprintf(os.Stderr, "Config %s: %v\n", *path, err)
			return 1
		}
	}
	if flagDoctor {
		if err := provider.RunDoctor(os.Stdout, cfg); err != nil {
			return 1
		}
		return 0
	}
	settings, err := cfg.Resolve(*theme, *layout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "UI:", err)
		if *check || *theme != "" || *layout != "" {
			return 1
		}
		settings = config.Builtin()
	}
	if *check {
		fmt.Println("OK", *path)
		return 0
	}
	if flagAudio {
		cfg.AudioOnly = true
	}
	if flagCookies != "" {
		cfg.CookiesFromBrowser = flagCookies
	}
	if flagProxy != "" {
		cfg.Proxy = flagProxy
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
		return waitUntilPlaybackEnds(ctrl)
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
		return waitUntilPlaybackEnds(ctrl)
	}

	// Mode 3: Full interactive TUI
	if err := ctrl.RestoreQueue(); err != nil {
		fmt.Fprintln(os.Stderr, "Queue:", err)
		return 1
	}
	initTab := tui.TabSearch
	if flagFeed {
		initTab = tui.TabFeed
	}
	model := tui.NewModel(cfg, store, prov, ctrl, tui.Options{
		InitialQuery: query, Settings: &settings, Theme: *theme, Layout: *layout,
		InitialTab: initTab,
	})

	defer model.Close()
	opts := []tea.ProgramOption{tea.WithAltScreen()}
	if settings.Mouse {
		opts = append(opts, tea.WithMouseCellMotion())
	}
	p := tea.NewProgram(model, opts...)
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

func waitUntilPlaybackEnds(ctrl *player.Controller) int {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case <-sigCh:
	case <-ctrl.WaitIdle():
		if msg := ctrl.State().LastError; msg != "" {
			fmt.Fprintln(os.Stderr, msg)
			return 1
		}
	}
	return 0
}
