package storage

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/Arerii7/ytc/internal/models"
)

const searchLimit = 100

func (s *Store) RecordSearch(query string) error {
	query = strings.TrimSpace(query)
	if query == "" || strings.Contains(query, "://") {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("INSERT OR REPLACE INTO search_history(query) VALUES (?)", query); err != nil {
		return err
	}
	if _, err = tx.Exec("DELETE FROM search_history WHERE id NOT IN (SELECT id FROM search_history ORDER BY id DESC LIMIT ?)", searchLimit); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) RecentSearches() ([]string, error) {
	rows, err := s.db.Query("SELECT query FROM search_history ORDER BY id DESC LIMIT ?", searchLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var queries []string
	for rows.Next() {
		var q string
		if err := rows.Scan(&q); err != nil {
			return nil, err
		}
		queries = append(queries, q)
	}
	return queries, rows.Err()
}

func (s *Store) ClearSearches() error {
	_, err := s.db.Exec("DELETE FROM search_history")
	return err
}

// One atomic snapshot preserves ordering, duplicates and all video metadata.
func (s *Store) SaveQueue(items []models.VideoItem) error {
	if len(items) == 0 {
		_, err := s.db.Exec("DELETE FROM play_queue")
		return err
	}
	data, err := json.Marshal(items)
	if err != nil {
		return err
	}
	_, err = s.db.Exec("INSERT OR REPLACE INTO play_queue(id,items) VALUES (1,?)", data)
	return err
}

func (s *Store) LoadQueue() ([]models.VideoItem, error) {
	var data []byte
	err := s.db.QueryRow("SELECT items FROM play_queue WHERE id=1").Scan(&data)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var items []models.VideoItem
	err = json.Unmarshal(data, &items)
	return items, err
}

// Batch bookmarking is additive. Already bookmarked videos stay bookmarked.
func (s *Store) AddBookmarks(items []models.VideoItem) (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT INTO bookmarks(video_id,title,channel,channel_id,duration,duration_sec,thumbnail,url,added_at)
 VALUES(?,?,?,?,?,?,?,?,?) ON CONFLICT(video_id) DO NOTHING`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	added := 0
	now := time.Now().Unix()
	for _, v := range items {
		if v.ID == "" || v.IsPlaylist {
			continue
		}
		res, err := stmt.Exec(v.ID, v.Title, v.Channel, v.ChannelID, v.Duration, v.DurationSec, v.Thumbnail, v.URL, now)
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
	if added > 0 {
		s.bookmarkVersion.Add(1)
	}
	return added, nil
}
