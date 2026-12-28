package storage

import (
	"database/sql"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	_ "modernc.org/sqlite"

	"github.com/Arerii7/ytc/internal/models"
)

type Store struct {
	db                              *sql.DB
	historyVersion, bookmarkVersion atomic.Uint64
}

// LibraryVersion tracks successful local writes separately. SQLite data_version
// reports commits from other connections, so compare it on this store's single
// connection only (see SetMaxOpenConns in Open).
type LibraryVersion struct {
	History, Bookmarks uint64
	External           int64
}

func (s *Store) LibraryVersion() (LibraryVersion, error) {
	var v LibraryVersion
	err := s.db.QueryRow("PRAGMA data_version").Scan(&v.External)
	v.History = s.historyVersion.Load()
	v.Bookmarks = s.bookmarkVersion.Load()
	return v, err
}

func Open(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate() error {
	const schema = `
	PRAGMA busy_timeout=5000;
	PRAGMA journal_mode=WAL;
	CREATE TABLE IF NOT EXISTS search_history (
        id INTEGER PRIMARY KEY,
        query TEXT NOT NULL UNIQUE
    );
    CREATE TABLE IF NOT EXISTS play_queue (
        id INTEGER PRIMARY KEY CHECK(id=1),
        items BLOB NOT NULL
    );
    CREATE TABLE IF NOT EXISTS history (
		video_id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		channel TEXT NOT NULL DEFAULT '',
		channel_id TEXT NOT NULL DEFAULT '',
		duration TEXT NOT NULL DEFAULT '',
		duration_sec INTEGER NOT NULL DEFAULT 0,
		thumbnail TEXT NOT NULL DEFAULT '',
		url TEXT NOT NULL,
		position_sec REAL NOT NULL DEFAULT 0,
		watched_at INTEGER NOT NULL
	);
	CREATE TABLE IF NOT EXISTS subscriptions (
		channel_id TEXT PRIMARY KEY,
		channel_name TEXT NOT NULL,
		added_at INTEGER NOT NULL
	);
	CREATE TABLE IF NOT EXISTS bookmarks (
		video_id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		channel TEXT NOT NULL DEFAULT '',
		channel_id TEXT NOT NULL DEFAULT '',
		duration TEXT NOT NULL DEFAULT '',
		duration_sec INTEGER NOT NULL DEFAULT 0,
		thumbnail TEXT NOT NULL DEFAULT '',
		url TEXT NOT NULL,
		added_at INTEGER NOT NULL
	);
	`
	_, err := s.db.Exec(schema)
	return err
}

func (s *Store) RecordWatch(v models.VideoItem, positionSec float64) error {
	if v.ID == "" {
		return nil
	}
	const q = `
	INSERT INTO history (video_id, title, channel, channel_id, duration, duration_sec, thumbnail, url, position_sec, watched_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(video_id) DO UPDATE SET
		title=excluded.title,
		channel=CASE WHEN excluded.channel != '' THEN excluded.channel ELSE history.channel END,
		channel_id=CASE WHEN excluded.channel_id != '' THEN excluded.channel_id ELSE history.channel_id END,
		duration=CASE WHEN excluded.duration != '' THEN excluded.duration ELSE history.duration END,
		duration_sec=CASE WHEN excluded.duration_sec > 0 THEN excluded.duration_sec ELSE history.duration_sec END,
		thumbnail=CASE WHEN excluded.thumbnail != '' THEN excluded.thumbnail ELSE history.thumbnail END,
		url=excluded.url,
		position_sec=excluded.position_sec,
		watched_at=excluded.watched_at;
	`
	_, err := s.db.Exec(q, v.ID, v.Title, v.Channel, v.ChannelID, v.Duration, v.DurationSec, v.Thumbnail, v.URL, positionSec, time.Now().Unix())
	if err == nil {
		s.historyVersion.Add(1)
	}
	return err
}

func (s *Store) UpdatePosition(videoID string, positionSec float64) error {
	if videoID == "" {
		return nil
	}
	_, err := s.db.Exec(`UPDATE history SET position_sec = ?, watched_at = ? WHERE video_id = ?`, positionSec, time.Now().Unix(), videoID)
	if err == nil {
		s.historyVersion.Add(1)
	}
	return err
}

func (s *Store) GetPosition(videoID string) (float64, error) {
	var pos float64
	err := s.db.QueryRow(`SELECT position_sec FROM history WHERE video_id = ?`, videoID).Scan(&pos)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return pos, err
}

func (s *Store) ListHistory(limit int) ([]models.HistoryEntry, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(`
		SELECT video_id, title, channel, channel_id, duration, duration_sec, thumbnail, url, position_sec, watched_at
		FROM history
		ORDER BY watched_at DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.HistoryEntry
	for rows.Next() {
		var e models.HistoryEntry
		var ts int64
		if err := rows.Scan(
			&e.Video.ID, &e.Video.Title, &e.Video.Channel, &e.Video.ChannelID,
			&e.Video.Duration, &e.Video.DurationSec, &e.Video.Thumbnail, &e.Video.URL,
			&e.PositionSec, &ts,
		); err != nil {
			return nil, err
		}
		e.WatchedAt = time.Unix(ts, 0)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) LastWatched() (*models.HistoryEntry, error) {
	list, err := s.ListHistory(1)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return &list[0], nil
}

func (s *Store) AddSubscription(channelID, channelName string) error {
	if channelID == "" {
		return nil
	}
	if channelName == "" {
		channelName = channelID
	}
	_, err := s.db.Exec(`
		INSERT INTO subscriptions (channel_id, channel_name, added_at)
		VALUES (?, ?, ?)
		ON CONFLICT(channel_id) DO UPDATE SET channel_name=excluded.channel_name`,
		channelID, channelName, time.Now().Unix())
	return err
}

func (s *Store) RemoveSubscription(channelID string) error {
	_, err := s.db.Exec(`DELETE FROM subscriptions WHERE channel_id = ?`, channelID)
	return err
}

func (s *Store) IsSubscribed(channelID string) bool {
	if channelID == "" {
		return false
	}
	var count int
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM subscriptions WHERE channel_id = ?`, channelID).Scan(&count)
	return count > 0
}

func (s *Store) ToggleSubscription(channelID, channelName string) (bool, error) {
	if channelID == "" {
		return false, nil
	}
	if channelName == "" {
		channelName = channelID
	}
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var count int
	if err := tx.QueryRow(`SELECT COUNT(1) FROM subscriptions WHERE channel_id = ?`, channelID).Scan(&count); err != nil {
		return false, err
	}
	if count > 0 {
		if _, err := tx.Exec(`DELETE FROM subscriptions WHERE channel_id = ?`, channelID); err != nil {
			return false, err
		}
		return false, tx.Commit()
	}
	if _, err := tx.Exec(`
		INSERT INTO subscriptions (channel_id, channel_name, added_at)
		VALUES (?, ?, ?)`,
		channelID, channelName, time.Now().Unix()); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

func (s *Store) ListSubscriptions() ([]models.Subscription, error) {
	rows, err := s.db.Query(`SELECT channel_id, channel_name, added_at FROM subscriptions ORDER BY channel_name COLLATE NOCASE ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Subscription
	for rows.Next() {
		var sub models.Subscription
		var ts int64
		if err := rows.Scan(&sub.ChannelID, &sub.ChannelName, &ts); err != nil {
			return nil, err
		}
		sub.AddedAt = time.Unix(ts, 0)
		out = append(out, sub)
	}
	return out, rows.Err()
}

func (s *Store) ToggleBookmark(v models.VideoItem) (bool, error) {
	if v.ID == "" {
		return false, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var count int
	if err := tx.QueryRow(`SELECT COUNT(1) FROM bookmarks WHERE video_id = ?`, v.ID).Scan(&count); err != nil {
		return false, err
	}
	added := count == 0
	if !added {
		if _, err := tx.Exec(`DELETE FROM bookmarks WHERE video_id = ?`, v.ID); err != nil {
			return false, err
		}
	} else {
		if _, err := tx.Exec(`
			INSERT INTO bookmarks (video_id, title, channel, channel_id, duration, duration_sec, thumbnail, url, added_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			v.ID, v.Title, v.Channel, v.ChannelID, v.Duration, v.DurationSec, v.Thumbnail, v.URL, time.Now().Unix()); err != nil {
			return false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	s.bookmarkVersion.Add(1)
	return added, nil
}

func (s *Store) ListBookmarks() ([]models.VideoItem, error) {
	rows, err := s.db.Query(`
		SELECT video_id, title, channel, channel_id, duration, duration_sec, thumbnail, url
		FROM bookmarks
		ORDER BY added_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.VideoItem
	for rows.Next() {
		var v models.VideoItem
		if err := rows.Scan(&v.ID, &v.Title, &v.Channel, &v.ChannelID, &v.Duration, &v.DurationSec, &v.Thumbnail, &v.URL); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// ImportSubscriptions keeps existing names and subscription dates.
func (s *Store) ImportSubscriptions(subs []models.Subscription) (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT INTO subscriptions (channel_id, channel_name, added_at)
        VALUES (?, ?, ?) ON CONFLICT(channel_id) DO NOTHING`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	now := time.Now().Unix()
	added := 0
	for _, sub := range subs {
		res, err := stmt.Exec(sub.ChannelID, sub.ChannelName, now)
		if err != nil {
			return 0, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return 0, err
		}
		added += int(n)
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return added, nil
}
