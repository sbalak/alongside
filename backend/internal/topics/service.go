package topics

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sbalak/alongside/backend/internal/family"

	_ "time/tzdata"
)

// Service selects daily topics and records parent actions for a child.
type Service struct {
	store    Store
	families *family.Service
	now      func() time.Time
	pickIdx  func(n int) int
}

// NewService returns a topics service backed by store and family ownership checks.
func NewService(store Store, families *family.Service) *Service {
	return &Service{
		store:    store,
		families: families,
		now:      time.Now,
		pickIdx:  cryptoRandInt,
	}
}

// Today returns the persisted daily suggestion for a child on the family's local date,
// or picks and saves a fresh shuffled suggestion if none is active today.
func (s *Service) Today(ctx context.Context, userID, childID string) (DailySuggestion, error) {
	return s.resolveToday(ctx, userID, childID, false)
}

// Another picks and saves a new shuffled suggestion for today (for example after "Not today").
func (s *Service) Another(ctx context.Context, userID, childID string) (DailySuggestion, error) {
	return s.resolveToday(ctx, userID, childID, true)
}

// Candidates returns unused topics for this child, optionally narrowed by interest or learning world,
// so a parent can manually choose Today's question from their child's curiosities.
func (s *Service) Candidates(ctx context.Context, userID, childID, interest, learningWorld string) ([]Topic, error) {
	_, child, _, err := s.ownedContext(ctx, userID, childID)
	if err != nil {
		return nil, err
	}
	if child.AgeWindow == "" {
		return nil, nil
	}
	eligible, err := s.store.ListActiveByWindow(ctx, child.AgeWindow)
	if err != nil {
		return nil, err
	}
	events, err := s.store.ListChildEvents(ctx, child.ID)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(events))
	for _, ev := range events {
		seen[strings.ToLower(ev.TopicID)] = true
	}

	interest = strings.TrimSpace(interest)
	learningWorld = strings.TrimSpace(learningWorld)
	interestList := []string{}
	if interest != "" {
		interestList = []string{interest}
	}
	worlds := interestWorldSet(interestList)

	var out []Topic
	for _, topic := range eligible {
		if seen[strings.ToLower(topic.ID)] {
			continue
		}
		if learningWorld != "" && topic.LearningWorld != learningWorld {
			continue
		}
		if interest != "" {
			if !textMatchesInterest(topic, interestList) && !worlds[topic.LearningWorld] {
				continue
			}
		}
		out = append(out, topic)
		if len(out) >= 12 {
			break
		}
	}
	return out, nil
}

// Choose sets an unused topic as today's suggestion, retiring any active suggestion with "replaced".
func (s *Service) Choose(ctx context.Context, userID, childID, topicID string) (DailySuggestion, error) {
	_, child, locNow, err := s.ownedContext(ctx, userID, childID)
	if err != nil {
		return DailySuggestion{}, err
	}
	topicID = strings.TrimSpace(topicID)
	if topicID == "" {
		return DailySuggestion{}, family.ValidationError{Message: "Choose a question to explore today."}
	}
	chosen, err := s.store.TopicByID(ctx, topicID)
	if err != nil {
		return DailySuggestion{}, err
	}
	if !chosen.IsActive || chosen.AgeWindow != child.AgeWindow {
		return DailySuggestion{}, family.ValidationError{Message: "That question is not available for this child right now."}
	}

	events, err := s.store.ListChildEvents(ctx, child.ID)
	if err != nil {
		return DailySuggestion{}, err
	}
	for _, ev := range events {
		if strings.EqualFold(ev.TopicID, topicID) {
			return DailySuggestion{}, family.ValidationError{Message: "That question has already been offered to this child."}
		}
	}

	localDate := locNow.Format("2006-01-02")
	if activeID, _, _ := inspectToday(events, localDate); activeID != "" && !strings.EqualFold(activeID, topicID) {
		if err := s.store.InsertEvent(ctx, Event{
			ID:        newID(),
			ChildID:   child.ID,
			TopicID:   activeID,
			LocalDate: localDate,
			EventType: EventReplaced,
			CreatedAt: s.now().UTC(),
		}); err != nil {
			return DailySuggestion{}, err
		}
	}

	if err := s.store.InsertEvent(ctx, Event{
		ID:        newID(),
		ChildID:   child.ID,
		TopicID:   chosen.ID,
		LocalDate: localDate,
		EventType: EventSuggested,
		CreatedAt: s.now().UTC(),
	}); err != nil {
		return DailySuggestion{}, err
	}

	return DailySuggestion{
		LocalDate: localDate,
		AgeWindow: child.AgeWindow,
		Topic:     &chosen,
	}, nil
}

