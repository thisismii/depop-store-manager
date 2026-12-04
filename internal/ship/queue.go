// Package ship implements a local shipping-label queue backed by synthetic
// fixtures. No mailbox OAuth, no network send, no live PDFs.
package ship

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	StatusPending = "pending"
	StatusPacked  = "packed"
	StatusSkipped = "skipped"
)

// ErrNotFound means the label_id is not in the fixture set.
var ErrNotFound = errors.New("ship label not found")

// Label is one shipping-label queue row (fixture + local status overlay).
type Label struct {
	LabelID         string     `json:"label_id"`
	OrderRef        string     `json:"order_ref"`
	BuyerHandle     string     `json:"buyer_handle"`
	Title           string     `json:"title"`
	Carrier         string     `json:"carrier"`
	Service         string     `json:"service"`
	ReceivedAt      time.Time  `json:"received_at"`
	ShipBy          string     `json:"ship_by"`
	LabelPreview    string     `json:"label_preview"`
	Source          string     `json:"source"`
	Status          string     `json:"status"`
	StatusUpdatedAt *time.Time `json:"status_updated_at,omitempty"`
}

// QueueStore merges fixture labels with local packed/skipped state under data/.
type QueueStore struct {
	fixturePath string
	statePath   string
	mu          sync.Mutex
}

func NewQueueStore(fixturePath, statePath string) *QueueStore {
	return &QueueStore{fixturePath: fixturePath, statePath: statePath}
}

type fixtureFile struct {
	Labels []fixtureLabel `json:"labels"`
}

type fixtureLabel struct {
	LabelID      string `json:"label_id"`
	OrderRef     string `json:"order_ref"`
	BuyerHandle  string `json:"buyer_handle"`
	Title        string `json:"title"`
	Carrier      string `json:"carrier"`
	Service      string `json:"service"`
	ReceivedAt   string `json:"received_at"`
	ShipBy       string `json:"ship_by"`
	LabelPreview string `json:"label_preview"`
	Source       string `json:"source"`
}

type stateFile struct {
	Statuses map[string]statusEntry `json:"statuses"`
}

type statusEntry struct {
	Status    string `json:"status"`
	UpdatedAt string `json:"updated_at"`
}

// List returns fixture labels with local status overlays.
// filter: pending | packed | skipped | all (default all).
func (s *QueueStore) List(filter string) ([]Label, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	fixtures, err := s.loadFixturesLocked()
	if err != nil {
		return nil, err
	}
	state, err := s.loadStateLocked()
	if err != nil {
		return nil, err
	}

	filter = strings.ToLower(strings.TrimSpace(filter))
	if filter == "" {
		filter = "all"
	}
	if filter != "all" && !ValidStatus(filter) {
		return nil, fmt.Errorf("invalid filter %q (use pending, packed, skipped, or all)", filter)
	}

	out := make([]Label, 0, len(fixtures))
	for _, f := range fixtures {
		label, err := f.toLabel(state)
		if err != nil {
			return nil, err
		}
		if filter != "all" && label.Status != filter {
			continue
		}
		out = append(out, label)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Status != out[j].Status {
			return statusRank(out[i].Status) < statusRank(out[j].Status)
		}
		if out[i].ShipBy != out[j].ShipBy {
			return out[i].ShipBy < out[j].ShipBy
		}
		return out[i].ReceivedAt.Before(out[j].ReceivedAt)
	})
	return out, nil
}

// SetStatus updates local packed/skipped/pending for a fixture label_id.
func (s *QueueStore) SetStatus(labelID, status string) (Label, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	labelID = strings.TrimSpace(labelID)
	status = strings.ToLower(strings.TrimSpace(status))
	if labelID == "" {
		return Label{}, fmt.Errorf("label_id required")
	}
	if !ValidStatus(status) {
		return Label{}, fmt.Errorf("invalid status %q (use pending, packed, or skipped)", status)
	}

	fixtures, err := s.loadFixturesLocked()
	if err != nil {
		return Label{}, err
	}
	var found *fixtureLabel
	for i := range fixtures {
		if fixtures[i].LabelID == labelID {
			found = &fixtures[i]
			break
		}
	}
	if found == nil {
		return Label{}, ErrNotFound
	}

	state, err := s.loadStateLocked()
	if err != nil {
		return Label{}, err
	}
	now := time.Now().UTC()
	if status == StatusPending {
		delete(state.Statuses, labelID)
	} else {
		if state.Statuses == nil {
			state.Statuses = map[string]statusEntry{}
		}
		state.Statuses[labelID] = statusEntry{
			Status:    status,
			UpdatedAt: now.Format(time.RFC3339),
		}
	}
	if err := s.saveStateLocked(state); err != nil {
		return Label{}, err
	}
	return found.toLabel(state)
}

