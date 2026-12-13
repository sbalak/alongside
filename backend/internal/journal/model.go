// Package journal manages private per-child journal entries and the child's chronological journey.
// Journal text is private family data: never log it and never send it to AI providers.
package journal

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrValidation = errors.New("validation error")
)

// Entry is one parent-authored memory for a child.
type Entry struct {
	ID                string
	ChildID           string
	TopicID           string
	TopicTitle        string
	SessionDate       string // YYYY-MM-DD
	Title             string
	ChildQuestions    string
	InterestingMoment string
	Discovery         string
	ActivityNotes     string
	WhatSurprisedUs   string
	ParentReflection  string
	NextQuestion      string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// ExploredTopic is a topic the parent marked as explored with this child.
type ExploredTopic struct {
	TopicID       string
	Title         string
	LearningWorld string
	Subject       string
	AgeWindow     string
	Summary       string
	LocalDate     string
	ExploredAt    time.Time
}

// CreateInput holds fields for creating a journal entry.
type CreateInput struct {
	TopicID           string
	SessionDate       string
	Title             string
	ChildQuestions    string
	InterestingMoment string
	Discovery         string
	ActivityNotes     string
	WhatSurprisedUs   string
	ParentReflection  string
	NextQuestion      string
}

// UpdateInput holds fields for updating an existing journal entry.
type UpdateInput struct {
	SessionDate       *string
	Title             *string
	ChildQuestions    *string
	InterestingMoment *string
	Discovery         *string
	ActivityNotes     *string
	WhatSurprisedUs   *string
	ParentReflection  *string
	NextQuestion      *string
}

// Journey combines a child's journal memories and explored topics.
type Journey struct {
	Entries        []Entry
	ExploredTopics []ExploredTopic
}

// Store persists JournalEntries and reads explored topics for a child.
type Store interface {
	ListEntries(ctx context.Context, childID string, limit, offset int) ([]Entry, error)
	GetEntry(ctx context.Context, childID, entryID string) (Entry, error)
	CreateEntry(ctx context.Context, entry Entry) (Entry, error)
	UpdateEntry(ctx context.Context, entry Entry) (Entry, error)
	DeleteEntry(ctx context.Context, childID, entryID string) error
	ListExploredTopics(ctx context.Context, childID string, limit, offset int) ([]ExploredTopic, error)
}
