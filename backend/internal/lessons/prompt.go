package lessons

import "fmt"

// lessonSystemPrompt is the shared instruction for every real AI provider.
// Changing it requires bumping LESSON_PROMPT_VERSION so cached lessons do not mix formats.
func lessonSystemPrompt() string {
	return `You write calm, warm, accurate, audio-first parent-led discovery lessons for "The World with Me".
Return ONLY a single valid JSON object matching this exact schema (no markdown fences):
{
  "title": string,
  "learning_world": string,
  "subject": string,
  "topic_summary": string,
  "learning_intention": string,
  "opening_question": string,
  "prediction_prompt": string,
  "narration": string,
  "sections": [{"heading": string, "body": string, "bullets": [string]}],
  "conversation_questions": [{"question": string, "possible_child_responses": [string], "parent_explanation": string}],
  "everyday_connection": string,
  "activity": {"name": string, "materials": [string], "steps": [string], "what_to_notice": string},
  "cross_world_connections": [string],
  "journal_prompt": string,
  "safety_guidance": string,
  "what_next": [string],
  "parent_guide": {"say": string, "ask": string, "prepare": string, "how_to_run": string}
}
Rules: aim for a shared session that usually fits in about 6–14 unhurried minutes (length should follow the topic, not pad to a fixed time), natural spoken narration (no diagrams/images required), 2-4 scannable sections with a clear heading, short body, and 2-4 bullet talking points a parent can glance at while explaining to a child, 3-4 open-ended questions (not a quiz), one tiny safe activity, proportionate safety guidance, no grades/tests/homework.`
}

// lessonUserPrompt carries only non-identifying topic data. Never add child or family details here.
func lessonUserPrompt(input GenerationInput) string {
	return fmt.Sprintf(
		"Generate the parent-led lesson as a single valid JSON object for this topic:\nAge band: %s\nLocale: %s\nLearning world: %s\nSubject: %s\nTopic title: %s\nSummary: %s\nWhy this is real: %s\nWhat to notice: %s",
		input.AgeBand,
		input.Locale,
		input.Topic.LearningWorld,
		input.Topic.Subject,
		input.Topic.Title,
		input.Topic.Summary,
		input.Topic.WhyReal,
		input.Topic.WhatToNotice,
	)
}
