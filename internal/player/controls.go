package player

import (
	"encoding/json"
	"errors"

	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/provider"
)

var ErrNoPlayback = errors.New("no active playback")
var ErrLoading = errors.New("mpv is loading a file")

// SetQuality changes the session default. An already running video needs
// to go through the ytdl hook again to pick up the new format.
func (c *Controller) SetQuality(quality string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return ErrNoPlayback
	}
	if c.loading && !c.audioOnly {
		return ErrLoading
	}
	if c.conn == nil || c.audioOnly {
		c.cfg.Quality = quality
		return nil
	}
	video := c.current
	cfg := c.cfg
	cfg.Quality = quality
	if _, err := c.sendCommandLocked("set_property", "ytdl-format", provider.FormatSelector(cfg, false)); err != nil {
		return err
	}
	if video != nil && c.current == video && c.state.Active && !c.loading {
		// Observations can lag behind a completed seek. Sample mpv just
		// before replacing the file, with the last observation as fallback.
		if !video.IsLive {
			value, _ := c.sendCommandLocked("get_property", "time-pos")
			if c.current != video || !c.state.Active || c.loading {
				c.cfg.Quality = quality
				return nil
			}
			pos, ok := value.(float64)
			if !ok {
				pos = c.state.Position
			}
			c.pendingStartPos = pos
		}
		c.loading = true
		if _, err := c.sendCommandLocked("loadfile", video.URL, "replace"); err != nil {
			if c.current == video {
				c.loading = false
				c.pendingStartPos = 0
				_ = c.writeAsyncLocked("set_property", "ytdl-format", provider.FormatSelector(c.cfg, false))
			}
			return err
		}
	}
	c.cfg.Quality = quality
	return nil
}

type Track struct {
	ID       int    `json:"id"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	Lang     string `json:"lang"`
	Codec    string `json:"codec"`
	Selected bool   `json:"selected"`
}

// Track IDs are local to a file. Keep the playback instance with the
// snapshot so a queue transition cannot apply a stale selection.
type TrackList struct {
	Tracks []Track
	video  *models.VideoItem
}

func (c *Controller) Tracks() (TrackList, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.state.Active || c.current == nil {
		return TrackList{}, ErrNoPlayback
	}
	if c.loading {
		return TrackList{}, ErrLoading
	}
	list := TrackList{video: c.current}
	data, err := c.sendCommandLocked("get_property", "track-list")
	if err != nil {
		return TrackList{}, err
	}
	if list.video != c.current || !c.state.Active {
		return TrackList{}, ErrNoPlayback
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return TrackList{}, err
	}
	err = json.Unmarshal(raw, &list.Tracks)
	return list, err
}

func (c *Controller) SelectTrack(list TrackList, track Track) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.state.Active || c.current == nil || c.current != list.video {
		return ErrNoPlayback
	}
	if c.loading {
		return ErrLoading
	}
	var value any = track.ID
	property := "aid"
	switch track.Type {
	case "sub":
		property = "sid"
		if track.ID == 0 {
			value = "no"
		}
	case "audio":
	default:
		return errors.New("unsupported track type")
	}
	_, err := c.sendCommandLocked("set_property", property, value)
	return err
}
