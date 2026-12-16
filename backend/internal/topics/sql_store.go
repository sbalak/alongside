package topics

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/sbalak/alongside/backend/internal/family"
)

type sqlDB interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// SQLStore persists topics and child events in SQL Server.
type SQLStore struct {
	db sqlDB
}

// NewSQLStore returns a SQL-backed topic store.
func NewSQLStore(db sqlDB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) UpsertTopic(ctx context.Context, topic Topic, now time.Time) error {
	if topic.ID == "" {
		topic.ID = newID()
	}
	if topic.Status == "" {
		topic.Status = StatusApproved
	}
	_, err := s.db.ExecContext(ctx, `
		IF EXISTS (SELECT 1 FROM Topics WHERE Slug = @slug)
			UPDATE Topics
			SET AgeWindow = @window,
			    LearningWorld = @world,
			    Subject = @subject,
			    Title = @title,
			    Summary = @summary,
			    WhyReal = @whyReal,
			    WhatToNotice = @whatToNotice,
			    IsActive = @active,
			    Status = @status,
			    GenerationProvider = @provider,
			    GenerationModel = @model,
			    GeneratedAtUtc = @generatedAt,
			    UpdatedAtUtc = @now
			WHERE Slug = @slug
		ELSE
			INSERT INTO Topics (Id, Slug, AgeWindow, LearningWorld, Subject, Title, Summary, WhyReal, WhatToNotice, IsActive, Status, GenerationProvider, GenerationModel, GeneratedAtUtc, CreatedAtUtc, UpdatedAtUtc)
			VALUES (@id, @slug, @window, @world, @subject, @title, @summary, @whyReal, @whatToNotice, @active, @status, @provider, @model, @generatedAt, @now, @now)`,
		sql.Named("id", topic.ID),
		sql.Named("slug", topic.Slug),
		sql.Named("window", topic.AgeWindow),
		sql.Named("world", topic.LearningWorld),
		sql.Named("subject", topic.Subject),
		sql.Named("title", topic.Title),
		sql.Named("summary", topic.Summary),
		sql.Named("whyReal", nullableString(topic.WhyReal)),
		sql.Named("whatToNotice", nullableString(topic.WhatToNotice)),
		sql.Named("active", topic.IsActive),
		sql.Named("status", topic.Status),
		sql.Named("provider", nullableString(topic.GenerationProvider)),
		sql.Named("model", nullableString(topic.GenerationModel)),
		sql.Named("generatedAt", nullableTime(topic.GeneratedAt)),
		sql.Named("now", now),
	)
	return err
}

func (s *SQLStore) ListActiveByWindow(ctx context.Context, ageWindow string) ([]Topic, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT CONVERT(varchar(36), Id), Slug, AgeWindow, LearningWorld, Subject, Title, Summary, WhyReal, WhatToNotice, IsActive,
		       Status, GenerationProvider, GenerationModel, GeneratedAtUtc, InkDrawingStatus, InkDrawingBlob
		FROM Topics
		WHERE IsActive = 1 AND Status = @approved AND AgeWindow = @window
		ORDER BY Slug`,
		sql.Named("approved", StatusApproved),
		sql.Named("window", ageWindow),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Topic
	for rows.Next() {
		t, err := scanTopic(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *SQLStore) TopicByID(ctx context.Context, topicID string) (Topic, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT CONVERT(varchar(36), Id), Slug, AgeWindow, LearningWorld, Subject, Title, Summary, WhyReal, WhatToNotice, IsActive,
		       Status, GenerationProvider, GenerationModel, GeneratedAtUtc, InkDrawingStatus, InkDrawingBlob
		FROM Topics
		WHERE Id = @id`, sql.Named("id", topicID))
	t, err := scanTopic(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Topic{}, family.ErrNotFound
	}
	return t, err
}