func ValidStatus(s string) bool {
	switch s {
	case StatusPending, StatusPacked, StatusSkipped:
		return true
	default:
		return false
	}
}

func statusRank(s string) int {
	switch s {
	case StatusPending:
		return 0
	case StatusPacked:
		return 1
	case StatusSkipped:
		return 2
	default:
		return 9
	}
}

func (s *QueueStore) loadFixturesLocked() ([]fixtureLabel, error) {
	raw, err := os.ReadFile(s.fixturePath)
	if err != nil {
		return nil, fmt.Errorf("read ship fixtures: %w", err)
	}
	var file fixtureFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("parse ship fixtures: %w", err)
	}
	if len(file.Labels) == 0 {
		return nil, fmt.Errorf("ship fixtures empty")
	}
	seen := map[string]struct{}{}
	for i, l := range file.Labels {
		id := strings.TrimSpace(l.LabelID)
		if id == "" {
			return nil, fmt.Errorf("ship fixtures: label %d missing label_id", i)
		}
		if _, ok := seen[id]; ok {
			return nil, fmt.Errorf("ship fixtures: duplicate label_id %q", id)
		}
		seen[id] = struct{}{}
		file.Labels[i].LabelID = id
		if strings.TrimSpace(l.Title) == "" {
			return nil, fmt.Errorf("ship fixtures: label %q missing title", id)
		}
	}
	return file.Labels, nil
}

func (s *QueueStore) loadStateLocked() (stateFile, error) {
	raw, err := os.ReadFile(s.statePath)
	if err != nil {
		if os.IsNotExist(err) {
			return stateFile{Statuses: map[string]statusEntry{}}, nil
		}
		return stateFile{}, fmt.Errorf("read ship state: %w", err)
	}
	var file stateFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return stateFile{}, fmt.Errorf("parse ship state: %w", err)
	}
	if file.Statuses == nil {
		file.Statuses = map[string]statusEntry{}
	}
	return file, nil
}

func (s *QueueStore) saveStateLocked(file stateFile) error {
	if err := os.MkdirAll(filepath.Dir(s.statePath), 0o755); err != nil {
		return fmt.Errorf("mkdir ship state: %w", err)
	}
	if file.Statuses == nil {
		file.Statuses = map[string]statusEntry{}
	}
	raw, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	tmp := s.statePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return fmt.Errorf("write ship state tmp: %w", err)
	}
	if err := os.Rename(tmp, s.statePath); err != nil {
		return fmt.Errorf("rename ship state: %w", err)
	}
	return nil
}

func (f fixtureLabel) toLabel(state stateFile) (Label, error) {
	received, err := time.Parse(time.RFC3339, strings.TrimSpace(f.ReceivedAt))
	if err != nil {
		return Label{}, fmt.Errorf("label %q received_at: %w", f.LabelID, err)
	}
	status := StatusPending
	var updatedAt *time.Time
	if entry, ok := state.Statuses[f.LabelID]; ok {
		st := strings.ToLower(strings.TrimSpace(entry.Status))
		if ValidStatus(st) && st != StatusPending {
			status = st
		}
		if ts := strings.TrimSpace(entry.UpdatedAt); ts != "" {
			if t, err := time.Parse(time.RFC3339, ts); err == nil {
				u := t.UTC()
				updatedAt = &u
			}
		}
	}
	source := strings.TrimSpace(f.Source)
	if source == "" {
		source = "fixture_inbox"
	}
	return Label{
		LabelID:         f.LabelID,
		OrderRef:        strings.TrimSpace(f.OrderRef),
		BuyerHandle:     strings.TrimSpace(f.BuyerHandle),
		Title:           strings.TrimSpace(f.Title),
		Carrier:         strings.TrimSpace(f.Carrier),
		Service:         strings.TrimSpace(f.Service),
		ReceivedAt:      received.UTC(),
		ShipBy:          strings.TrimSpace(f.ShipBy),
		LabelPreview:    strings.TrimSpace(f.LabelPreview),
		Source:          source,
		Status:          status,
		StatusUpdatedAt: updatedAt,
	}, nil
}