// RecordAction saves a parent's response to a topic for one child.
// If showAnother is true, it immediately picks and returns the next shuffled topic for today.
func (s *Service) RecordAction(ctx context.Context, userID, childID, topicID, action, reasonNote, lessonID string, showAnother bool) (DailySuggestion, error) {
	parent, child, locNow, err := s.ownedContext(ctx, userID, childID)
	if err != nil {
		return DailySuggestion{}, err
	}
	_ = parent

	if !isActionEvent(action) {
		return DailySuggestion{}, family.ValidationError{Message: "Choose a valid response for this topic."}
	}
	reasonNote = strings.TrimSpace(reasonNote)
	if utf8.RuneCountInString(reasonNote) > 500 {
		return DailySuggestion{}, family.ValidationError{Message: "A note can be at most 500 characters."}
	}
	if _, err := s.store.TopicByID(ctx, topicID); err != nil {
		return DailySuggestion{}, err
	}

	localDate := locNow.Format("2006-01-02")
	event := Event{
		ID:         newID(),
		ChildID:    child.ID,
		TopicID:    topicID,
		LocalDate:  localDate,
		EventType:  action,
		ReasonNote: reasonNote,
		LessonID:   strings.TrimSpace(lessonID),
		CreatedAt:  s.now().UTC(),
	}
	if err := s.store.InsertEvent(ctx, event); err != nil {
		return DailySuggestion{}, err
	}

	return s.resolveToday(ctx, userID, child.ID, showAnother)
}

// PinnedLesson is the revision this child explored for the topic. Empty when they have not explored one.
func (s *Service) PinnedLesson(ctx context.Context, userID, childID, topicID string) (string, error) {
	_, child, _, err := s.ownedContext(ctx, userID, childID)
	if err != nil {
		return "", err
	}
	events, err := s.store.ListChildEvents(ctx, child.ID)
	if err != nil {
		return "", err
	}
	var pin string
	var at time.Time
	topicID = strings.ToLower(strings.TrimSpace(topicID))
	for _, ev := range events {
		if strings.ToLower(ev.TopicID) != topicID || ev.EventType != EventExplored || strings.TrimSpace(ev.LessonID) == "" {
			continue
		}
		if pin == "" || ev.CreatedAt.After(at) {
			pin = ev.LessonID
			at = ev.CreatedAt
		}
	}
	return pin, nil
}

func (s *Service) resolveToday(ctx context.Context, userID, childID string, forceNew bool) (DailySuggestion, error) {
	_, child, locNow, err := s.ownedContext(ctx, userID, childID)
	if err != nil {
		return DailySuggestion{}, err
	}
	localDate := locNow.Format("2006-01-02")
	result := DailySuggestion{
		LocalDate: localDate,
		AgeWindow: child.AgeWindow,
	}
	if child.AgeWindow == "" {
		return result, nil
	}

	events, err := s.store.ListChildEvents(ctx, child.ID)
	if err != nil {
		return DailySuggestion{}, err
	}

	if !forceNew {
		if activeTopicID, explored, deferredToday := inspectToday(events, localDate); activeTopicID != "" {
			topic, err := s.store.TopicByID(ctx, activeTopicID)
			if err == nil {
				result.Topic = &topic
				result.Explored = explored
				return result, nil
			}
		} else if deferredToday {
			result.DeferredToday = true
			return result, nil
		}
	}

	eligible, err := s.store.ListActiveByWindow(ctx, child.AgeWindow)
	if err != nil {
		return DailySuggestion{}, err
	}

	seenTopics := make(map[string]bool, len(events))
	var lastSuggestedTopicID string
	for _, ev := range events {
		seenTopics[strings.ToLower(ev.TopicID)] = true
		if ev.EventType == EventSuggested {
			lastSuggestedTopicID = ev.TopicID
		}
	}

	var candidates []Topic
	for _, t := range eligible {
		if !seenTopics[strings.ToLower(t.ID)] {
			candidates = append(candidates, t)
		}
	}
	if len(candidates) == 0 {
		result.Exhausted = true
		return result, nil
	}

	slots, _ := s.families.ListRhythmSlots(ctx, userID, child.ID)
	todayWeekday := int(locNow.Weekday())
	pinnedSlot, rhythmSlot := rhythmForDay(slots, todayWeekday)

	var activeInterests []string
	if interests, err := s.families.ListInterests(ctx, userID, child.ID); err == nil {
		for _, item := range interests {
			if item.IsActive {
				activeInterests = append(activeInterests, item.Name)
			}
		}
	}

	lastWorld := ""
	if lastSuggestedTopicID != "" {
		if prev, err := s.store.TopicByID(ctx, lastSuggestedTopicID); err == nil {
			lastWorld = prev.LearningWorld
		}
	}

	chosen := s.pickCandidate(ctx, candidates, pinnedSlot, rhythmSlot, activeInterests, lastWorld, events)

	if err := s.store.InsertEvent(ctx, Event{
		ID:        newID(),
		ChildID:   child.ID,
		TopicID:   chosen.ID,
		LocalDate: localDate,
		EventType: EventSuggested,
		CreatedAt: s.now().UTC(),
	}); err != nil {
		return DailySuggestion{}, err
	}

	result.Topic = &chosen
	return result, nil
}

