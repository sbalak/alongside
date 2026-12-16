package lessons

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/sbalak/alongside/backend/internal/drawings"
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

func TestCacheReuseAndYearlyRefresh(t *testing.T) {
	store := NewMemoryStore()
	gen := &countingGenerator{inner: MockGenerator{}}
	svc := NewService(store, stubTopics{topic: sampleTopic()}, gen, "v1")

	baseTime := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return baseTime }

	r1, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en", OpenOptions{})
	if err != nil {
		t.Fatalf("first open: %v", err)
	}
	if r1.FromCache || gen.calls != 1 {
		t.Fatalf("expected fresh generation (calls=%d, fromCache=%v)", gen.calls, r1.FromCache)
	}

	svc.now = func() time.Time { return baseTime.AddDate(0, 6, 1) }
	r2, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en", OpenOptions{})
	if err != nil {
		t.Fatalf("within the year: %v", err)
	}
	if !r2.FromCache || gen.calls != 1 || r2.Lesson.ID != r1.Lesson.ID {
		t.Fatalf("expected the same revision inside a year (calls=%d, fromCache=%v)", gen.calls, r2.FromCache)
	}

	svc.now = func() time.Time { return baseTime.AddDate(0, 12, 1) }
	r3, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en", OpenOptions{})
	if err != nil {
		t.Fatalf("stale refresh: %v", err)
	}
	if r3.FromCache || gen.calls != 2 || r3.Lesson.ID == r1.Lesson.ID {
		t.Fatalf("expected a new revision (calls=%d, fromCache=%v)", gen.calls, r3.FromCache)
	}
	kept, ok, err := store.GetByID(context.Background(), r1.Lesson.ID)
	if err != nil || !ok || kept.ID != r1.Lesson.ID {
		t.Fatalf("old revision should stay, got ok=%v err=%v", ok, err)
	}

	svc.now = func() time.Time { return baseTime.AddDate(2, 1, 0) }
	gen.fail = true
	r4, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en", OpenOptions{})
	if err != nil {
		t.Fatalf("stale fallback should not error: %v", err)
	}
	if !r4.Stale || !r4.FromCache || r4.Notice == "" || r4.Lesson.ID != r3.Lesson.ID {
		t.Fatalf("expected the previous revision with a notice, got %+v", r4)
	}
}

func TestPinnedLessonStaysAfterANewerRevision(t *testing.T) {
	store := NewMemoryStore()
	gen := &countingGenerator{inner: MockGenerator{}}
	svc := NewService(store, stubTopics{topic: sampleTopic()}, gen, "v1")
	baseTime := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return baseTime }

	first, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en", OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	svc.now = func() time.Time { return baseTime.AddDate(1, 0, 2) }
	latest, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en", OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	pinned, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en", OpenOptions{PinnedLessonID: first.Lesson.ID})
	if err != nil {
		t.Fatal(err)
	}
	if pinned.Lesson.ID != first.Lesson.ID || !pinned.NewerAvailable || gen.calls != 2 {
		t.Fatalf("pinned open should keep the explored revision, got id=%s newer=%v calls=%d", pinned.Lesson.ID, pinned.NewerAvailable, gen.calls)
	}
	current, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en", OpenOptions{PinnedLessonID: first.Lesson.ID, PreferCurrent: true})
	if err != nil {
		t.Fatal(err)
	}
	if current.Lesson.ID != latest.Lesson.ID || current.NewerAvailable {
		t.Fatalf("prefer current should open the latest revision, got %+v", current.Lesson.ID)
	}
}

