package config

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

//go:embed themes/*.toml layouts/*.toml
var presets embed.FS

type Interface struct {
	Theme       string
	Layout      string
	Transparent bool
	Borders     string
	Icons       string
	Mouse       bool
	Animations  bool
	Navigation  struct {
		Position    string
		ShowNumbers bool `toml:"show_numbers"`
		ShowCounts  bool `toml:"show_counts"`
		ShowLogo    bool `toml:"show_logo"`
		ShowQueue   bool `toml:"show_queue"`
		Compact     string
	}
	List struct {
		Style         string
		ShowHeader    bool `toml:"show_header"`
		ShowChannel   bool `toml:"show_channel"`
		ShowDuration  bool `toml:"show_duration"`
		ShowBookmarks bool `toml:"show_bookmarks"`
		ShowPlaying   bool `toml:"show_playing"`
		ShowScrollbar bool `toml:"show_scrollbar"`
		Selection     string
	}
	Preview struct {
		Enabled      bool
		Position     string
		WidthPercent int  `toml:"width_percent"`
		MaxWidth     int  `toml:"max_width"`
		ShowMetadata bool `toml:"show_metadata"`
		ShowActions  bool `toml:"show_actions"`
		DebounceMS   int  `toml:"debounce_ms"`
	}
	Player struct {
		Style            string
		ProgressStyle    string `toml:"progress_style"`
		ShowVolume       bool   `toml:"show_volume"`
		ShowQuality      bool   `toml:"show_quality"`
		ShowQueue        bool   `toml:"show_queue"`
		ShowSponsorBlock bool   `toml:"show_sponsorblock"`
		Compact          string
	}
	Status struct {
		ShowHints bool `toml:"show_hints"`
		Duration  int  `toml:"notification_duration_ms"`
	}
}

type Settings struct {
	Interface
	Colors map[string]string
	Keys   map[string][]string
}

func defaults() Interface {
	u := Interface{Theme: "ytc", Layout: "native", Transparent: true, Borders: "rounded", Icons: "unicode", Animations: true}
	n := &u.Navigation
	n.Position, n.ShowNumbers, n.ShowCounts, n.ShowLogo, n.Compact = "top", true, true, true, "auto"
	l := &u.List
	l.Style, l.Selection = "table", "bar"
	l.ShowHeader, l.ShowChannel, l.ShowDuration, l.ShowBookmarks, l.ShowPlaying, l.ShowScrollbar = true, true, true, true, true, true
	p := &u.Preview
	p.Enabled, p.Position, p.WidthPercent, p.MaxWidth, p.ShowMetadata, p.ShowActions, p.DebounceMS = true, "right", 38, 48, true, true, 110
	b := &u.Player
	b.Style, b.ProgressStyle, b.ShowVolume, b.ShowQuality, b.ShowQueue, b.ShowSponsorBlock, b.Compact = "full", "line", true, true, true, true, "auto"
	u.Status.ShowHints, u.Status.Duration = true, 2500
	return u
}

func (c Config) Dir() string {
	if c.Path == "" {
		return ConfigDir()
	}
	return filepath.Dir(c.Path)
}

