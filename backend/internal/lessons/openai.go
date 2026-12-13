package lessons

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// OpenAIGenerator calls an OpenAI-compatible Chat Completions endpoint to generate
// structured lesson JSON. It never sends child PII or logs API keys.
type OpenAIGenerator struct {
	APIKey     string
	Model      string
	BaseURL    string
	HTTPClient *http.Client
	MaxRetries int
}

func NewOpenAIGenerator(apiKey, model string) *OpenAIGenerator {
	if strings.TrimSpace(model) == "" {
		model = "gpt-4o-mini"
	}
	return &OpenAIGenerator{
		APIKey:  apiKey,
		Model:   model,
		BaseURL: "https://api.openai.com/v1/chat/completions",
		HTTPClient: &http.Client{
			Timeout: 45 * time.Second,
		},
		MaxRetries: 2,
	}
}

func (g *OpenAIGenerator) ProviderName() string { return "openai" }

func (g *OpenAIGenerator) ModelName() string { return g.Model }

func (g *OpenAIGenerator) GenerateLesson(ctx context.Context, input GenerationInput) (Content, error) {
	if strings.TrimSpace(g.APIKey) == "" {
		return Content{}, fmt.Errorf("openai api key is not configured")
	}

	var lastErr error
	attempts := g.MaxRetries + 1
	if attempts < 1 {
		attempts = 1
	}
	for attempt := 0; attempt < attempts; attempt++ {
		content, err := g.callOnce(ctx, input)
		if err == nil {
			if verr := content.Validate(); verr == nil {
				return content, nil
			} else {
				lastErr = verr
				continue
			}
		}
		lastErr = err
	}
	return Content{}, lastErr
}

func (g *OpenAIGenerator) callOnce(ctx context.Context, input GenerationInput) (Content, error) {
	payload := map[string]any{
		"model": g.Model,
		"response_format": map[string]string{
			"type": "json_object",
		},
		"max_tokens": 1800,
		"messages": []map[string]string{
			{"role": "system", "content": lessonSystemPrompt()},
			{"role": "user", "content": lessonUserPrompt(input)},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return Content{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.BaseURL, bytes.NewReader(body))
	if err != nil {
		return Content{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+g.APIKey)

	resp, err := g.HTTPClient.Do(req)
	if err != nil {
		return Content{}, fmt.Errorf("ai request failed: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Content{}, fmt.Errorf("read ai response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Content{}, fmt.Errorf("ai provider returned status %d", resp.StatusCode)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Content{}, fmt.Errorf("decode ai envelope: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return Content{}, fmt.Errorf("ai provider returned no choices")
	}

	var content Content
	if err := json.Unmarshal([]byte(parsed.Choices[0].Message.Content), &content); err != nil {
		return Content{}, fmt.Errorf("decode lesson json: %w", err)
	}
	return content, nil
}
