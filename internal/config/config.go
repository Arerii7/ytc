package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

type Config struct {
	UI   map[string]any `toml:"ui,omitempty"`
	Path string         `toml:"-"`

	Language           string   `toml:"language"`
	Quality            string   `toml:"quality"`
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
			_ = Save(cfg)
			return cfg, nil
		}
		return cfg, err
	}
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return cfg, err
	}
	if cfg.SearchLimit <= 0 {
		cfg.SearchLimit = 25
	}
	if cfg.Quality == "" {
		cfg.Quality = "1080"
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
	return cfg, nil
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
	return nil
}
