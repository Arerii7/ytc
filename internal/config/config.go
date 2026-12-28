package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

type Config struct {
	UI   map[string]any `toml:"ui,omitempty"`
	Path string         `toml:"-"`

	Language           string   `toml:"language"`
	Quality            string   `toml:"quality"`
	VideoCodec         string   `toml:"video_codec"`
	AudioLanguage      string   `toml:"audio_language"`
	StreamProtocol     string   `toml:"stream_protocol"`
	AudioOnly          bool     `toml:"audio_only"`
	HideShorts         bool     `toml:"hide_shorts"`
	SearchLimit        int      `toml:"search_limit"`
	SearchBackend      string   `toml:"search_backend"`
	PreviewProtocol    string   `toml:"preview_protocol"`
	SponsorBlock       bool     `toml:"sponsorblock"`
	SponsorCategories  []string `toml:"sponsorblock_categories"`
	CookiesFromBrowser string   `toml:"cookies_from_browser"`
	Proxy              string   `toml:"proxy"`
	DownloadDir        string   `toml:"download_dir"`
	ExtraMpvArgs       []string `toml:"extra_mpv_args"`
}

func Default() Config {
	home, _ := os.UserHomeDir()
	return Config{
		Language:           "auto",
		Quality:            "1080",
		VideoCodec:         "auto",
		AudioLanguage:      "auto",
		StreamProtocol:     "auto",
		AudioOnly:          false,
		HideShorts:         true,
		SearchLimit:        25,
		SearchBackend:      "auto",
		PreviewProtocol:    "auto",
		SponsorBlock:       true,
		SponsorCategories:  []string{"sponsor", "selfpromo", "interaction", "intro", "outro"},
		CookiesFromBrowser: "",
		Proxy:              "",
		DownloadDir:        filepath.Join(home, "Videos", "ytc"),
		ExtraMpvArgs:       []string{},
	}
}

func ConfigDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "ytc")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "ytc")
}

func DataDir() string {
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "ytc")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "ytc")
}

func CacheDir() string {
	if xdg := os.Getenv("XDG_CACHE_HOME"); xdg != "" {
		return filepath.Join(xdg, "ytc")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "ytc")
}

func ConfigPath() string {
	return filepath.Join(ConfigDir(), "config.toml")
}

func Load() (Config, error) {
	return LoadFile(ConfigPath(), true)
}

func LoadFile(path string, create bool) (Config, error) {
	cfg := Default()
	cfg.Path = path
	data, err := os.ReadFile(path)
	if err != nil {
		if create && os.IsNotExist(err) {
			return cfg, Save(cfg)
		}
		return cfg, err
	}
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return cfg, err
	}
	if cfg.SearchLimit <= 0 {
		cfg.SearchLimit = 25
	}
	if cfg.SearchBackend == "" {
		cfg.SearchBackend = "auto"
	}
	if cfg.Language == "" {
		cfg.Language = "auto"
	}
	if cfg.PreviewProtocol == "" {
		cfg.PreviewProtocol = "auto"
	}
	cfg.DownloadDir = expandHome(cfg.DownloadDir)
	err = cfg.NormalizeMedia()
	return cfg, err
}

func expandHome(path string) string {
	path = strings.TrimSpace(path)
	if path == "" || path[0] != '~' {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if path == "~" {
		return home
	}
	if strings.HasPrefix(path, "~/") {
		return filepath.Join(home, path[2:])
	}
	return path
}

var languageTag = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]{2,8})*$`)

func (c *Config) NormalizeMedia() error {
	q := strings.ToLower(strings.TrimSpace(c.Quality))
	switch q {
	case "":
		c.Quality = "1080"
	case "best":
		c.Quality = q
	default:
		digits := strings.TrimSuffix(q, "p")
		n, err := strconv.ParseUint(digits, 10, 32)
		if err != nil || n == 0 {
			return fmt.Errorf("invalid quality %q (best or a positive height such as 720 or 1080p)", c.Quality)
		}
		c.Quality = strconv.FormatUint(n, 10)
	}
	for _, value := range []*string{&c.VideoCodec, &c.AudioLanguage, &c.StreamProtocol} {
		*value = strings.ToLower(strings.TrimSpace(*value))
		if *value == "" {
			*value = "auto"
		}
	}
	switch c.VideoCodec {
	case "auto", "h264", "vp9", "av1":
	default:
		return fmt.Errorf("invalid video_codec %q (auto, h264, vp9, av1)", c.VideoCodec)
	}
	switch c.StreamProtocol {
	case "auto", "https":
	default:
		return fmt.Errorf("invalid stream_protocol %q (auto, https)", c.StreamProtocol)
	}
	if c.AudioLanguage != "auto" && !languageTag.MatchString(c.AudioLanguage) {
		return fmt.Errorf("invalid audio_language %q (auto, ru, en, ...)", c.AudioLanguage)
	}
	return nil
}

// ResolveLanguage returns "ru" or "en" based on config and system locale.
func ResolveLanguage(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "ru":
		return "ru"
	case "en":
		return "en"
	}
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if val := strings.ToLower(strings.TrimSpace(os.Getenv(key))); val != "" {
			if strings.HasPrefix(val, "ru") {
				return "ru"
			}
			return "en"
		}
	}
	return "en"
}

func Save(cfg Config) error {
	path := cfg.Path
	if path == "" {
		path = ConfigPath()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return toml.NewEncoder(f).Encode(cfg)
}

// CheckFile also flags misspelled top-level keys without breaking normal startup
// for configs written by a different version.
func CheckFile(path string) error {
	var c Config
	md, err := toml.DecodeFile(path, &c)
	if err != nil {
		return err
	}
	for _, k := range md.Undecoded() {
		if len(k) > 0 && k[0] != "ui" {
			return fmt.Errorf("unknown option %s", k)
		}
	}
	return c.NormalizeMedia()
}
