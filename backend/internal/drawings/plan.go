package drawings

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/sbalak/alongside/backend/internal/topics"
)

// Decision says whether a topic needs one ink drawing.
type Decision struct {
	InRoom  bool
	Subject string
}

// Planner asks the lesson model whether the real thing is already in the room.
type Planner struct {
	APIKey     string
	Model      string
	BaseURL    string
	HTTPClient *http.Client
}

func NewPlanner(baseURL, apiKey, model string) *Planner {
	return &Planner{
		APIKey:     apiKey,
		Model:      model,
		BaseURL:    strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		HTTPClient: &http.Client{Timeout: 45 * time.Second},
	}
}

func (p *Planner) Plan(ctx context.Context, topic topics.Topic, activity string) (Decision, error) {
	if strings.TrimSpace(p.APIKey) == "" || strings.TrimSpace(p.BaseURL) == "" || strings.TrimSpace(p.Model) == "" {
		return Decision{}, errors.New("lesson model is not configured for drawing decisions")
	}
	payload := map[string]any{
		"model":             p.Model,
		"instructions":      "You choose whether a parent and child can look at the real thing for a topic. Reply with JSON only.",
		"input":             planInput(topic, activity),
		"max_output_tokens": 300,
		"text": map[string]any{
			"format": map[string]string{"type": "json_object"},
		},
	}
	name := strings.ToLower(strings.TrimSpace(p.Model))
	if strings.Contains(name, "gpt-5") || strings.Contains(name, "gpt-6") {
		payload["reasoning"] = map[string]string{"effort": "low"}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return Decision{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.BaseURL+"/responses", bytes.NewReader(body))
	if err != nil {
		return Decision{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-key", p.APIKey)
	resp, err := p.HTTPClient.Do(req)
	if err != nil {
		return Decision{}, fmt.Errorf("drawing decision request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Decision{}, fmt.Errorf("read drawing decision: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Decision{}, fmt.Errorf("drawing decision returned status %d", resp.StatusCode)
	}
	text, err := outputText(raw)
	if err != nil {
		return Decision{}, err
	}
	decision, err := ParseDecision(text)
	if err != nil {
		return Decision{}, err
	}
	if !decision.InRoom && decision.Subject == "" {
		decision.Subject = cleanSubject(topic.Title)
	}
	if !decision.InRoom && decision.Subject == "" {
		return Decision{}, errors.New("drawing decision named nothing to draw")
	}
	return decision, nil
}

func planInput(topic topics.Topic, activity string) string {
	return fmt.Sprintf(`Topic title: %s
Summary: %s
Why it is real: %s
What to notice: %s
Lesson activity: %s

Decide whether the lesson activity is one ordinary object already in the child's hands, so a picture would replace looking at it.
Answer JSON only: {"in_their_hands": true or false, "subject": "a short noun phrase"}
Set in_their_hands true only when the activity itself is that object: a puddle they are standing over, a shadow they are making, a spoon they are holding, or their own hands. Leave subject empty in that case.
Set in_their_hands false for every other topic. Things they might notice outside, in the sky, in the body, in a machine, or in a story are drawings. The Moon, rain, a heart, a train, a bird, a gear, a volcano, and a ship are drawings.
subject is what to draw when in_their_hands is false.`,
		oneLine(topic.Title), oneLine(topic.Summary), oneLine(topic.WhyReal), oneLine(topic.WhatToNotice), oneLine(activity))
}

// ParseDecision reads the model's JSON. A markdown fence around the object is ignored.
func ParseDecision(text string) (Decision, error) {
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	text = strings.TrimSpace(text)
	var wire struct {
		InHands bool   `json:"in_their_hands"`
		Subject string `json:"subject"`
	}
	if err := json.Unmarshal([]byte(text), &wire); err != nil {
		return Decision{}, fmt.Errorf("decode drawing decision: %w", err)
	}
	return Decision{InRoom: wire.InHands, Subject: cleanSubject(wire.Subject)}, nil
}

func cleanSubject(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	if len(value) > 160 {
		value = value[:160]
	}
	return strings.TrimSpace(value)
}

func oneLine(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	if value == "" {
		return "(none)"
	}
	return value
}

func outputText(raw []byte) (string, error) {
	var parsed struct {
		Status string `json:"status"`
		Output []struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("decode drawing decision envelope: %w", err)
	}
	if parsed.Status == "incomplete" {
		return "", errors.New("drawing decision was cut short")
	}
	var b strings.Builder
	for _, item := range parsed.Output {
		for _, part := range item.Content {
			if part.Type == "output_text" {
				b.WriteString(part.Text)
			}
		}
	}
	if strings.TrimSpace(b.String()) == "" {
		return "", errors.New("drawing decision returned no text")
	}
	return b.String(), nil
}
