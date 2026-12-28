package config

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
)

// The first default key is also the internal navigation command.
type Binding struct{ Action, Default string }

var Bindings = []Binding{
	{"navigation.back", "alt+left"},
	{"navigation.forward", "alt+right"},
	{"navigation.down", "j down"},
	{"navigation.up", "k up"},
	{"navigation.first", "g"},
	{"navigation.last", "G"},
	{"navigation.search", "/"},
	{"navigation.next_tab", "tab"},
	{"navigation.previous_tab", "shift+tab"},
	{"navigation.more", "L"},
	{"navigation.refresh", "r"},
	{"navigation.filter", "f"},
	{"navigation.shorts", "H"},
	{"video.select", "v"},
	{"video.select_all", "V"},
	{"video.copy_link", "y"},
	{"video.copy_timestamp", "Y"},
	{"video.play", "enter"},
	{"video.enqueue", "a"},
	{"video.enqueue_all", "A"},
	{"video.queue_down", "J"},
	{"video.queue_up", "K"},
	{"video.remove", "x delete"},
	{"video.bookmark", "b"},
	{"video.subscribe", "S"},
	{"video.channel", "c"},
	{"video.download", "d"},
	{"video.description", "i"},
	{"video.chapters", "C"},
	{"player.pause", "space"},
	{"player.seek_backward", "[ left"},
	{"player.seek_forward", "] right"},
	{"player.volume_up", "+ ="},
	{"player.volume_down", "-"},
	{"player.next", "n"},
	{"player.stop", "s"},
	{"player.quality", "Q"},
	{"player.quality_menu", "R"},
	{"player.tracks", "T"},
	{"player.slower", "<"},
	{"player.faster", ">"},
	{"player.normal_speed", "backspace"},
	{"player.mode", "m"},
	{"interface.actions", "w"},
	{"interface.command_palette", ": ctrl+p"},
	{"interface.toggle_sidebar", "\\"},
	{"interface.toggle_preview", "p"},
	{"interface.help", "? f1"},
	{"interface.quit", "q"},
}

func (b Binding) Command() string { return strings.Fields(b.Default)[0] }

func loadKeys(file string) (map[string][]string, error) {
	var overrides map[string]map[string][]string
	if file != "" {
		if _, err := toml.DecodeFile(file, &overrides); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	keys := map[string][]string{}
	used := map[string]string{}
	for _, b := range Bindings {
		group, action, _ := strings.Cut(b.Action, ".")
		list, ok := overrides[group][action]
		if ok {
			delete(overrides[group], action)
		} else {
			list = strings.Fields(b.Default)
		}
		if len(list) == 0 {
			return nil, fmt.Errorf("empty binding %s", b.Action)
		}
		for _, key := range list {
			if key == "" || strings.ContainsAny(key, " \t\r\n") || slices.Contains([]string{"esc", "ctrl+c", "1", "2", "3", "4", "5", "6", "7", "8"}, key) {
				return nil, fmt.Errorf("invalid or reserved key %q", key)
			}
			if utf8.RuneCountInString(key) > 1 && !slices.Contains(strings.Fields("space tab shift+tab alt+left alt+right enter up down left right pgup pgdown home end backspace delete f1 f2 f3 f4 f5 f6 f7 f8 f9 f10 f11 f12"), key) && !(strings.HasPrefix(key, "ctrl+") && len(key) == 6) {
				return nil, fmt.Errorf("unknown key %q", key)
			}
			if prev := used[key]; prev != "" {
				return nil, fmt.Errorf("key %q conflicts: %s and %s", key, prev, b.Action)
			}
			used[key] = b.Action
		}
		keys[b.Command()] = list
	}
	for group, actions := range overrides {
		for action := range actions {
			return nil, fmt.Errorf("unknown binding %s.%s", group, action)
		}
	}
	return keys, nil
}
