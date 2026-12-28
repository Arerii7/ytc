package player

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/Arerii7/ytc/internal/models"
)

// Direct URL and resume-only invocations never consume the interactive queue.
func (c *Controller) RestoreQueue() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	items, err := c.store.LoadQueue()
	if err != nil {
		return err
	}
	c.queue = items
	c.audioOnly = c.cfg.AudioOnly
	c.persistQueue = true
	return nil
}

func (c *Controller) queueChangedLocked() {
	c.state.QueueLen = len(c.queue)
	if c.persistQueue {
		if err := c.store.SaveQueue(c.queue); err != nil {
			c.state.LastError = fmt.Sprintf("Queue: %v", err)
		}
	}
}

var ErrQueueChanged = errors.New("queue changed")

func (c *Controller) PlayQueued(index int, displayed []models.VideoItem, audioOnly bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if index < 0 || index >= len(c.queue) || !slices.Equal(displayed, c.queue) {
		return ErrQueueChanged
	}
	return c.playQueuedLocked(index, audioOnly)
}

func (c *Controller) MoveInQueueIfUnchanged(index, delta int, displayed []models.VideoItem) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !slices.Equal(c.queue, displayed) {
		return index, ErrQueueChanged
	}
	target := index + delta
	if delta == 0 || index < 0 || index >= len(c.queue) || target < 0 || target >= len(c.queue) {
		return index, nil
	}
	c.queue[index], c.queue[target] = c.queue[target], c.queue[index]
	c.queueChangedLocked()
	return target, nil
}

// playLocked may release the mutex while waiting for mpv. Only consume
// the requested item if it still occupies the same queue position.
func (c *Controller) playQueuedLocked(index int, audioOnly bool) error {
	item := c.queue[index]
	if err := c.playLocked(item, audioOnly, true, 0); err != nil {
		return err
	}
	if index >= len(c.queue) || c.queue[index] != item {
		return ErrQueueChanged
	}
	c.removeFromQueueLocked(index)
	return nil
}

// AdjustSpeed takes quarter-speed steps. Zero restores normal speed.
func (c *Controller) AdjustSpeed(steps int) (float64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	speed := c.speed
	if steps == 0 {
		speed = 1
	} else {
		speed = math.Max(.25, math.Min(3, speed+float64(steps)*.25))
	}
	if c.conn != nil {
		if _, err := c.sendCommandLocked("set_property", "speed", speed); err != nil {
			return c.speed, err
		}
	} else if c.loading {
		return c.speed, ErrLoading
	}
	c.speed = speed
	return speed, nil
}

func (c *Controller) CurrentLink() (string, int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.state.Active || c.current == nil {
		return "", 0, ErrNoPlayback
	}
	if c.loading {
		return "", 0, ErrLoading
	}
	return c.current.URL, int(c.state.Position), nil
}
