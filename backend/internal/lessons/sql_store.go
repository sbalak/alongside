package lessons

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type sqlDB interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	Conn(ctx context.Context) (*sql.Conn, error)
}

// SQLStore persists TopicLessons in SQL Server.
type SQLStore struct {
	db sqlDB
}

func NewSQLStore(db sqlDB) *SQLStore {
	return &SQLStore{db: db}
}

const lessonColumns = `
	SELECT CONVERT(VARCHAR(36), Id),
	       CONVERT(VARCHAR(36), TopicId),
	       AgeBand, Locale, PromptVersion, ContentJson,
	       GeneratedAtUtc, UpdatedAtUtc, GenerationProvider, GenerationModel
	FROM dbo.TopicLessons
`

func (s *SQLStore) Latest(ctx context.Context, topicID, ageBand, locale string) (TopicLesson, bool, error) {
	return s.scanOne(ctx, `
		SELECT TOP (1) CONVERT(VARCHAR(36), Id),
		       CONVERT(VARCHAR(36), TopicId),
		       AgeBand, Locale, PromptVersion, ContentJson,
		       GeneratedAtUtc, UpdatedAtUtc, GenerationProvider, GenerationModel
		FROM dbo.TopicLessons
		WHERE TopicId = @p1 AND AgeBand = @p2 AND Locale = @p3
		ORDER BY GeneratedAtUtc DESC
	`, topicID, ageBand, locale)
}

func (s *SQLStore) GetByID(ctx context.Context, lessonID string) (TopicLesson, bool, error) {
	return s.scanOne(ctx, lessonColumns+` WHERE Id = @p1`, lessonID)
}

func (s *SQLStore) Insert(ctx context.Context, lesson TopicLesson) (TopicLesson, error) {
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
	lesson.ID = strings.ToLower(strings.TrimSpace(lesson.ID))
	lesson.TopicID = strings.ToLower(strings.TrimSpace(lesson.TopicID))

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO dbo.TopicLessons (
			Id, TopicId, AgeBand, Locale, PromptVersion,
			ContentJson, GeneratedAtUtc, UpdatedAtUtc, GenerationProvider, GenerationModel
		)
		VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, @p9, @p10)
	`, lesson.ID, lesson.TopicID, lesson.AgeBand, lesson.Locale, lesson.PromptVersion,
		string(raw), lesson.GeneratedAt, lesson.UpdatedAt, nullStr(lesson.GenerationProvider), nullStr(lesson.GenerationModel))
	if err != nil {
		return TopicLesson{}, err
	}
	return lesson, nil
}

// WithLock holds an exclusive SQL Server application lock for key until fn returns.
// The lock is on one connection, so a second API instance waits instead of generating again.
func (s *SQLStore) WithLock(ctx context.Context, key string, fn func(context.Context) error) error {
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	var code int
	err = conn.QueryRowContext(ctx, `
		DECLARE @result int;
		EXEC @result = sp_getapplock
			@Resource = @p1,
			@LockMode = 'Exclusive',
			@LockOwner = 'Session',
			@LockTimeout = 75000;
		SELECT @result;
	`, key).Scan(&code)
	if err != nil {
		return err
	}
	if code < 0 {
		return fmt.Errorf("lesson generation is already in progress")
	}

	defer func() {
		releaseCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = conn.ExecContext(releaseCtx, `
			EXEC sp_releaseapplock @Resource = @p1, @LockOwner = 'Session';
		`, key)
	}()
	return fn(ctx)
}

func (s *SQLStore) ContentOffCount(ctx context.Context, lessonID string) (int, error) {
	lessonID = strings.TrimSpace(lessonID)
	if lessonID == "" {
		return 0, nil
	}
	var n int
	err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(DISTINCT ChildId)
		FROM dbo.ChildTopicEvents
		WHERE LessonId = @p1 AND EventType = N'content_off'
	`, lessonID).Scan(&n)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func (s *SQLStore) scanOne(ctx context.Context, query string, args ...any) (TopicLesson, bool, error) {
	var l TopicLesson
	var contentJSON string
	var provider sql.NullString
	var model sql.NullString
	err := s.db.QueryRowContext(ctx, query, args...).Scan(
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

func nullStr(s string) sql.NullString {
	if strings.TrimSpace(s) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}
