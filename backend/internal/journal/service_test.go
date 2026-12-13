package journal

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sbalak/alongside/backend/internal/family"
)

type stubOwners struct {
	allowed map[string]bool
}

func (s stubOwners) GetChild(_ context.Context, userID, childID string) (family.Child, error) {
	if !s.allowed[userID+":"+childID] {
		return family.Child{}, family.ErrNotFound
	}
	return family.Child{ID: childID}, nil
}

func TestJournalCRUDAndChildIsolation(t *testing.T) {
	store := NewMemoryStore()
	owners := stubOwners{allowed: map[string]bool{
		"parentA:child1": true,
		"parentA:child2": true,
	}}
	svc := NewService(store, owners)
	store.AddExplored("child1", ExploredTopic{
		TopicID:    "topic-1",
		Title:      "Why do leaves fall?",
		LocalDate:  "2026-11-27",
		ExploredAt: time.Now().UTC(),
	})

	created, err := svc.CreateEntry(context.Background(), "parentA", "child1", CreateInput{
		TopicID:           "topic-1",
		SessionDate:       "2026-11-27",
		Title:             "Walk in the park",
		InterestingMoment: "He collected five yellow leaves.",
	})
	if err != nil {
		t.Fatalf("create entry: %v", err)
	}

	// Child 1 journey has both the entry and explored topic.
	j1, err := svc.Journey(context.Background(), "parentA", "child1", 25, 0)
	if err != nil {
		t.Fatalf("journey child1: %v", err)
	}
	if len(j1.Entries) != 1 || len(j1.ExploredTopics) != 1 {
		t.Fatalf("expected 1 entry and 1 explored topic, got %d and %d", len(j1.Entries), len(j1.ExploredTopics))
	}

	// Child 2 journey is completely isolated.
	j2, err := svc.Journey(context.Background(), "parentA", "child2", 25, 0)
	if err != nil {
		t.Fatalf("journey child2: %v", err)
	}
	if len(j2.Entries) != 0 || len(j2.ExploredTopics) != 0 {
		t.Fatalf("child2 should be empty, got %d entries and %d explored", len(j2.Entries), len(j2.ExploredTopics))
	}

	// Parent B cannot access Parent A's child.
	if _, err := svc.Journey(context.Background(), "parentB", "child1", 25, 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for parentB, got %v", err)
	}

	// Update and delete work for Parent A.
	newReflection := "A quiet afternoon."
	updated, err := svc.UpdateEntry(context.Background(), "parentA", "child1", created.ID, UpdateInput{
		ParentReflection: &newReflection,
	})
	if err != nil || updated.ParentReflection != newReflection {
		t.Fatalf("update failed: %v %+v", err, updated)
	}
	if err := svc.DeleteEntry(context.Background(), "parentA", "child1", created.ID); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
}
