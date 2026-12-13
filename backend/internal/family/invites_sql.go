package family

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// ensureFamilyMembershipTx attaches the user to a pending invite family as parent,
// or creates a new family as owner when no membership exists.
func ensureFamilyMembershipTx(ctx context.Context, tx *sql.Tx, userID, email, timeZone string, now time.Time) error {
	var familyID string
	err := tx.QueryRowContext(ctx, `
		SELECT TOP 1 CONVERT(varchar(36), FamilyId)
		FROM FamilyMembers
		WHERE UserId = @user
		ORDER BY CreatedAtUtc`, sql.Named("user", userID)).Scan(&familyID)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	var inviteID, inviteFamilyID, inviteRole string
	err = tx.QueryRowContext(ctx, `
		SELECT TOP 1 CONVERT(varchar(36), Id), CONVERT(varchar(36), FamilyId), Role
		FROM dbo.FamilyParentInvites WITH (UPDLOCK, ROWLOCK)
		WHERE Email = @email AND AcceptedAtUtc IS NULL AND ExpiresAtUtc > @now
		ORDER BY CreatedAtUtc DESC`,
		sql.Named("email", email), sql.Named("now", now),
	).Scan(&inviteID, &inviteFamilyID, &inviteRole)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		familyID = newID()
		if _, err = tx.ExecContext(ctx, `
			INSERT INTO Families (Id, Name, TimeZone, CreatedAtUtc, UpdatedAtUtc)
			VALUES (@id, NULL, @zone, @now, @now)`,
			sql.Named("id", familyID), sql.Named("zone", timeZone), sql.Named("now", now)); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO FamilyMembers (Id, FamilyId, UserId, Role, CreatedAtUtc)
			VALUES (@id, @family, @user, N'owner', @now)`,
			sql.Named("id", newID()), sql.Named("family", familyID), sql.Named("user", userID), sql.Named("now", now))
		return err
	case err != nil:
		return err
	}

	role := strings.TrimSpace(inviteRole)
	if role == "" {
		role = "parent"
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO FamilyMembers (Id, FamilyId, UserId, Role, CreatedAtUtc)
		VALUES (@id, @family, @user, @role, @now)`,
		sql.Named("id", newID()),
		sql.Named("family", inviteFamilyID),
		sql.Named("user", userID),
		sql.Named("role", role),
		sql.Named("now", now),
	); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE dbo.FamilyParentInvites
		SET AcceptedAtUtc = @now, AcceptedUserId = @user
		WHERE Id = @id AND AcceptedAtUtc IS NULL`,
		sql.Named("now", now), sql.Named("user", userID), sql.Named("id", inviteID))
	return err
}

func (s *SQLStore) MemberRole(ctx context.Context, familyID, userID string) (string, error) {
	var role string
	err := s.db.QueryRowContext(ctx, `
		SELECT Role FROM FamilyMembers WHERE FamilyId = @family AND UserId = @user`,
		sql.Named("family", familyID), sql.Named("user", userID)).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return strings.ToLower(role), nil
}

func (s *SQLStore) ListFamilyMembers(ctx context.Context, familyID string) ([]FamilyMember, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT CONVERT(varchar(36), u.Id), u.Email, u.DisplayName, m.Role
		FROM FamilyMembers m
		INNER JOIN Users u ON u.Id = m.UserId
		WHERE m.FamilyId = @family AND u.IsActive = 1
		ORDER BY CASE m.Role WHEN N'owner' THEN 0 ELSE 1 END, m.CreatedAtUtc`,
		sql.Named("family", familyID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []FamilyMember
	for rows.Next() {
		var item FamilyMember
		var display sql.NullString
		if err := rows.Scan(&item.UserID, &item.Email, &display, &item.Role); err != nil {
			return nil, err
		}
		item.UserID = strings.ToLower(item.UserID)
		item.DisplayName = display.String
		item.Role = strings.ToLower(item.Role)
		members = append(members, item)
	}
	return members, rows.Err()
}

