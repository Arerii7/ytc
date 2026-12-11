package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os/exec"
	"strings"

	"github.com/Arerii7/ytc/internal/models"
)

// PlaylistURL strips the selected video and index so playback starts with
// the full playlist, even for a shared watch link.
func PlaylistURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	switch strings.ToLower(u.Hostname()) {
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com":
		path := strings.TrimSuffix(u.Path, "/")
		if path != "/playlist" && path != "/watch" && !strings.HasPrefix(path, "/shorts/") {
			return ""
		}
	case "youtu.be":
	default:
		return ""
	}
	id := u.Query().Get("list")
	if id == "" {
		return ""
	}
	return "https://www.youtube.com/playlist?list=" + url.QueryEscape(id)
}

func (p *Provider) metadata(ctx context.Context, raw string, out any, options ...string) error {
	args := append(p.baseYtdlpArgs(), "--no-warnings", "--skip-download", "--dump-single-json")
	args = append(args, options...)
	args = append(args, "--", raw)
	data, err := exec.CommandContext(ctx, "yt-dlp", args...).Output()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return fmt.Errorf("yt-dlp: %w", err)
	}
	return json.Unmarshal(data, out)
}

func (p *Provider) Details(ctx context.Context, video models.VideoItem) (models.VideoDetails, error) {
	var details models.VideoDetails
	err := p.metadata(ctx, video.URL, &details, "--no-playlist")
	return details, err
}

func (p *Provider) Playlist(ctx context.Context, raw string) (models.Playlist, error) {
	canonical := PlaylistURL(raw)
	if canonical == "" {
		return models.Playlist{}, fmt.Errorf("invalid YouTube playlist URL")
	}
	var data struct {
		Title   string           `json:"title"`
		Entries []ytdlpFlatEntry `json:"entries"`
	}
	if err := p.metadata(ctx, canonical, &data, "--yes-playlist", "--flat-playlist"); err != nil {
		return models.Playlist{}, err
	}
	list := models.Playlist{Title: data.Title}
	for _, e := range data.Entries {
		if e.ID == "" || e.Availability == "private" || e.Title == "[Private video]" || e.Title == "[Deleted video]" {
			continue
		}
		item := e.videoItem()
		if item.IsPlaylist {
			continue
		}
		// Never hand mpv a URL containing list= for an individual row.
		item.URL = "https://www.youtube.com/watch?v=" + url.QueryEscape(item.ID)
		list.Items = append(list.Items, item)
	}
	if len(list.Items) == 0 {
		return list, fmt.Errorf("no playable videos in playlist")
	}
	return list, nil
}
