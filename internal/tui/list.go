package tui

import (
	"fmt"
	"strings"

	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/provider"
)

func (m *Model) downloadLabel(d models.DownloadTask) string {
	switch d.Status {
	case models.DownloadDone:
		return m.str.states[2]
	case models.DownloadFailed:
		return m.str.states[3]
	case models.DownloadRunning:
		return fmt.Sprintf("%.0f%%", d.Progress)
	}
	return m.str.states[0]
}

func (m *Model) item(i int) models.VideoItem {
	switch m.tab {
	case TabSearch:
		return m.searchItems[i]
	case TabFeed:
		return m.feedItems[i]
	case TabHistory:
		return m.histEntries[i].Video
	case TabBookmarks:
		return m.bookmarks[i]
	case TabQueue:
		return m.queueItems[i]
	case TabPlaylist:
		return m.playlist.Items[i]
	case TabDownloads:
		return m.downloads[i].Video
	}
	return models.VideoItem{}
}

// Cache the rendered columns only. Focus and scrollbar decoration are
// applied afterwards and change independently of the row contents.
type rowContent struct {
	title, channel, extra, prefix, role         string
	tab                                         Tab
	width, height                               int
	selected, header, showChannel, showDuration bool
}

type cachedRow struct {
	content rowContent
	lines   []string
}

func (m *Model) row(i, w, rowHeight int) []string {
	u := m.ui.List
	header := i < 0
	selected := !header && i == m.cursors[m.tab]
	prefix := "  "
	if selected {
		mark := m.glyph("▎", ">")
		if u.Selection == "arrow" {
			mark = m.glyph("▸", ">")
		}
		prefix = mark + " "
	}
	role := "foreground"
	title, channel, extra := m.str.title, m.str.channel, m.str.time
	if m.tab == TabFeed {
		extra = m.str.date
	}
	if m.tab == TabDownloads {
		extra = strings.TrimSuffix(m.str.labelStatus, ": ")
		channel = m.str.progress
	}
	if m.tab == TabSubscriptions {
		title, channel, extra = m.str.channel, "ID", ""
	}
	if !header {
		if m.tab == TabSubscriptions {
			s := m.subscriptions[i]
			title, channel = s.ChannelName, s.ChannelID
			if title == "" {
				title = channel
			}
			if title == channel {
				channel = ""
			}
		} else {
			v := m.item(i)
			title, channel, extra = v.Title, v.Channel, v.Duration
			if m.chosen.ids[v.ID] {
				title = m.glyph("✓ ", "[x] ") + title
			}
			if !u.ShowDuration {
				extra = ""
			}
			if v.IsPlaylist {
				title = "[" + m.str.playlist + "] " + title
			}
			if u.ShowPlaying && m.playerState.Active && m.playerState.VideoID == v.ID && v.ID != "" {
				role = "playing"
				title = m.glyph("▶ ", "> ") + title
			}
			if u.ShowBookmarks && m.marked[v.ID] && m.tab != TabBookmarks {
				if role != "playing" {
					role = "bookmark"
				}
				title = m.glyph("★ ", "* ") + title
			}
			switch m.tab {
			case TabFeed:
				extra = shortDate(v.Published)
			case TabHistory:
				e := m.histEntries[i]
				if e.PositionSec > 5 {
					extra = "@" + provider.FormatDuration(int64(e.PositionSec))
					if w >= 72 && v.DurationSec > 0 {
						channel = m.progress(12, e.PositionSec/float64(v.DurationSec), false) + " " + v.Duration
					}
				}
			case TabPlaylist, TabQueue:
				title = fmt.Sprintf("%d. %s", i+1, title)
			case TabDownloads:
				d := m.downloads[i]
				extra = m.downloadLabel(d)
				channel = ""
				if d.Status == models.DownloadFailed {
					role = "error"
				} else if d.Status == models.DownloadDone {
					role = "success"
				}
				if d.Status == models.DownloadRunning {
					channel = m.progress(14, d.Progress/100, false)
				}
			}
		}
	}
	content := rowContent{
		title: title, channel: channel, extra: extra, prefix: prefix, role: role,
		tab: m.tab, width: w, height: rowHeight, selected: selected, header: header,
		showChannel: u.ShowChannel, showDuration: u.ShowDuration,
	}
	if header || len(m.rowCache) == 0 {
		return m.formatRow(content)
	}
	// A sliding viewport reuses every slot except the newly exposed row.
	slot := &m.rowCache[i%len(m.rowCache)]
	if slot.content != content {
		slot.content = content
		slot.lines = m.formatRow(content)
	}
	return slot.lines
}