func (s *SQLStore) CountChildrenInFamily(ctx context.Context, familyID string) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM Children WHERE FamilyId = @family AND IsActive = 1`,
		sql.Named("family", familyID)).Scan(&count)
	return count, err
}

func (s *SQLStore) FindPendingInviteByEmail(ctx context.Context, email string, now time.Time) (ParentInvite, error) {
	var invite ParentInvite
	err := s.db.QueryRowContext(ctx, `
		SELECT CONVERT(varchar(36), Id), CONVERT(varchar(36), FamilyId), Email,
			CONVERT(varchar(36), InvitedByUserId), Role, CreatedAtUtc, ExpiresAtUtc
		FROM dbo.FamilyParentInvites
		WHERE Email = @email AND AcceptedAtUtc IS NULL AND ExpiresAtUtc > @now
		ORDER BY CreatedAtUtc DESC`,
		sql.Named("email", email), sql.Named("now", now),
	).Scan(&invite.ID, &invite.FamilyID, &invite.Email, &invite.InvitedByUserID, &invite.Role, &invite.CreatedAt, &invite.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ParentInvite{}, ErrNotFound
	}
	if err != nil {
		return ParentInvite{}, err
	}
	normalizeInvite(&invite)
	return invite, nil
}

func (s *SQLStore) InsertParentInvite(ctx context.Context, invite ParentInvite, tokenHash []byte) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO dbo.FamilyParentInvites
			(Id, FamilyId, Email, InvitedByUserId, TokenHash, Role, CreatedAtUtc, ExpiresAtUtc)
		VALUES (@id, @family, @email, @inviter, @hash, @role, @now, @expires)`,
		sql.Named("id", invite.ID),
		sql.Named("family", invite.FamilyID),
		sql.Named("email", invite.Email),
		sql.Named("inviter", invite.InvitedByUserID),
		sql.Named("hash", tokenHash),
		sql.Named("role", invite.Role),
		sql.Named("now", invite.CreatedAt),
		sql.Named("expires", invite.ExpiresAt),
	)
	return err
}

func (s *SQLStore) ListFamilyInvites(ctx context.Context, familyID string) ([]ParentInvite, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT CONVERT(varchar(36), Id), CONVERT(varchar(36), FamilyId), Email,
			CONVERT(varchar(36), InvitedByUserId), Role, CreatedAtUtc, ExpiresAtUtc,
			AcceptedAtUtc, CONVERT(varchar(36), AcceptedUserId)
		FROM dbo.FamilyParentInvites
		WHERE FamilyId = @family
		ORDER BY CreatedAtUtc DESC`,
		sql.Named("family", familyID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invites []ParentInvite
	for rows.Next() {
		var invite ParentInvite
		var acceptedAt sql.NullTime
		var acceptedUser sql.NullString
		if err := rows.Scan(
			&invite.ID, &invite.FamilyID, &invite.Email, &invite.InvitedByUserID, &invite.Role,
			&invite.CreatedAt, &invite.ExpiresAt, &acceptedAt, &acceptedUser,
		); err != nil {
			return nil, err
		}
		if acceptedAt.Valid {
			t := acceptedAt.Time.UTC()
			invite.AcceptedAt = &t
		}
		invite.AcceptedUserID = strings.ToLower(acceptedUser.String)
		normalizeInvite(&invite)
		invites = append(invites, invite)
	}
	return invites, rows.Err()
}

func (s *SQLStore) ParentInviteByID(ctx context.Context, inviteID string) (ParentInvite, error) {
	var invite ParentInvite
	var acceptedAt sql.NullTime
	var acceptedUser sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT CONVERT(varchar(36), Id), CONVERT(varchar(36), FamilyId), Email,
			CONVERT(varchar(36), InvitedByUserId), Role, CreatedAtUtc, ExpiresAtUtc,
			AcceptedAtUtc, CONVERT(varchar(36), AcceptedUserId)
		FROM dbo.FamilyParentInvites WHERE Id = @id`,
		sql.Named("id", inviteID),
	).Scan(
		&invite.ID, &invite.FamilyID, &invite.Email, &invite.InvitedByUserID, &invite.Role,
		&invite.CreatedAt, &invite.ExpiresAt, &acceptedAt, &acceptedUser,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return ParentInvite{}, ErrNotFound
	}
	if err != nil {
		return ParentInvite{}, err
	}
	if acceptedAt.Valid {
		t := acceptedAt.Time.UTC()
		invite.AcceptedAt = &t
	}
	invite.AcceptedUserID = strings.ToLower(acceptedUser.String)
	normalizeInvite(&invite)
	return invite, nil
}

