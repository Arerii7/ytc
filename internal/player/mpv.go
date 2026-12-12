package player

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/core"
	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/provider"
	"github.com/Arerii7/ytc/internal/storage"
)

const (
	obsTimePos    = 1
	obsDuration   = 2
	obsPause      = 3
	obsVolume     = 4
	obsIdleActive = 5
)

type ipcMsg struct {
	Event     string `json:"event"`
	Reason    string `json:"reason"`
	FileError string `json:"file_error"`
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Data      any    `json:"data"`
	RequestID int64  `json:"request_id"`
	Error     string `json:"error"`
}

type ipcReply struct {
	data any
	err  error
}

var nextControllerID atomic.Uint64

type Controller struct {
	workers          sync.WaitGroup
	generation       uint64
	fetchingSponsors bool
	mu               sync.Mutex
	cfg              config.Config
	store            *storage.Store
	sockPath         string
	cmd              *exec.Cmd
	conn             net.Conn
	audioOnly        bool
	current          *models.VideoItem
	pendingStartPos  float64
	queue            []models.VideoItem
	segments         []models.SponsorSegment
	lastSkipEnd      float64
	state            models.PlayerState
	nextReqID        int64
	pendingReqs      map[int64]chan ipcReply
	closed           bool
	lastSavedAt      time.Time
	loading          bool
	idleCh           chan struct{}
}

func NewController(cfg config.Config, store *storage.Store) *Controller {
	cfg.SponsorCategories = slices.Clone(cfg.SponsorCategories)
	cfg.ExtraMpvArgs = slices.Clone(cfg.ExtraMpvArgs)
	return &Controller{
		cfg:         cfg,
		store:       store,
		sockPath:    filepath.Join(os.TempDir(), fmt.Sprintf("ytc-mpv-%d-%d.sock", os.Getpid(), nextControllerID.Add(1))),
		pendingReqs: make(map[int64]chan ipcReply),
	}
}

func (c *Controller) Close() {
	c.mu.Lock()
	if !c.closed {
		c.closed = true
		c.stopLocked()
		c.queue = nil
	}
	c.mu.Unlock()
	// Readers need mu to exit. No new workers can start once closed.
	c.workers.Wait()
}

func (c *Controller) Play(video models.VideoItem, audioOnly bool, resume bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.playLocked(video, audioOnly, resume, 0)
}

// PlayChapter seeks the selected video in place, or starts it at the
// chapter timestamp without applying the saved history position.
func (c *Controller) PlayChapter(video models.VideoItem, audioOnly bool, start float64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Active && c.current != nil && c.current.ID == video.ID {
		if c.loading {
			c.pendingStartPos = start
			return nil
		}
		_, err := c.sendCommandLocked("seek", start, "absolute+exact")
		return err
	}
	return c.playLocked(video, audioOnly, false, start)
}

func (c *Controller) playLocked(video models.VideoItem, audioOnly, resume bool, startPos float64) error {
	if c.closed {
		return errors.New("player controller is closed")
	}
	c.generation++
	generation := c.generation
	c.saveCurrentPositionLocked()

	if resume && c.store != nil && video.ID != "" && !video.IsLive {
		if pos, err := c.store.GetPosition(video.ID); err == nil && pos > 5 {
			if video.DurationSec <= 0 || pos < float64(video.DurationSec)-15 {
				startPos = pos
			}
		}
	}

	// sendCommandLocked releases mu. A newer Play, Stop or Close owns
	// the controller when it returns, even if a successful reply raced it.
	for attempt := 0; attempt < 2; attempt++ {
		if c.conn == nil || c.audioOnly != audioOnly {
			c.killProcessLocked()
			if err := c.startProcessLocked(audioOnly); err != nil {
				c.finishPlaybackLocked()
				return err
			}
		}
		c.pendingStartPos = startPos
		c.loading = true
		_, err := c.sendCommandLocked("loadfile", video.URL, "replace")
		if generation != c.generation {
			return errors.New("playback interrupted")
		}
		if err == nil {
			break
		}
		if c.conn == nil || attempt == 1 {
			c.killProcessLocked()
			c.finishPlaybackLocked()
			return fmt.Errorf("mpv loadfile failed: %w", err)
		}
		c.killProcessLocked()
	}

	vCopy := video
	c.current = &vCopy
	c.segments = nil
	c.lastSkipEnd = 0
	c.state.Active = true
	c.state.Title = video.Title
	c.state.VideoID = video.ID
	c.state.AudioOnly = audioOnly
	c.state.Position = startPos
	c.state.Duration = float64(video.DurationSec)
	c.state.LastError = ""
	if c.idleCh == nil {
		c.idleCh = make(chan struct{})
	}

	if c.store != nil {
		_ = c.store.RecordWatch(video, startPos)
	}

	if c.cfg.SponsorBlock && video.ID != "" && !video.IsLive && !c.fetchingSponsors {
		c.fetchingSponsors = true
		c.workers.Go(func() { c.loadSponsorSegments(&vCopy) })
	}

	return nil
}

