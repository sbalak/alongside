package drawings

import (
	"context"
	"log/slog"
	"strings"

	"github.com/sbalak/alongside/backend/internal/topics"
)

// Planner decides whether the real thing is already in the room.
type PlanFunc interface {
	Plan(ctx context.Context, topic topics.Topic, activity string) (Decision, error)
}

// PNGFunc renders one e-ink PNG for a subject.
type PNGFunc interface {
	Render(ctx context.Context, subject string) ([]byte, error)
}

// Service generates one drawing per topic and reuses the stored PNG.
type Service struct {
	topics   topics.Store
	planner  PlanFunc
	renderer PNGFunc
	blobs    Blobs
}

func NewService(store topics.Store, planner PlanFunc, renderer PNGFunc, blobs Blobs) *Service {
	return &Service{topics: store, planner: planner, renderer: renderer, blobs: blobs}
}

// Ensure returns the topic's PNG. A nil slice means the topic has no drawing.
// activity is the lesson activity, used only when a decision is still pending.
// A failure leaves a pending topic pending so the next open can try again.
func (s *Service) Ensure(ctx context.Context, topic topics.Topic, activity string) ([]byte, error) {
	if s == nil {
		return nil, nil
	}
	switch topic.InkDrawingStatus {
	case topics.InkSkipped:
		slog.Info("ink drawing", "topic", topic.ID, "outcome", "skipped", "saved", true)
		return nil, nil
	case topics.InkStored:
		if strings.TrimSpace(topic.InkDrawingBlob) == "" {
			return nil, nil
		}
		png, err := s.blobs.Get(ctx, topic.InkDrawingBlob)
		if err != nil {
			return nil, err
		}
		slog.Info("ink drawing", "topic", topic.ID, "outcome", "reused", "bytes", len(png))
		return png, nil
	}

	decision, err := s.planner.Plan(ctx, topic, activity)
	if err != nil {
		return nil, err
	}
	// A named subject is a drawing even if the model also set the skip flag.
	// Skip only when the activity is the object and nothing was named to draw.
	if decision.InRoom && decision.Subject == "" {
		if err := s.topics.SaveInkDrawing(ctx, topic.ID, topics.InkSkipped, ""); err != nil {
			return nil, err
		}
		slog.Info("ink drawing", "topic", topic.ID, "outcome", "skipped", "saved", false)
		return nil, nil
	}
	if decision.Subject == "" {
		decision.Subject = cleanSubject(topic.Title)
	}
	png, err := s.renderer.Render(ctx, decision.Subject)
	if err != nil {
		return nil, err
	}
	name := strings.ToLower(strings.TrimSpace(topic.ID)) + ".png"
	if err := s.blobs.Put(ctx, name, png); err != nil {
		return nil, err
	}
	if err := s.topics.SaveInkDrawing(ctx, topic.ID, topics.InkStored, name); err != nil {
		return nil, err
	}
	slog.Info("ink drawing", "topic", topic.ID, "outcome", "stored", "subject", decision.Subject, "bytes", len(png))
	return png, nil
}
