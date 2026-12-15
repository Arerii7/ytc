package tui

import (
	"os"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\U0010EEEE' {
			return ' '
		}
		return r
	}, s)
}

func width(s string) int { return ansi.StringWidth(s) }

func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	return ansi.Truncate(clean(s), n, "…")
}

func spaces(n int) string { return strings.Repeat(" ", max(0, n)) }

func padRight(s string, n int) string { s = truncate(s, n); return s + spaces(n-width(s)) }

func padLeft(s string, n int) string { s = truncate(s, n); return spaces(n-width(s)) + s }

func fit(s string, n int) string {
	if n <= 0 {
		return ""
	}
	used := width(s)
	if used > n {
		s = ansi.Truncate(s, n, "…")
		used = width(s)
	}
	return s + spaces(n-used)
}

func center(s string, w int) string { return fit(spaces((w-width(s))/2)+s, w) }

func apart(a, b string, w int) string {
	rightW := width(b)
	if rightW+2 >= w {
		return fit(a, w)
	}
	return fit(a, w-rightW) + b
}

func shortDate(raw string) string {
	if len(raw) >= 10 && raw[4] == '-' && raw[7] == '-' {
		return raw[:10]
	}
	return raw
}

type themeStyles map[string]lipgloss.Style

func (m *Model) themeStyles(colors map[string]string) themeStyles {
	styles := make(themeStyles, len(colors)+2)
	mono := os.Getenv("NO_COLOR") != ""
	for name, c := range colors {
		st := lipgloss.NewStyle()
		if !mono {
			st = st.Foreground(lipgloss.Color(c))
			if !m.ui.Transparent {
				st = st.Background(lipgloss.Color(colors["background"]))
			}
		}
		styles[name] = st
	}
	for name, pair := range map[string][2]string{"selected": {"selection_fg", "selection_bg"}, "active": {"background", "accent"}} {
		st := lipgloss.NewStyle().Bold(true)
		if mono {
			st = st.Reverse(true)
		} else {
			st = st.Foreground(lipgloss.Color(colors[pair[0]])).Background(lipgloss.Color(colors[pair[1]]))
		}
		styles[name] = st
	}
	styles["accent"] = styles["accent"].Bold(true)
	return styles
}

func (m *Model) paint(role, s string) string {
	if s == "" {
		return ""
	}
	return m.styles[role].Render(s)
}

func (m *Model) glyph(s, ascii string) string {
	if m.ui.Icons == "ascii" {
		return ascii
	}
	return s
}

func (m *Model) panel(r rect, border int, title string, focus bool, lines []string) []string {
	return m.panelRows(r, border, title, focus, lines, len(lines))
}

// Rows from fittedFrom onwards already occupy the full interior width.
// Avoid measuring every Unicode grapheme again when framing a list.
func (m *Model) panelRows(r rect, border int, title string, focus bool, lines []string, fittedFrom int) []string {
	if r.h == 0 || r.w == 0 {
		return nil
	}

	if r.w < 3 || r.h < 3 {
		border = 0
	}
	role := "border"
	if focus {
		role = "border_focused"
	}
	out := make([]string, r.h)
	tl, tr, bl, br, h, v := "╭", "╮", "╰", "╯", "─", "│"
	if m.ui.Borders == "square" {
		tl, tr, bl, br = "┌", "┐", "└", "┘"
	}
	if m.ui.Icons == "ascii" {
		tl, tr, bl, br, h, v = "+", "+", "+", "+", "-", "|"
	}
	if border == 1 {
		label := truncate(" "+title+" ", r.w-3)
		out[0] = m.paint(role, tl+h+label+strings.Repeat(h, r.w-3-width(label))+tr)
		out[r.h-1] = m.paint(role, bl+strings.Repeat(h, r.w-2)+br)
	}
	edge := ""
	if border == 1 {
		edge = m.paint(role, v)
	}
	var blank string
	for i := border; i < r.h-border; i++ {
		if i-border >= len(lines) {
			if blank == "" {
				blank = edge + spaces(r.w-2*border) + edge
			}
			out[i] = blank
			continue
		}
		s := lines[i-border]
		// Image rows arrive fully padded. Never wrap, recolor or slice Kitty placeholders.
		if i-border < fittedFrom && (!strings.Contains(s, "\x1b[38;2;") || !strings.ContainsRune(s, '\U0010EEEE')) {
			s = fit(s, r.w-2*border)
		}
		out[i] = edge + s + edge
	}
	return out
}

// Reapply the base background after styled spans. Kitty foreground IDs and
// placeholder runs are left intact, including their original 39m terminators.
func (m *Model) screen(rows []string) string {
	if !m.ui.Transparent {
		sample := m.paint("foreground", "X")
		base, _, _ := strings.Cut(sample, "X")
		if base != "" {
			for i, row := range rows {
				rows[i] = base + strings.ReplaceAll(row, "\x1b[0m", "\x1b[0m"+base) + "\x1b[0m"
			}
		}
	}
	return strings.Join(rows, "\n")
}