// WaitIdle returns a channel closed when playback finishes or mpv exits.
func (c *Controller) WaitIdle() <-chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.state.Active && !c.loading {
		ch := make(chan struct{})
		close(ch)
		return ch
	}
	if c.idleCh == nil {
		c.idleCh = make(chan struct{})
	}
	return c.idleCh
}

func (c *Controller) notifyIdleLocked() {
	if c.idleCh != nil {
		close(c.idleCh)
		c.idleCh = nil
	}
}

// Keep at most one native request in flight when rapidly skipping videos.
func (c *Controller) loadSponsorSegments(video *models.VideoItem) {
	for {
		segs, err := core.FetchSponsorBlock(video.ID, c.cfg.SponsorCategories, c.cfg.Proxy)
		c.mu.Lock()
		if c.current == video && c.state.Active && err == nil {
			c.segments = segs
		}
		next := c.current
		if next == video || next == nil || !c.state.Active || next.ID == "" || next.IsLive {
			c.fetchingSponsors = false
			c.mu.Unlock()
			return
		}
		video = next
		c.mu.Unlock()
	}
}

func (c *Controller) Enqueue(video models.VideoItem, audioOnly bool) error {
	return c.EnqueueMany([]models.VideoItem{video}, audioOnly)
}

func (c *Controller) EnqueueMany(items []models.VideoItem, audioOnly bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(items) == 0 {
		return nil
	}
	if c.current == nil || !c.state.Active {
		if err := c.playLocked(items[0], audioOnly, true, 0); err != nil {
			return err
		}
		items = items[1:]
	}
	c.queue = append(c.queue, items...)
	c.state.QueueLen = len(c.queue)
	return nil
}

func (c *Controller) RemoveFromQueue(index int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.removeFromQueueLocked(index)
}

// RemoveFromQueueIfUnchanged checks the displayed snapshot under the same lock
// as deletion. An end-file event may have advanced the queue since the last tick.
func (c *Controller) RemoveFromQueueIfUnchanged(index int, displayed []models.VideoItem) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Equal(c.queue, displayed) && c.removeFromQueueLocked(index)
}

func (c *Controller) removeFromQueueLocked(index int) bool {
	if index < 0 || index >= len(c.queue) {
		return false
	}
	c.queue = slices.Delete(c.queue, index, index+1)
	c.state.QueueLen = len(c.queue)
	return true
}

func (c *Controller) Next() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.nextLocked()
}

func (c *Controller) nextLocked() error {
	if len(c.queue) == 0 {
		return nil
	}
	next := c.queue[0]
	c.queue[0] = models.VideoItem{}
	c.queue = c.queue[1:]
	if len(c.queue) == 0 {
		c.queue = nil
	}
	c.state.QueueLen = len(c.queue)
	return c.playLocked(next, c.audioOnly, true, 0)
}