func (c Config) Names(kind string) []string {
	var names []string
	add := func(files []os.DirEntry) {
		for _, f := range files {
			name, ok := strings.CutSuffix(f.Name(), ".toml")
			if ok && !f.IsDir() && validName.MatchString(name) && !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	files, _ := presets.ReadDir(kind)
	add(files)
	files, _ = os.ReadDir(filepath.Join(c.Dir(), kind))
	add(files)
	slices.Sort(names)
	return names
}

var validName = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
var validColor = regexp.MustCompile(`^(#[0-9a-fA-F]{6}|[0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$`)

func strict(data []byte, dst any) error {
	md, err := toml.Decode(string(data), dst)
	if err != nil {
		return err
	}
	if keys := md.Undecoded(); len(keys) > 0 {
		return fmt.Errorf("unknown option %s", keys[0])
	}
	return nil
}

func (c Config) preset(kind, name string) ([]byte, error) {
	if !validName.MatchString(name) {
		return nil, fmt.Errorf("invalid %s name %q", kind, name)
	}
	file := kind + "/" + name + ".toml"

	data, err := os.ReadFile(filepath.Join(c.Dir(), file))
	if os.IsNotExist(err) {
		return presets.ReadFile(file)
	}
	return data, err
}

// ThemeColors resolves only the requested palette and its parents.
func (c Config) ThemeColors(name string) (map[string]string, error) {
	return palette(name, c.preset)
}

func palette(name string, read func(string, string) ([]byte, error)) (map[string]string, error) {
	roles := strings.Fields("background foreground muted accent secondary border border_focused selection_bg selection_fg success warning error progress_filled progress_empty playing bookmark")
	colors := make(map[string]string, len(roles))
	seen := map[string]bool{}
	for name != "" {
		if seen[name] || len(seen) > 32 {
			return nil, fmt.Errorf("recursive theme %q", name)
		}
		seen[name] = true
		data, err := read("themes", name)
		if err != nil {
			return nil, err
		}
		var t struct {
			Name, Inherits      string
			Palette, Components map[string]string
		}
		if err = strict(data, &t); err != nil {
			return nil, err
		}
		for _, part := range []map[string]string{t.Components, t.Palette} {
			for k, v := range part {
				if !slices.Contains(roles, k) || !validColor.MatchString(v) {
					return nil, fmt.Errorf("invalid color %s=%q", k, v)
				}
				if colors[k] == "" {
					colors[k] = v
				}
			}
		}
		name = t.Inherits
	}
	for _, k := range strings.Fields("background foreground muted accent secondary border selection_bg selection_fg success warning error") {
		if colors[k] == "" {
			return nil, fmt.Errorf("missing color %s", k)
		}
	}
	for k, base := range map[string]string{"border_focused": "accent", "progress_filled": "accent", "progress_empty": "border", "playing": "success", "bookmark": "warning"} {
		if colors[k] == "" {
			colors[k] = colors[base]
		}
	}
	return colors, nil
}

func (c Config) Resolve(theme, layout string) (Settings, error) {
	var s Settings
	var buf bytes.Buffer
	if c.UI != nil {
		if err := toml.NewEncoder(&buf).Encode(c.UI); err != nil {
			return s, err
		}
	}
	u := defaults()
	if err := strict(buf.Bytes(), &u); err != nil {
		return s, err
	}
	if layout == "" {
		layout = u.Layout
	}
	data, err := c.preset("layouts", layout)
	if err != nil {
		return s, err
	}
	u = defaults()
	if err = strict(data, &u); err != nil {
		return s, err
	}
	if err = strict(buf.Bytes(), &u); err != nil {
		return s, err
	}
	u.Layout = layout
	if theme != "" {
		u.Theme = theme
	}
	for _, item := range [][2]string{
		{u.Borders, "rounded square none"},
		{u.Icons, "unicode ascii"},
		{u.List.Style, "table cards"},
		{u.List.Selection, "bar arrow"},
		{u.Navigation.Position, "top sidebar auto"},
		{u.Navigation.Compact, "auto always never"},
		{u.Player.Compact, "auto always never"},
		{u.Player.Style, "full compact"},
		{u.Player.ProgressStyle, "line thin blocks ascii"},
		{u.Preview.Position, "right left"},
	} {
		if !slices.Contains(strings.Fields(item[1]), item[0]) {
			return s, fmt.Errorf("invalid value %q (expected %s)", item[0], item[1])
		}
	}
	p := u.Preview
	if p.WidthPercent < 20 || p.WidthPercent > 60 || p.MaxWidth < 16 || p.MaxWidth > 80 || p.DebounceMS < 0 || p.DebounceMS > 5000 || u.Status.Duration < 0 || u.Status.Duration > 60000 {
		return s, fmt.Errorf("invalid preview dimensions or UI timing")
	}
	s.Interface = u
	s.Colors, err = c.ThemeColors(u.Theme)
	if err != nil {
		return s, err
	}
	s.Keys, err = loadKeys(filepath.Join(c.Dir(), "keymap.toml"))
	return s, err
}

// Builtin ignores local files, including invalid overrides of the default preset.
func Builtin() Settings {
	colors, err := palette("ytc", func(kind, name string) ([]byte, error) { return presets.ReadFile(kind + "/" + name + ".toml") })
	if err != nil {
		panic(err)
	}
	keys, _ := loadKeys("")
	return Settings{Interface: defaults(), Colors: colors, Keys: keys}
}
