package family

import (
	"context"
	"testing"
)

func TestCoParentInviteAutoJoinsOnRegister(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := context.Background()

	_, owner, err := svc.Register(ctx, "owner@example.com", "password123", "UTC")
	if err != nil {
		t.Fatalf("register owner: %v", err)
	}
	child, err := svc.CreateChild(ctx, owner.ID, ChildInput{Name: "Ada", DateOfBirth: "2020-01-01"})
	if err != nil {
		t.Fatalf("create child: %v", err)
	}

	invite, err := svc.CreateParentInvite(ctx, owner.ID, "coparent@example.com")
	if err != nil {
		t.Fatalf("invite: %v", err)
	}
	if invite.Email != "coparent@example.com" {
		t.Fatalf("invite email = %q", invite.Email)
	}

	_, coparent, err := svc.Register(ctx, "coparent@example.com", "password123", "UTC")
	if err != nil {
		t.Fatalf("register coparent: %v", err)
	}
	if coparent.FamilyID != owner.FamilyID {
		t.Fatalf("family id = %q, want %q", coparent.FamilyID, owner.FamilyID)
	}
	if coparent.Role != "parent" {
		t.Fatalf("role = %q, want parent", coparent.Role)
	}

	children, err := svc.ListChildren(ctx, coparent.ID)
	if err != nil {
		t.Fatalf("list children: %v", err)
	}
	if len(children) != 1 || children[0].ID != child.ID {
		t.Fatalf("coparent children = %+v", children)
	}
}

func TestInviteBlockedWhenEmailHasChildren(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := context.Background()

	_, owner, err := svc.Register(ctx, "owner@example.com", "password123", "UTC")
	if err != nil {
		t.Fatalf("register owner: %v", err)
	}
	_, other, err := svc.Register(ctx, "other@example.com", "password123", "UTC")
	if err != nil {
		t.Fatalf("register other: %v", err)
	}
	if _, err := svc.CreateChild(ctx, other.ID, ChildInput{Name: "Bea", DateOfBirth: "2019-01-01"}); err != nil {
		t.Fatalf("create child: %v", err)
	}
	if _, err := svc.CreateParentInvite(ctx, owner.ID, "other@example.com"); err == nil {
		t.Fatal("expected invite to fail for email with children")
	}
}

func TestOnlyOwnerCanInviteAndRevoke(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := context.Background()

	_, owner, err := svc.Register(ctx, "owner@example.com", "password123", "UTC")
	if err != nil {
		t.Fatalf("register owner: %v", err)
	}
	if _, err := svc.CreateParentInvite(ctx, owner.ID, "coparent@example.com"); err != nil {
		t.Fatalf("invite: %v", err)
	}
	_, coparent, err := svc.Register(ctx, "coparent@example.com", "password123", "UTC")
	if err != nil {
		t.Fatalf("register coparent: %v", err)
	}
	if _, err := svc.CreateParentInvite(ctx, coparent.ID, "third@example.com"); err == nil {
		t.Fatal("non-owner should not invite")
	}

	invite, err := svc.CreateParentInvite(ctx, owner.ID, "third@example.com")
	if err != nil {
		t.Fatalf("second invite: %v", err)
	}
	if err := svc.RevokeParentInvite(ctx, coparent.ID, invite.ID); err == nil {
		t.Fatal("non-owner should not revoke")
	}
	if err := svc.RevokeParentInvite(ctx, owner.ID, invite.ID); err != nil {
		t.Fatalf("owner revoke: %v", err)
	}
}
