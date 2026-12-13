package family

import (
	"context"
	"errors"
	"testing"
)

func TestMagicLinkCreatesSessionOnce(t *testing.T) {
	svc := NewService(NewMemoryStore())
	token, err := svc.IssueMagicLink(context.Background(), "parent@example.com", "UTC")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	session, parent, err := svc.CompleteMagicLink(context.Background(), token)
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	if session == "" || parent.Email != "parent@example.com" {
		t.Fatalf("unexpected session/parent: %q %+v", session, parent)
	}
	if _, _, err := svc.CompleteMagicLink(context.Background(), token); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("expected one-time use, got %v", err)
	}
	loaded, err := svc.ParentFromToken(context.Background(), session)
	if err != nil || loaded.ID != parent.ID {
		t.Fatalf("session parent = %+v err=%v", loaded, err)
	}
}
