package lessons

import (
	"context"
	"strings"
	"sync"
)

// MemoryStore is an in-memory Store for unit tests.
type MemoryStore struct {
	mu      sync.Mutex
	records map[string]TopicLesson
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{records: make(map[string]TopicLesson)}
}

func cacheKey(topicID, ageBand, locale, promptVersion string) string {
	return strings.ToLower(topicID) + "|" + ageBand + "|" + locale + "|" + promptVersion
}

func (m *MemoryStore) GetByKey(_ context.Context, topicID, ageBand, locale, promptVersion string) (TopicLesson, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	l, ok := m.records[cacheKey(topicID, ageBand, locale, promptVersion)]
	return l, ok, nil
}

func (m *MemoryStore) Upsert(_ context.Context, lesson TopicLesson) (TopicLesson, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := cacheKey(lesson.TopicID, lesson.AgeBand, lesson.Locale, lesson.PromptVersion)
	if existing, ok := m.records[key]; ok {
		lesson.ID = existing.ID
	}
	m.records[key] = lesson
	return lesson, nil
}