func (s *Service) pickCandidate(
	ctx context.Context,
	candidates []Topic,
	pinned *family.RhythmSlot,
	rhythm *family.RhythmSlot,
	interests []string,
	lastWorld string,
	events []Event,
) Topic {
	pool := candidates

	// Explicit weekday pin hard-filters when topics remain in that world.
	if pinned != nil && pinned.SlotType == family.SlotLearningWorld && pinned.LearningWorld != "" {
		if worldMatches := filterWorld(pool, pinned.LearningWorld); len(worldMatches) > 0 {
			pool = worldMatches
		}
	} else if lastWorld != "" {
		if varied := excludeWorld(pool, lastWorld); len(varied) > 0 {
			pool = varied
		}
	}

	signals, recentWorlds := s.historySignals(ctx, events)
	pref := scorePrefs{
		interests:      interests,
		interestWorlds: interestWorldSet(interests),
		lastWorld:      lastWorld,
		recentWorlds:   recentWorlds,
		signals:        signals,
	}
	if pinned == nil && rhythm != nil {
		switch rhythm.SlotType {
		case family.SlotLearningWorld:
			pref.rhythmWorld = rhythm.LearningWorld
		case family.SlotChildInterest:
			pref.preferInterests = true
		}
	}

	var best []Topic
	var bestScore int
	for _, topic := range pool {
		score := scoreTopic(topic, pref)
		if len(best) == 0 || score > bestScore {
			bestScore = score
			best = []Topic{topic}
			continue
		}
		if score == bestScore {
			best = append(best, topic)
		}
	}
	return best[s.pickIdx(len(best))]
}

type historySignals struct {
	exploredByWorld      map[string]int
	advancedByWorld      map[string]int
	easyByWorld          map[string]int
	unmovedByWorld       map[string]int
	engagedByWorld       map[string]int
	restlessByWorld      map[string]int
	notInterestedByWorld map[string]int
	knowsByWorld         map[string]int
}

type scorePrefs struct {
	interests       []string
	interestWorlds  map[string]bool
	rhythmWorld     string
	preferInterests bool
	lastWorld       string
	recentWorlds    map[string]int
	signals         historySignals
}

// rhythmForDay returns an explicit weekday pin if set, otherwise the soft
// rotating slot for this weekday from the child's 7-slot rhythm.
func rhythmForDay(slots []family.RhythmSlot, weekday int) (pinned *family.RhythmSlot, soft *family.RhythmSlot) {
	if len(slots) == 0 {
		slots = family.DefaultRhythmSlots()
	}
	for i := range slots {
		if slots[i].PinnedWeekday != nil && *slots[i].PinnedWeekday == weekday {
			return &slots[i], nil
		}
	}
	ordered := append([]family.RhythmSlot(nil), slots...)
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].Position < ordered[j].Position
	})
	idx := weekday % len(ordered)
	return nil, &ordered[idx]
}

func (s *Service) historySignals(ctx context.Context, events []Event) (historySignals, map[string]int) {
	out := historySignals{
		exploredByWorld:      map[string]int{},
		advancedByWorld:      map[string]int{},
		easyByWorld:          map[string]int{},
		unmovedByWorld:       map[string]int{},
		engagedByWorld:       map[string]int{},
		restlessByWorld:      map[string]int{},
		notInterestedByWorld: map[string]int{},
		knowsByWorld:         map[string]int{},
	}
	recentWorlds := map[string]int{}
	cache := map[string]string{}
	worldOf := func(topicID string) string {
		key := strings.ToLower(topicID)
		if w, ok := cache[key]; ok {
			return w
		}
		topic, err := s.store.TopicByID(ctx, topicID)
		if err != nil {
			cache[key] = ""
			return ""
		}
		cache[key] = topic.LearningWorld
		return topic.LearningWorld
	}

	var suggested []string
	for _, ev := range events {
		world := worldOf(ev.TopicID)
		if world == "" {
			continue
		}
		switch ev.EventType {
		case EventSuggested:
			suggested = append(suggested, world)
		case EventExplored:
			out.exploredByWorld[world]++
		case EventTooAdvanced:
			out.advancedByWorld[world]++
		case EventTooEasy:
			out.easyByWorld[world]++
		case EventAlreadyKnows:
			out.knowsByWorld[world]++
		case EventNotInterested:
			out.notInterestedByWorld[world]++
		case EventResponseEngaged:
			out.engagedByWorld[world]++
		case EventResponseRestless:
			out.restlessByWorld[world]++
		case EventResponseUnmoved:
			out.unmovedByWorld[world]++
		}
	}

	// Penalize worlds suggested in the most recent handful of picks.
	start := len(suggested) - 5
	if start < 0 {
		start = 0
	}
	for _, world := range suggested[start:] {
		recentWorlds[world]++
	}
	return out, recentWorlds
}

