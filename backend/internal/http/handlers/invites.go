package handlers

import (
	"net/http"
	"time"

	"github.com/sbalak/alongside/backend/internal/family"
	"github.com/sbalak/alongside/backend/internal/http/middleware"
	"github.com/sbalak/alongside/backend/internal/http/response"
)

// ListFamilyMembers returns adults in the signed-in parent's family.
func ListFamilyMembers(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		members, err := accounts.ListFamilyMembers(r.Context(), parent.ID)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		payload := make([]map[string]any, 0, len(members))
		for _, member := range members {
			payload = append(payload, familyMemberData(member))
		}
		response.JSON(w, http.StatusOK, map[string]any{"members": payload})
	}
}

// ListParentInvites returns pending and accepted invites for the family.
func ListParentInvites(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		invites, err := accounts.ListParentInvites(r.Context(), parent.ID)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		payload := make([]map[string]any, 0, len(invites))
		for _, invite := range invites {
			payload = append(payload, parentInviteData(invite))
		}
		response.JSON(w, http.StatusOK, map[string]any{"invites": payload})
	}
}

// CreateParentInvite invites a co-parent by email (owner only).
func CreateParentInvite(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		var body struct {
			Email string `json:"email"`
		}
		if err := readJSON(r, &body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please check the supplied details.")
			return
		}
		invite, err := accounts.CreateParentInvite(r.Context(), parent.ID, body.Email)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusCreated, map[string]any{"invite": parentInviteData(invite)})
	}
}

// RevokeParentInvite deletes a pending invite (owner only).
func RevokeParentInvite(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		if err := accounts.RevokeParentInvite(r.Context(), parent.ID, r.PathValue("inviteId")); err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

func familyMemberData(member family.FamilyMember) map[string]any {
	var display any
	if member.DisplayName != "" {
		display = member.DisplayName
	}
	return map[string]any{
		"userId":      member.UserID,
		"email":       member.Email,
		"displayName": display,
		"role":        member.Role,
	}
}

func parentInviteData(invite family.ParentInvite) map[string]any {
	var acceptedAt any
	if invite.AcceptedAt != nil {
		acceptedAt = invite.AcceptedAt.UTC().Format(time.RFC3339)
	}
	var acceptedUser any
	if invite.AcceptedUserID != "" {
		acceptedUser = invite.AcceptedUserID
	}
	status := "pending"
	now := time.Now().UTC()
	if invite.AcceptedAt != nil {
		status = "accepted"
	} else if !invite.ExpiresAt.After(now) {
		status = "expired"
	}
	return map[string]any{
		"id":              invite.ID,
		"email":           invite.Email,
		"role":            invite.Role,
		"status":          status,
		"createdAt":       invite.CreatedAt.UTC().Format(time.RFC3339),
		"expiresAt":       invite.ExpiresAt.UTC().Format(time.RFC3339),
		"acceptedAt":      acceptedAt,
		"acceptedUserId":  acceptedUser,
		"invitedByUserId": invite.InvitedByUserID,
	}
}
