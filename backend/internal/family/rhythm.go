package family

import (
	"context"
	"sort"
	"strings"
)

const (
	SlotLearningWorld = "learning_world"
	SlotChildInterest = "child_interest"
)

// CanonicalWorlds lists the six learning worlds in their default rhythm order.
var CanonicalWorlds = []string{
	"the-human-world",
	"the-world-of-machines",
	"the-world-of-stories-and-history",
	"the-world-of-numbers",
	"the-world-around-us",
	"the-human-society",
}

// DefaultRhythmSlots returns the default 7-slot order (six canonical worlds + child_interest, all unpinned).
func DefaultRhythmSlots() []RhythmSlot {
	slots := make([]RhythmSlot, 0, 7)
	for i, world := range CanonicalWorlds {
		slots = append(slots, RhythmSlot{
			Position:      i + 1,
			SlotType:      SlotLearningWorld,
			LearningWorld: world,
		})
	}
	slots = append(slots, RhythmSlot{
		Position: 7,
		SlotType: SlotChildInterest,
	})
	return slots
}

// ListRhythmSlots returns a child's 7-slot learning rhythm, falling back to the default order.
func (s *Service) ListRhythmSlots(ctx context.Context, userID, childID string) ([]RhythmSlot, error) {
	if _, _, err := s.ownedChild(ctx, userID, childID); err != nil {
		return nil, err
	}
	slots, err := s.store.ListRhythmSlots(ctx, childID)
	if err != nil {
		return nil, err
	}
	if len(slots) == 0 {
		return DefaultRhythmSlots(), nil
	}
	return slots, nil
}

// SaveRhythmSlots validates and replaces a child's 7-slot learning rhythm.
func (s *Service) SaveRhythmSlots(ctx context.Context, userID, childID string, input []RhythmSlot) ([]RhythmSlot, error) {
	if _, _, err := s.ownedChild(ctx, userID, childID); err != nil {
		return nil, err
	}
	cleaned, err := cleanRhythmSlots(input)
	if err != nil {
		return nil, err
	}
	if err := s.store.ReplaceRhythmSlots(ctx, childID, cleaned, s.now().UTC()); err != nil {
		return nil, err
	}
	return s.store.ListRhythmSlots(ctx, childID)
}

func cleanRhythmSlots(input []RhythmSlot) ([]RhythmSlot, error) {
	if len(input) != 7 {
		return nil, ValidationError{Message: "A learning rhythm needs 7 slots."}
	}

	seenPositions := make(map[int]bool, 7)
	seenWeekdays := make(map[int]bool, 7)
	out := make([]RhythmSlot, 0, 7)

	for i, raw := range input {
		pos := raw.Position
		if pos == 0 {
			pos = i + 1
		}
		if pos < 1 || pos > 7 || seenPositions[pos] {
			return nil, ValidationError{Message: "Each rhythm position from 1 to 7 must appear once."}
		}
		seenPositions[pos] = true

		slotType := strings.TrimSpace(raw.SlotType)
		world := strings.TrimSpace(raw.LearningWorld)
		switch slotType {
		case SlotLearningWorld:
			if !isCanonicalWorld(world) {
				return nil, ValidationError{Message: "Choose one of the six learning worlds."}
			}
		case SlotChildInterest:
			if world != "" {
				return nil, ValidationError{Message: "The Child's Interest slot cannot also set a learning world."}
			}
		default:
			return nil, ValidationError{Message: "Each slot must be a learning world or Child's Interest."}
		}

		var pinned *int
		if raw.PinnedWeekday != nil {
			day := *raw.PinnedWeekday
			if day < 0 || day > 6 {
				return nil, ValidationError{Message: "A pinned weekday must be between Sunday (0) and Saturday (6)."}
			}
			if seenWeekdays[day] {
				return nil, ValidationError{Message: "Two slots cannot be pinned to the same weekday."}
			}
			seenWeekdays[day] = true
			d := day
			pinned = &d
		}

		out = append(out, RhythmSlot{
			Position:      pos,
			SlotType:      slotType,
			LearningWorld: world,
			PinnedWeekday: pinned,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].Position < out[j].Position
	})
	return out, nil
}

func isCanonicalWorld(world string) bool {
	for _, candidate := range CanonicalWorlds {
		if candidate == world {
			return true
		}
	}
	return false
}