func scoreTopic(topic Topic, pref scorePrefs) int {
	score := 0
	world := topic.LearningWorld
	textHit := textMatchesInterest(topic, pref.interests)
	worldHit := pref.interestWorlds[world]

	if textHit {
		score += 55
	}
	if worldHit {
		score += 32
	}
	if pref.preferInterests && (textHit || worldHit) {
		score += 28
	}
	if pref.rhythmWorld != "" && world == pref.rhythmWorld {
		score += 42
	}

	if world == pref.lastWorld {
		score -= 25
	}
	score -= pref.recentWorlds[world] * 16

	signals := pref.signals
	if signals.exploredByWorld[world] == 0 {
		score += 12
	} else if signals.exploredByWorld[world] <= 2 {
		score += 4
	}
	score += signals.engagedByWorld[world] * 6
	score -= signals.advancedByWorld[world] * 18
	score -= signals.easyByWorld[world] * 10
	score -= signals.unmovedByWorld[world] * 14
	score -= signals.restlessByWorld[world] * 6
	score -= signals.notInterestedByWorld[world] * 30
	score -= signals.knowsByWorld[world] * 8
	return score
}

func inspectToday(events []Event, localDate string) (activeTopicID string, explored bool, deferredToday bool) {
	skipped := map[string]bool{}
	exploredMap := map[string]bool{}
	var latestSuggested string
	var latestTodayEvent string

	for _, ev := range events {
		if ev.LocalDate != localDate {
			continue
		}
		latestTodayEvent = ev.EventType
		key := strings.ToLower(ev.TopicID)
		switch ev.EventType {
		case EventSuggested:
			latestSuggested = ev.TopicID
		case EventExplored:
			exploredMap[key] = true
		case EventTooAdvanced, EventTooEasy, EventAlreadyKnows, EventDeferred, EventReplaced, EventNotInterested:
			skipped[key] = true
		}
	}

	if latestSuggested != "" && !skipped[strings.ToLower(latestSuggested)] {
		return latestSuggested, exploredMap[strings.ToLower(latestSuggested)], false
	}
	if latestTodayEvent == EventDeferred {
		return "", false, true
	}
	return "", false, false
}

func (s *Service) ownedContext(ctx context.Context, userID, childID string) (family.Parent, family.Child, time.Time, error) {
	child, err := s.families.GetChild(ctx, userID, childID)
	if err != nil {
		return family.Parent{}, family.Child{}, time.Time{}, err
	}
	parent, err := s.families.CurrentParent(ctx, userID)
	if err != nil {
		return family.Parent{}, family.Child{}, time.Time{}, err
	}
	loc, err := time.LoadLocation(parent.TimeZone)
	if err != nil {
		loc = time.UTC
	}
	return parent, child, s.now().In(loc), nil
}

func filterWorld(list []Topic, world string) []Topic {
	var out []Topic
	for _, t := range list {
		if t.LearningWorld == world {
			out = append(out, t)
		}
	}
	return out
}

func excludeWorld(list []Topic, world string) []Topic {
	var out []Topic
	for _, t := range list {
		if t.LearningWorld != world {
			out = append(out, t)
		}
	}
	return out
}

func isActionEvent(action string) bool {
	switch action {
	case EventExplored, EventTooAdvanced, EventTooEasy, EventAlreadyKnows, EventDeferred, EventReplaced,
		EventNotInterested, EventResponseEngaged, EventResponseRestless, EventResponseUnmoved, EventContentOff:
		return true
	default:
		return false
	}
}

func cryptoRandInt(n int) int {
	if n <= 1 {
		return 0
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0
	}
	return int(binary.BigEndian.Uint64(b[:]) % uint64(n))
}

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
