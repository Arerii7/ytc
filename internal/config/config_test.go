package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAndSaveConfig(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load default config: %v", err)
	}
	if cfg.Quality != "1080" || !cfg.SponsorBlock || !cfg.HideShorts {
		t.Fatalf("unexpected default config: %+v", cfg)
	}
	if _, err := os.Stat(filepath.Join(tmp, "ytc", "config.toml")); err != nil {
		t.Fatalf("expected config.toml created: %v", err)
	}

	cfg.Quality = "720"
	cfg.AudioOnly = true
	if err := Save(cfg); err != nil {
		t.Fatalf("save config: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("reload config: %v", err)
	}
	if loaded.Quality != "720" || !loaded.AudioOnly {
		t.Fatalf("unexpected reloaded config: %+v", loaded)
	}
}

func TestResolveLanguage(t *testing.T) {
	if got := ResolveLanguage("ru"); got != "ru" {
		t.Fatalf("expected ru, got %s", got)
	}
	if got := ResolveLanguage("en"); got != "en" {
		t.Fatalf("expected en, got %s", got)
	}
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	if got := ResolveLanguage("auto"); got != "ru" {
		t.Fatalf("expected auto->ru, got %s", got)
	}
	t.Setenv("LC_ALL", "en_US.UTF-8")
	if got := ResolveLanguage("auto"); got != "en" {
		t.Fatalf("expected auto->en, got %s", got)
	}
}
