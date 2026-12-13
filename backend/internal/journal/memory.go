package journal

import (
	"context"
	"sort"
	"strings"
	"sync"
)

// MemoryStore is an in-memory Store for unit tests.
type MemoryStore struct {
	mu       sync.Mutex
	entries  map[string]Entry
	explored map[string][]ExploredTopic
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		entries:  make(map[string]Entry),
		explored: make(map[string][]ExploredTopic),
	}
}

func (m *MemoryStore) AddExplored(childID string, item ExploredTopic) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := strings.ToLower(childID)
	m.explored[key] = append(m.explored[key], item)
}

func (m *MemoryStore) ListEntries(_ context.Context, childID string, limit, offset int) ([]Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Entry
	for _, e := range m.entries {
		if strings.EqualFold(e.ChildID, childID) {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SessionDate != out[j].SessionDate {
			return out[i].SessionDate > out[j].SessionDate
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return paginate(out, limit, offset), nil
}

func (m *MemoryStore) GetEntry(_ context.Context, childID, entryID string) (Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.entries[strings.ToLower(entryID)]
	if !ok || !strings.EqualFold(e.ChildID, childID) {
		return Entry{}, ErrNotFound
	}
	return e, nil
}

func (m *MemoryStore) CreateEntry(_ context.Context, entry Entry) (Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries[strings.ToLower(entry.ID)] = entry
	return entry, nil
}

func (m *MemoryStore) UpdateEntry(_ context.Context, entry Entry) (Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := strings.ToLower(entry.ID)
	existing, ok := m.entries[key]
	if !ok || !strings.EqualFold(existing.ChildID, entry.ChildID) {
		return Entry{}, ErrNotFound
	}
	m.entries[key] = entry
	return entry, nil
}

func (m *MemoryStore) DeleteEntry(_ context.Context, childID, entryID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := strings.ToLower(entryID)
	existing, ok := m.entries[key]
	if !ok || !strings.EqualFold(existing.ChildID, childID) {
		return ErrNotFound
	}
	delete(m.entries, key)
	return nil
}

func (m *MemoryStore) ListExploredTopics(_ context.Context, childID string, limit, offset int) ([]ExploredTopic, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := append([]ExploredTopic(nil), m.explored[strings.ToLower(childID)]...)
	sort.Slice(list, func(i, j int) bool {
		return list[i].ExploredAt.After(list[j].ExploredAt)
	})
	return paginate(list, limit, offset), nil
}

func paginate[T any](items []T, limit, offset int) []T {
	if offset >= len(items) {
		return nil
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end]
}
