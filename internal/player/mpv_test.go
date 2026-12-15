package player

import (
	"bufio"
	"encoding/json"
	"net"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/storage"
)

func TestMatchSponsorSegment(t *testing.T) {
	segs := []models.SponsorSegment{
		{Start: 10.0, End: 25.0, Category: "intro"},
		{Start: 100.0, End: 135.0, Category: "sponsor"},
	}

	if target, ok := MatchSponsorSegment(5.0, segs, 0); ok || target != 0 {
		t.Fatalf("should not match at 5s")
	}
	if target, ok := MatchSponsorSegment(12.0, segs, 0); !ok || target != 25.0 {
		t.Fatalf("expected skip to 25.0, got %v %v", target, ok)
	}
	// Already skipped to 25.0 -> don't re-trigger loop
	if _, ok := MatchSponsorSegment(12.0, segs, 25.0); ok {
		t.Fatalf("should not re-skip same segment")
	}
}

func TestPersistentIPCLifecycle(t *testing.T) {
	tmp := t.TempDir()
	sockPath := filepath.Join(tmp, "mock-mpv.sock")
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	defer ln.Close()

	var (
		mu       sync.Mutex
		commands [][]any
		connCh   = make(chan net.Conn, 1)
	)

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		connCh <- conn
		defer conn.Close()

		sc := bufio.NewScanner(conn)
		for sc.Scan() {
			var req struct {
				Command   []any `json:"command"`
				RequestID int64 `json:"request_id"`
			}
			if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
				continue
			}
			mu.Lock()
			commands = append(commands, req.Command)
			mu.Unlock()
			if req.RequestID != 0 {
				reply, _ := json.Marshal(map[string]any{
					"request_id": req.RequestID,
					"error":      "success",
					"data":       nil,
				})
				_, _ = conn.Write(append(reply, '\n'))
			}
		}
	}()

	store, err := storage.Open(filepath.Join(tmp, "state.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	cfg := config.Default()
	cfg.SponsorBlock = false // disable network call in unit test
	ctrl := NewController(cfg, store)
	ctrl.sockPath = sockPath
	defer ctrl.Close()

	// Seed history position so resume triggers on file-loaded.
	v := models.VideoItem{
		ID:          "vidResume1",
		Title:       "Русский ролик",
		DurationSec: 600,
		URL:         "https://www.youtube.com/watch?v=vidResume1",
	}
	if err := store.RecordWatch(v, 42.5); err != nil {
		t.Fatalf("seed watch: %v", err)
	}

	client, err := net.DialTimeout("unix", sockPath, time.Second)
	if err != nil {
		t.Fatalf("connect mock socket: %v", err)
	}
	ctrl.mu.Lock()
	ctrl.attachSocketLocked(client)
	ctrl.mu.Unlock()

	conn := <-connCh

	if err := ctrl.Play(v, false, true); err != nil {
		t.Fatalf("play failed: %v", err)
	}

	// Inject SponsorBlock segment and emit file-loaded + time-pos inside sponsor + end-file.
	ctrl.mu.Lock()
	ctrl.segments = []models.SponsorSegment{{Start: 100, End: 130, Category: "sponsor"}}
	ctrl.mu.Unlock()

	sendEvent := func(ev map[string]any) {
		b, _ := json.Marshal(ev)
		_, _ = conn.Write(append(b, '\n'))
	}

	sendEvent(map[string]any{"event": "file-loaded"})
	sendEvent(map[string]any{"event": "property-change", "id": obsDuration, "data": 600.0})
	sendEvent(map[string]any{"event": "property-change", "id": obsTimePos, "data": 105.0})

	time.Sleep(80 * time.Millisecond)

	st := ctrl.State()
	if !st.Active || st.Duration != 600.0 || st.Position != 105.0 {
		t.Fatalf("unexpected state after events: %+v", st)
	}

	if err := ctrl.SeekTimeline(st.PlaybackID-1, 190); err != ErrNoPlayback {
		t.Fatalf("stale click: %v", err)
	}
	if err := ctrl.SeekTimeline(st.PlaybackID, 210); err != nil {
		t.Fatal(err)
	}

	// Verify resume, SponsorBlock and timeline seeks.
	mu.Lock()
	var sawResume, sawSponsor, sawClick bool
	for _, cmd := range commands {
		if len(cmd) >= 3 && cmd[0] == "seek" && (cmd[2] == "absolute" || cmd[2] == "absolute+exact") {
			if pos, ok := cmd[1].(float64); ok {
				if pos == 210 {
					sawClick = true
				}
				if pos == 42.5 {
					sawResume = true
				}
				if pos == 130.0 {
					sawSponsor = true
				}
			}
		}
	}
	mu.Unlock()

	if !sawClick {
		t.Fatal("missing absolute timeline seek")
	}
	if !sawResume {
		t.Fatalf("expected resume seek to 42.5 on file-loaded")
	}
	if !sawSponsor {
		t.Fatalf("expected SponsorBlock seek to 130.0 on time-pos=105.0")
	}

	// Emit end-file eof -> WaitIdle should unblock and save position 105.0 in SQLite.
	idleCh := ctrl.WaitIdle()
	sendEvent(map[string]any{"event": "end-file", "reason": "eof"})

	select {
	case <-idleCh:
	case <-time.After(1 * time.Second):
		t.Fatal("timed out waiting for WaitIdle on end-file")
	}

	saved, err := store.GetPosition("vidResume1")
	if err != nil || saved != 105.0 {
		t.Fatalf("expected saved position 105.0, got %v (err=%v)", saved, err)
	}
}

func TestEnqueueMany(t *testing.T) {
	c := NewController(config.Default(), nil)
	defer c.Close()
	c.current = &models.VideoItem{ID: "playing"}
	c.state.Active = true
	c.queue = []models.VideoItem{{ID: "existing"}}
	if err := c.EnqueueMany([]models.VideoItem{{ID: "a"}, {ID: "b"}, {ID: "a"}}, false); err != nil {
		t.Fatal(err)
	}
	queue := c.Queue()
	if c.State().QueueLen != 4 || len(queue) != 4 || queue[0].ID != "existing" || queue[1].ID != "a" || queue[2].ID != "b" || queue[3].ID != "a" {
		t.Fatal(queue)
	}
}

func TestRemoveFromQueueAfterAdvance(t *testing.T) {
	c := NewController(config.Default(), nil)
	defer c.Close()
	c.queue = []models.VideoItem{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	displayed := c.Queue()
	c.RemoveFromQueue(0)
	if c.RemoveFromQueueIfUnchanged(1, displayed) {
		t.Fatal("removed a different item from a stale screen")
	}
	current := c.Queue()
	if len(current) != 2 || current[1].ID != "c" {
		t.Fatal(current)
	}
	if !c.RemoveFromQueueIfUnchanged(1, current) || c.State().QueueLen != 1 {
		t.Fatal("valid removal failed")
	}
}

func TestSnapshotQueueIsolation(t *testing.T) {
	c := NewController(config.Default(), nil)
	defer c.Close()
	c.queue = []models.VideoItem{{ID: "first"}}
	state, first := c.Snapshot(nil)
	if state.QueueLen != 1 || len(first) != 1 {
		t.Fatal(state, first)
	}
	_, unchanged := c.Snapshot(first)
	if &unchanged[0] != &first[0] {
		t.Fatal("unchanged queue was copied")
	}
	c.queue[0].ID = "replacement"
	_, changed := c.Snapshot(first)
	if first[0].ID != "first" || changed[0].ID != "replacement" {
		t.Fatal("queue snapshot shared mutable storage or missed a replacement")
	}
}
