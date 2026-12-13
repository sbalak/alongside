package journal

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

type sqlDB interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// SQLStore persists JournalEntries and queries explored topics in SQL Server.
type SQLStore struct {
	db sqlDB
}

func NewSQLStore(db sqlDB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) ListEntries(ctx context.Context, childID string, limit, offset int) ([]Entry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT CONVERT(VARCHAR(36), j.Id),
		       CONVERT(VARCHAR(36), j.ChildId),
		       CONVERT(VARCHAR(36), j.TopicId),
		       ISNULL(t.Title, N''),
		       CONVERT(VARCHAR(10), j.SessionDate, 23),
		       ISNULL(j.Title, N''),
		       ISNULL(j.ChildQuestions, N''),
		       ISNULL(j.InterestingMoment, N''),
		       ISNULL(j.Discovery, N''),
		       ISNULL(j.ActivityNotes, N''),
		       ISNULL(j.WhatSurprisedUs, N''),
		       ISNULL(j.ParentReflection, N''),
		       ISNULL(j.NextQuestion, N''),
		       j.CreatedAtUtc,
		       j.UpdatedAtUtc
		FROM dbo.JournalEntries j
		LEFT JOIN dbo.Topics t ON t.Id = j.TopicId
		WHERE j.ChildId = @p1
		ORDER BY j.SessionDate DESC, j.CreatedAtUtc DESC
		OFFSET @p2 ROWS FETCH NEXT @p3 ROWS ONLY
	`, childID, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Entry
	for rows.Next() {
		var e Entry
		var topicID sql.NullString
		if err := rows.Scan(
			&e.ID, &e.ChildID, &topicID, &e.TopicTitle, &e.SessionDate,
			&e.Title, &e.ChildQuestions, &e.InterestingMoment, &e.Discovery,
			&e.ActivityNotes, &e.WhatSurprisedUs, &e.ParentReflection, &e.NextQuestion,
			&e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, err
		}
		e.ID = strings.ToLower(e.ID)
		e.ChildID = strings.ToLower(e.ChildID)
		e.TopicID = strings.ToLower(topicID.String)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *SQLStore) GetEntry(ctx context.Context, childID, entryID string) (Entry, error) {
	var e Entry
	var topicID sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT CONVERT(VARCHAR(36), j.Id),
		       CONVERT(VARCHAR(36), j.ChildId),
		       CONVERT(VARCHAR(36), j.TopicId),
		       ISNULL(t.Title, N''),
		       CONVERT(VARCHAR(10), j.SessionDate, 23),
		       ISNULL(j.Title, N''),
		       ISNULL(j.ChildQuestions, N''),
		       ISNULL(j.InterestingMoment, N''),
		       ISNULL(j.Discovery, N''),
		       ISNULL(j.ActivityNotes, N''),
		       ISNULL(j.WhatSurprisedUs, N''),
		       ISNULL(j.ParentReflection, N''),
		       ISNULL(j.NextQuestion, N''),
		       j.CreatedAtUtc,
		       j.UpdatedAtUtc
		FROM dbo.JournalEntries j
		LEFT JOIN dbo.Topics t ON t.Id = j.TopicId
		WHERE j.ChildId = @p1 AND j.Id = @p2
	`, childID, entryID).Scan(
		&e.ID, &e.ChildID, &topicID, &e.TopicTitle, &e.SessionDate,
		&e.Title, &e.ChildQuestions, &e.InterestingMoment, &e.Discovery,
		&e.ActivityNotes, &e.WhatSurprisedUs, &e.ParentReflection, &e.NextQuestion,
		&e.CreatedAt, &e.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Entry{}, ErrNotFound
	}
	if err != nil {
		return Entry{}, err
	}
	e.ID = strings.ToLower(e.ID)
	e.ChildID = strings.ToLower(e.ChildID)
	e.TopicID = strings.ToLower(topicID.String)
	return e, nil
}

