package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/Arerii7/ytc/internal/provider"
)

func (m *Model) progress(n int, f float64, styled bool) string {
	if n <= 0 {
		return ""
	}
	full, point, empty := "━", "●", "─"
	switch m.ui.Player.ProgressStyle {
	case "thin":
		full, point = "─", "◆"
	case "blocks":
		full, point, empty = "█", "█", "░"
	}
	if m.ui.Player.ProgressStyle == "ascii" || m.ui.Icons == "ascii" {
		full, point, empty = "=", "|", "-"
	}
	count := max(0, min(n, int(float64(n)*f)))
	a, b := strings.Repeat(full, count), strings.Repeat(empty, n-count)
	if count < n && f > 0 && m.ui.Player.ProgressStyle != "blocks" {
		a += point
		b = strings.Repeat(empty, n-count-1)
	}
	if styled {
		return m.paint("progress_filled", a) + m.paint("progress_empty", b)
	}
	return a + b
}

func (m *Model) footer(l layout) []string {
	if l.footer == 0 {
		return nil
	}
	w := m.width
	st := m.playerState
	u := m.ui.Player
	rows := l.footer
	if l.hints {
		rows--
	}
	var tags []string
	if u.ShowQuality {
		mode := qualityLabel(m.cfg.Quality)
		if st.Active && st.AudioOnly || !st.Active && m.audioOnly {
			mode = m.str.audio
		}
		tags = append(tags, mode)
	}
	if st.Speed > 0 && st.Speed != 1 {
		tags = append(tags, fmt.Sprintf("%g×", st.Speed))
	}
	if u.ShowSponsorBlock && m.cfg.SponsorBlock {
		tags = append(tags, "SB")
	}
	if u.ShowVolume && st.Active {
		tags = append(tags, fmt.Sprintf("%s %.0f%%", m.str.volume, st.Volume))
	}
	if u.ShowQueue {
		tags = append(tags, fmt.Sprintf("%s %d", m.str.queueWord, st.QueueLen))
	}
	right := m.paint("secondary", "  "+strings.Join(tags, "  ")+" ")
	icon, title := m.glyph("■", "#"), m.str.playerStoppedBar
	if st.Active {
		icon = m.glyph("▶", ">")
		if st.Paused {
			icon = m.glyph("Ⅱ", "||")
		}
		title = clean(st.Title)
	}
	left := " " + m.paint("accent", icon) + " "
	if width(right)+24 > w {
		right = ""
	}
	timeline, _ := m.timeline(l)
	lines := []string{}
	if rows == 1 && st.Active {
		if w < 60 || width(left)+min(32, w/2)+width(right)+8 > w {
			right = ""
		}
		left += timeline + "  "
	}
	lines = append(lines, apart(left+m.paint("foreground", title), right, w))
	if rows == 2 {
		line := m.paint("border", strings.Repeat(m.glyph("─", "-"), w))
		if st.Active {
			line = " " + timeline
		}
		lines = append(lines, fit(line, w))
	}
	status := m.hasStatus()
	if l.hints || status {
		line := " " + m.hints()
		if status {
			line = " " + m.paint("secondary", clean(m.status))
		}
		if l.hints {
			lines = append(lines, fit(line, w))
		} else {
			lines[len(lines)-1] = fit(line, w)
		}
	}
	return lines
}

func (m *Model) hint(key string) string {
	label := m.str.actions[key]
	if key == "enter" {
		v, _ := m.selectedVideo()
		if v.IsPlaylist || m.tab == TabSubscriptions {
			label = m.str.open
		}
	}
	name := m.key(key)
	if name == "enter" || name == "tab" || name == "space" {
		name = strings.ToUpper(name[:1]) + name[1:]
	}
	return m.paint("accent", name) + " " + m.paint("muted", label)
}

func (m *Model) hints() string {
	if m.searchMode {
		return m.str.hintSearch
	}
	if m.details != nil {
		return m.str.detailHint
	}
	keys := []string{"/", "enter", "v", "a", "b", "i", "?", "C", "T", "space", ":"}
	switch m.tab {
	case TabQueue:
		keys = []string{"enter", "x", "n", "space", "?"}
	case TabSubscriptions:
		keys = []string{"enter", "x", "r", "/", "?"}
	case TabPlaylist:
		keys = []string{"enter", "a", "A", "i", "?"}
	}
	if v, ok := m.selectedVideo(); ok && v.IsPlaylist {
		keys = []string{"enter", "A", "/", "?"}
	}
	if m.currentLen() == 0 {
		keys = []string{"/", "tab", ":", "?"}
	}
	if m.pendingPlaylist != nil {
		return m.str.openingPlaylist
	}
	if len(m.chosen.items) > 0 {
		keys = []string{"a", "b", "d", "esc"}
	}
	var parts []string
	used := 1
	for _, key := range keys {
		hint := m.hint(key)
		if used+width(hint) <= m.width {
			used += width(hint) + 3
			parts = append(parts, hint)
		}
	}
	return strings.Join(parts, "   ")
}

// Return the exact clickable cells alongside the rendered timeline.
func (m *Model) timeline(l layout) (string, rect) {
	st := m.playerState
	if !st.Active || l.footer == 0 {
		return "", rect{}
	}
	pos := provider.FormatDuration(int64(st.Position))
	if st.Duration <= 0 {
		return pos, rect{}
	}
	dur := provider.FormatDuration(int64(st.Duration))
	rows := l.footer
	if l.hints {
		rows--
	}
	x, size := 1, m.width-2
	if rows == 1 {
		x = 3
		if st.Paused {
			x = 2 + width(m.glyph("Ⅱ", "||"))
		}
		size = min(32, m.width/2)
	}
	n := size - width(pos) - width(dur) - 2
	if n < 3 {
		return pos + "/" + dur, rect{}
	}
	bar := rect{x + width(pos) + 1, m.height - l.footer + rows - 1, n, 1}
	return pos + " " + m.progress(n, st.Position/st.Duration, true) + " " + dur, bar
}

func (m *Model) hasStatus() bool { return time.Now().Before(m.statusUntil) && m.status != "" }
