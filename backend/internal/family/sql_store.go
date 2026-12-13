package family

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// sqlDB is the SQL pool used by the store.
// A LocalDB pool can replace its connection when the instance pipe changes.
type sqlDB interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// SQLStore persists families in SQL Server.
type SQLStore struct {
	db sqlDB
}

// NewSQLStore returns a store for the given pool.
func NewSQLStore(db sqlDB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) EnsureParent(ctx context.Context, email, displayName, timeZone string, now time.Time) (Parent, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Parent{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var userID string
	err = tx.QueryRowContext(ctx, `SELECT CONVERT(varchar(36), Id) FROM Users WHERE Email = @email`, sql.Named("email", email)).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		userID = newID()
		_, err = tx.ExecContext(ctx, `
			INSERT INTO Users (Id, Email, DisplayName, CreatedAtUtc, UpdatedAtUtc, IsActive)
			VALUES (@id, @email, @display, @now, @now, 1)`,
			sql.Named("id", userID),
			sql.Named("email", email),
			sql.Named("display", nullableString(displayName)),
			sql.Named("now", now),
		)
	}
	if err != nil {
		return Parent{}, err
	}
	if displayName != "" {
		if _, err := tx.ExecContext(ctx, `UPDATE Users SET DisplayName = @display, UpdatedAtUtc = @now WHERE Id = @id`,
			sql.Named("display", displayName), sql.Named("now", now), sql.Named("id", userID)); err != nil {
			return Parent{}, err
		}
	}

	if err := ensureFamilyMembershipTx(ctx, tx, userID, email, timeZone, now); err != nil {
		return Parent{}, err
	}
	if err := tx.Commit(); err != nil {
		return Parent{}, err
	}
	return s.ParentByID(ctx, userID)
}

func (s *SQLStore) ParentByID(ctx context.Context, userID string) (Parent, error) {
	var parent Parent
	var display, familyName sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT TOP 1 CONVERT(varchar(36), u.Id), u.Email, u.DisplayName,
			CONVERT(varchar(36), f.Id), f.Name, f.TimeZone, m.Role
		FROM Users u
		INNER JOIN FamilyMembers m ON m.UserId = u.Id
		INNER JOIN Families f ON f.Id = m.FamilyId
		WHERE u.Id = @id AND u.IsActive = 1
		ORDER BY m.CreatedAtUtc`, sql.Named("id", userID)).Scan(
		&parent.ID, &parent.Email, &display, &parent.FamilyID, &familyName, &parent.TimeZone, &parent.Role,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Parent{}, ErrNotFound
	}
	if err != nil {
		return Parent{}, err
	}
	parent.ID = strings.ToLower(parent.ID)
	parent.FamilyID = strings.ToLower(parent.FamilyID)
	parent.DisplayName = display.String
	parent.FamilyName = familyName.String
	parent.Role = strings.ToLower(parent.Role)
	return parent, nil
}

func (s *SQLStore) ParentCredentialsByEmail(ctx context.Context, email string) (Parent, string, error) {
	var parent Parent
	var display, familyName, passwordHash sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT TOP 1 CONVERT(varchar(36), u.Id), u.Email, u.DisplayName, u.PasswordHash,
			CONVERT(varchar(36), f.Id), f.Name, f.TimeZone, m.Role
		FROM Users u
		INNER JOIN FamilyMembers m ON m.UserId = u.Id
		INNER JOIN Families f ON f.Id = m.FamilyId
		WHERE u.Email = @email AND u.IsActive = 1
		ORDER BY m.CreatedAtUtc`, sql.Named("email", email)).Scan(
		&parent.ID, &parent.Email, &display, &passwordHash, &parent.FamilyID, &familyName, &parent.TimeZone, &parent.Role,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Parent{}, "", ErrNotFound
	}
	if err != nil {
		return Parent{}, "", err
	}
	parent.ID = strings.ToLower(parent.ID)
	parent.FamilyID = strings.ToLower(parent.FamilyID)
	parent.DisplayName = display.String
	parent.FamilyName = familyName.String
	parent.Role = strings.ToLower(parent.Role)
	return parent, passwordHash.String, nil
}

