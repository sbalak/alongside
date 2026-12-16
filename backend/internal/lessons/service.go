package lessons

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/sbalak/alongside/backend/internal/drawings"
	"github.com/sbalak/alongside/backend/internal/topics"
)

const DefaultLocale = "en"

const (
	defaultMaxAgeMonths         = 12
	defaultFeedbackRefreshCount = 5
)

// Service resolves shared lesson revisions or generates a new one when the current revision is due.
type Service struct {
	store                Store
	topics               TopicLookup
	generator            LessonGenerator
	promptVersion        string
	maxAgeMonths         int
	feedbackRefreshCount int
	now                  func() time.Time
	ink                  *drawings.Service
}

func NewService(store Store, topicLookup TopicLookup, generator LessonGenerator, promptVersion string) *Service {
	if strings.TrimSpace(promptVersion) == "" {
		promptVersion = "v1"
	}
	if generator == nil {
		generator = MockGenerator{}
	}
	return &Service{
		store:                store,
		topics:               topicLookup,
		generator:            generator,
		promptVersion:        promptVersion,
		maxAgeMonths:         defaultMaxAgeMonths,
		feedbackRefreshCount: defaultFeedbackRefreshCount,
		now:                  func() time.Time { return time.Now().UTC() },
	}
}

// SetDrawings attaches one-time ink drawings. Nil leaves lessons as text.
func (s *Service) SetDrawings(ink *drawings.Service) {
	s.ink = ink
}

// SetRefreshPolicy sets how old a current revision may be, and how many families
// can mark it off before the next open writes a new revision. Values below 1 are ignored.
func (s *Service) SetRefreshPolicy(maxAgeMonths, feedbackRefreshCount int) {
	if maxAgeMonths > 0 {
		s.maxAgeMonths = maxAgeMonths
	}
	if feedbackRefreshCount > 0 {
		s.feedbackRefreshCount = feedbackRefreshCount
	}
}

// GetOrGenerate returns the revision this child already explored, or the current one.
// A current revision is rewritten only when it is older than the configured age or enough families marked it off.
// The previous row is kept. If AI fails and a revision exists, that revision is returned with a notice.
func (s *Service) GetOrGenerate(ctx context.Context, topicID, locale string, opt OpenOptions) (Result, error) {
	if strings.TrimSpace(locale) == "" {
		locale = DefaultLocale
	}
	topic, err := s.topics.TopicByID(ctx, topicID)
	if err != nil {
		return Result{}, ErrNotFound
	}

	if pin := strings.TrimSpace(opt.PinnedLessonID); pin != "" && !opt.PreferCurrent {
		pinned, found, err := s.store.GetByID(ctx, pin)
		if err != nil {
			return Result{}, err
		}
		if found && strings.EqualFold(pinned.TopicID, topic.ID) {
			latest, hasLatest, err := s.store.Latest(ctx, topic.ID, topic.AgeWindow, locale)
			if err != nil {
				return Result{}, err
			}
			return s.withDrawing(ctx, topic, Result{
				Lesson:         pinned,
				FromCache:      true,
				NewerAvailable: hasLatest && !strings.EqualFold(latest.ID, pinned.ID),
			}), nil
		}
	}

	var out Result
	err = s.store.WithLock(ctx, lessonLockKey(topic.ID, topic.AgeWindow, locale), func(ctx context.Context) error {
		var lockErr error
		out, lockErr = s.generateCurrent(ctx, topic, locale)
		if lockErr != nil {
			return lockErr
		}
		out = s.withDrawing(ctx, topic, out)
		return nil
	})
	return out, err
}

// generateCurrent returns the saved revision or writes one. The caller holds the lesson lock.
func (s *Service) generateCurrent(ctx context.Context, topic topics.Topic, locale string) (Result, error) {
	now := s.now()
	cached, found, err := s.store.Latest(ctx, topic.ID, topic.AgeWindow, locale)
	if err != nil {
		return Result{}, err
	}
	off := 0
	if found {
		off, err = s.store.ContentOffCount(ctx, cached.ID)
		if err != nil {
			return Result{}, err
		}
	}
	due := !found || isStale(cached.GeneratedAt, now, s.maxAgeMonths) || off >= s.feedbackRefreshCount
	if found && !due {
		return Result{Lesson: cached, FromCache: true}, nil
	}

	content, err := s.generator.GenerateLesson(ctx, GenerationInput{
		Topic:         topic,
		AgeBand:       topic.AgeWindow,
		Locale:        locale,
		PromptVersion: s.promptVersion,
	})
	if err != nil {
		slog.Warn("lesson generation failed", "provider", s.generator.ProviderName(), "has_revision", found, "err", err.Error())
		if found {
			return staleResult(cached), nil
		}
		return Result{}, err
	}
	if err := content.Validate(); err != nil {
		if found {
			return staleResult(cached), nil
		}
		return Result{}, err
	}

	stored, err := s.insert(ctx, topic, locale, content, now)
	if err != nil {
		return Result{}, err
	}
	return Result{Lesson: stored, FromCache: false}, nil
}

