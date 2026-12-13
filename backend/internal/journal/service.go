package journal

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"
	"time"

	"github.com/sbalak/alongside/backend/internal/family"
)

type childOwner interface {
	GetChild(ctx context.Context, userID, childID string) (family.Child, error)
}

// Service enforces family ownership on every journal and journey operation.
type Service struct {
	store  Store
	owners childOwner
	now    func() time.Time
}

func NewService(store Store, owners childOwner) *Service {
	return &Service{
		store:  store,
		owners: owners,
		now:    func() time.Time { return time.Now().UTC() },
	}
}

func clampPage(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

func (s *Service) Journey(ctx context.Context, userID, childID string, limit, offset int) (Journey, error) {
	if _, err := s.owners.GetChild(ctx, userID, childID); err != nil {
		return Journey{}, ErrNotFound
	}
	limit, offset = clampPage(limit, offset)
	entries, err := s.store.ListEntries(ctx, childID, limit, offset)
	if err != nil {
		return Journey{}, err
	}
	explored, err := s.store.ListExploredTopics(ctx, childID, limit, offset)
	if err != nil {
		return Journey{}, err
	}
	return Journey{Entries: entries, ExploredTopics: explored}, nil
}

func (s *Service) ListEntries(ctx context.Context, userID, childID string, limit, offset int) ([]Entry, error) {
	if _, err := s.owners.GetChild(ctx, userID, childID); err != nil {
		return nil, ErrNotFound
	}
	limit, offset = clampPage(limit, offset)
	return s.store.ListEntries(ctx, childID, limit, offset)
}

func (s *Service) GetEntry(ctx context.Context, userID, childID, entryID string) (Entry, error) {
	if _, err := s.owners.GetChild(ctx, userID, childID); err != nil {
		return Entry{}, ErrNotFound
	}
	return s.store.GetEntry(ctx, childID, entryID)
}

func (s *Service) CreateEntry(ctx context.Context, userID, childID string, input CreateInput) (Entry, error) {
	if _, err := s.owners.GetChild(ctx, userID, childID); err != nil {
		return Entry{}, ErrNotFound
	}
	now := s.now()
	sessionDate := strings.TrimSpace(input.SessionDate)
	if sessionDate == "" {
		sessionDate = now.Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", sessionDate); err != nil {
		return Entry{}, fmt.Errorf("%w: sessionDate must be YYYY-MM-DD", ErrValidation)
	}

	entry := Entry{
		ID:                newID(),
		ChildID:           strings.ToLower(childID),
		TopicID:           strings.ToLower(strings.TrimSpace(input.TopicID)),
		SessionDate:       sessionDate,
		Title:             strings.TrimSpace(input.Title),
		ChildQuestions:    strings.TrimSpace(input.ChildQuestions),
		InterestingMoment: strings.TrimSpace(input.InterestingMoment),
		Discovery:         strings.TrimSpace(input.Discovery),
		ActivityNotes:     strings.TrimSpace(input.ActivityNotes),
		WhatSurprisedUs:   strings.TrimSpace(input.WhatSurprisedUs),
		ParentReflection:  strings.TrimSpace(input.ParentReflection),
		NextQuestion:      strings.TrimSpace(input.NextQuestion),
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if !hasAnyContent(entry) {
		return Entry{}, fmt.Errorf("%w: add at least a title or one note to save a memory", ErrValidation)
	}
	return s.store.CreateEntry(ctx, entry)
}

func (s *Service) UpdateEntry(ctx context.Context, userID, childID, entryID string, input UpdateInput) (Entry, error) {
	if _, err := s.owners.GetChild(ctx, userID, childID); err != nil {
		return Entry{}, ErrNotFound
	}
	existing, err := s.store.GetEntry(ctx, childID, entryID)
	if err != nil {
		return Entry{}, err
	}
	if input.SessionDate != nil {
		d := strings.TrimSpace(*input.SessionDate)
		if _, err := time.Parse("2006-01-02", d); err != nil {
			return Entry{}, fmt.Errorf("%w: sessionDate must be YYYY-MM-DD", ErrValidation)
		}
		existing.SessionDate = d
	}
	if input.Title != nil {
		existing.Title = strings.TrimSpace(*input.Title)
	}
	if input.ChildQuestions != nil {
		existing.ChildQuestions = strings.TrimSpace(*input.ChildQuestions)
	}
	if input.InterestingMoment != nil {
		existing.InterestingMoment = strings.TrimSpace(*input.InterestingMoment)
	}
	if input.Discovery != nil {
		existing.Discovery = strings.TrimSpace(*input.Discovery)
	}
	if input.ActivityNotes != nil {
		existing.ActivityNotes = strings.TrimSpace(*input.ActivityNotes)
	}
	if input.WhatSurprisedUs != nil {
		existing.WhatSurprisedUs = strings.TrimSpace(*input.WhatSurprisedUs)
	}
	if input.ParentReflection != nil {
		existing.ParentReflection = strings.TrimSpace(*input.ParentReflection)
	}
	if input.NextQuestion != nil {
		existing.NextQuestion = strings.TrimSpace(*input.NextQuestion)
	}
	if !hasAnyContent(existing) {
		return Entry{}, fmt.Errorf("%w: add at least a title or one note to save a memory", ErrValidation)
	}
	existing.UpdatedAt = s.now()
	return s.store.UpdateEntry(ctx, existing)
}

func (s *Service) DeleteEntry(ctx context.Context, userID, childID, entryID string) error {
	if _, err := s.owners.GetChild(ctx, userID, childID); err != nil {
		return ErrNotFound
	}
	return s.store.DeleteEntry(ctx, childID, entryID)
}

func hasAnyContent(e Entry) bool {
	return e.Title != "" ||
		e.ChildQuestions != "" ||
		e.InterestingMoment != "" ||
		e.Discovery != "" ||
		e.ActivityNotes != "" ||
		e.WhatSurprisedUs != "" ||
		e.ParentReflection != "" ||
		e.NextQuestion != ""
}

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