func (m *Model) formatRow(r rowContent) []string {
	title, channel, extra := r.title, r.channel, r.extra
	w := r.width
	paint := func(role, s string) string {
		if r.selected || r.header {
			return s
		}
		return m.paint(role, s)
	}
	if !r.header && r.height == 2 {
		if !r.showChannel {
			channel = ""
		}
		return []string{paint(r.role, padRight(r.prefix+title, w)), paint("muted", apart("  "+clean(channel), clean(extra)+" ", w))}
	}
	ew, cw := 0, 0
	if w >= 36 && r.tab != TabSubscriptions && (r.showDuration || r.tab == TabDownloads || r.tab == TabFeed || r.tab == TabHistory) {
		ew = 11
	}
	if w >= 56 && r.showChannel {
		cw = min(24, w/3)
	}
	titleW := max(0, w-2-ew-cw)
	line := r.prefix + paint(r.role, padRight(title, titleW))
	if cw > 0 {
		line += " " + paint("muted", padRight(channel, cw-1))
	}
	if ew > 0 {
		line += paint("secondary", padLeft(extra, ew-1)) + " "
	}
	return []string{fit(line, w)}
}

func (m *Model) empty() string {
	if m.tab == TabSearch && m.loading || m.tab == TabFeed && m.loadingFeed || m.tab == TabPlaylist && m.pendingPlaylist != nil {
		return clean(m.status)
	}
	if m.tab == TabFeed && len(m.subscriptions) > 0 {
		return m.str.noFeed
	}
	if m.tab == TabSearch && m.searched {
		return m.str.noResults
	}
	msg := [tabCount]string{m.str.emptySearch, m.str.emptyFeed, m.str.emptyHistory, m.str.emptyBookmarks, m.str.emptyQueue, m.str.emptyDownloads, m.str.emptySubs, m.str.emptyPlaylist}[m.tab]
	return strings.NewReplacer(" / ", " "+m.key("/")+" ", " b ", " "+m.key("b")+" ", " a ", " "+m.key("a")+" ", " S ", " "+m.key("S")+" ", " d ", " "+m.key("d")+" ").Replace(strings.TrimSpace(msg))
}

func (m *Model) listPanel(l layout) []string {
	if l.list.w == 0 {
		return nil
	}
	n := m.currentLen()
	pos := min(n, m.cursors[m.tab]+1)
	title := m.tabName(m.tab, false)
	if n := len(m.chosen.items); n > 0 {
		title += " · " + fmt.Sprintf(m.str.selectedFmt, n)
	}
	if m.ui.Navigation.ShowCounts {
		title += fmt.Sprintf("  %d/%d", pos, n)
		if m.tab == TabSearch && (len(m.remaining.Items) > 0 || m.remaining.Continuation != "") {
			title += "+"
		}
	}
	w := l.rows.w
	vis := l.visibleRows()
	if size := min(n, vis); len(m.rowCache) != size {
		m.rowCache = make([]cachedRow, size)
	}
	scroll := m.ui.List.ShowScrollbar && n > vis && w > 4
	if scroll {
		w--
	}
	lines := make([]string, 0, l.list.h)
	if l.border == 0 && l.list.h >= 4 {
		lines = append(lines, m.paint("accent", " "+title))
	}
	if l.columns {
		lines = append(lines, m.paint("muted", m.row(-1, w, l.rowHeight)[0]))
	}
	if n == 0 {
		msg := strings.Split(m.empty(), "\n")
		for i := 0; i < (l.rows.h-len(msg))/2; i++ {
			lines = append(lines, "")
		}
		for _, s := range msg {
			lines = append(lines, center(m.paint("muted", strings.TrimSpace(s)), w))
		}
	}
	fittedFrom := len(lines)
	start := m.offsets[m.tab]
	var track, handle string
	var thumb int
	if scroll {
		track = m.paint("border", m.glyph("│", "|"))
		handle = m.paint("accent", m.glyph("█", "#"))
		thumb = min(l.rows.h-1, start*(l.rows.h-1)/max(1, n-vis))
	}
	for i := start; i < min(start+vis, n); i++ {
		for j, line := range m.row(i, w, l.rowHeight) {
			if i == m.cursors[m.tab] {
				role := "selected"
				if m.details != nil || m.searchMode {
					role = "muted"
				}
				line = m.paint(role, line)
			}
			if scroll {
				at := (i-start)*l.rowHeight + j
				if at == thumb {
					line += handle
				} else {
					line += track
				}
			}
			lines = append(lines, line)
		}
	}
	return m.panelRows(l.list, l.border, title, m.details == nil && !m.searchMode, lines, fittedFrom)
}