func TestOverlappingOpensShareOneRevision(t *testing.T) {
	store := NewMemoryStore()
	release := make(chan struct{})
	entered := make(chan struct{})
	gen := &gateGenerator{inner: MockGenerator{}, entered: entered, release: release}
	svc := NewService(store, stubTopics{topic: sampleTopic()}, gen, "v1")

	var first, second Result
	var firstErr, secondErr error
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		first, firstErr = svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en", OpenOptions{})
	}()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("generation did not start")
	}
	go func() {
		defer wg.Done()
		second, secondErr = svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en", OpenOptions{})
	}()
	time.Sleep(30 * time.Millisecond)
	gen.mu.Lock()
	callsWhileFirstRuns := gen.calls
	gen.mu.Unlock()
	close(release)
	wg.Wait()

	if firstErr != nil || secondErr != nil {
		t.Fatalf("opens: %v %v", firstErr, secondErr)
	}
	if callsWhileFirstRuns != 1 {
		t.Fatalf("second open called the model while the first was still writing, calls=%d", callsWhileFirstRuns)
	}
	if gen.calls != 1 || first.Lesson.ID == "" || first.Lesson.ID != second.Lesson.ID || !second.FromCache {
		t.Fatalf("expected one shared revision, calls=%d first=%s second=%s cache=%v", gen.calls, first.Lesson.ID, second.Lesson.ID, second.FromCache)
	}
}

type gateGenerator struct {
	mu      sync.Mutex
	calls   int
	entered chan struct{}
	release chan struct{}
	once    sync.Once
	inner   LessonGenerator
}

func (g *gateGenerator) ProviderName() string { return "gate" }

func (g *gateGenerator) ModelName() string { return "gate-model" }

func (g *gateGenerator) GenerateLesson(ctx context.Context, input GenerationInput) (Content, error) {
	g.mu.Lock()
	g.calls++
	n := g.calls
	g.mu.Unlock()
	if n == 1 {
		g.once.Do(func() { close(g.entered) })
		select {
		case <-g.release:
		case <-ctx.Done():
			return Content{}, ctx.Err()
		}
	}
	return g.inner.GenerateLesson(ctx, input)
}

func TestContentOffWritesANewRevisionInsideTheYear(t *testing.T) {
	store := NewMemoryStore()
	gen := &countingGenerator{inner: MockGenerator{}}
	svc := NewService(store, stubTopics{topic: sampleTopic()}, gen, "v1")
	baseTime := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return baseTime }

	first, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en", OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	store.SetContentOffCount(first.Lesson.ID, 5)
	svc.now = func() time.Time { return baseTime.AddDate(0, 3, 0) }
	next, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en", OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if next.Lesson.ID == first.Lesson.ID || gen.calls != 2 {
		t.Fatalf("expected a new revision after five notes, got id=%s calls=%d", next.Lesson.ID, gen.calls)
	}
	again, err := svc.GetOrGenerate(context.Background(), sampleTopic().ID, "en", OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if again.Lesson.ID != next.Lesson.ID || !again.FromCache || gen.calls != 2 {
		t.Fatalf("the new revision should stay until it is due, got id=%s calls=%d", again.Lesson.ID, gen.calls)
	}
}

type failPlan struct{}

func (failPlan) Plan(context.Context, topics.Topic, string) (drawings.Decision, error) {
	return drawings.Decision{}, errors.New("drawing model down")
}

type noopRender struct{}

func (noopRender) Render(context.Context, string) ([]byte, error) {
	return nil, errors.New("should not render")
}

type noopBlobs struct{}

func (noopBlobs) Put(context.Context, string, []byte) error { return errors.New("should not store") }

func (noopBlobs) Get(context.Context, string) ([]byte, error) {
	return nil, errors.New("should not read")
}

func TestLessonStillOpensWhenDrawingFails(t *testing.T) {
	catalogue := topics.NewMemoryStore()
	topic := sampleTopic()
	if err := catalogue.UpsertTopic(context.Background(), topic, time.Now()); err != nil {
		t.Fatal(err)
	}
	svc := NewService(NewMemoryStore(), catalogue, MockGenerator{}, "v1")
	svc.SetDrawings(drawings.NewService(catalogue, failPlan{}, noopRender{}, noopBlobs{}))

	res, err := svc.GetOrGenerate(context.Background(), topic.ID, "en", OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Lesson.Content.Title == "" || len(res.DrawingPNG) != 0 {
		t.Fatalf("lesson should open without a drawing, title=%q png=%d", res.Lesson.Content.Title, len(res.DrawingPNG))
	}
}
