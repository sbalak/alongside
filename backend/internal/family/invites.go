package family

import (
	"context"
	"errors"
	"strings"
	"time"
)

const parentInviteLength = 14 * 24 * time.Hour

// CreateParentInvite records a pending co-parent invite for an email.
// No outbound email is sent; the owner asks them to register with that address.
func (s *Service) CreateParentInvite(ctx context.Context, userID, email string) (ParentInvite, error) {
	parent, err := s.store.ParentByID(ctx, userID)
	if err != nil {
		return ParentInvite{}, err
	}
	role, err := s.store.MemberRole(ctx, parent.FamilyID, parent.ID)
	if err != nil {
		return ParentInvite{}, err
	}
	if role != "owner" {
		return ParentInvite{}, ValidationError{Message: "Only the family owner can invite a co-parent."}
	}
	email, err = cleanEmail(email)
	if err != nil {
		return ParentInvite{}, err
	}
	if email == parent.Email {
		return ParentInvite{}, ValidationError{Message: "You are already in this family."}
	}

	members, err := s.store.ListFamilyMembers(ctx, parent.FamilyID)
	if err != nil {
		return ParentInvite{}, err
	}
	for _, member := range members {
		if member.Email == email {
			return ParentInvite{}, ValidationError{Message: "That email is already in this family."}
		}
	}

	now := s.now().UTC()
	if _, err := s.store.FindPendingInviteByEmail(ctx, email, now); err == nil {
		return ParentInvite{}, ValidationError{Message: "An invite is already pending for that email."}
	} else if !errors.Is(err, ErrNotFound) {
		return ParentInvite{}, err
	}

	if existing, _, credErr := s.store.ParentCredentialsByEmail(ctx, email); credErr == nil {
		count, countErr := s.store.CountChildrenInFamily(ctx, existing.FamilyID)
		if countErr != nil {
			return ParentInvite{}, countErr
		}
		if count > 0 {
			return ParentInvite{}, ValidationError{Message: "That email already belongs to a family with children."}
		}
		if existing.FamilyID == parent.FamilyID {
			return ParentInvite{}, ValidationError{Message: "That email is already in this family."}
		}
	} else if !errors.Is(credErr, ErrNotFound) {
		return ParentInvite{}, credErr
	}

	_, hash, err := newToken()
	if err != nil {
		return ParentInvite{}, err
	}
	invite := ParentInvite{
		ID:              newID(),
		FamilyID:        parent.FamilyID,
		Email:           email,
		InvitedByUserID: parent.ID,
		Role:            "parent",
		CreatedAt:       now,
		ExpiresAt:       now.Add(parentInviteLength),
	}
	if err := s.store.InsertParentInvite(ctx, invite, hash); err != nil {
		if isUniqueViolation(err) {
			return ParentInvite{}, ValidationError{Message: "An invite is already pending for that email."}
		}
		return ParentInvite{}, err
	}
	return invite, nil
}

// ListParentInvites returns invites for the signed-in parent's family.
func (s *Service) ListParentInvites(ctx context.Context, userID string) ([]ParentInvite, error) {
	parent, err := s.store.ParentByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.store.ListFamilyInvites(ctx, parent.FamilyID)
}

// RevokeParentInvite deletes a pending invite (owner only).
func (s *Service) RevokeParentInvite(ctx context.Context, userID, inviteID string) error {
	parent, err := s.store.ParentByID(ctx, userID)
	if err != nil {
		return err
	}
	role, err := s.store.MemberRole(ctx, parent.FamilyID, parent.ID)
	if err != nil {
		return err
	}
	if role != "owner" {
		return ValidationError{Message: "Only the family owner can revoke an invite."}
	}
	inviteID = strings.ToLower(strings.TrimSpace(inviteID))
	if !validID(inviteID) {
		return ErrNotFound
	}
	invite, err := s.store.ParentInviteByID(ctx, inviteID)
	if err != nil {
		return err
	}
	if invite.FamilyID != parent.FamilyID {
		return ErrNotFound
	}
	if invite.AcceptedAt != nil {
		return ValidationError{Message: "That invite was already accepted."}
	}
	return s.store.DeletePendingInvite(ctx, inviteID, parent.FamilyID)
}

// ListFamilyMembers returns adults in the signed-in parent's family.
func (s *Service) ListFamilyMembers(ctx context.Context, userID string) ([]FamilyMember, error) {
	parent, err := s.store.ParentByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.store.ListFamilyMembers(ctx, parent.FamilyID)
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate") || strings.Contains(msg, "2627") || strings.Contains(msg, "2601")
}