func (c *Controller) TogglePause() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return nil
	}
	_, err := c.sendCommandLocked("cycle", "pause")
	return err
}

// SeekTimeline applies a click only to the playback instance the user saw.
// The last time-pos event may be stale, so send an absolute position.
func (c *Controller) SeekTimeline(playbackID uint64, position float64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.generation != playbackID || !c.state.Active || c.conn == nil {
		return ErrNoPlayback
	}
	if c.loading {
		return ErrLoading
	}
	_, err := c.sendCommandLocked("seek", position, "absolute+exact")
	return err
}

func (c *Controller) Seek(delta float64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return nil
	}
	_, err := c.sendCommandLocked("seek", delta, "relative")
	return err
}

func (c *Controller) AdjustVolume(delta float64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return nil
	}
	_, err := c.sendCommandLocked("add", "volume", delta)
	return err
}

func (c *Controller) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopLocked()
}

func (c *Controller) stopLocked() {
	c.saveCurrentPositionLocked()
	c.killProcessLocked()
	c.state = models.PlayerState{QueueLen: len(c.queue)}
	c.finishPlaybackLocked()
}

func (c *Controller) finishPlaybackLocked() {
	c.generation++
	c.current = nil
	c.segments = nil
	c.loading = false
	c.pendingStartPos = 0
	c.state.Active = false
	c.notifyIdleLocked()
}

func (c *Controller) State() models.PlayerState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stateLocked()
}

func (c *Controller) stateLocked() models.PlayerState {
	st := c.state
	st.PlaybackID = c.generation
	st.QueueLen = len(c.queue)
	return st
}

// Snapshot reads state and queue under one lock. Reuse the caller's copy
// when unchanged, never exposing the controller's mutable backing array.
func (c *Controller) Snapshot(previous []models.VideoItem) (models.PlayerState, []models.VideoItem) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !slices.Equal(previous, c.queue) {
		previous = slices.Clone(c.queue)
	}
	return c.stateLocked(), previous
}

func (c *Controller) Queue() []models.VideoItem {
	c.mu.Lock()
	defer c.mu.Unlock()
	cp := make([]models.VideoItem, len(c.queue))
	copy(cp, c.queue)
	return cp
}

func (c *Controller) startProcessLocked(audioOnly bool) error {
	_ = os.Remove(c.sockPath)

	args := []string{
		"--idle=yes",
		"--no-terminal",
		"--keep-open=no",
		"--input-ipc-server=" + c.sockPath,
		"--ytdl-format=" + provider.FormatSelector(c.cfg.Quality, audioOnly),
	}

	if audioOnly {
		args = append(args, "--no-video")
	}

	var rawOpts []string
	if c.cfg.CookiesFromBrowser != "" {
		rawOpts = append(rawOpts, "cookies-from-browser="+c.cfg.CookiesFromBrowser)
	}
	if c.cfg.Proxy != "" {
		rawOpts = append(rawOpts, "proxy="+c.cfg.Proxy)
	}
	if len(rawOpts) > 0 {
		args = append(args, "--ytdl-raw-options="+strings.Join(rawOpts, ","))
	}
	args = append(args, c.cfg.ExtraMpvArgs...)

	cmd := exec.Command("mpv", args...)
	cmd.Stdout = nil
	stderrPipe, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start mpv: %w", err)
	}
	if stderrPipe != nil {
		c.workers.Go(func() { c.drainStderr(cmd, stderrPipe) })
	}

	c.cmd = cmd
	c.audioOnly = audioOnly

	// Wait up to 3s for Unix socket creation and attach persistent reader.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if err := c.connectSocketLocked(c.sockPath); err == nil {
			return nil
		}
		time.Sleep(40 * time.Millisecond)
	}

	c.killProcessLocked()
	return errors.New("timed out waiting for mpv IPC socket")
}

