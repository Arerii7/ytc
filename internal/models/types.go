package models

import "time"

type SearchPage struct {
	Items        []VideoItem `json:"items"`
	Continuation string      `json:"continuation"`
}

type Chapter struct {
	Title string  `json:"title"`
	Start float64 `json:"start_time"`
}

type VideoDetails struct {
	Description string    `json:"description"`
	Chapters    []Chapter `json:"chapters"`
}

type Playlist struct {
	Title string
	Items []VideoItem
}

type VideoItem struct {
	IsPlaylist  bool   `json:"is_playlist,omitempty"`
	ID          string `json:"id"`
	Title       string `json:"title"`
	Channel     string `json:"channel"`
	ChannelID   string `json:"channel_id"`
	Duration    string `json:"duration"`
	DurationSec int64  `json:"duration_sec"`
	Views       string `json:"views"`
	Published   string `json:"published"`
	Thumbnail   string `json:"thumbnail"`
	URL         string `json:"url"`
	IsLive      bool   `json:"is_live"`
	IsShort     bool   `json:"is_short"`
}

type SponsorSegment struct {
	Start    float64 `json:"start"`
	End      float64 `json:"end"`
	Category string  `json:"category"`
}

type Subscription struct {
	ChannelID   string
	ChannelName string
	AddedAt     time.Time
}

type HistoryEntry struct {
	Video       VideoItem
	PositionSec float64
	WatchedAt   time.Time
}

type DownloadStatus string

const (
	DownloadPending DownloadStatus = "pending"
	DownloadRunning DownloadStatus = "downloading"
	DownloadDone    DownloadStatus = "done"
	DownloadFailed  DownloadStatus = "failed"
)

type DownloadTask struct {
	ID        string
	Video     VideoItem
	AudioOnly bool
	Status    DownloadStatus
	Progress  float64
	FilePath  string
	Err       string
}

type PlayerState struct {
	PlaybackID uint64 // Distinguishes successive plays of the same video.
	Active     bool
	Paused     bool
	Position   float64
	Duration   float64
	Title      string
	VideoID    string
	AudioOnly  bool
	Volume     float64
	Speed      float64
	QueueLen   int
	LastError  string
}

type PreviewResult struct {
	Transmit string `json:"transmit"`
	Display  string `json:"display"`
}
