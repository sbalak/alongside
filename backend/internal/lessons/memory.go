package lessons

import (
	"context"
	"strings"
	"sync"
)

// MemoryStore is an in-memory Store for unit tests.
type MemoryStore struct {
	mu         sync.Mutex
	byID       map[string]TopicLesson
	contentOff map[string]int
	keyMu      sync.Map
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		byID:       map[string]TopicLesson{},
		contentOff: map[string]int{},
	}
}

func (m *MemoryStore) Latest(_ context.Context, topicID, ageBand, locale string) (TopicLesson, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var found TopicLesson
	ok := false
	for _, lesson := range m.byID {
		if !sameLessonScope(lesson, topicID, ageBand, locale) {
			continue
		}
		if !ok || lesson.GeneratedAt.After(found.GeneratedAt) {
			found = lesson
			ok = true
		}
	}
	return found, ok, nil
}

func (m *MemoryStore) GetByID(_ context.Context, lessonID string) (TopicLesson, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	lesson, ok := m.byID[strings.ToLower(strings.TrimSpace(lessonID))]
	return lesson, ok, nil
}

func (m *MemoryStore) Insert(_ context.Context, lesson TopicLesson) (TopicLesson, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	lesson.ID = strings.ToLower(strings.TrimSpace(lesson.ID))
	m.byID[lesson.ID] = lesson
	return lesson, nil
}

// WithLock serializes generations for one key. Different keys can run together.
func (m *MemoryStore) WithLock(ctx context.Context, key string, fn func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	value, _ := m.keyMu.LoadOrStore(key, &sync.Mutex{})
	mu := value.(*sync.Mutex)
	mu.Lock()
	defer mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	return fn(ctx)
}

func (m *MemoryStore) ContentOffCount(_ context.Context, lessonID string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.contentOff[strings.ToLower(strings.TrimSpace(lessonID))], nil
}

// SetContentOffCount is for tests that decide whether a revision should refresh early.
func (m *MemoryStore) SetContentOffCount(lessonID string, n int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.contentOff[strings.ToLower(strings.TrimSpace(lessonID))] = n
}

func sameLessonScope(lesson TopicLesson, topicID, ageBand, locale string) bool {
	return strings.EqualFold(lesson.TopicID, topicID) &&
		lesson.AgeBand == ageBand &&
		lesson.Locale == locale
}
