package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/provider"
)

var (
	styleTabActive   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(lipgloss.Color("203")).Padding(0, 1)
	styleTabInactive = lipgloss.NewStyle().Foreground(lipgloss.Color("248")).Padding(0, 1)
	styleBorder      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("239"))
	styleSelected    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("229")).Background(lipgloss.Color("237"))
	styleDim         = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	styleAccent      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("203"))
	styleBadgeAudio  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(lipgloss.Color("78")).Padding(0, 1)
	styleBadgeVideo  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(lipgloss.Color("39")).Padding(0, 1)
	stylePlayerBar   = lipgloss.NewStyle().Foreground(lipgloss.Color("255")).Background(lipgloss.Color("235")).Padding(0, 1)
	styleStatus      = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
)

func (m *Model) View() string {
	if m.width <= 0 || m.height <= 0 {
		return m.str.initMsg
	}
	if m.tracks != nil {
		return m.renderTrackMenu()
	}
	if m.showHelp {
		return m.renderHelp()
	}

	header := m.renderHeader()
	body := m.renderBody()
	footer := m.renderFooter()

	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

func (m *Model) renderHeader() string {
	var tabs []string
	for i, name := range m.str.tabs {
		if Tab(i) == m.tab {
			tabs = append(tabs, styleTabActive.Render(name))
		} else {
			tabs = append(tabs, styleTabInactive.Render(name))
		}
	}

	modeBadge := styleBadgeVideo.Render(qualityLabel(m.cfg.Quality))
	if m.audioOnly {
		modeBadge = styleBadgeAudio.Render("AUDIO")
	}

	topRow := lipgloss.JoinHorizontal(lipgloss.Center, strings.Join(tabs, " "), "  ", modeBadge)

	if lipgloss.Width(topRow) > m.width {
		var compact []string
		for i, name := range m.str.tabs {
			if Tab(i) == m.tab {
				compact = append(compact, styleTabActive.Render(name))
			} else {
				compact = append(compact, styleDim.Render(fmt.Sprint(i+1)))
			}
		}
		topRow = strings.Join(compact, " ") + "  " + modeBadge
	}

	searchLabel := styleDim.Render(" / ")
	if m.searchMode {
		searchLabel = styleAccent.Render(" / ")
	}
	loadingPart := ""
	if m.loading || m.loadingMore || m.loadingFeed || m.pendingPlaylist != nil {
		loadingPart = " " + m.spinner.View()
	}
	searchRow := searchLabel + m.input.View() + loadingPart
	if m.tab == TabPlaylist && !m.searchMode && len(m.playlist.Items) > 0 {
		searchRow = styleAccent.Render(truncate(fmt.Sprintf(" %s · %d · %s", m.str.queueAll, len(m.playlist.Items), m.playlist.Title), m.width))
	}

	return lipgloss.JoinVertical(lipgloss.Left, topRow, searchRow)
}

func (m *Model) renderBody() string {
	bodyH := m.visibleRows() + 2
	leftW := m.leftPaneWidth()

	if m.width < 80 && m.details != nil {
		return styleBorder.Width(leftW).Height(bodyH).Render(m.renderDetails(m.detailWidth(), bodyH))
	}
	leftContent := m.renderList(leftW - 2)
	leftPane := styleBorder.Width(leftW).Height(bodyH).MaxHeight(bodyH + 2).Render(leftContent)

	if m.width < 80 {
		return leftPane
	}

	rightW := m.width - leftW - 4
	if rightW < 20 {
		return leftPane
	}
	rightContent := m.renderDetailPane(rightW-2, bodyH)
	rightPane := styleBorder.Width(rightW).Height(bodyH).MaxHeight(bodyH + 2).Render(rightContent)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}

func (m *Model) renderList(innerW int) string {
	n := m.currentLen()
	if n == 0 {
		switch m.tab {
		case TabPlaylist:
			return styleDim.Render(m.str.emptyPlaylist)
		case TabSearch:
			return styleDim.Render(m.str.emptySearch)
		case TabFeed, TabSubscriptions:
			return styleDim.Render(m.str.emptyFeed)
		case TabHistory:
			return styleDim.Render(m.str.emptyHistory)
		case TabBookmarks:
			return styleDim.Render(m.str.emptyBookmarks)
		case TabQueue:
			return styleDim.Render(m.str.emptyQueue)
		case TabDownloads:
			return styleDim.Render(m.str.emptyDownloads)
		}
	}

	vis := m.visibleRows()
	start := m.offsets[m.tab]
	end := start + vis
	if end > n {
		end = n
	}

	var rows []string
	for i := start; i < end; i++ {
		line := m.formatRow(i, innerW)
		if i == m.cursors[m.tab] {
			line = styleSelected.Width(innerW).Render(line)
		}
		rows = append(rows, line)
	}
	return strings.Join(rows, "\n")
}

func (m *Model) formatRow(idx, maxW int) string {
	prefix := "  "
	if idx == m.cursors[m.tab] {
		prefix = "▸ "
	}

	if m.tab == TabSubscriptions {
		sub := m.subscriptions[idx]
		if sub.ChannelName == sub.ChannelID {
			return truncate(prefix+sub.ChannelID, maxW)
		}
		return truncate(prefix+sub.ChannelName+"  "+sub.ChannelID, maxW)
	}
	if m.tab == TabDownloads {
		dl := m.downloads[idx]
		tag := "[WAIT]"
		switch dl.Status {
		case models.DownloadRunning:
			tag = fmt.Sprintf("[%3.0f%%]", dl.Progress)
		case models.DownloadDone:
			tag = "[DONE]"
		case models.DownloadFailed:
			tag = "[ERR ]"
		}
		return truncate(fmt.Sprintf("%s%s %s", prefix, tag, dl.Video.Title), maxW)
	}

	var v models.VideoItem
	var extra string
	switch m.tab {
	case TabPlaylist:
		v = m.playlist.Items[idx]
		prefix += fmt.Sprintf("%d. ", idx+1)
		extra = v.Duration
	case TabSearch:
		v = m.searchItems[idx]
		if v.IsPlaylist {
			return truncate(prefix+"["+m.str.playlist+"] "+v.Title, maxW)
		}
		extra = v.Duration
	case TabFeed:
		v = m.feedItems[idx]
		extra = shortDate(v.Published)
	case TabHistory:
		h := m.histEntries[idx]
		v = h.Video
		if h.PositionSec > 5 {
			extra = "@" + provider.FormatDuration(int64(h.PositionSec))
		} else {
			extra = v.Duration
		}
	case TabBookmarks:
		v = m.bookmarks[idx]
		extra = v.Duration
	case TabQueue:
		v = m.queueItems[idx]
		extra = fmt.Sprintf("#%d", idx+1)
	}

	if extra == "" {
		extra = "—"
	}
	prefixW := runewidth.StringWidth(prefix)
	metaW := 10
	chanW := 18
	titleW := maxW - prefixW - metaW - chanW - 3
	if titleW < 12 {
		return truncate(prefix+v.Title, maxW)
	}
	return prefix + padRight(v.Title, titleW) + "  " + padRight(v.Channel, chanW) + " " + padLeft(extra, metaW)
}

func (m *Model) renderDetailPane(innerW, maxLines int) string {
	if m.details != nil {
		return m.renderDetails(innerW, maxLines)
	}
	if m.tab == TabSubscriptions {
		if m.currentLen() == 0 {
			return ""
		}
		sub := m.subscriptions[m.cursors[m.tab]]
		return strings.Join([]string{styleAccent.Render(truncate(sub.ChannelName, innerW)), sub.ChannelID, sub.AddedAt.Format("2006-01-02"), "", m.str.subHint}, "\n")
	}
	v, ok := m.selectedVideo()
	if !ok {
		return styleDim.Render(m.str.selectVideo)
	}

	var parts []string

	if art, has := m.previews[v.ID]; has {
		if art != "" {
			parts = append(parts, art)
		}
	} else if m.cfg.PreviewProtocol != "none" && v.Thumbnail != "" {
		parts = append(parts, styleDim.Render(m.str.loadingPreview))
	}

	parts = append(parts, "")
	parts = append(parts, styleAccent.Render(wrapText(v.Title, innerW)))

	subMark := ""
	if m.store != nil && m.store.IsSubscribed(v.ChannelID) {
		subMark = m.str.subBadge
	}
	if v.Channel != "" {
		parts = append(parts, truncate(m.str.labelChannel+v.Channel+subMark, innerW))
	}
	if v.Duration != "" {
		parts = append(parts, m.str.labelDuration+v.Duration)
	}
	if v.Views != "" {
		parts = append(parts, m.str.labelViews+v.Views)
	}
	if v.Published != "" {
		parts = append(parts, m.str.labelDate+shortDate(v.Published))
	}
	if m.tab == TabDownloads && m.cursors[TabDownloads] < len(m.downloads) {
		dl := m.downloads[m.cursors[TabDownloads]]
		parts = append(parts, fmt.Sprintf("%s%s (%.1f%%)", m.str.labelStatus, dl.Status, dl.Progress))
		if dl.FilePath != "" {
			parts = append(parts, styleDim.Render(truncate(dl.FilePath, innerW)))
		}
		if dl.Err != "" {
			parts = append(parts, styleAccent.Render(truncate(dl.Err, innerW)))
		}
	}

	parts = append(parts, "")
	hint := m.str.actionHint
	if v.IsPlaylist {
		hint = m.str.playlistHint
	}
	parts = append(parts, styleDim.Render(truncate(hint, innerW)))

	joined := strings.Join(parts, "\n")
	if maxLines > 0 {
		lines := strings.Split(joined, "\n")
		if len(lines) > maxLines {
			joined = strings.Join(lines[:maxLines], "\n")
		}
	}
	return joined
}

func (m *Model) renderFooter() string {
	st := m.playerState
	var bar string
	if st.Active {
		icon := "▶"
		if st.Paused {
			icon = "⏸"
		}
		mode := qualityLabel(m.cfg.Quality)
		if st.AudioOnly {
			mode = "AUDIO"
		}
		posStr := provider.FormatDuration(int64(st.Position))
		durStr := provider.FormatDuration(int64(st.Duration))
		sbTag := ""
		if m.cfg.SponsorBlock {
			sbTag = " [SB]"
		}
		bar = fmt.Sprintf("%s [%s%s] %s  %s/%s  %s:%d",
			icon, mode, sbTag, truncate(st.Title, max(16, m.width-42)), posStr, durStr, m.str.queueWord, st.QueueLen)
	} else {
		bar = m.str.playerStoppedBar
	}

	playerLine := stylePlayerBar.Width(m.width).Render(truncate(bar, m.width-2))
	statusLine := styleStatus.Render(" " + truncate(m.status, m.width-2))
	return lipgloss.JoinVertical(lipgloss.Left, playerLine, statusLine)
}

func (m *Model) renderHelp() string {
	return styleBorder.Width(min(m.width-2, 92)).Render(m.str.helpText)
}

// truncate trims string by terminal display columns (handles Cyrillic, CJK, emoji).
func truncate(s string, maxCols int) string {
	if maxCols <= 0 {
		return ""
	}
	if runewidth.StringWidth(s) <= maxCols {
		return s
	}
	if maxCols == 1 {
		return runewidth.Truncate(s, 1, "")
	}
	return runewidth.Truncate(s, maxCols, "…")
}

func padRight(s string, width int) string {
	t := truncate(s, width)
	w := runewidth.StringWidth(t)
	if w >= width {
		return t
	}
	return t + strings.Repeat(" ", width-w)
}

func padLeft(s string, width int) string {
	t := truncate(s, width)
	w := runewidth.StringWidth(t)
	if w >= width {
		return t
	}
	return strings.Repeat(" ", width-w) + t
}

func wrapText(s string, width int) string {
	if width <= 4 {
		return s
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return ""
	}
	var lines []string
	cur := truncate(words[0], width)
	for _, w := range words[1:] {
		if runewidth.StringWidth(cur)+1+runewidth.StringWidth(w) > width {
			lines = append(lines, cur)
			cur = truncate(w, width)
		} else {
			cur += " " + w
		}
	}
	lines = append(lines, cur)
	return strings.Join(lines, "\n")
}

func shortDate(raw string) string {
	if len(raw) >= 10 && raw[4] == '-' && raw[7] == '-' {
		return raw[:10]
	}
	return raw
}