func (s *SQLStore) RegisterParentWithPassword(ctx context.Context, email, passwordHash, timeZone string, now time.Time) (Parent, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Parent{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var userID string
	var existingHash sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT CONVERT(varchar(36), Id), PasswordHash FROM Users WHERE Email = @email`,
		sql.Named("email", email)).Scan(&userID, &existingHash)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		userID = newID()
		if _, err = tx.ExecContext(ctx, `
			INSERT INTO Users (Id, Email, DisplayName, PasswordHash, CreatedAtUtc, UpdatedAtUtc, IsActive)
			VALUES (@id, @email, NULL, @hash, @now, @now, 1)`,
			sql.Named("id", userID),
			sql.Named("email", email),
			sql.Named("hash", passwordHash),
			sql.Named("now", now),
		); err != nil {
			return Parent{}, err
		}
	case err != nil:
		return Parent{}, err
	default:
		if existingHash.Valid && strings.TrimSpace(existingHash.String) != "" {
			return Parent{}, ErrConflict
		}
		if _, err = tx.ExecContext(ctx, `
			UPDATE Users SET PasswordHash = @hash, UpdatedAtUtc = @now WHERE Id = @id`,
			sql.Named("hash", passwordHash), sql.Named("now", now), sql.Named("id", userID)); err != nil {
			return Parent{}, err
		}
	}

	if err := ensureFamilyMembershipTx(ctx, tx, userID, email, timeZone, now); err != nil {
		return Parent{}, err
	}
	if err := tx.Commit(); err != nil {
		return Parent{}, err
	}
	return s.ParentByID(ctx, userID)
}

func (s *SQLStore) SaveSession(ctx context.Context, userID string, tokenHash []byte, now, expires time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO Sessions (Id, UserId, TokenHash, CreatedAtUtc, ExpiresAtUtc)
		VALUES (@id, @user, @hash, @now, @expires)`,
		sql.Named("id", newID()),
		sql.Named("user", userID),
		sql.Named("hash", tokenHash),
		sql.Named("now", now),
		sql.Named("expires", expires),
	)
	return err
}

func (s *SQLStore) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM Sessions WHERE TokenHash = @hash`, sql.Named("hash", tokenHash))
	return err
}

func (s *SQLStore) ParentBySession(ctx context.Context, tokenHash []byte, now time.Time) (Parent, error) {
	var userID string
	err := s.db.QueryRowContext(ctx, `
		SELECT CONVERT(varchar(36), UserId)
		FROM Sessions
		WHERE TokenHash = @hash AND ExpiresAtUtc > @now`,
		sql.Named("hash", tokenHash), sql.Named("now", now)).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return Parent{}, ErrUnauthenticated
	}
	if err != nil {
		return Parent{}, err
	}
	return s.ParentByID(ctx, userID)
}

func (s *SQLStore) SaveMagicLink(ctx context.Context, link MagicLink) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO dbo.MagicLinkTokens (Id, Email, TokenHash, TimeZone, CreatedAtUtc, ExpiresAtUtc)
		VALUES (@id, @email, @hash, @zone, @now, @expires)`,
		sql.Named("id", link.ID),
		sql.Named("email", link.Email),
		sql.Named("hash", link.TokenHash),
		sql.Named("zone", link.TimeZone),
		sql.Named("now", link.CreatedAt),
		sql.Named("expires", link.ExpiresAt),
	)
	return err
}

