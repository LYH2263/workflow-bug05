package checkpoint

import (
	"fmt"
	"sync"
)

// Store persists checkpoint records.
type Store interface {
	Save(rec *Record) error
	Load(runID string) (*Record, error)
	Validate(rec *Record) error
}

// MemoryStore is an in-memory checkpoint store.
type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]*Record
}

// NewMemoryStore creates an empty store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{data: make(map[string]*Record)}
}

// Save stores a checkpoint record.
func (m *MemoryStore) Save(rec *Record) error {
	if rec == nil || rec.RunID == "" {
		return fmt.Errorf("checkpoint: invalid record")
	}
	cp := rec.Clone()
	m.mu.Lock()
	m.data[rec.RunID] = cp
	m.mu.Unlock()
	return nil
}

// Load retrieves a checkpoint by run id.
func (m *MemoryStore) Load(runID string) (*Record, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rec, ok := m.data[runID]
	if !ok {
		return nil, fmt.Errorf("checkpoint: not found")
	}
	return rec.Clone(), nil
}

// Validate checks record integrity before resume.
func (m *MemoryStore) Validate(rec *Record) error {
	if rec == nil || !rec.Valid {
		return fmt.Errorf("checkpoint: invalid record")
	}
	if rec.RunID == "" || rec.WorkflowID == "" {
		return fmt.Errorf("checkpoint: missing ids")
	}
	return nil
}
