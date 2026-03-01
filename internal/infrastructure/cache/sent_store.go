package cache

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const retentionDays = 7

type sentEntry struct {
	ID     string `json:"id"`
	SentAt string `json:"sent_at"`
}

type storeData struct {
	Articles []sentEntry `json:"articles"`
}

// FileSentStore は JSON ファイルで送信済み記事IDを管理する。
type FileSentStore struct {
	path string
}

func NewFileSentStore(path string) *FileSentStore {
	return &FileSentStore{path: path}
}

func (s *FileSentStore) LoadSentIDs() (map[string]bool, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return make(map[string]bool), nil
		}
		return nil, fmt.Errorf("failed to read sent store: %w", err)
	}

	var store storeData
	if err := json.Unmarshal(data, &store); err != nil {
		return make(map[string]bool), nil
	}

	cutoff := time.Now().AddDate(0, 0, -retentionDays).Format("2006-01-02")
	ids := make(map[string]bool, len(store.Articles))
	for _, entry := range store.Articles {
		if entry.SentAt >= cutoff {
			ids[entry.ID] = true
		}
	}
	return ids, nil
}

func (s *FileSentStore) SaveSentIDs(ids []string) error {
	today := time.Now().Format("2006-01-02")
	cutoff := time.Now().AddDate(0, 0, -retentionDays).Format("2006-01-02")

	// 既存データを読み込み、有効期限内のエントリだけ保持
	existing, _ := s.loadRaw()
	entries := make([]sentEntry, 0, len(existing)+len(ids))
	seen := make(map[string]bool, len(existing)+len(ids))

	for _, e := range existing {
		if e.SentAt >= cutoff && !seen[e.ID] {
			entries = append(entries, e)
			seen[e.ID] = true
		}
	}
	for _, id := range ids {
		if !seen[id] {
			entries = append(entries, sentEntry{ID: id, SentAt: today})
			seen[id] = true
		}
	}

	store := storeData{Articles: entries}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal sent store: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("failed to create cache directory: %w", err)
	}

	if err := os.WriteFile(s.path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write sent store: %w", err)
	}
	return nil
}

func (s *FileSentStore) loadRaw() ([]sentEntry, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil, err
	}
	var store storeData
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, err
	}
	return store.Articles, nil
}