// connectSocketLocked opens a persistent IPC connection, launches the event
// reader goroutine, and registers observe_property subscriptions.
func (c *Controller) connectSocketLocked(sockPath string) error {
	conn, err := net.DialTimeout("unix", sockPath, 200*time.Millisecond)
	if err != nil {
		return err
	}
	c.conn = conn
	c.state.Paused = false // The initial pause observation can arrive before loadfile replies.
	c.workers.Go(func() { c.ipcReadLoop(conn) })

	// Subscribe to properties so mpv pushes updates without polling.
	observers := []struct {
		id   int
		prop string
	}{
		{obsTimePos, "time-pos"},
		{obsDuration, "duration"},
		{obsPause, "pause"},
		{obsVolume, "volume"},
		{obsIdleActive, "idle-active"},
	}
	for _, o := range observers {
		_ = c.writeAsyncLocked("observe_property", o.id, o.prop)
	}
	return nil
}

func (c *Controller) ipcReadLoop(conn net.Conn) {
	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 0, 16*1024), 512*1024)

	for scanner.Scan() {
		var m ipcMsg
		if err := json.Unmarshal(scanner.Bytes(), &m); err != nil {
			continue
		}

		c.mu.Lock()
		if c.conn != conn {
			c.mu.Unlock()
			return
		}
		if m.RequestID != 0 {
			if ch := c.pendingReqs[m.RequestID]; ch != nil {
				delete(c.pendingReqs, m.RequestID)
				var err error
				if m.Error != "" && m.Error != "success" {
					err = errors.New(m.Error)
				}
				ch <- ipcReply{data: m.Data, err: err}
			}
		} else {
			c.handleEventLocked(m)
		}
		c.mu.Unlock()
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == conn {
		c.saveCurrentPositionLocked()
		if err := scanner.Err(); err != nil {
			c.state.LastError = "mpv IPC: " + err.Error()
		}
		_ = conn.Close()
		c.conn = nil
		// EOF can precede process exit. Always reap our child.
		c.killProcessLocked()
		c.finishPlaybackLocked()
	}
}

func (c *Controller) handleEventLocked(m ipcMsg) {
	switch m.Event {
	case "file-loaded":
		c.loading = false
		c.state.Active = true
		if c.pendingStartPos > 0 {
			pos := c.pendingStartPos
			c.pendingStartPos = 0
			_ = c.writeAsyncLocked("seek", pos, "absolute+exact")
		}

	case "end-file":
		// During loadfile replace, mpv can report stop for the previous file.
		if m.Reason == "replace" || m.Reason == "redirect" || (m.Reason == "stop" && c.loading) {
			return
		}
		c.saveCurrentPositionLocked()
		c.loading = false

		if m.Reason == "error" {
			if m.FileError != "" {
				c.state.LastError = "mpv: " + m.FileError
			} else if c.state.LastError == "" {
				c.state.LastError = "mpv: failed to open video"
			}
		}

		// On natural end-of-file, auto-advance queue if any.
		if m.Reason == "eof" && len(c.queue) > 0 {
			c.loading = true
			generation := c.generation
			conn := c.conn
			c.workers.Go(func() {
				c.mu.Lock()
				defer c.mu.Unlock()
				if c.conn != conn || generation != c.generation {
					return
				}
				if len(c.queue) == 0 {
					c.finishPlaybackLocked()
					return
				}
				if err := c.nextLocked(); err != nil && !c.closed && !c.state.Active {
					c.state.LastError = err.Error()
				}
			})
			return
		}

		c.finishPlaybackLocked()

	case "property-change":
		switch m.ID {
		case obsTimePos:
			if f, ok := m.Data.(float64); ok {
				c.state.Position = f
				if !c.state.Paused && len(c.segments) > 0 {
					if target, hit := MatchSponsorSegment(f, c.segments, c.lastSkipEnd); hit {
						c.lastSkipEnd = target
						_ = c.writeAsyncLocked("seek", target, "absolute")
					}
				}
				if time.Since(c.lastSavedAt) >= 3*time.Second {
					c.saveCurrentPositionLocked()
				}
			}
		case obsDuration:
			if f, ok := m.Data.(float64); ok {
				c.state.Duration = f
			}
		case obsPause:
			if b, ok := m.Data.(bool); ok {
				c.state.Paused = b
			}
		case obsVolume:
			if f, ok := m.Data.(float64); ok {
				c.state.Volume = f
			}
		case obsIdleActive:
			if idle, ok := m.Data.(bool); ok && idle && !c.loading {
				c.state.Active = false
				c.notifyIdleLocked()
			}
		}
	}
}

