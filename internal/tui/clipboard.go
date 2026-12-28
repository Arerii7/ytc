package tui

import (
	"context"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type clipboardMsg struct{ fallback string }

func linkAt(raw string, seconds int) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	if seconds >= 0 {
		q := u.Query()
		q.Del("start")
		q.Set("t", strconv.Itoa(seconds)+"s")
		u.RawQuery = q.Encode()
		if strings.HasPrefix(u.Fragment, "t=") {
			u.Fragment = ""
		}
	}
	return u.String()
}

func (m *Model) copyLink(timestamp bool) tea.Cmd {
	raw, seconds := "", -1
	if timestamp {
		if m.ctrl == nil {
			m.notify(m.str.noPlayback)
			return nil
		}
		var err error
		raw, seconds, err = m.ctrl.CurrentLink()
		if err != nil {
			m.notify(m.playerError(err))
			return nil
		}
	} else if v, ok := m.selectedVideo(); ok {
		raw = v.URL
	}
	link := linkAt(raw, seconds)
	if link == "" {
		m.notify(m.str.selectVideo)
		return nil
	}
	ctx := m.ctx
	return func() tea.Msg {
		if writeClipboard(ctx, link) {
			return clipboardMsg{}
		}
		if ctx.Err() != nil {
			return nil
		}
		return clipboardMsg{fallback: ansi.SetSystemClipboard(link)}
	}
}

func writeClipboard(parent context.Context, text string) bool {
	var tools [][]string
	if runtime.GOOS == "darwin" {
		tools = append(tools, []string{"pbcopy"})
	}
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		tools = append(tools, []string{"wl-copy"})
	}
	if os.Getenv("DISPLAY") != "" {
		tools = append(tools, []string{"xclip", "-selection", "clipboard"}, []string{"xsel", "--clipboard", "--input"})
	}
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	defer cancel()
	for _, args := range tools {
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		cmd.Stdin = strings.NewReader(text)
		if cmd.Run() == nil {
			return true
		}
	}
	return false
}