func (s *SQLStore) SaveInkDrawing(ctx context.Context, topicID, status, blob string) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE Topics
		SET InkDrawingStatus = @status,
		    InkDrawingBlob = @blob,
		    UpdatedAtUtc = SYSUTCDATETIME()
		WHERE Id = @id`,
		sql.Named("status", status),
		sql.Named("blob", nullableString(blob)),
		sql.Named("id", topicID),
	)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return family.ErrNotFound
	}
	return nil
}

func (s *SQLStore) ListChildEvents(ctx context.Context, childID string) ([]Event, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT CONVERT(varchar(36), Id), CONVERT(varchar(36), ChildId), CONVERT(varchar(36), TopicId),
		       CONVERT(char(10), LocalDate, 23), EventType, ReasonNote, CONVERT(varchar(36), LessonId), CreatedAtUtc
		FROM ChildTopicEvents
		WHERE ChildId = @child
		ORDER BY CreatedAtUtc ASC`, sql.Named("child", childID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Event
	for rows.Next() {
		var ev Event
		var note sql.NullString
		var lessonID sql.NullString
		if err := rows.Scan(&ev.ID, &ev.ChildID, &ev.TopicID, &ev.LocalDate, &ev.EventType, &note, &lessonID, &ev.CreatedAt); err != nil {
			return nil, err
		}
		ev.ID = strings.ToLower(strings.TrimSpace(ev.ID))
		ev.ChildID = strings.ToLower(strings.TrimSpace(ev.ChildID))
		ev.TopicID = strings.ToLower(strings.TrimSpace(ev.TopicID))
		ev.LocalDate = strings.TrimSpace(ev.LocalDate)
		ev.ReasonNote = note.String
		ev.LessonID = strings.ToLower(strings.TrimSpace(lessonID.String))
		out = append(out, ev)
	}
	return out, rows.Err()
}

func (s *SQLStore) InsertEvent(ctx context.Context, event Event) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO ChildTopicEvents (Id, ChildId, TopicId, LocalDate, EventType, ReasonNote, LessonId, CreatedAtUtc)
		VALUES (@id, @child, @topic, @localDate, @type, @note, @lesson, @now)`,
		sql.Named("id", event.ID),
		sql.Named("child", event.ChildID),
		sql.Named("topic", event.TopicID),
		sql.Named("localDate", event.LocalDate),
		sql.Named("type", event.EventType),
		sql.Named("note", nullableString(event.ReasonNote)),
		sql.Named("lesson", nullableString(event.LessonID)),
		sql.Named("now", event.CreatedAt),
	)
	return err
}

type scanner interface {
	Scan(dest ...any) error
}

func scanTopic(row scanner) (Topic, error) {
	var t Topic
	var whyReal, whatToNotice, provider, model, inkStatus, inkBlob sql.NullString
	var generatedAt sql.NullTime
	err := row.Scan(
		&t.ID, &t.Slug, &t.AgeWindow, &t.LearningWorld, &t.Subject, &t.Title, &t.Summary, &whyReal, &whatToNotice, &t.IsActive,
		&t.Status, &provider, &model, &generatedAt, &inkStatus, &inkBlob,
	)
	if err != nil {
		return Topic{}, err
	}
	t.ID = strings.ToLower(strings.TrimSpace(t.ID))
	t.WhyReal = whyReal.String
	t.WhatToNotice = whatToNotice.String
	if t.Status == "" {
		t.Status = StatusApproved
	}
	t.GenerationProvider = provider.String
	t.GenerationModel = model.String
	t.InkDrawingStatus = inkStatus.String
	if t.InkDrawingStatus == "" {
		t.InkDrawingStatus = InkPending
	}
	t.InkDrawingBlob = inkBlob.String
	if generatedAt.Valid {
		value := generatedAt.Time
		t.GeneratedAt = &value
	}
	return t, nil
}

func nullableString(v string) any {
	if v == "" {
		return nil
	}
	return v
}

func nullableTime(v *time.Time) any {
	if v == nil {
		return nil
	}
	return *v
}
