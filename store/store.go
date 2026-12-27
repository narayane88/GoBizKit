package store

import (
	"context"
	"sync"
	"time"

	"github.com/narayane88/GoBizKit/config"
)

// Store defines the persistence contract for GoBizKit settings.
// Implement this interface to persist settings in any custom database or secret manager.
type Store interface {
	Load(ctx context.Context) (*config.Settings, error)
	Save(ctx context.Context, settings *config.Settings) error
}

// MemoryStore is a thread-safe in-memory Store ideal for tests, prototypes, and ephemeral runs.
type MemoryStore struct {
	mu       sync.RWMutex
	settings *config.Settings
}

// NewMemoryStore creates an in-memory store initialized with defaults (or initial if non-nil).
func NewMemoryStore(initial *config.Settings) *MemoryStore {
	s := config.DefaultSettings()
	if initial != nil {
		s = initial.Clone()
	}
	s.Normalize()
	return &MemoryStore{settings: s}
}

// Load returns a copy of the stored settings.
func (m *MemoryStore) Load(_ context.Context) (*config.Settings, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings.Clone(), nil
}

// Save stores a normalized copy of settings.
func (m *MemoryStore) Save(_ context.Context, s *config.Settings) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := s.Clone()
	cp.Normalize()
	cp.UpdatedAt = time.Now().UTC()
	m.settings = cp
	return nil
}
