// Package topics manages the shared topic catalogue and per-child daily suggestions.
package topics

import (
	"context"
	"time"
)

const (
	EventSuggested     = "suggested"
	EventExplored      = "explored"
	EventTooAdvanced   = "too_advanced"
	EventTooEasy       = "too_easy"
	EventAlreadyKnows  = "already_knows"
	EventDeferred      = "deferred"
	EventReplaced      = "replaced"
	EventNotInterested = "not_interested"
	// Calm parent reflections after explore — not skips; do not clear Today's active topic.
	EventResponseEngaged  = "response_engaged"
	EventResponseRestless = "response_restless"
	EventResponseUnmoved  = "response_unmoved"
	// Optional content note. It does not skip the topic. Enough of these can refresh a lesson for the next family.
	EventContentOff = "content_off"
)

const (
	StatusDraft    = "draft"
	StatusApproved = "approved"
	StatusRejected = "rejected"
)

const (
	// InkPending means this topic has not been considered for a drawing yet.
	InkPending = "pending"
	// InkSkipped means the real thing is already in the room, so no drawing is stored.
	InkSkipped = "skipped"
	// InkStored means InkDrawingBlob names a private PNG for this topic.
	InkStored = "stored"
)

// Topic is one catalogue item shared across all families.
// Today only serves StatusApproved with IsActive true.
type Topic struct {
	ID                 string
	Slug               string
	AgeWindow          string
	LearningWorld      string
	Subject            string
	Title              string
	Summary            string
	WhyReal            string
	WhatToNotice       string
	IsActive           bool
	Status             string
	GenerationProvider string
	GenerationModel    string
	GeneratedAt        *time.Time
	// InkDrawingStatus is pending, skipped, or stored.
	InkDrawingStatus string
	// InkDrawingBlob is the private blob name when InkDrawingStatus is stored.
	InkDrawingBlob string
}

// Event is a per-child suggestion or parent response on a topic.
type Event struct {
	ID         string
	ChildID    string
	TopicID    string
	LocalDate  string
	EventType  string
	ReasonNote string
	LessonID   string
	CreatedAt  time.Time
}

// DailySuggestion is what Today returns for a child on their family's local date.
type DailySuggestion struct {
	LocalDate     string
	AgeWindow     string
	Topic         *Topic
	Explored      bool
	DeferredToday bool
	Exhausted     bool
}

// Store persists topics and child topic events.
type Store interface {
	UpsertTopic(ctx context.Context, topic Topic, now time.Time) error
	ListActiveByWindow(ctx context.Context, ageWindow string) ([]Topic, error)
	TopicByID(ctx context.Context, topicID string) (Topic, error)
	ListChildEvents(ctx context.Context, childID string) ([]Event, error)
	InsertEvent(ctx context.Context, event Event) error
	// SaveInkDrawing records a one-time drawing decision for a topic.
	// blob is empty unless status is InkStored.
	SaveInkDrawing(ctx context.Context, topicID, status, blob string) error
}
