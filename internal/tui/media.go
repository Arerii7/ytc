package tui

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-runewidth"

	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/provider"
)

type playlistRequest struct {
	url     string
	tab     Tab
	seq     int
	enqueue bool
	cancel  context.CancelFunc
}

type playlistMsg struct {
	request *playlistRequest
	list    models.Playlist
	err     error
}

func (m *Model) openPlaylist(url string, enqueue bool) tea.Cmd {
	if pending := m.pendingPlaylist; pending != nil {
		if pending.url == url {
			pending.enqueue = pending.enqueue || enqueue
			return nil
		}
		pending.cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	req := &playlistRequest{url: url, tab: m.tab, seq: m.searchSeq, enqueue: enqueue, cancel: cancel}
	m.pendingPlaylist = req
	m.status = m.str.openingPlaylist
	prov := m.prov
	return func() tea.Msg {
		defer cancel()
		list, err := prov.Playlist(ctx, url)
		return playlistMsg{req, list, err}
	}
}

func (m *Model) enqueuePlaylist() {
	if len(m.playlist.Items) == 0 {
		return
	}
	if err := m.ctrl.EnqueueMany(m.playlist.Items, m.audioOnly); err != nil {
		m.status = m.str.queueErr + err.Error()
		return
	}
	m.reloadLocalTabs()
	m.status = fmt.Sprintf("%s%s (%d)", m.str.queued, m.playlist.Title, len(m.playlist.Items))
}

type detailPanel struct {
	video           models.VideoItem
	data            models.VideoDetails
	chapters        bool
	chapter, scroll int
	cancel          context.CancelFunc
	err             error
}

type detailsMsg struct {
	panel *detailPanel
	data  models.VideoDetails
	err   error
}

func (m *Model) openDetails(chapters bool) tea.Cmd {
	video, ok := m.selectedVideo()
	if !ok || video.IsPlaylist {
		return nil
	}
	panel := &detailPanel{video: video, chapters: chapters}
	m.details = panel
	if video.ID == m.cachedVideo && video.ID != "" {
		panel.data = m.cachedDetails
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	panel.cancel = cancel
	prov := m.prov
	return func() tea.Msg {
		defer cancel()
		data, err := prov.Details(ctx, video)
		return detailsMsg{panel, data, err}
	}
}

func (m *Model) detailWidth() int {
	if m.width < 80 {
		return max(1, m.width-4)
	}
	return m.width - m.leftPaneWidth() - 6
}

func (p *detailPanel) lines(width int) []string {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return ' '
		}
		return r
	}, p.data.Description)
	return strings.Split(runewidth.Wrap(clean, width), "\n")
}

func (m *Model) handleDetailKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	p := m.details
	index := &p.scroll
	last := 0
	if p.chapters {
		index = &p.chapter
		last = max(0, len(p.data.Chapters)-1)
	} else {
		last = max(0, len(p.lines(m.detailWidth()))-m.visibleRows()+1)
	}
	switch key.String() {
	case "ctrl+c", "esc", "q", "left":
		if p.cancel != nil {
			p.cancel()
		}
		m.details = nil
		if key.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case "tab", "shift+tab", "right":
		p.chapters = !p.chapters
	case "C":
		p.chapters = true
	case "i":
		p.chapters = false
	case "j", "down":
		*index = min(*index+1, last)
	case "k", "up":
		*index = max(*index-1, 0)
	case "pgdown":
		*index = min(*index+m.visibleRows()-1, last)
	case "pgup":
		*index = max(*index-m.visibleRows()+1, 0)
	case "g":
		*index = 0
	case "G":
		*index = last
	case "enter":
		if p.chapters && len(p.data.Chapters) > 0 {
			ch := p.data.Chapters[p.chapter]
			if err := m.ctrl.PlayChapter(p.video, m.audioOnly, ch.Start); err != nil {
				m.status = m.str.mpvErr + err.Error()
			} else {
				m.status = "▶ " + provider.FormatDuration(int64(ch.Start)) + " " + ch.Title
				m.playerState = m.ctrl.State()
			}
		}
	}
	return m, nil
}

func (m *Model) renderDetails(w, h int) string {
	p := m.details
	title := m.str.description
	if p.chapters {
		title = fmt.Sprintf("%s (%d)", m.str.chapters, len(p.data.Chapters))
	}
	lines := []string{styleAccent.Render(truncate(p.video.Title, w)), truncate(title, w), styleDim.Render(truncate(m.str.detailHint, w))}
	n := max(1, h-len(lines))
	switch {
	case p.cancel != nil:
		lines = append(lines, m.spinner.View()+" "+m.str.fetchDetails)
	case p.err != nil:
		lines = append(lines, wrapText(p.err.Error(), w))
	case p.chapters && len(p.data.Chapters) == 0:
		lines = append(lines, m.str.noChapters)
	case p.chapters:
		start := max(0, min(p.chapter-n/2, len(p.data.Chapters)-n))
		for i := start; i < min(start+n, len(p.data.Chapters)); i++ {
			ch := p.data.Chapters[i]
			line := truncate(provider.FormatDuration(int64(ch.Start))+" "+ch.Title, w-2)
			if i == p.chapter {
				line = styleSelected.Render("› " + line)
			} else {
				line = "  " + line
			}
			lines = append(lines, line)
		}
	case strings.TrimSpace(p.data.Description) == "":
		lines = append(lines, m.str.noDescription)
	default:
		body := p.lines(w)
		start := min(p.scroll, max(0, len(body)-n))
		lines = append(lines, body[start:min(start+n, len(body))]...)
	}
	return strings.Join(lines, "\n")
}
