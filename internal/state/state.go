package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type State struct {
	LastBackupDate       string `json:"last_backup_date"`
	LastBackupStatus     string `json:"last_backup_status"`
	LastBackupTime       string `json:"last_backup_time"`
	LastNotificationDate string `json:"last_notification_date"`
}

func DefaultPath() string {
	return filepath.Join(os.Getenv("HOME"), ".local", "state", "archiver", "state.json")
}

func Load(path string) (*State, error) {
	if path == "" {
		path = DefaultPath()
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &State{}, nil
		}
		return nil, err
	}

	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("failed to parse state: %w", err)
	}

	return &s, nil
}

func (s *State) Save(path string) error {
	if path == "" {
		path = DefaultPath()
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create state directory: %w", err)
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write state: %w", err)
	}

	return nil
}

func (s *State) IsBackupCurrent() bool {
	today := time.Now().UTC().Format("2006-01-02")
	return s.LastBackupDate == today && s.LastBackupStatus == "success"
}

func (s *State) WasNotifiedToday() bool {
	today := time.Now().UTC().Format("2006-01-02")
	return s.LastNotificationDate == today
}

func (s *State) RecordBackupSuccess() {
	now := time.Now().UTC()
	s.LastBackupDate = now.Format("2006-01-02")
	s.LastBackupStatus = "success"
	s.LastBackupTime = now.Format(time.RFC3339)
}

func (s *State) RecordBackupFailure() {
	now := time.Now().UTC()
	s.LastBackupDate = now.Format("2006-01-02")
	s.LastBackupStatus = "failed"
	s.LastBackupTime = now.Format(time.RFC3339)
}

func (s *State) RecordNotification() {
	s.LastNotificationDate = time.Now().UTC().Format("2006-01-02")
}