func (s *SQLStore) CreateEntry(ctx context.Context, entry Entry) (Entry, error) {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO dbo.JournalEntries (
			Id, ChildId, TopicId, SessionDate, Title,
			ChildQuestions, InterestingMoment, Discovery, ActivityNotes,
			WhatSurprisedUs, ParentReflection, NextQuestion,
			CreatedAtUtc, UpdatedAtUtc
		)
		VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, @p9, @p10, @p11, @p12, @p13, @p14)
	`, entry.ID, entry.ChildID, nullUUID(entry.TopicID), entry.SessionDate,
		nullStr(entry.Title), nullStr(entry.ChildQuestions), nullStr(entry.InterestingMoment),
		nullStr(entry.Discovery), nullStr(entry.ActivityNotes), nullStr(entry.WhatSurprisedUs),
		nullStr(entry.ParentReflection), nullStr(entry.NextQuestion),
		entry.CreatedAt, entry.UpdatedAt)
	if err != nil {
		return Entry{}, err
	}
	return s.GetEntry(ctx, entry.ChildID, entry.ID)
}

func (s *SQLStore) UpdateEntry(ctx context.Context, entry Entry) (Entry, error) {
	res, err := s.db.ExecContext(ctx, `
		UPDATE dbo.JournalEntries
		SET SessionDate = @p3,
		    Title = @p4,
		    ChildQuestions = @p5,
		    InterestingMoment = @p6,
		    Discovery = @p7,
		    ActivityNotes = @p8,
		    WhatSurprisedUs = @p9,
		    ParentReflection = @p10,
		    NextQuestion = @p11,
		    UpdatedAtUtc = @p12
		WHERE ChildId = @p1 AND Id = @p2
	`, entry.ChildID, entry.ID, entry.SessionDate,
		nullStr(entry.Title), nullStr(entry.ChildQuestions), nullStr(entry.InterestingMoment),
		nullStr(entry.Discovery), nullStr(entry.ActivityNotes), nullStr(entry.WhatSurprisedUs),
		nullStr(entry.ParentReflection), nullStr(entry.NextQuestion), entry.UpdatedAt)
	if err != nil {
		return Entry{}, err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return Entry{}, ErrNotFound
	}
	return s.GetEntry(ctx, entry.ChildID, entry.ID)
}

func (s *SQLStore) DeleteEntry(ctx context.Context, childID, entryID string) error {
	res, err := s.db.ExecContext(ctx, `
		DELETE FROM dbo.JournalEntries
		WHERE ChildId = @p1 AND Id = @p2
	`, childID, entryID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) ListExploredTopics(ctx context.Context, childID string, limit, offset int) ([]ExploredTopic, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT CONVERT(VARCHAR(36), t.Id),
		       t.Title,
		       t.LearningWorld,
		       t.Subject,
		       t.AgeWindow,
		       t.Summary,
		       CONVERT(VARCHAR(10), e.LocalDate, 23),
		       e.CreatedAtUtc
		FROM dbo.ChildTopicEvents e
		JOIN dbo.Topics t ON t.Id = e.TopicId
		WHERE e.ChildId = @p1 AND e.EventType = 'explored'
		ORDER BY e.LocalDate DESC, e.CreatedAtUtc DESC
		OFFSET @p2 ROWS FETCH NEXT @p3 ROWS ONLY
	`, childID, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ExploredTopic
	for rows.Next() {
		var item ExploredTopic
		var exploredAt time.Time
		if err := rows.Scan(
			&item.TopicID, &item.Title, &item.LearningWorld, &item.Subject,
			&item.AgeWindow, &item.Summary, &item.LocalDate, &exploredAt,
		); err != nil {
			return nil, err
		}
		item.TopicID = strings.ToLower(item.TopicID)
		item.ExploredAt = exploredAt
		out = append(out, item)
	}
	return out, rows.Err()
}

func nullStr(s string) sql.NullString {
	if strings.TrimSpace(s) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func nullUUID(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}
