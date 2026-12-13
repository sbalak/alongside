package lessons

import (
	"context"
	"fmt"
	"strings"
)

// MockGenerator produces a calm, audio-first, structured lesson from the topic metadata
// without calling an external AI provider. Used in local development and tests.
type MockGenerator struct{}

func (MockGenerator) ProviderName() string { return "mock" }

func (MockGenerator) ModelName() string { return "mock" }

func (MockGenerator) GenerateLesson(_ context.Context, input GenerationInput) (Content, error) {
	t := input.Topic
	worldLabel := humanWorld(t.LearningWorld)
	whyReal := strings.TrimSpace(t.WhyReal)
	if whyReal == "" {
		whyReal = t.Summary
	}
	notice := strings.TrimSpace(t.WhatToNotice)
	if notice == "" {
		notice = "Pause and look closely together at what is right in front of you."
	}

	narration := fmt.Sprintf(
		"Have you ever stopped to wonder: %s\n\n%s\n\n%s\n\nNext time you notice this in everyday life, you are seeing a real piece of how the world works—not a trick, and not magic, just something you can watch and wonder about together.",
		t.Title,
		t.Summary,
		whyReal,
	)

	return Content{
		Title:             t.Title,
		LearningWorld:     t.LearningWorld,
		Subject:           t.Subject,
		TopicSummary:      t.Summary,
		LearningIntention: fmt.Sprintf("Begin noticing %s in everyday life and wondering how it works.", strings.ToLower(t.Subject)),
		OpeningQuestion:   t.Title,
		PredictionPrompt:  "Before I tell you what I think, what is your best guess? Why do you think it happens that way?",
		Narration:         narration,
		Sections: []Section{
			{
				Heading: "The simple idea",
				Body:    t.Summary,
				Bullets: []string{
					whyReal,
					"It is something you can notice in ordinary life, not a trick.",
				},
			},
			{
				Heading: "What to look for together",
				Body:    "Take a quiet minute to notice one real example nearby.",
				Bullets: []string{
					notice,
					"Describe what you see before explaining it.",
					"Compare it with one other everyday example.",
				},
			},
		},
		ConversationQuestions: []ConversationQuestion{
			{
				Question: "Where have you seen something like this before?",
				PossibleChildResponses: []string{
					"At home or on our walk",
					"In a book or outside in the yard",
				},
				ParentExplanation: "Follow their example first—even a surprising connection is worth exploring.",
			},
			{
				Question: "What do you think would change if one part of it were different?",
				PossibleChildResponses: []string{
					"It might stop working or look completely different",
					"I don't know—can we test it?",
				},
				ParentExplanation: "There is no single right answer here; curiosity matters more than precision.",
			},
			{
				Question: "If you could ask one more question about this, what would it be?",
				PossibleChildResponses: []string{
					"Why does it happen every time?",
					"Does it happen for animals or other places too?",
				},
				ParentExplanation: "You can jot their question in your notebook to revisit another day.",
			},
		},
		EverydayConnection: notice,
		Activity: Activity{
			Name:      "Look closely together",
			Materials: []string{"No special materials needed—just your eyes, ears, and a few quiet minutes."},
			Steps: []string{
				"Find one ordinary place at home or outside where this idea shows up.",
				"Take turns describing what you notice before explaining anything.",
				"Test one small guess together and see what happens.",
			},
			WhatToNotice: notice,
		},
		CrossWorldConnections: []string{
			fmt.Sprintf("This connects %s to everyday patterns you can count, compare, or tell stories about.", worldLabel),
		},
		JournalPrompt:  fmt.Sprintf("In your notebook, draw or write one thing you noticed today about \"%s\"—or one new question it gave you.", t.Title),
		SafetyGuidance: "Ordinary adult supervision is sufficient for this conversation and observation.",
		WhatNext: []string{
			fmt.Sprintf("Notice another example of %s later this week and compare it with today.", strings.ToLower(t.Subject)),
		},
		ParentGuide: ParentGuide{
			Say:      "Read the opening question slowly and leave a few seconds of quiet for their guess.",
			Ask:      "Use 'What do you notice?' and 'Why do you think that?' rather than quizzing.",
			Prepare:  "No preparation needed—just 10 to 15 unhurried minutes together.",
			HowToRun: "Start with the opening question, hear their prediction, read the short narration aloud in your own voice, and pick one or two conversation questions that feel natural.",
		},
	}, nil
}

func humanWorld(slug string) string {
	switch slug {
	case "the-human-world":
		return "The Human World"
	case "the-world-of-machines":
		return "The World of Machines"
	case "the-world-of-stories-and-history":
		return "The World of Stories & History"
	case "the-world-of-numbers":
		return "The World of Numbers"
	case "the-world-around-us":
		return "The World Around Us"
	case "the-human-society":
		return "The Human Society"
	default:
		return slug
	}
}
