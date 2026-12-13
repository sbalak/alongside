package family

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestOtherFamilyCannotReadChild(t *testing.T) {
	store := newMemory()
	service := NewService(store)
	service.now = func() time.Time { return time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC) }

	_, owner, err := service.BeginDevSession(context.Background(), "owner@example.com", "", "Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	_, other, err := service.BeginDevSession(context.Background(), "other@example.com", "", "Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	child, err := service.CreateChild(context.Background(), owner.ID, ChildInput{
		Name:        "Ada",
		DateOfBirth: "2020-06-01",
	})
	if err != nil {
		t.Fatal(err)
	}
	if child.AgeWindow != "6-7" {
		t.Fatalf("age window = %q", child.AgeWindow)
	}
	if _, err := service.GetChild(context.Background(), other.ID, child.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other family get = %v, want not found", err)
	}
	if _, err := service.AddInterest(context.Background(), other.ID, child.ID, "trains"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other family interest = %v, want not found", err)
	}
	if _, err := service.ListChildren(context.Background(), other.ID); err != nil {
		t.Fatal(err)
	} else if children, _ := service.ListChildren(context.Background(), other.ID); len(children) != 0 {
		t.Fatalf("other family sees %d children", len(children))
	}
	own, err := service.ListChildren(context.Background(), owner.ID)
	if err != nil || len(own) != 1 || own[0].ID != child.ID {
		t.Fatalf("owner children = %+v, %v", own, err)
	}
}

func TestChildMustBeInsideTheProgrammeYears(t *testing.T) {
	store := newMemory()
	service := NewService(store)
	service.now = func() time.Time { return time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC) }
	_, parent, err := service.BeginDevSession(context.Background(), "parent@example.com", "", "UTC")
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.CreateChild(context.Background(), parent.ID, ChildInput{Name: "Young", DateOfBirth: "2024-01-01"})
	if err == nil {
		t.Fatal("expected a child under 4 to be refused")
	}
}
