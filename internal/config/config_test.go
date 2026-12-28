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

func TestPresets(t *testing.T) {
	c := Default()
	c.Path = filepath.Join(t.TempDir(), "config.toml")
	for _, name := range c.Names("themes") {
		for _, layout := range c.Names("layouts") {
			s, err := c.Resolve(name, layout)
			if err != nil || len(s.Keys) == 0 || s.Layout != layout || s.Theme != name {
				t.Fatal(name, layout, err)
			}
		}
	}
	if err := os.WriteFile(c.Path, []byte("[ui]\nlayout='dashboard'\n[ui.list]\nstyle='table'\nshow_channel=false"), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := LoadFile(c.Path, false)
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.Resolve("", "")
	if err != nil || s.List.ShowChannel || s.List.Style != "table" || s.Navigation.Position != "sidebar" {
		t.Fatal(s, err)
	}
}

func TestCustomUI(t *testing.T) {
	dir := t.TempDir()
	c := Default()
	c.Path = filepath.Join(dir, "config.toml")
	write := func(name, content string) {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("themes/custom.toml", "inherits='nord'\n[palette]\naccent='#123456'")
	write("layouts/custom.toml", "[list]\nstyle='cards'")
	settings, err := c.Resolve("custom", "custom")
	if err != nil || settings.Colors["progress_filled"] != "#123456" || settings.List.Style != "cards" {
		t.Fatal(settings, err)
	}
	for _, item := range []struct{ name, content string }{
		{"themes/custom.toml", "inherits='custom'"},
		{"themes/custom.toml", "inherits='nord'\n[palette]\naccent='red'"},
		{"layouts/custom.toml", "[preview]\nmax_width=100"},
		{"layouts/custom.toml", "[list]\nunknown=true"},
		{"keymap.toml", "[video]\nbookmark=['j']"},
		{"keymap.toml", "[video]\nbookmark=['ctrl+c']"},
	} {
		write(item.name, item.content)
		if _, err := c.Resolve("custom", "custom"); err == nil {
			t.Errorf("accepted %v", item)
		}
		write(item.name, map[string]string{"themes/custom.toml": "inherits='nord'", "layouts/custom.toml": "", "keymap.toml": ""}[item.name])
	}
	if _, err := c.Resolve("../config", "native"); err == nil {
		t.Fatal("invalid preset name")
	}
}

func TestMediaOptions(t *testing.T) {
	cfg := Config{VideoCodec: "H264", AudioLanguage: "pt-BR", StreamProtocol: "HTTPS"}
	if err := cfg.NormalizeMedia(); err != nil || cfg.VideoCodec != "h264" || cfg.AudioLanguage != "pt-br" || cfg.StreamProtocol != "https" {
		t.Fatalf("unexpected media options %+v (%v)", cfg, err)
	}
	for _, bad := range []Config{{VideoCodec: "unknown"}, {AudioLanguage: "ru]/best"}, {StreamProtocol: "rtmp"}} {
		if bad.NormalizeMedia() == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestQualityValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	for input, want := range map[string]string{
		"720p": "720", " 1440P ": "1440", "BEST": "best", "360": "360", "2160": "2160",
		"oops": "", "0": "", "-1080": "", "720pp": "", "720.5": "", "p": "", "bestp": "", "1080/other": "",
	} {
		if err := os.WriteFile(path, []byte("quality = '"+input+"'"), 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := LoadFile(path, false)
		check := CheckFile(path)
		if want == "" {
			if err == nil || check == nil {
				t.Errorf("accepted %q (load %v, check %v)", input, err, check)
			}
		} else if err != nil || check != nil || cfg.Quality != want {
			t.Errorf("%q became %q (load %v, check %v)", input, cfg.Quality, err, check)
		}
	}
}

func TestDownloadDirHomeExpansion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("download_dir = '~/Videos/ytc'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFile(path, false)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, "Videos", "ytc")
	if cfg.DownloadDir != want {
		t.Fatalf("download_dir=%q, want %q", cfg.DownloadDir, want)
	}
}
