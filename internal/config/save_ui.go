package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
)

// SaveAppearance updates just the two selected presets in the active file.
// Never serialize the running Config here: it can contain CLI-only overrides.
func (c Config) SaveAppearance(theme, layout string) error {
	path := c.Path
	if path == "" {
		path = ConfigPath()
	}
	mode := os.FileMode(0600)
	var original []byte
	info, err := os.Lstat(path)
	switch {
	case os.IsNotExist(err):
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
	case err != nil:
		return err
	default:
		// Keep the symlink itself in place for dotfile managers.
		if info.Mode()&os.ModeSymlink != 0 {
			path, err = filepath.EvalSymlinks(path)
			if err != nil {
				return err
			}
			info, err = os.Stat(path)
			if err != nil {
				return err
			}
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s is not a regular file", path)
		}
		mode = info.Mode().Perm()
		original, err = os.ReadFile(path)
		if err != nil {
			return err
		}
	}

	updated, err := editAppearance(string(original), theme, layout)
	if err != nil {
		return err
	}
	// Resolve against the original config directory, even for a symlink.
	disk := Default()
	disk.Path = c.Path
	if _, err := toml.Decode(updated, &disk); err != nil {
		return err
	}
	if _, err := disk.Resolve("", ""); err != nil {
		return err
	}
	if updated == string(original) {
		return nil
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".ytc-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.WriteString(updated); err == nil {
		err = tmp.Chmod(mode)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}

	// Refuse to overwrite edits made while the replacement was being prepared.
	if info == nil {
		return os.Link(tmp.Name(), path)
	}
	current, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, original) {
		return errors.New("config changed during save")
	}
	return os.Rename(tmp.Name(), path)
}

var uiHeader = regexp.MustCompile(`(?m)^[ \t]*\[[ \t]*(?:ui|"ui"|'ui')[ \t]*\][ \t]*(?:#[^\n]*)?\r?$`)
var inlineUI = regexp.MustCompile(`(?m)^[ \t]*(?:ui|"ui"|'ui')[ \t]*=[ \t]*\{`)

// Keep comments, whitespace and unrelated keys intact. Text matches are only
// candidates: accept an edit only if decoding it gives the exact expected TOML.
func editAppearance(src, theme, layout string) (string, error) {
	if !validName.MatchString(theme) || !validName.MatchString(layout) {
		return "", errors.New("invalid preset name")
	}
	doc := map[string]any{}
	if _, err := toml.Decode(src, &doc); err != nil {
		return "", err
	}
	ui, ok := doc["ui"].(map[string]any)
	if !ok {
		ui = map[string]any{}
		doc["ui"] = ui
	}
	newline := "\n"
	if strings.Contains(src, "\r\n") {
		newline = "\r\n"
	}
	matches := func(candidate string) bool {
		var check map[string]any
		_, err := toml.Decode(candidate, &check)
		return err == nil && reflect.DeepEqual(check, doc)
	}
	for _, field := range []struct{ key, value string }{{"layout", layout}, {"theme", theme}} {
		key, value := field.key, field.value
		old, exists := ui[key]
		if old == value {
			continue
		}
		ui[key] = value
		candidate := appearanceEdit(src, key, value, newline, exists, matches)
		if candidate == "" {
			return "", fmt.Errorf("cannot safely edit ui.%s", key)
		}
		src = candidate
	}
	return src, nil
}

func appearanceEdit(src, key, value, newline string, exists bool, matches func(string) bool) string {
	if exists {
		re := regexp.MustCompile(`(?m)(?:^|[.{,])[ \t]*(?:` + key + `|"` + key + `"|'` + key + `')[ \t]*=[ \t]*("[^"\n]*"|'[^'\n]*')`)
		for _, loc := range re.FindAllStringSubmatchIndex(src, -1) {
			candidate := src[:loc[2]+1] + value + src[loc[3]-1:]
			if matches(candidate) {
				return candidate
			}
		}
		return ""
	}
	line := fmt.Sprintf("%s = %q", key, value)
	var candidate string
	if loc := uiHeader.FindStringIndex(src); loc != nil {
		pos := loc[1]
		if pos == len(src) {
			candidate = src + newline + line + newline
		} else {
			pos++ // skip the line feed following the header
			candidate = src[:pos] + line + newline + src[pos:]
		}
	} else if loc := inlineUI.FindStringIndex(src); loc != nil {
		pos := loc[1]
		if !strings.HasPrefix(strings.TrimSpace(src[pos:]), "}") {
			line += ", "
		}
		candidate = src[:pos] + line + src[pos:]
	} else {
		sep := ""
		if src != "" && !strings.HasSuffix(src, "\n") {
			sep = newline
		}
		candidate = src + sep + "[ui]" + newline + line + newline
		if matches(candidate) {
			return candidate
		}
		candidate = "ui." + line + newline + src
	}
	if matches(candidate) {
		return candidate
	}
	return ""
}
