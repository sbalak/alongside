package lessons

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sbalak/alongside/backend/internal/topics"
)

const validLessonJSON = `{
  "title": "Why does our heart beat?",
  "learning_world": "the-human-world",
  "subject": "Human body",
  "topic_summary": "The heart is a muscle that pushes blood around the body.",
  "learning_intention": "Notice that the heart works like a pump.",
  "opening_question": "What do you think is inside your chest, making that thump?",
  "prediction_prompt": "What do you think happens to your heartbeat after jumping?",
  "narration": "Your heart is a muscle about the size of your fist.",
  "sections": [
    {"heading": "The heart is a pump", "body": "It squeezes to push blood around the body.", "bullets": ["It never rests for long.", "You can feel the beat at your wrist."]},
    {"heading": "Why it speeds up", "body": "When you move, your body needs blood faster.", "bullets": ["Jumping makes the beat quicker.", "Resting slows it again."]}
  ],
  "conversation_questions": [
    {"question": "When does your heart beat fastest?", "possible_child_responses": ["When I run"], "parent_explanation": "Accept any answer."},
    {"question": "Where can you feel it?", "possible_child_responses": ["My wrist"], "parent_explanation": ""}
  ],
  "everyday_connection": "Running to catch a bus makes your heart beat faster.",
  "activity": {"name": "Feel your pulse", "materials": [], "steps": ["Rest for a minute", "Find your pulse at the wrist", "Jump ten times and check again"], "what_to_notice": "The beats speed up after jumping."},
  "cross_world_connections": ["The World Around Us: animals have hearts too."],
  "journal_prompt": "Draw a heart and write one thing you noticed.",
  "safety_guidance": "Ordinary adult supervision is sufficient.",
  "what_next": ["How does blood travel through the body?"],
  "parent_guide": {"say": "Start quietly.", "ask": "What do you notice?", "prepare": "None needed.", "how_to_run": "Read the narration and try the activity."}
}`

func testInput() GenerationInput {
	return GenerationInput{
		Topic: topics.Topic{
			ID:            "topic-1",
			LearningWorld: "the-human-world",
			Subject:       "Human body",
			Title:         "Why does our heart beat?",
			Summary:       "Discover how the heart moves blood.",
		},
		AgeBand:       "5-6",
		Locale:        "en",
		PromptVersion: "v2",
	}
}

func TestAzureResponsesGeneratorSendsDeploymentAndParsesOutput(t *testing.T) {
	const apiKey = "test-key-not-real"
	var gotPath, gotKey, gotModel string
	var gotReasoning bool

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotKey = r.Header.Get("api-key")
		body, _ := io.ReadAll(r.Body)
		var payload struct {
			Model     string          `json:"model"`
			Reasoning json.RawMessage `json:"reasoning"`
		}
		_ = json.Unmarshal(body, &payload)
		gotModel = payload.Model
		gotReasoning = len(payload.Reasoning) > 0

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":"completed","output":[{"type":"reasoning","content":[]},{"type":"message","content":[{"type":"output_text","text":`+quoteJSON(validLessonJSON)+`}]}]}`)
	}))
	defer server.Close()

	gen := NewAzureResponsesGenerator(server.URL+"/openai/v1/", apiKey, "gpt-4.1")
	content, err := gen.GenerateLesson(context.Background(), testInput())
	if err != nil {
		t.Fatalf("GenerateLesson: %v", err)
	}
	if gotPath != "/openai/v1/responses" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotKey != apiKey {
		t.Fatal("api-key header was not sent")
	}
	if gotModel != "gpt-4.1" {
		t.Fatalf("model = %q, want deployment name", gotModel)
	}
	if gotReasoning {
		t.Fatal("gpt-4.1 must not send a reasoning effort")
	}
	if content.Title != "Why does our heart beat?" {
		t.Fatalf("title = %q", content.Title)
	}
}

func TestAzureResponsesGeneratorSetsLowReasoningForGPT5(t *testing.T) {
	var gotEffort string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var payload struct {
			Reasoning struct {
				Effort string `json:"effort"`
			} `json:"reasoning"`
		}
		_ = json.Unmarshal(body, &payload)
		gotEffort = payload.Reasoning.Effort

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":`+quoteJSON(validLessonJSON)+`}]}]}`)
	}))
	defer server.Close()

	gen := NewAzureResponsesGenerator(server.URL+"/openai/v1", "test-key-not-real", "gpt-5.6-terra")
	if _, err := gen.GenerateLesson(context.Background(), testInput()); err != nil {
		t.Fatalf("GenerateLesson: %v", err)
	}
	if gotEffort != "low" {
		t.Fatalf("reasoning effort = %q, want low", gotEffort)
	}
}

func TestAzureResponsesGeneratorErrorHidesProviderDetails(t *testing.T) {
	const apiKey = "test-key-not-real"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":{"message":"bad key `+apiKey+`"}}`)
	}))
	defer server.Close()

	gen := NewAzureResponsesGenerator(server.URL+"/openai/v1", apiKey, "gpt-4.1")
	gen.MaxRetries = 0
	_, err := gen.GenerateLesson(context.Background(), testInput())
	if err == nil {
		t.Fatal("expected an error for a 401 response")
	}
	if strings.Contains(err.Error(), apiKey) || strings.Contains(err.Error(), "bad key") {
		t.Fatalf("error leaked provider detail: %v", err)
	}
}

func TestResponsesOutputTextRejectsEmptyOutput(t *testing.T) {
	if _, err := responsesOutputText([]byte(`{"status":"completed","output":[]}`)); err == nil {
		t.Fatal("empty output must be an error")
	}
	if _, err := responsesOutputText([]byte(`{"status":"incomplete","output":[]}`)); err == nil {
		t.Fatal("incomplete output must be an error")
	}
}

func quoteJSON(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
