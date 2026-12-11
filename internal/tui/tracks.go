package tui

import (
	"fmt"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Arerii7/ytc/internal/player"
)

func qualityLabel(q string) string {
	if q == "best" {
		return q
	}
	return strings.TrimSuffix(q, "p") + "p"
}

func nextQuality(q string) string {
	levels := [...]string{"360", "480", "720", "1080", "best"}
	for i, level := range levels {
		if strings.TrimSuffix(q, "p") == level {
			return levels[(i+1)%len(levels)]
		}
	}
	return levels[0]
}

func (m *Model) playerError(err error) string {
	switch err {
	case player.ErrNoPlayback:
		return m.str.noPlayback
	case player.ErrLoading:
		return m.str.waitPlayback
	}
	return m.str.mpvErr + err.Error()
}

type trackMenu struct {
	list    player.TrackList
	groups  [2][]player.Track
	cursors [2]int
	tab     int
}

func newTrackMenu(list player.TrackList) *trackMenu {
	menu := &trackMenu{list: list}

	for _, track := range list.Tracks {
		tab := 0
		switch track.Type {
		case "audio":
		case "sub":
			tab = 1
			if len(menu.groups[1]) == 0 {
				menu.groups[1] = []player.Track{{Type: "sub", Selected: true}}
			}
		default:
			continue
		}
		if track.Selected {
			menu.cursors[tab] = len(menu.groups[tab])
			if tab == 1 {
				menu.groups[1][0].Selected = false
			}
		}
		menu.groups[tab] = append(menu.groups[tab], track)
	}
	if len(menu.groups[0]) == 0 && len(menu.groups[1]) > 0 {
		menu.tab = 1
	}
	return menu
}

func (m *Model) trackLabel(t player.Track) string {
	if t.ID == 0 {
		return m.str.subOff
	}
	label := fmt.Sprintf("#%d", t.ID)
	for _, part := range []string{t.Lang, t.Title, t.Codec} {
		if part != "" {
			label += "  " + part
		}
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, label)
}

func (m *Model) handleTrackKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	menu := m.tracks
	rows := menu.groups[menu.tab]
	cursor := &menu.cursors[menu.tab]
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "q", "esc", "T":
		m.tracks = nil
	case "tab", "shift+tab", "left", "right", "h", "l":
		menu.tab = 1 - menu.tab
	case "j", "down":
		if *cursor+1 < len(rows) {
			*cursor++
		}
	case "k", "up":
		if *cursor > 0 {
			*cursor--
		}
	case "enter":
		if len(rows) == 0 {
			return m, nil
		}
		track := rows[*cursor]
		if err := m.ctrl.SelectTrack(menu.list, track); err != nil {
			m.status = m.playerError(err)
		} else {
			m.status = m.str.trackTabs[menu.tab] + " · " + m.trackLabel(track)
		}
		m.tracks = nil
	}
	return m, nil
}

func (m *Model) renderTrackMenu() string {
	menu := m.tracks
	width := max(1, min(64, m.width-6))
	var tabs []string
	for i, name := range m.str.trackTabs {
		style := styleTabInactive
		if i == menu.tab {
			style = styleTabActive
		}
		tabs = append(tabs, style.Render(truncate(name, max(1, width/2-3))))
	}
	lines := []string{strings.Join(tabs, " "), ""}
	rows := menu.groups[menu.tab]
	cursor := menu.cursors[menu.tab]
	count := min(len(rows), max(1, min(12, m.height-8)))
	start := max(0, min(cursor-count/2, len(rows)-count))
	if len(rows) == 0 {
		lines = append(lines, m.str.noTracks)
	}
	for i := start; i < start+count; i++ {
		marker := "  "
		if rows[i].Selected {
			marker = "✓ "
		}
		label := padRight(marker+m.trackLabel(rows[i]), width-2)
		if i == cursor {
			label = styleSelected.Render("› " + label)
		} else {
			label = "  " + label
		}
		lines = append(lines, label)
	}
	lines = append(lines, "", styleDim.Render(truncate(m.str.trackHint, width)))
	box := styleBorder.Padding(0, 1).Width(width + 2).MaxWidth(m.width).MaxHeight(m.height).Render(strings.Join(lines, "\n"))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}
