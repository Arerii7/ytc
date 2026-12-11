package player

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/Arerii7/ytc/internal/config"
	"github.com/Arerii7/ytc/internal/models"
)

func pipeController(t *testing.T) (*Controller, net.Conn) {
	t.Helper()
	cfg := config.Default()
	cfg.SponsorBlock = false
	c := NewController(cfg, nil)
	conn, peer := net.Pipe()
	c.conn = conn
	c.state.Active = true
	c.current = &models.VideoItem{ID: "first"}
	c.workers.Go(func() { c.ipcReadLoop(conn) })
	t.Cleanup(func() { peer.Close(); c.Close() })
	if err := peer.SetDeadline(time.Now().Add(6 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return c, peer
}

func expectIdle(t *testing.T, idle <-chan struct{}) {
	t.Helper()
	select {
	case <-idle:
	case <-time.After(3 * time.Second):
		t.Fatal("player did not go idle")
	}
}

func TestCloseInterruptsLoadfile(t *testing.T) {
	c, peer := pipeController(t)
	idle := c.WaitIdle()
	done := make(chan error, 1)
	go func() { done <- c.Play(models.VideoItem{ID: "next", URL: "test"}, false, false) }()
	reader := bufio.NewReader(peer)
	if _, err := reader.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	go io.Copy(io.Discard, reader)
	var closes sync.WaitGroup
	for range 4 {
		closes.Go(c.Close)
	}
	closes.Wait()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("loadfile succeeded after Close")
		}
	case <-time.After(time.Second):
		t.Fatal("loadfile retried after Close")
	}
	expectIdle(t, idle)
	expectIdle(t, c.WaitIdle())
	if c.State().Active || c.conn != nil || c.cmd != nil || len(c.pendingReqs) != 0 {
		t.Fatal("live state after Close")
	}
}

func TestDisconnectReleasesWaitersAndReapsProcess(t *testing.T) {
	c, peer := pipeController(t)
	proc := exec.Command("sh", "-c", "exit 0")
	if err := proc.Start(); err != nil {
		t.Fatal(err)
	}
	c.mu.Lock()
	c.cmd = proc
	c.mu.Unlock()
	idle := c.WaitIdle()
	const n = 8
	done := make(chan error, n)
	for range n {
		go func() { done <- c.Seek(5) }()
	}
	reader := bufio.NewReader(peer)
	for range n {
		if _, err := reader.ReadString('\n'); err != nil {
			t.Fatal(err)
		}
	}
	// A partial reply at EOF must not complete any request successfully.
	fmt.Fprint(peer, `{"request_id":1`)
	peer.Close()
	expectIdle(t, idle)
	for range n {
		select {
		case err := <-done:
			if err == nil {
				t.Fatal("unexpected success")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("waiter stuck")
		}
	}
	if proc.ProcessState == nil || len(c.pendingReqs) != 0 {
		t.Fatal("child not reaped or leaked pending request")
	}
}

func TestTimeoutDropsRequestAndIgnoresLateReply(t *testing.T) {
	c, peer := pipeController(t)
	done := make(chan error, 1)
	go func() { done <- c.Seek(1) }()
	decoder := json.NewDecoder(peer)
	var request ipcMsg
	if err := decoder.Decode(&request); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err == nil {
		t.Fatal("expected timeout")
	}
	c.mu.Lock()
	n := len(c.pendingReqs)
	c.mu.Unlock()
	if n != 0 {
		t.Fatalf("%d pending requests after timeout", n)
	}
	go func() { done <- c.Seek(2) }()
	first := request.RequestID
	if err := decoder.Decode(&request); err != nil {
		t.Fatal(err)
	}
	fmt.Fprintf(peer, "{\"request_id\":%d,\"error\":\"stale\"}\n{\"request_id\":%d,\"error\":\"success\"}\n", first, request.RequestID)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestOldReaderCannotAffectNewSession(t *testing.T) {
	c, peer := pipeController(t)
	old, stale := net.Pipe()
	defer old.Close()
	defer stale.Close()
	done := make(chan struct{})
	go func() { c.ipcReadLoop(old); close(done) }()
	fmt.Fprintln(stale, `{"event":"end-file","reason":"eof"}`)
	stale.Close()
	expectIdle(t, done)
	if !c.State().Active {
		t.Fatal("stale end-file closed new session")
	}
	peer.Close()
	expectIdle(t, c.WaitIdle())
}