func (s *SQLStore) DeletePendingInvite(ctx context.Context, inviteID, familyID string) error {
	res, err := s.db.ExecContext(ctx, `
		DELETE FROM dbo.FamilyParentInvites
		WHERE Id = @id AND FamilyId = @family AND AcceptedAtUtc IS NULL`,
		sql.Named("id", inviteID), sql.Named("family", familyID))
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// AcceptPendingInviteForUser joins a pending invite when the user has no children
// in their current family (or no membership). Returns true when an invite was accepted.
func (s *SQLStore) AcceptPendingInviteForUser(ctx context.Context, userID, email string, now time.Time) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	var inviteID, inviteFamilyID, inviteRole string
	err = tx.QueryRowContext(ctx, `
		SELECT TOP 1 CONVERT(varchar(36), Id), CONVERT(varchar(36), FamilyId), Role
		FROM dbo.FamilyParentInvites WITH (UPDLOCK, ROWLOCK)
		WHERE Email = @email AND AcceptedAtUtc IS NULL AND ExpiresAtUtc > @now
		ORDER BY CreatedAtUtc DESC`,
		sql.Named("email", email), sql.Named("now", now),
	).Scan(&inviteID, &inviteFamilyID, &inviteRole)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	var currentFamily sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT TOP 1 CONVERT(varchar(36), FamilyId)
		FROM FamilyMembers WHERE UserId = @user ORDER BY CreatedAtUtc`,
		sql.Named("user", userID)).Scan(&currentFamily)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if currentFamily.Valid {
		if strings.EqualFold(currentFamily.String, inviteFamilyID) {
			return false, nil
		}
		var childCount int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM Children WHERE FamilyId = @family AND IsActive = 1`,
			sql.Named("family", currentFamily.String)).Scan(&childCount); err != nil {
			return false, err
		}
		if childCount > 0 {
			return false, ValidationError{Message: "This email already belongs to a family with children, so the invite cannot be accepted."}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM FamilyMembers WHERE UserId = @user`, sql.Named("user", userID)); err != nil {
			return false, err
		}
		// Drop empty solo family if no members remain.
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM Families
			WHERE Id = @family
			  AND NOT EXISTS (SELECT 1 FROM FamilyMembers WHERE FamilyId = @family)
			  AND NOT EXISTS (SELECT 1 FROM Children WHERE FamilyId = @family)`,
			sql.Named("family", currentFamily.String)); err != nil {
			return false, err
		}
	}

	role := strings.TrimSpace(inviteRole)
	if role == "" {
		role = "parent"
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO FamilyMembers (Id, FamilyId, UserId, Role, CreatedAtUtc)
		VALUES (@id, @family, @user, @role, @now)`,
		sql.Named("id", newID()),
		sql.Named("family", inviteFamilyID),
		sql.Named("user", userID),
		sql.Named("role", role),
		sql.Named("now", now),
	); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE dbo.FamilyParentInvites
		SET AcceptedAtUtc = @now, AcceptedUserId = @user
		WHERE Id = @id AND AcceptedAtUtc IS NULL`,
		sql.Named("now", now), sql.Named("user", userID), sql.Named("id", inviteID)); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func normalizeInvite(invite *ParentInvite) {
	invite.ID = strings.ToLower(invite.ID)
	invite.FamilyID = strings.ToLower(invite.FamilyID)
	invite.InvitedByUserID = strings.ToLower(invite.InvitedByUserID)
	invite.Role = strings.ToLower(invite.Role)
	invite.Email = strings.ToLower(invite.Email)
}
