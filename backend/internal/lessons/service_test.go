package lessons

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sbalak/alongside/backend/internal/topics"
)

type stubTopics struct {
	topic topics.Topic
}

func (s stubTopics) TopicByID(_ context.Context, id string) (topics.Topic, error) {
	if id != s.topic.ID {
		return topics.Topic{}, errors.New("not found")
	}
	return s.topic, nil
}

type countingGenerator struct {
	calls int
	fail  bool
	inner LessonGenerator
}

func (g *countingGenerator) ProviderName() string { return "counting" }

func (g *countingGenerator) ModelName() string { return "counting-model" }

func (g *countingGenerator) GenerateLesson(ctx context.Context, input GenerationInput) (Content, error) {
	g.calls++
	if g.fail {
		return Content{}, errors.New("provider down")
	}
	return g.inner.GenerateLesson(ctx, input)
}

func sampleTopic() topics.Topic {
	return topics.Topic{
		ID:            "11111111-1111-4111-8111-111111111111",
		Slug:          "why-do-leaves-fall",
		AgeWindow:     "4-5",
		LearningWorld: "the-world-around-us",
		Subject:       "Plants",
		Title:         "Why do leaves fall from trees?",
		Summary:       "Trees rest in winter and let go of leaves to save water.",
		WhyReal:       "Deciduous trees seal off leaf stems as days grow shorter.",
		WhatToNotice:  "Look at the stem of a fallen leaf together.",
		IsActive:      true,
	}
}

func TestCacheReuseAndSixMonthRefresh(t *testing.T) {
	store := NewMemoryStore()
	gen := &countingGenerator{inner: MockGenerator{}}
	svc := NewService(store, stubTopics{topic: sampleTopic()}, gen, "v1")

	baseTime := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return baseTime }

	// First open generates and caches.
	r1, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en")
	if err != nil {
		t.Fatalf("first open: %v", err)
	}
	if r1.FromCache || gen.calls != 1 {
		t.Fatalf("expected fresh generation (calls=%d, fromCache=%v)", gen.calls, r1.FromCache)
	}

	// Second open reuses cache without calling AI.
	svc.now = func() time.Time { return baseTime.AddDate(0, 3, 0) }
	r2, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en")
	if err != nil {
		t.Fatalf("second open: %v", err)
	}
	if !r2.FromCache || gen.calls != 1 {
		t.Fatalf("expected cache hit (calls=%d, fromCache=%v)", gen.calls, r2.FromCache)
	}

	// After 6 calendar months, refreshes automatically.
	svc.now = func() time.Time { return baseTime.AddDate(0, 6, 1) }
	r3, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en")
	if err != nil {
		t.Fatalf("stale refresh: %v", err)
	}
	if r3.FromCache || gen.calls != 2 {
		t.Fatalf("expected refresh (calls=%d, fromCache=%v)", gen.calls, r3.FromCache)
	}

	// When AI fails and stale cache exists, returns stale content with notice.
	svc.now = func() time.Time { return baseTime.AddDate(1, 1, 0) }
	gen.fail = true
	r4, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en")
	if err != nil {
		t.Fatalf("stale fallback should not error: %v", err)
	}
	if !r4.Stale || !r4.FromCache || r4.Notice == "" {
		t.Fatalf("expected stale fallback with notice, got %+v", r4)
	}
}
