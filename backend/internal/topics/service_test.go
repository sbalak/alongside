package topics

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sbalak/alongside/backend/internal/family"
)

func TestScoreTopicPrefersInterestsAndDampensHardWorlds(t *testing.T) {
	trains := Topic{
		LearningWorld: "the-world-of-machines",
		Subject:       "Trains",
		Title:         "Why do trains stay on tracks?",
		Summary:       "Train wheels have flanges.",
	}
	body := Topic{
		LearningWorld: "the-human-world",
		Subject:       "Human body",
		Title:         "Why do we blink?",
		Summary:       "Blinking keeps eyes moist.",
	}
	pref := scorePrefs{
		interests:      []string{"Trains"},
		interestWorlds: interestWorldSet([]string{"Trains"}),
		lastWorld:      "the-human-world",
		recentWorlds:   map[string]int{},
		signals: historySignals{
			exploredByWorld:      map[string]int{},
			advancedByWorld:      map[string]int{"the-human-world": 2},
			easyByWorld:          map[string]int{},
			unmovedByWorld:       map[string]int{},
			engagedByWorld:       map[string]int{"the-world-of-machines": 1},
			restlessByWorld:      map[string]int{},
			notInterestedByWorld: map[string]int{},
			knowsByWorld:         map[string]int{},
		},
	}
	trainScore := scoreTopic(trains, pref)
	bodyScore := scoreTopic(body, pref)
	if trainScore <= bodyScore {
		t.Fatalf("expected trains to outrank penalized body topic: trains=%d body=%d", trainScore, bodyScore)
	}
}

func TestScoreTopicDoesNotBoostWholeWorldFromHumanToken(t *testing.T) {
	body := Topic{
		LearningWorld: "the-human-world",
		Subject:       "Human body",
		Title:         "Why do we blink?",
		Summary:       "Blinking keeps eyes moist.",
	}
	society := Topic{
		LearningWorld: "the-human-society",
		Subject:       "Families",
		Title:         "How do people help each other?",
		Summary:       "Neighbours share tools and time.",
	}
	pref := scorePrefs{
		interests:      []string{"Human body"},
		interestWorlds: interestWorldSet([]string{"Human body"}),
		recentWorlds:   map[string]int{},
		signals: historySignals{
			exploredByWorld:      map[string]int{},
			advancedByWorld:      map[string]int{},
			easyByWorld:          map[string]int{},
			unmovedByWorld:       map[string]int{},
			engagedByWorld:       map[string]int{},
			restlessByWorld:      map[string]int{},
			notInterestedByWorld: map[string]int{},
			knowsByWorld:         map[string]int{},
		},
	}
	if scoreTopic(body, pref) <= scoreTopic(society, pref) {
		t.Fatalf("human body interest should prefer body topics over society topics")
	}
	if textMatchesInterest(society, []string{"Human body"}) {
		t.Fatalf("society topic should not text-match Human body")
	}
}

func TestScoreTopicPrefersRhythmWorld(t *testing.T) {
	machines := Topic{LearningWorld: "the-world-of-machines", Title: "Gears", Subject: "Machines", Summary: "Wheels turn."}
	around := Topic{LearningWorld: "the-world-around-us", Title: "Rain", Subject: "Weather", Summary: "Clouds hold water."}
	pref := scorePrefs{
		rhythmWorld:  "the-world-around-us",
		recentWorlds: map[string]int{},
		signals: historySignals{
			exploredByWorld:      map[string]int{},
			advancedByWorld:      map[string]int{},
			easyByWorld:          map[string]int{},
			unmovedByWorld:       map[string]int{},
			engagedByWorld:       map[string]int{},
			restlessByWorld:      map[string]int{},
			notInterestedByWorld: map[string]int{},
			knowsByWorld:         map[string]int{},
		},
	}
	if scoreTopic(around, pref) <= scoreTopic(machines, pref) {
		t.Fatalf("rhythm world should outrank other worlds")
	}
}

