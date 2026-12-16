package topics

import (
	"context"
	"strings"
	"time"

	"github.com/sbalak/alongside/backend/internal/family"
)

// NewMemoryStore returns an in-memory topic store for unit tests.
func NewMemoryStore() Store {
	return &memoryStore{
		byID:   map[string]Topic{},
		bySlug: map[string]string{},
		events: map[string][]Event{},
	}
}

type memoryStore struct {
	byID   map[string]Topic
	bySlug map[string]string
	events map[string][]Event
}

func (m *memoryStore) UpsertTopic(_ context.Context, topic Topic, _ time.Time) error {
	if id, ok := m.bySlug[topic.Slug]; ok {
		topic.ID = id
	} else if topic.ID == "" {
		topic.ID = newID()
	}
	if topic.Status == "" {
		topic.Status = StatusApproved
	}
	if prev, ok := m.byID[strings.ToLower(topic.ID)]; ok && topic.InkDrawingStatus == "" {
		topic.InkDrawingStatus = prev.InkDrawingStatus
		topic.InkDrawingBlob = prev.InkDrawingBlob
	}
	if topic.InkDrawingStatus == "" {
		topic.InkDrawingStatus = InkPending
	}
	m.bySlug[topic.Slug] = topic.ID
	m.byID[strings.ToLower(topic.ID)] = topic
	return nil
}

func (m *memoryStore) SaveInkDrawing(_ context.Context, topicID, status, blob string) error {
	topic, ok := m.byID[strings.ToLower(topicID)]
	if !ok {
		return family.ErrNotFound
	}
	topic.InkDrawingStatus = status
	topic.InkDrawingBlob = blob
	m.byID[strings.ToLower(topic.ID)] = topic
	return nil
}

func (m *memoryStore) ListActiveByWindow(_ context.Context, ageWindow string) ([]Topic, error) {
	var out []Topic
	for _, t := range m.byID {
		status := t.Status
		if status == "" {
			status = StatusApproved
		}
		if t.IsActive && status == StatusApproved && t.AgeWindow == ageWindow {
			out = append(out, t)
		}
	}
	return out, nil
}

func (m *memoryStore) TopicByID(_ context.Context, topicID string) (Topic, error) {
	t, ok := m.byID[strings.ToLower(topicID)]
	if !ok {
		return Topic{}, family.ErrNotFound
	}
	return t, nil
}

func (m *memoryStore) ListChildEvents(_ context.Context, childID string) ([]Event, error) {
	list := m.events[strings.ToLower(childID)]
	out := make([]Event, len(list))
	copy(out, list)
	return out, nil
}

func (m *memoryStore) InsertEvent(_ context.Context, event Event) error {
	key := strings.ToLower(event.ChildID)
	m.events[key] = append(m.events[key], event)
	return nil
}