func (s *SQLStore) ConsumeMagicLink(ctx context.Context, tokenHash []byte, now time.Time) (MagicLink, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return MagicLink{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var link MagicLink
	err = tx.QueryRowContext(ctx, `
		SELECT CONVERT(varchar(36), Id), Email, TokenHash, TimeZone, CreatedAtUtc, ExpiresAtUtc
		FROM dbo.MagicLinkTokens WITH (UPDLOCK, ROWLOCK)
		WHERE TokenHash = @hash AND ConsumedAtUtc IS NULL AND ExpiresAtUtc > @now`,
		sql.Named("hash", tokenHash), sql.Named("now", now),
	).Scan(&link.ID, &link.Email, &link.TokenHash, &link.TimeZone, &link.CreatedAt, &link.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return MagicLink{}, ErrUnauthenticated
	}
	if err != nil {
		return MagicLink{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE dbo.MagicLinkTokens SET ConsumedAtUtc = @now WHERE Id = @id AND ConsumedAtUtc IS NULL`,
		sql.Named("now", now), sql.Named("id", link.ID)); err != nil {
		return MagicLink{}, err
	}
	if err := tx.Commit(); err != nil {
		return MagicLink{}, err
	}
	link.ID = strings.ToLower(link.ID)
	return link, nil
}

func (s *SQLStore) UpdateFamily(ctx context.Context, familyID string, name *string, timeZone string, now time.Time) error {
	var familyName any
	if name == nil {
		_, err := s.db.ExecContext(ctx, `
			UPDATE Families SET TimeZone = @zone, UpdatedAtUtc = @now WHERE Id = @id`,
			sql.Named("zone", timeZone), sql.Named("now", now), sql.Named("id", familyID))
		return err
	}
	if *name == "" {
		familyName = nil
	} else {
		familyName = *name
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE Families SET Name = @name, TimeZone = @zone, UpdatedAtUtc = @now WHERE Id = @id`,
		sql.Named("name", familyName), sql.Named("zone", timeZone), sql.Named("now", now), sql.Named("id", familyID))
	return err
}

func (s *SQLStore) ListChildren(ctx context.Context, familyID string) ([]Child, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT CONVERT(varchar(36), Id), CONVERT(varchar(36), FamilyId), Name,
			CONVERT(char(10), DateOfBirth, 23), Gender, IsActive
		FROM Children
		WHERE FamilyId = @family AND IsActive = 1
		ORDER BY CreatedAtUtc`, sql.Named("family", familyID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var children []Child
	for rows.Next() {
		child, err := scanChild(rows)
		if err != nil {
			return nil, err
		}
		children = append(children, child)
	}
	return children, rows.Err()
}

func (s *SQLStore) ChildByID(ctx context.Context, childID string) (Child, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT CONVERT(varchar(36), Id), CONVERT(varchar(36), FamilyId), Name,
			CONVERT(char(10), DateOfBirth, 23), Gender, IsActive
		FROM Children
		WHERE Id = @id`, sql.Named("id", childID))
	child, err := scanChild(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Child{}, ErrNotFound
	}
	return child, err
}

func (s *SQLStore) InsertChild(ctx context.Context, child Child, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO Children (Id, FamilyId, Name, DateOfBirth, Gender, CreatedAtUtc, UpdatedAtUtc, IsActive)
		VALUES (@id, @family, @name, @dob, @gender, @now, @now, @active)`,
		sql.Named("id", child.ID),
		sql.Named("family", child.FamilyID),
		sql.Named("name", child.Name),
		sql.Named("dob", child.DateOfBirth),
		sql.Named("gender", nullableString(child.Gender)),
		sql.Named("now", now),
		sql.Named("active", child.IsActive),
	)
	return err
}

func (s *SQLStore) UpdateChild(ctx context.Context, child Child, now time.Time) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE Children
		SET Name = @name, DateOfBirth = @dob, Gender = @gender, IsActive = @active, UpdatedAtUtc = @now
		WHERE Id = @id AND FamilyId = @family`,
		sql.Named("name", child.Name),
		sql.Named("dob", child.DateOfBirth),
		sql.Named("gender", nullableString(child.Gender)),
		sql.Named("active", child.IsActive),
		sql.Named("now", now),
		sql.Named("id", child.ID),
		sql.Named("family", child.FamilyID),
	)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) ListInterests(ctx context.Context, childID string) ([]Interest, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT CONVERT(varchar(36), Id), CONVERT(varchar(36), ChildId), Name, IsActive
		FROM ChildInterests
		WHERE ChildId = @child
		ORDER BY CreatedAtUtc`, sql.Named("child", childID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var interests []Interest
	for rows.Next() {
		var interest Interest
		if err := rows.Scan(&interest.ID, &interest.ChildID, &interest.Name, &interest.IsActive); err != nil {
			return nil, err
		}
		interest.ID = strings.ToLower(interest.ID)
		interest.ChildID = strings.ToLower(interest.ChildID)
		interests = append(interests, interest)
	}
	return interests, rows.Err()
}

func (s *SQLStore) InterestByID(ctx context.Context, interestID string) (Interest, error) {
	var interest Interest
	err := s.db.QueryRowContext(ctx, `
		SELECT CONVERT(varchar(36), Id), CONVERT(varchar(36), ChildId), Name, IsActive
		FROM ChildInterests WHERE Id = @id`, sql.Named("id", interestID)).Scan(
		&interest.ID, &interest.ChildID, &interest.Name, &interest.IsActive,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Interest{}, ErrNotFound
	}
	if err != nil {
		return Interest{}, err
	}
	interest.ID = strings.ToLower(interest.ID)
	interest.ChildID = strings.ToLower(interest.ChildID)
	return interest, nil
}

func (s *SQLStore) InsertInterest(ctx context.Context, interest Interest, normalized string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO ChildInterests (Id, ChildId, Name, NormalizedName, IsActive, CreatedAtUtc)
		VALUES (@id, @child, @name, @normalized, @active, @now)`,
		sql.Named("id", interest.ID),
		sql.Named("child", interest.ChildID),
		sql.Named("name", interest.Name),
		sql.Named("normalized", normalized),
		sql.Named("active", interest.IsActive),
		sql.Named("now", now),
	)
	return err
}