func TestTodayPersistsSkipsNeverRepeatAndIsolatesChildren(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)

	famSvc := family.NewService(family.NewMemoryStore())
	store := NewMemoryStore()
	svc := NewService(store, famSvc)
	svc.now = func() time.Time { return now }
	svc.pickIdx = func(n int) int { return 0 }

	seed := []Topic{
		{Slug: "blink-4-5", AgeWindow: "4-5", LearningWorld: "the-human-world", Subject: "Human body", Title: "Why do we blink?", Summary: "Blinking keeps eyes moist.", IsActive: true},
		{Slug: "trains-4-5", AgeWindow: "4-5", LearningWorld: "the-world-of-machines", Subject: "Trains", Title: "Why do trains stay on tracks?", Summary: "Train wheels have flanges.", IsActive: true},
		{Slug: "heart-5-6", AgeWindow: "5-6", LearningWorld: "the-human-world", Subject: "Human body", Title: "Why does our heart beat?", Summary: "The heart pumps blood.", IsActive: true},
	}
	for _, topic := range seed {
		if err := store.UpsertTopic(ctx, topic, now); err != nil {
			t.Fatal(err)
		}
	}

	_, owner, err := famSvc.BeginDevSession(ctx, "parent@example.com", "", "UTC")
	if err != nil {
		t.Fatal(err)
	}
	_, stranger, err := famSvc.BeginDevSession(ctx, "stranger@example.com", "", "UTC")
	if err != nil {
		t.Fatal(err)
	}

	childA, err := famSvc.CreateChild(ctx, owner.ID, family.ChildInput{Name: "Thanvik", DateOfBirth: "2022-05-01"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := famSvc.AddInterest(ctx, owner.ID, childA.ID, "Trains"); err != nil {
		t.Fatal(err)
	}
	childB, err := famSvc.CreateChild(ctx, owner.ID, family.ChildInput{Name: "Leo", DateOfBirth: "2021-05-01"})
	if err != nil {
		t.Fatal(err)
	}

	firstA, err := svc.Today(ctx, owner.ID, childA.ID)
	if err != nil {
		t.Fatal(err)
	}
	if firstA.Topic == nil || firstA.Topic.Slug != "trains-4-5" {
		t.Fatalf("expected interest-matched trains topic, got %+v", firstA.Topic)
	}

	reopenA, err := svc.Today(ctx, owner.ID, childA.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reopenA.Topic == nil || reopenA.Topic.ID != firstA.Topic.ID {
		t.Fatalf("reopen changed topic: got %+v want %s", reopenA.Topic, firstA.Topic.ID)
	}

	firstB, err := svc.Today(ctx, owner.ID, childB.ID)
	if err != nil {
		t.Fatal(err)
	}
	if firstB.Topic == nil || firstB.Topic.Slug != "heart-5-6" {
		t.Fatalf("expected 5-6 topic for Child B, got %+v", firstB.Topic)
	}

	nextA, err := svc.RecordAction(ctx, owner.ID, childA.ID, firstA.Topic.ID, EventAlreadyKnows, "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if nextA.Topic == nil || nextA.Topic.Slug != "blink-4-5" {
		t.Fatalf("expected blink-4-5 next, got %+v", nextA.Topic)
	}

	deferred, err := svc.RecordAction(ctx, owner.ID, childA.ID, nextA.Topic.ID, EventDeferred, "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if !deferred.DeferredToday || deferred.Topic != nil {
		t.Fatalf("expected deferred today, got %+v", deferred)
	}

	if _, err := svc.Today(ctx, stranger.ID, childA.ID); !errors.Is(err, family.ErrNotFound) {
		t.Fatalf("stranger Today = %v, want ErrNotFound", err)
	}
}

func TestChooseSetsManualTopicForToday(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)

	famSvc := family.NewService(family.NewMemoryStore())
	store := NewMemoryStore()
	svc := NewService(store, famSvc)
	svc.now = func() time.Time { return now }
	svc.pickIdx = func(n int) int { return 0 }

	seed := []Topic{
		{Slug: "blink-4-5", AgeWindow: "4-5", LearningWorld: "the-human-world", Subject: "Human body", Title: "Why do we blink?", Summary: "Blinking keeps eyes moist.", IsActive: true},
		{Slug: "trains-4-5", AgeWindow: "4-5", LearningWorld: "the-world-of-machines", Subject: "Trains", Title: "Why do trains stay on tracks?", Summary: "Train wheels have flanges.", IsActive: true},
	}
	for _, topic := range seed {
		if err := store.UpsertTopic(ctx, topic, now); err != nil {
			t.Fatal(err)
		}
	}

	_, owner, err := famSvc.BeginDevSession(ctx, "parent@example.com", "", "UTC")
	if err != nil {
		t.Fatal(err)
	}
	child, err := famSvc.CreateChild(ctx, owner.ID, family.ChildInput{Name: "Thanvik", DateOfBirth: "2022-05-01"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := famSvc.AddInterest(ctx, owner.ID, child.ID, "Trains"); err != nil {
		t.Fatal(err)
	}

	first, err := svc.Today(ctx, owner.ID, child.ID)
	if err != nil || first.Topic == nil {
		t.Fatalf("today: %+v %v", first.Topic, err)
	}
	candidates, err := svc.Candidates(ctx, owner.ID, child.ID, "Human body", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) == 0 || candidates[0].Slug != "blink-4-5" {
		t.Fatalf("expected blink candidate, got %+v", candidates)
	}

	chosen, err := svc.Choose(ctx, owner.ID, child.ID, candidates[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if chosen.Topic == nil || chosen.Topic.Slug != "blink-4-5" {
		t.Fatalf("expected blink chosen, got %+v", chosen.Topic)
	}

	reopen, err := svc.Today(ctx, owner.ID, child.ID)
	if err != nil || reopen.Topic == nil || reopen.Topic.Slug != "blink-4-5" {
		t.Fatalf("reopen should keep chosen topic, got %+v %v", reopen.Topic, err)
	}
}

func TestNotInterestedDampensWorldOnNextPick(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 23, 9, 0, 0, 0, time.UTC)

	famSvc := family.NewService(family.NewMemoryStore())
	store := NewMemoryStore()
	svc := NewService(store, famSvc)
	svc.now = func() time.Time { return now }
	svc.pickIdx = func(n int) int { return 0 }

	seed := []Topic{
		{Slug: "animals-4-5", AgeWindow: "4-5", LearningWorld: "the-world-around-us", Subject: "Animals", Title: "Why do birds sing?", Summary: "Birds call to each other.", IsActive: true},
		{Slug: "gears-4-5", AgeWindow: "4-5", LearningWorld: "the-world-of-machines", Subject: "Machines", Title: "How do gears turn?", Summary: "Teeth push teeth.", IsActive: true},
		{Slug: "rain-4-5", AgeWindow: "4-5", LearningWorld: "the-world-around-us", Subject: "Weather", Title: "Where does rain come from?", Summary: "Clouds hold water.", IsActive: true},
	}
	for _, topic := range seed {
		if err := store.UpsertTopic(ctx, topic, now); err != nil {
			t.Fatal(err)
		}
	}

	_, owner, err := famSvc.BeginDevSession(ctx, "parent@example.com", "", "UTC")
	if err != nil {
		t.Fatal(err)
	}
	child, err := famSvc.CreateChild(ctx, owner.ID, family.ChildInput{Name: "Thanvik", DateOfBirth: "2022-05-01"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := famSvc.AddInterest(ctx, owner.ID, child.ID, "Animals"); err != nil {
		t.Fatal(err)
	}

	first, err := svc.Today(ctx, owner.ID, child.ID)
	if err != nil {
		t.Fatal(err)
	}
	if first.Topic == nil || first.Topic.Slug != "animals-4-5" {
		t.Fatalf("expected animals first from interest, got %+v", first.Topic)
	}

	next, err := svc.RecordAction(ctx, owner.ID, child.ID, first.Topic.ID, EventNotInterested, "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if next.Topic == nil || next.Topic.LearningWorld == "the-world-around-us" {
		t.Fatalf("expected a different world after not_interested, got %+v", next.Topic)
	}
	if next.Topic.Slug != "gears-4-5" {
		t.Fatalf("expected gears next, got %+v", next.Topic)
	}
}
