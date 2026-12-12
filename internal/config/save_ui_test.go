package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestEditAppearance(t *testing.T) {
	for name, src := range map[string]string{
		"empty":        "",
		"legacy":       "language='ru' # keep",
		"subsection":   "[ui.list]\nstyle='cards'\n",
		"comments":     "[ui] # keep\r\n  theme  = 'ytc'  # keep\r\n[ui.list]\r\nstyle='cards'\r\n",
		"quoted":       "['ui']\n\"theme\"='ytc'\n'layout'='cinema'",
		"inline":       "ui = { mouse=true, theme='ytc' } # keep",
		"dotted":       "ui.theme='ytc'\nui.list.style='cards'\n",
		"other tables": "[other]\ntheme='ytc'\nlayout='power'\n[ui]\ntheme='ytc'\nlayout='power'\n",
		"multiline":    "note='''sample\ntheme='ytc'\n'''\n[ui]\ntheme='ytc'\n",
	} {
		t.Run(name, func(t *testing.T) {
			updated, err := editAppearance(src, "nord", "minimal")
			if err != nil {
				t.Fatal(err)
			}
			var c Config
			if _, err := toml.Decode(updated, &c); err != nil || c.UI["theme"] != "nord" || c.UI["layout"] != "minimal" {
				t.Fatal(updated, err)
			}
			if strings.Count(src, "# keep") != strings.Count(updated, "# keep") {
				t.Fatal("lost comment", updated)
			}
			if name == "comments" && updated != "[ui] # keep\r\nlayout = \"minimal\"\r\n  theme  = 'nord'  # keep\r\n[ui.list]\r\nstyle='cards'\r\n" {
				t.Fatalf("formatting: %q", updated)
			}
			again, err := editAppearance(updated, "nord", "minimal")
			if err != nil || again != updated {
				t.Fatal("not idempotent", again, err)
			}
		})
	}
}

func TestSaveAppearanceSymlink(t *testing.T) {
	dir := t.TempDir()
	original := filepath.Join(dir, "dotfiles.toml")
	link := filepath.Join(dir, "custom.toml")
	if err := os.WriteFile(original, []byte("quality='720'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("dotfiles.toml", link); err != nil {
		t.Fatal(err)
	}
	c, err := LoadFile(link, false)
	if err != nil {
		t.Fatal(err)
	}
	c.Quality = "360"
	if err := os.WriteFile(original, []byte("quality='480' # edited during session\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := c.SaveAppearance("nord", "minimal"); err != nil {
		t.Fatal(err)
	}
	if target, err := os.Readlink(link); err != nil || target != "dotfiles.toml" {
		t.Fatal("symlink lost")
	}
	if info, err := os.Stat(original); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("permissions changed")
	}
	got, err := os.ReadFile(original)
	if err != nil || !strings.HasPrefix(string(got), "quality='480' # edited during session\n") {
		t.Fatal(string(got), err)
	}
	if err := c.SaveAppearance("missing-theme", "minimal"); err == nil {
		t.Fatal("saved invalid theme")
	}
	after, err := os.ReadFile(original)
	if err != nil || string(after) != string(got) {
		t.Fatal("overwrote config on failure")
	}
}
