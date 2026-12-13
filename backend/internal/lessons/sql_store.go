package lessons

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type sqlDB interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// SQLStore persists TopicLessons in SQL Server.
type SQLStore struct {
	db sqlDB
}

func NewSQLStore(db sqlDB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) GetByKey(ctx context.Context, topicID, ageBand, locale, promptVersion string) (TopicLesson, bool, error) {
	var l TopicLesson
	var contentJSON string
	var provider sql.NullString
	var model sql.NullString

	err := s.db.QueryRowContext(ctx, `
		SELECT CONVERT(VARCHAR(36), Id),
		       CONVERT(VARCHAR(36), TopicId),
		       AgeBand, Locale, PromptVersion, ContentJson,
		       GeneratedAtUtc, UpdatedAtUtc, GenerationProvider, GenerationModel
		FROM dbo.TopicLessons
		WHERE TopicId = @p1 AND AgeBand = @p2 AND Locale = @p3 AND PromptVersion = @p4
	`, topicID, ageBand, locale, promptVersion).Scan(
		&l.ID, &l.TopicID, &l.AgeBand, &l.Locale, &l.PromptVersion,
		&contentJSON, &l.GeneratedAt, &l.UpdatedAt, &provider, &model,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return TopicLesson{}, false, nil
	}
	if err != nil {
		return TopicLesson{}, false, err
	}
	if err := json.Unmarshal([]byte(contentJSON), &l.Content); err != nil {
		return TopicLesson{}, false, err
	}
	l.ID = strings.ToLower(l.ID)
	l.TopicID = strings.ToLower(l.TopicID)
	l.GenerationProvider = provider.String
	l.GenerationModel = model.String
	return l, true, nil
}

func (s *SQLStore) Upsert(ctx context.Context, lesson TopicLesson) (TopicLesson, error) {
	raw, err := json.Marshal(lesson.Content)
	if err != nil {
		return TopicLesson{}, err
	}
	if lesson.GeneratedAt.IsZero() {
		lesson.GeneratedAt = time.Now().UTC()
	}
	if lesson.UpdatedAt.IsZero() {
		lesson.UpdatedAt = lesson.GeneratedAt
	}

	_, err = s.db.ExecContext(ctx, `
		IF EXISTS (
			SELECT 1 FROM dbo.TopicLessons
			WHERE TopicId = @p2 AND AgeBand = @p3 AND Locale = @p4 AND PromptVersion = @p5
		)
		BEGIN
			UPDATE dbo.TopicLessons
			SET ContentJson = @p6,
			    GeneratedAtUtc = @p7,
			    UpdatedAtUtc = @p8,
			    GenerationProvider = @p9,
			    GenerationModel = @p10
			WHERE TopicId = @p2 AND AgeBand = @p3 AND Locale = @p4 AND PromptVersion = @p5
		END
		ELSE
		BEGIN
			INSERT INTO dbo.TopicLessons (
				Id, TopicId, AgeBand, Locale, PromptVersion,
				ContentJson, GeneratedAtUtc, UpdatedAtUtc, GenerationProvider, GenerationModel
			)
			VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, @p9, @p10)
		END
	`, lesson.ID, lesson.TopicID, lesson.AgeBand, lesson.Locale, lesson.PromptVersion,
		string(raw), lesson.GeneratedAt, lesson.UpdatedAt, nullStr(lesson.GenerationProvider), nullStr(lesson.GenerationModel))
	if err != nil {
		return TopicLesson{}, err
	}

	stored, _, err := s.GetByKey(ctx, lesson.TopicID, lesson.AgeBand, lesson.Locale, lesson.PromptVersion)
	if err != nil {
		return lesson, nil
	}
	return stored, nil
}

func nullStr(s string) sql.NullString {
	if strings.TrimSpace(s) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}