// Refresh forces regeneration of the shared cached lesson (intended for dev/admin use).
func (s *Service) Refresh(ctx context.Context, topicID, locale string) (Result, error) {
	if strings.TrimSpace(locale) == "" {
		locale = DefaultLocale
	}
	topic, err := s.topics.TopicByID(ctx, topicID)
	if err != nil {
		return Result{}, ErrNotFound
	}
	var out Result
	err = s.store.WithLock(ctx, lessonLockKey(topic.ID, topic.AgeWindow, locale), func(ctx context.Context) error {
		content, genErr := s.generator.GenerateLesson(ctx, GenerationInput{
			Topic:         topic,
			AgeBand:       topic.AgeWindow,
			Locale:        locale,
			PromptVersion: s.promptVersion,
		})
		if genErr != nil {
			return genErr
		}
		if genErr = content.Validate(); genErr != nil {
			return genErr
		}
		stored, genErr := s.insert(ctx, topic, locale, content, s.now())
		if genErr != nil {
			return genErr
		}
		out = s.withDrawing(ctx, topic, Result{Lesson: stored, FromCache: false})
		return nil
	})
	return out, err
}

func lessonLockKey(topicID, ageBand, locale string) string {
	return "lesson:" + strings.ToLower(strings.TrimSpace(topicID)) + ":" + strings.TrimSpace(ageBand) + ":" + strings.TrimSpace(locale)
}

func (s *Service) insert(ctx context.Context, topic topics.Topic, locale string, content Content, now time.Time) (TopicLesson, error) {
	return s.store.Insert(ctx, TopicLesson{
		ID:                 newID(),
		TopicID:            topic.ID,
		AgeBand:            topic.AgeWindow,
		Locale:             locale,
		PromptVersion:      s.promptVersion,
		Content:            content,
		GeneratedAt:        now,
		UpdatedAt:          now,
		GenerationProvider: s.generator.ProviderName(),
		GenerationModel:    s.generator.ModelName(),
	})
}

func (s *Service) withDrawing(ctx context.Context, topic topics.Topic, result Result) Result {
	if s.ink == nil {
		return result
	}
	if fresh, err := s.topics.TopicByID(ctx, topic.ID); err == nil {
		topic = fresh
	}
	png, err := s.ink.Ensure(ctx, topic, activityNote(result.Lesson.Content.Activity))
	if err != nil {
		slog.Warn("ink drawing", "topic", topic.ID, "outcome", "failed", "err", err.Error())
		return result
	}
	result.DrawingPNG = png
	return result
}

func activityNote(activity Activity) string {
	parts := []string{
		activity.Name,
		strings.Join(activity.Materials, ", "),
		strings.Join(activity.Steps, " "),
		activity.WhatToNotice,
	}
	var kept []string
	for _, part := range parts {
		part = strings.Join(strings.Fields(part), " ")
		if part != "" {
			kept = append(kept, part)
		}
	}
	note := strings.Join(kept, ". ")
	if len(note) > 500 {
		note = note[:500]
	}
	return note
}

func staleResult(cached TopicLesson) Result {
	return Result{
		Lesson:    cached,
		FromCache: true,
		Stale:     true,
		Notice:    "Showing an earlier version of this lesson while refresh is unavailable.",
	}
}

// isStale returns true when generatedAt is more than maxAgeMonths calendar months before now.
func isStale(generatedAt, now time.Time, maxAgeMonths int) bool {
	if maxAgeMonths < 1 {
		maxAgeMonths = defaultMaxAgeMonths
	}
	return generatedAt.AddDate(0, maxAgeMonths, 0).Before(now)
}

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
