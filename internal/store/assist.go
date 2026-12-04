package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// AssistSession is the pending create-assist pack for the extension.
// Stored under data/ (gitignored). Never silent-submits to Depop.
type AssistSession struct {
	UpdatedAt string        `json:"updated_at"`
	ItemID    string        `json:"item_id"`
	Payload   CreatePayload `json:"payload"`
}

// AssistSessionPath returns the default path beside the catalog file.
func AssistSessionPath(catalogPath string) string {
	dir := filepath.Dir(catalogPath)
	return filepath.Join(dir, "assist-session.json")
}

func (s *CatalogStore) AssistPath() string {
	return AssistSessionPath(s.path)
}

// WriteAssistSession saves a pending create-assist pack for the extension.
func (s *CatalogStore) WriteAssistSession(payload CreatePayload, now time.Time) error {
	if strings.TrimSpace(payload.ItemID) == "" {
		return fmt.Errorf("item_id required")
	}
	if !payload.ConfirmRequired {
		payload.ConfirmRequired = true
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	session := AssistSession{
		UpdatedAt: now.UTC().Format(time.RFC3339),
		ItemID:    payload.ItemID,
		Payload:   payload,
	}
	raw, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return err
	}
	path := s.AssistPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// LoadAssistSession returns the pending assist pack, or nil if none.
func (s *CatalogStore) LoadAssistSession() (*AssistSession, error) {
	raw, err := os.ReadFile(s.AssistPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var session AssistSession
	if err := json.Unmarshal(raw, &session); err != nil {
		return nil, fmt.Errorf("parse assist session: %w", err)
	}
	if strings.TrimSpace(session.ItemID) == "" {
		return nil, nil
	}
	session.Payload.ConfirmRequired = true
	return &session, nil
}

// ClearAssistSession removes the pending assist pack.
func (s *CatalogStore) ClearAssistSession() error {
	err := os.Remove(s.AssistPath())
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