func (s *SQLStore) UpdateInterest(ctx context.Context, interest Interest, normalized string) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE ChildInterests
		SET Name = @name, NormalizedName = @normalized, IsActive = @active
		WHERE Id = @id AND ChildId = @child`,
		sql.Named("name", interest.Name),
		sql.Named("normalized", normalized),
		sql.Named("active", interest.IsActive),
		sql.Named("id", interest.ID),
		sql.Named("child", interest.ChildID),
	)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) ListRhythmSlots(ctx context.Context, childID string) ([]RhythmSlot, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT Position, SlotType, LearningWorld, PinnedWeekday
		FROM ChildRhythmSlots
		WHERE ChildId = @child
		ORDER BY Position`, sql.Named("child", childID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slots []RhythmSlot
	for rows.Next() {
		var slot RhythmSlot
		var world sql.NullString
		var weekday sql.NullInt64
		if err := rows.Scan(&slot.Position, &slot.SlotType, &world, &weekday); err != nil {
			return nil, err
		}
		slot.LearningWorld = world.String
		if weekday.Valid {
			day := int(weekday.Int64)
			slot.PinnedWeekday = &day
		}
		slots = append(slots, slot)
	}
	return slots, rows.Err()
}

func (s *SQLStore) ReplaceRhythmSlots(ctx context.Context, childID string, slots []RhythmSlot, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM ChildRhythmSlots WHERE ChildId = @child`, sql.Named("child", childID)); err != nil {
		return err
	}
	for _, slot := range slots {
		var pinned any
		if slot.PinnedWeekday != nil {
			pinned = *slot.PinnedWeekday
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO ChildRhythmSlots (Id, ChildId, Position, SlotType, LearningWorld, PinnedWeekday, UpdatedAtUtc)
			VALUES (@id, @child, @position, @type, @world, @weekday, @now)`,
			sql.Named("id", newID()),
			sql.Named("child", childID),
			sql.Named("position", slot.Position),
			sql.Named("type", slot.SlotType),
			sql.Named("world", nullableString(slot.LearningWorld)),
			sql.Named("weekday", pinned),
			sql.Named("now", now),
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type scanner interface {
	Scan(dest ...any) error
}

func scanChild(row scanner) (Child, error) {
	var child Child
	var gender sql.NullString
	err := row.Scan(&child.ID, &child.FamilyID, &child.Name, &child.DateOfBirth, &gender, &child.IsActive)
	if err != nil {
		return Child{}, err
	}
	child.ID = strings.ToLower(strings.TrimSpace(child.ID))
	child.FamilyID = strings.ToLower(strings.TrimSpace(child.FamilyID))
	child.DateOfBirth = strings.TrimSpace(child.DateOfBirth)
	child.Gender = gender.String
	return child, nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
