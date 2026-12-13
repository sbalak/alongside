package lessons

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

const DefaultLocale = "en"

// Service resolves cached shared lessons or generates and caches them on first open.
type Service struct {
	store         Store
	topics        TopicLookup
	generator     LessonGenerator
	promptVersion string
	now           func() time.Time
}

func NewService(store Store, topicLookup TopicLookup, generator LessonGenerator, promptVersion string) *Service {
	if strings.TrimSpace(promptVersion) == "" {
		promptVersion = "v1"
	}
	if generator == nil {
		generator = MockGenerator{}
	}
	return &Service{
		store:         store,
		topics:        topicLookup,
		generator:     generator,
		promptVersion: promptVersion,
		now:           func() time.Time { return time.Now().UTC() },
	}
}

// GetOrGenerate returns a cached lesson if fresh (<= 6 calendar months), or generates and saves one.
// If AI fails and stale content exists, returns the stale content with a non-blocking notice.
func (s *Service) GetOrGenerate(ctx context.Context, topicID, locale string) (Result, error) {
	if strings.TrimSpace(locale) == "" {
		locale = DefaultLocale
	}
	topic, err := s.topics.TopicByID(ctx, topicID)
	if err != nil {
		return Result{}, ErrNotFound
	}

	now := s.now()
	cached, found, err := s.store.GetByKey(ctx, topic.ID, topic.AgeWindow, locale, s.promptVersion)
	if err != nil {
		return Result{}, err
	}
	if found && !isStale(cached.GeneratedAt, now) {
		return Result{Lesson: cached, FromCache: true}, nil
	}

	content, err := s.generator.GenerateLesson(ctx, GenerationInput{
		Topic:         topic,
		AgeBand:       topic.AgeWindow,
		Locale:        locale,
		PromptVersion: s.promptVersion,
	})
	if err != nil {
		slog.Warn("lesson generation failed", "provider", s.generator.ProviderName(), "has_stale_cache", found, "err", err.Error())
		if found {
			return Result{
				Lesson:    cached,
				FromCache: true,
				Stale:     true,
				Notice:    "Showing an earlier version of this lesson while refresh is unavailable.",
			}, nil
		}
		return Result{}, err
	}
	if err := content.Validate(); err != nil {
		if found {
			return Result{
				Lesson:    cached,
				FromCache: true,
				Stale:     true,
				Notice:    "Showing an earlier version of this lesson while refresh is unavailable.",
			}, nil
		}
		return Result{}, err
	}

	stored, err := s.store.Upsert(ctx, TopicLesson{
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
	content, err := s.generator.GenerateLesson(ctx, GenerationInput{
		Topic:         topic,
		AgeBand:       topic.AgeWindow,
		Locale:        locale,
		PromptVersion: s.promptVersion,
	})
	if err != nil {
		return Result{}, err
	}
	if err := content.Validate(); err != nil {
		return Result{}, err
	}
	now := s.now()
	stored, err := s.store.Upsert(ctx, TopicLesson{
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
	if err != nil {
		return Result{}, err
	}
	return Result{Lesson: stored, FromCache: false}, nil
}

// isStale returns true when generatedAt is more than 6 calendar months before now.
func isStale(generatedAt, now time.Time) bool {
	return generatedAt.AddDate(0, 6, 0).Before(now)
}

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
