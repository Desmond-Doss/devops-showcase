package store

import (
	"context"
	"sync"
	"time"
)

// Memory is an in-process Store for tests and database-free local runs.
type Memory struct {
	mu    sync.Mutex
	links map[string]*Link
	order []string
}

// NewMemory returns an empty Memory store.
func NewMemory() *Memory {
	return &Memory{links: map[string]*Link{}}
}

// Create implements Store.
func (m *Memory) Create(_ context.Context, code, url string) (Link, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, taken := m.links[code]; taken {
		return Link{}, ErrConflict
	}
	l := &Link{Code: code, URL: url, CreatedAt: time.Now().UTC()}
	m.links[code] = l
	m.order = append(m.order, code)
	return *l, nil
}

// Visit implements Store.
func (m *Memory) Visit(_ context.Context, code string) (Link, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	l, ok := m.links[code]
	if !ok {
		return Link{}, ErrNotFound
	}
	l.Hits++
	return *l, nil
}

// Recent implements Store.
func (m *Memory) Recent(_ context.Context, limit int) ([]Link, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Link{}
	for i := len(m.order) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, *m.links[m.order[i]])
	}
	return out, nil
}

// Ping implements Store.
func (m *Memory) Ping(context.Context) error { return nil }
