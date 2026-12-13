package family

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRhythmSlotsDefaultSaveAndIsolation(t *testing.T) {
	ctx := context.Background()
	svc := NewService(NewMemoryStore())
	svc.now = func() time.Time { return time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC) }

	_, owner, err := svc.BeginDevSession(ctx, "owner@example.com", "", "UTC")
	if err != nil {
		t.Fatal(err)
	}
	_, other, err := svc.BeginDevSession(ctx, "other@example.com", "", "UTC")
	if err != nil {
		t.Fatal(err)
	}
	child, err := svc.CreateChild(ctx, owner.ID, ChildInput{Name: "Ada", DateOfBirth: "2020-06-01"})
	if err != nil {
		t.Fatal(err)
	}

	defaults, err := svc.ListRhythmSlots(ctx, owner.ID, child.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(defaults) != 7 || defaults[6].SlotType != SlotChildInterest {
		t.Fatalf("unexpected defaults: %+v", defaults)
	}

	// Reorder and pin Child's Interest to Sunday (0) and World Around Us to Saturday (6).
	sun := 0
	sat := 6
	reordered := make([]RhythmSlot, 7)
	reordered[0] = RhythmSlot{Position: 1, SlotType: SlotChildInterest, PinnedWeekday: &sun}
	for i, world := range CanonicalWorlds {
		slot := RhythmSlot{Position: i + 2, SlotType: SlotLearningWorld, LearningWorld: world}
		if world == "the-world-around-us" {
			slot.PinnedWeekday = &sat
		}
		reordered[i+1] = slot
	}

	saved, err := svc.SaveRhythmSlots(ctx, owner.ID, child.ID, reordered)
	if err != nil {
		t.Fatal(err)
	}
	if saved[0].SlotType != SlotChildInterest || saved[0].PinnedWeekday == nil || *saved[0].PinnedWeekday != 0 {
		t.Fatalf("unexpected saved slot 1: %+v", saved[0])
	}

	// Duplicate weekday pin is rejected.
	reordered[1].PinnedWeekday = &sun
	if _, err := svc.SaveRhythmSlots(ctx, owner.ID, child.ID, reordered); err == nil {
		t.Fatal("expected duplicate weekday error")
	}

	// Another family cannot read or write this child's rhythm.
	if _, err := svc.ListRhythmSlots(ctx, other.ID, child.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other family read = %v, want ErrNotFound", err)
	}
}
