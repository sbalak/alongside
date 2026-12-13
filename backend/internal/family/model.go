// Package family stores parents, families, children, and interests.
package family

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound means the record is missing or belongs to another family.
var ErrNotFound = errors.New("not found")

// ErrUnauthenticated means the session is missing or expired.
var ErrUnauthenticated = errors.New("unauthenticated")

// ErrConflict means the email already has a password-protected account.
var ErrConflict = errors.New("conflict")

// ErrPasswordSetupRequired means a legacy account exists without a password.
var ErrPasswordSetupRequired = errors.New("password setup required")

// ValidationError is a message that is safe to show to a parent.
type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string { return e.Message }

// Parent is the signed-in account and its one family.
type Parent struct {
	ID          string
	Email       string
	DisplayName string
	FamilyID    string
	FamilyName  string
	TimeZone    string
	// Role is this parent's membership in the family (owner, parent, guardian).
	Role string
}

// FamilyMember is one adult in a family.
type FamilyMember struct {
	UserID      string
	Email       string
	DisplayName string
	Role        string
}

// ParentInvite is a pending or accepted co-parent invite.
type ParentInvite struct {
	ID              string
	FamilyID        string
	Email           string
	InvitedByUserID string
	Role            string
	CreatedAt       time.Time
	ExpiresAt       time.Time
	AcceptedAt      *time.Time
	AcceptedUserID  string
}

// Child is one child in a family.
type Child struct {
	ID          string
	FamilyID    string
	Name        string
	DateOfBirth string
	Gender      string
	IsActive    bool
	AgeYears    int
	AgeWindow   string
}

// Interest is a short label a parent keeps for one child.
type Interest struct {
	ID       string
	ChildID  string
	Name     string
	IsActive bool
}

// RhythmSlot is one slot in a child's 7-slot learning rhythm.
type RhythmSlot struct {
	Position      int
	SlotType      string
	LearningWorld string
	PinnedWeekday *int
}

// ChildInput is a new or edited child. Empty Gender clears the value on edit
// only when GenderSet is true.
type ChildInput struct {
	Name        string
	DateOfBirth string
	Gender      string
	GenderSet   bool
	IsActive    bool
	IsActiveSet bool
}

// MagicLink is a one-time sign-in challenge. Only the token hash is stored.
type MagicLink struct {
	ID        string
	Email     string
	TokenHash []byte
	TimeZone  string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// Store is the persistence used by Service.
type Store interface {
	EnsureParent(ctx context.Context, email, displayName, timeZone string, now time.Time) (Parent, error)
	ParentByID(ctx context.Context, userID string) (Parent, error)
	ParentCredentialsByEmail(ctx context.Context, email string) (Parent, string, error)
	RegisterParentWithPassword(ctx context.Context, email, passwordHash, timeZone string, now time.Time) (Parent, error)
	SaveSession(ctx context.Context, userID string, tokenHash []byte, now, expires time.Time) error
	DeleteSession(ctx context.Context, tokenHash []byte) error
	ParentBySession(ctx context.Context, tokenHash []byte, now time.Time) (Parent, error)
	SaveMagicLink(ctx context.Context, link MagicLink) error
	ConsumeMagicLink(ctx context.Context, tokenHash []byte, now time.Time) (MagicLink, error)
	UpdateFamily(ctx context.Context, familyID string, name *string, timeZone string, now time.Time) error
	MemberRole(ctx context.Context, familyID, userID string) (string, error)
	ListFamilyMembers(ctx context.Context, familyID string) ([]FamilyMember, error)
	CountChildrenInFamily(ctx context.Context, familyID string) (int, error)
	FindPendingInviteByEmail(ctx context.Context, email string, now time.Time) (ParentInvite, error)
	InsertParentInvite(ctx context.Context, invite ParentInvite, tokenHash []byte) error
	ListFamilyInvites(ctx context.Context, familyID string) ([]ParentInvite, error)
	ParentInviteByID(ctx context.Context, inviteID string) (ParentInvite, error)
	DeletePendingInvite(ctx context.Context, inviteID, familyID string) error
	AcceptPendingInviteForUser(ctx context.Context, userID, email string, now time.Time) (bool, error)
	ListChildren(ctx context.Context, familyID string) ([]Child, error)
	ChildByID(ctx context.Context, childID string) (Child, error)
	InsertChild(ctx context.Context, child Child, now time.Time) error
	UpdateChild(ctx context.Context, child Child, now time.Time) error
	ListInterests(ctx context.Context, childID string) ([]Interest, error)
	InterestByID(ctx context.Context, interestID string) (Interest, error)
	InsertInterest(ctx context.Context, interest Interest, normalized string, now time.Time) error
	UpdateInterest(ctx context.Context, interest Interest, normalized string) error
	ListRhythmSlots(ctx context.Context, childID string) ([]RhythmSlot, error)
	ReplaceRhythmSlots(ctx context.Context, childID string, slots []RhythmSlot, now time.Time) error
}
