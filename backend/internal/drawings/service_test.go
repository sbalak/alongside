package drawings

import (
	"context"
	"testing"
	"time"

	"github.com/sbalak/alongside/backend/internal/topics"
)

type planStub struct {
	inRoom  bool
	subject string
	calls   int
}

func (p *planStub) Plan(context.Context, topics.Topic, string) (Decision, error) {
	p.calls++
	return Decision{InRoom: p.inRoom, Subject: p.subject}, nil
}

type renderStub struct {
	calls int
	png   []byte
}

func (r *renderStub) Render(context.Context, string) ([]byte, error) {
	r.calls++
	return r.png, nil
}

type memBlobs struct {
	files map[string][]byte
	puts  int
}

func (m *memBlobs) Put(_ context.Context, name string, png []byte) error {
	m.puts++
	m.files[name] = append([]byte(nil), png...)
	return nil
}

func (m *memBlobs) Get(_ context.Context, name string) ([]byte, error) {
	return m.files[name], nil
}

func TestEnsureStoresOneDrawing(t *testing.T) {
	store := topics.NewMemoryStore()
	topic := topics.Topic{
		ID: "11111111-1111-4111-8111-111111111111", Slug: "the-moon", AgeWindow: "4-5",
		LearningWorld: "the-world-around-us", Subject: "Sky", Title: "Why does the Moon change shape?",
		Summary: "The Moon is far away.", IsActive: true, InkDrawingStatus: topics.InkPending,
	}
	if err := store.UpsertTopic(context.Background(), topic, time.Now()); err != nil {
		t.Fatal(err)
	}
	plan := &planStub{subject: "the Moon"}
	render := &renderStub{png: []byte("\x89PNG\r\n\x1a\nmoon")}
	blobs := &memBlobs{files: map[string][]byte{}}
	svc := NewService(store, plan, render, blobs)

	png, err := svc.Ensure(context.Background(), topic, "")
	if err != nil {
		t.Fatal(err)
	}
	if string(png) != string(render.png) || render.calls != 1 || blobs.puts != 1 {
		t.Fatalf("first ensure calls=%d puts=%d", render.calls, blobs.puts)
	}

	saved, err := store.TopicByID(context.Background(), topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	again, err := svc.Ensure(context.Background(), saved, "")
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(render.png) || render.calls != 1 || plan.calls != 1 {
		t.Fatalf("second ensure regenerated plan=%d render=%d", plan.calls, render.calls)
	}
}

func TestEnsureSkipsWhatIsInTheRoom(t *testing.T) {
	store := topics.NewMemoryStore()
	topic := topics.Topic{
		ID: "22222222-2222-4222-8222-222222222222", Slug: "a-puddle", AgeWindow: "3-4",
		LearningWorld: "the-world-around-us", Subject: "Water", Title: "What is a puddle?",
		Summary: "Rain leaves a puddle on the path.", IsActive: true, InkDrawingStatus: topics.InkPending,
	}
	if err := store.UpsertTopic(context.Background(), topic, time.Now()); err != nil {
		t.Fatal(err)
	}
	plan := &planStub{inRoom: true}
	render := &renderStub{png: []byte("nope")}
	blobs := &memBlobs{files: map[string][]byte{}}
	svc := NewService(store, plan, render, blobs)
	png, err := svc.Ensure(context.Background(), topic, "")
	if err != nil {
		t.Fatal(err)
	}
	if png != nil || render.calls != 0 || blobs.puts != 0 {
		t.Fatalf("skip still drew calls=%d puts=%d png=%v", render.calls, blobs.puts, png)
	}
	saved, err := store.TopicByID(context.Background(), topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.InkDrawingStatus != topics.InkSkipped {
		t.Fatalf("status = %s", saved.InkDrawingStatus)
	}
}

func TestEnsureDrawsWhenASubjectIsNamed(t *testing.T) {
	store := topics.NewMemoryStore()
	topic := topics.Topic{
		ID: "33333333-3333-4333-8333-333333333333", Slug: "the-heart", AgeWindow: "5-6",
		LearningWorld: "the-human-world", Subject: "Human body", Title: "Why does our heart beat?",
		Summary: "The heart pumps blood.", IsActive: true, InkDrawingStatus: topics.InkPending,
	}
	if err := store.UpsertTopic(context.Background(), topic, time.Now()); err != nil {
		t.Fatal(err)
	}
	plan := &planStub{inRoom: true, subject: "a heart"}
	render := &renderStub{png: []byte("\x89PNG\r\n\x1a\nheart")}
	blobs := &memBlobs{files: map[string][]byte{}}
	svc := NewService(store, plan, render, blobs)
	png, err := svc.Ensure(context.Background(), topic, "Listen to a heartbeat")
	if err != nil {
		t.Fatal(err)
	}
	if string(png) != string(render.png) || render.calls != 1 {
		t.Fatalf("named subject should still draw, calls=%d", render.calls)
	}
}
