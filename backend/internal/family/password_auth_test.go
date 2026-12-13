package family

import (
	"context"
	"errors"
	"testing"
)

func TestRegisterLoginAndBearerSession(t *testing.T) {
	svc := NewService(NewMemoryStore())
	token, parent, err := svc.Register(context.Background(), "parent@example.com", "password123", "UTC")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if token == "" || parent.Email != "parent@example.com" {
		t.Fatalf("unexpected register result token=%q parent=%+v", token, parent)
	}

	if _, _, err := svc.Register(context.Background(), "parent@example.com", "password123", "UTC"); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}

	loginToken, loggedIn, err := svc.Login(context.Background(), "parent@example.com", "password123", "UTC")
	if err != nil || loggedIn.ID != parent.ID || loginToken == "" {
		t.Fatalf("login failed: token=%q parent=%+v err=%v", loginToken, loggedIn, err)
	}

	if _, err := svc.ParentFromToken(context.Background(), loginToken); err != nil {
		t.Fatalf("bearer session: %v", err)
	}
	if _, _, err := svc.Login(context.Background(), "parent@example.com", "wrong-password", "UTC"); err == nil {
		t.Fatal("expected bad password to fail")
	}
}

func TestLegacyPasswordSetupRequired(t *testing.T) {
	store := NewMemoryStore()
	svc := NewService(store)
	_, parent, err := svc.BeginDevSession(context.Background(), "legacy@example.com", "", "UTC")
	if err != nil {
		t.Fatalf("dev session: %v", err)
	}
	if _, _, err := svc.Login(context.Background(), "legacy@example.com", "password123", "UTC"); !errors.Is(err, ErrPasswordSetupRequired) {
		t.Fatalf("expected password setup required, got %v", err)
	}
	token, upgraded, err := svc.Register(context.Background(), "legacy@example.com", "password123", "UTC")
	if err != nil || upgraded.ID != parent.ID || token == "" {
		t.Fatalf("upgrade register failed: %+v err=%v", upgraded, err)
	}
}
