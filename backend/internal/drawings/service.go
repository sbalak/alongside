package drawings

import (
	"context"
	"strings"

	"github.com/sbalak/alongside/backend/internal/topics"
)

// Planner decides whether the real thing is already in the room.
type PlanFunc interface {
	Plan(ctx context.Context, topic topics.Topic) (Decision, error)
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
// A failure leaves a pending topic pending so the next open can try again.
func (s *Service) Ensure(ctx context.Context, topic topics.Topic) ([]byte, error) {
	if s == nil {
		return nil, nil
	}
	switch topic.InkDrawingStatus {
	case topics.InkSkipped:
		return nil, nil
	case topics.InkStored:
		if strings.TrimSpace(topic.InkDrawingBlob) == "" {
			return nil, nil
		}
		return s.blobs.Get(ctx, topic.InkDrawingBlob)
	}

	decision, err := s.planner.Plan(ctx, topic)
	if err != nil {
		return nil, err
	}
	if decision.InRoom {
		if err := s.topics.SaveInkDrawing(ctx, topic.ID, topics.InkSkipped, ""); err != nil {
			return nil, err
		}
		return nil, nil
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
	return png, nil
}
