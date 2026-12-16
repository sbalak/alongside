// Package lessons manages shared AI-generated lesson revisions.
package lessons

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/sbalak/alongside/backend/internal/topics"
)

var (
	ErrNotFound     = errors.New("lesson or topic not found")
	ErrInvalidInput = errors.New("invalid lesson content")
)

// ConversationQuestion is one open-ended prompt for the parent and child.
type ConversationQuestion struct {
	Question               string   `json:"question"`
	PossibleChildResponses []string `json:"possible_child_responses"`
	ParentExplanation      string   `json:"parent_explanation,omitempty"`
}

// Activity is one small practical observation or activity.
type Activity struct {
	Name         string   `json:"name"`
	Materials    []string `json:"materials"`
	Steps        []string `json:"steps"`
	WhatToNotice string   `json:"what_to_notice"`
}

// ParentGuide holds short preparation notes separate from the child's narration.
type ParentGuide struct {
	Say      string `json:"say"`
	Ask      string `json:"ask"`
	Prepare  string `json:"prepare"`
	HowToRun string `json:"how_to_run"`
}

// Section is a scannable WYSIWYG block: heading, short body, and talking-point bullets.
type Section struct {
	Heading string   `json:"heading"`
	Body    string   `json:"body"`
	Bullets []string `json:"bullets"`
}

// Content is the fixed structured JSON lesson contract from PROJECT_SPEC.md section 6.
type Content struct {
	Title                 string                 `json:"title"`
	LearningWorld         string                 `json:"learning_world"`
	Subject               string                 `json:"subject"`
	TopicSummary          string                 `json:"topic_summary"`
	LearningIntention     string                 `json:"learning_intention"`
	OpeningQuestion       string                 `json:"opening_question"`
	PredictionPrompt      string                 `json:"prediction_prompt"`
	Narration             string                 `json:"narration"`
	Sections              []Section              `json:"sections"`
	ConversationQuestions []ConversationQuestion `json:"conversation_questions"`
	EverydayConnection    string                 `json:"everyday_connection"`
	Activity              Activity               `json:"activity"`
	CrossWorldConnections []string               `json:"cross_world_connections"`
	JournalPrompt         string                 `json:"journal_prompt"`
	SafetyGuidance        string                 `json:"safety_guidance"`
	WhatNext              []string               `json:"what_next"`
	ParentGuide           ParentGuide            `json:"parent_guide"`
}

// Validate checks that all required fields of the fixed contract are present.
func (c Content) Validate() error {
	req := map[string]string{
		"title":               c.Title,
		"learning_world":      c.LearningWorld,
		"subject":             c.Subject,
		"topic_summary":       c.TopicSummary,
		"learning_intention":  c.LearningIntention,
		"opening_question":    c.OpeningQuestion,
		"prediction_prompt":   c.PredictionPrompt,
		"narration":           c.Narration,
		"everyday_connection": c.EverydayConnection,
		"journal_prompt":      c.JournalPrompt,
		"safety_guidance":     c.SafetyGuidance,
		"activity.name":       c.Activity.Name,
		"activity.notice":     c.Activity.WhatToNotice,
		"parent_guide.say":    c.ParentGuide.Say,
		"parent_guide.ask":    c.ParentGuide.Ask,
		"parent_guide.how":    c.ParentGuide.HowToRun,
	}
	for k, v := range req {
		if strings.TrimSpace(v) == "" {
			return fmt.Errorf("%w: missing %s", ErrInvalidInput, k)
		}
	}
	if len(c.Sections) < 2 {
		return fmt.Errorf("%w: need at least 2 sections", ErrInvalidInput)
	}
	for i, section := range c.Sections {
		if strings.TrimSpace(section.Heading) == "" {
			return fmt.Errorf("%w: sections[%d].heading is empty", ErrInvalidInput, i)
		}
		if strings.TrimSpace(section.Body) == "" {
			return fmt.Errorf("%w: sections[%d].body is empty", ErrInvalidInput, i)
		}
		if len(section.Bullets) == 0 {
			return fmt.Errorf("%w: sections[%d].bullets is empty", ErrInvalidInput, i)
		}
	}
	if len(c.ConversationQuestions) < 2 {
		return fmt.Errorf("%w: need at least 2 conversation_questions", ErrInvalidInput)
	}
	for i, q := range c.ConversationQuestions {
		if strings.TrimSpace(q.Question) == "" {
			return fmt.Errorf("%w: conversation_questions[%d].question is empty", ErrInvalidInput, i)
		}
	}
	if len(c.Activity.Steps) == 0 {
		return fmt.Errorf("%w: activity.steps is empty", ErrInvalidInput)
	}
	if len(c.CrossWorldConnections) == 0 {
		return fmt.Errorf("%w: cross_world_connections is empty", ErrInvalidInput)
	}
	if len(c.WhatNext) == 0 {
		return fmt.Errorf("%w: what_next is empty", ErrInvalidInput)
	}
	return nil
}

// TopicLesson is one immutable revision of a shared lesson.
type TopicLesson struct {
	ID                 string
	TopicID            string
	AgeBand            string
	Locale             string
	PromptVersion      string
	Content            Content
	GeneratedAt        time.Time
	UpdatedAt          time.Time
	GenerationProvider string
	GenerationModel    string
}

// Result wraps a resolved lesson with cache/staleness metadata.
type Result struct {
	Lesson         TopicLesson
	FromCache      bool
	Stale          bool
	Notice         string
	NewerAvailable bool
	// DrawingPNG is the topic's ink drawing when one is stored. It is empty when the real thing is in the room.
	DrawingPNG []byte
}

// GenerationInput is the non-PII input passed to a LessonGenerator.
// Never includes child names, emails, dates of birth, or journal entries.
type GenerationInput struct {
	Topic         topics.Topic
	AgeBand       string
	Locale        string
	PromptVersion string
}

// LessonGenerator produces structured lesson content for a topic.
type LessonGenerator interface {
	ProviderName() string
	ModelName() string
	GenerateLesson(ctx context.Context, input GenerationInput) (Content, error)
}

// Store persists lesson revisions. Insert never overwrites an existing row.
type Store interface {
	Latest(ctx context.Context, topicID, ageBand, locale string) (TopicLesson, bool, error)
	GetByID(ctx context.Context, lessonID string) (TopicLesson, bool, error)
	Insert(ctx context.Context, lesson TopicLesson) (TopicLesson, error)
	ContentOffCount(ctx context.Context, lessonID string) (int, error)
	// WithLock runs fn while excluding other generations of the same key, including on another API instance.
	WithLock(ctx context.Context, key string, fn func(context.Context) error) error
}

// OpenOptions chooses which revision a parent sees.
type OpenOptions struct {
	// PinnedLessonID is the revision this child already explored.
	PinnedLessonID string
	// PreferCurrent ignores the pin and opens the latest revision, refreshing it when it is due.
	PreferCurrent bool
}

// TopicLookup reads a single topic from the shared catalogue.
type TopicLookup interface {
	TopicByID(ctx context.Context, topicID string) (topics.Topic, error)
}