func (c *Controller) writeAsyncLocked(cmdArgs ...any) error {
	if c.conn == nil {
		return errors.New("mpv IPC not connected")
	}
	payload, err := json.Marshal(map[string]any{"command": cmdArgs})
	if err != nil {
		return err
	}
	payload = append(payload, '\n')
	_ = c.conn.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
	_, err = c.conn.Write(payload)
	return err
}

func (c *Controller) sendCommandLocked(cmdArgs ...any) (any, error) {
	if c.conn == nil {
		return nil, errors.New("mpv IPC not connected")
	}
	c.nextReqID++
	reqID := c.nextReqID
	ch := make(chan ipcReply, 1)
	c.pendingReqs[reqID] = ch

	payload, err := json.Marshal(map[string]any{
		"command":    cmdArgs,
		"request_id": reqID,
	})
	if err != nil {
		delete(c.pendingReqs, reqID)
		return nil, err
	}
	payload = append(payload, '\n')
	_ = c.conn.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
	if _, err := c.conn.Write(payload); err != nil {
		delete(c.pendingReqs, reqID)
		return nil, err
	}

	// Release lock while waiting for ipcReadLoop to deliver the matching response.
	conn := c.conn
	c.mu.Unlock()
	var reply ipcReply
	select {
	case reply = <-ch:
	case <-time.After(1500 * time.Millisecond):
		reply.err = errors.New("mpv IPC command timeout")
	}
	c.mu.Lock()
	delete(c.pendingReqs, reqID)
	if c.conn != conn {
		return nil, errors.New("mpv IPC disconnected")
	}
	return reply.data, reply.err
}

func (c *Controller) killProcessLocked() {
	if c.conn != nil {
		_ = c.writeAsyncLocked("quit")
		_ = c.conn.Close()
		c.conn = nil
	}
	for id, ch := range c.pendingReqs {
		delete(c.pendingReqs, id)
		ch <- ipcReply{err: errors.New("mpv stopped")}
	}
	if c.cmd != nil && c.cmd.Process != nil {
		proc := c.cmd
		c.cmd = nil
		done := make(chan struct{})
		go func() {
			_ = proc.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(500 * time.Millisecond):
			_ = proc.Process.Kill()
			<-done
		}
	}
	_ = os.Remove(c.sockPath)
}

func (c *Controller) drainStderr(cmd *exec.Cmd, r io.Reader) {
	sc := bufio.NewScanner(r)
	defer io.Copy(io.Discard, r) // keep draining after an oversized line
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if strings.Contains(lower, "error") || strings.Contains(lower, "failed") {
			c.mu.Lock()
			if c.cmd == cmd {
				c.state.LastError = line
			}
			c.mu.Unlock()
		}
	}
}

func (c *Controller) saveCurrentPositionLocked() {
	if c.store == nil || c.current == nil || c.current.ID == "" || c.state.Position <= 0 {
		return
	}
	_ = c.store.UpdatePosition(c.current.ID, c.state.Position)
	c.lastSavedAt = time.Now()
}

func MatchSponsorSegment(pos float64, segments []models.SponsorSegment, lastSkipEnd float64) (float64, bool) {
	for _, seg := range segments {
		if pos >= seg.Start && pos < seg.End-0.5 {
			if seg.End == lastSkipEnd {
				return 0, false
			}
			return seg.End, true
		}
	}
	return 0, false
}
