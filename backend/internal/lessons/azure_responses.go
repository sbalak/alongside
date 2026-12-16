package lessons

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
)

// AzureResponsesGenerator calls the Responses API on an Azure AI Foundry endpoint, for example
// https://<resource>.services.ai.azure.com/openai/v1/responses. Model is the deployment name.
// The API key is sent only in the api-key header and is never logged.
type AzureResponsesGenerator struct {
	APIKey     string
	Model      string
	BaseURL    string // base without /responses, e.g. https://<resource>.services.ai.azure.com/openai/v1
	HTTPClient *http.Client
	MaxRetries int
}

func NewAzureResponsesGenerator(baseURL, apiKey, deployment string) *AzureResponsesGenerator {
	return &AzureResponsesGenerator{
		APIKey:     apiKey,
		Model:      deployment,
		BaseURL:    strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		HTTPClient: &http.Client{Timeout: 60 * time.Second},
		MaxRetries: 2,
	}
}

func (g *AzureResponsesGenerator) ProviderName() string { return "azure_openai" }

func (g *AzureResponsesGenerator) ModelName() string { return g.Model }

// reasoningModel reports deployment names that think inside max_output_tokens.
func reasoningModel(model string) bool {
	name := strings.ToLower(strings.TrimSpace(model))
	return strings.Contains(name, "gpt-5") || strings.Contains(name, "gpt-6")
}

func (g *AzureResponsesGenerator) GenerateLesson(ctx context.Context, input GenerationInput) (Content, error) {
	if strings.TrimSpace(g.APIKey) == "" || strings.TrimSpace(g.BaseURL) == "" || strings.TrimSpace(g.Model) == "" {
		return Content{}, errors.New("azure ai is not fully configured")
	}

	var lastErr error
	attempts := g.MaxRetries + 1
	for attempt := 0; attempt < attempts; attempt++ {
		content, err := g.callOnce(ctx, input)
		if err != nil {
			lastErr = err
			continue
		}
		if verr := content.Validate(); verr != nil {
			lastErr = verr
			continue
		}
		return content, nil
	}
	return Content{}, lastErr
}

func (g *AzureResponsesGenerator) callOnce(ctx context.Context, input GenerationInput) (Content, error) {
	payload := map[string]any{
		"model":             g.Model,
		"instructions":      lessonSystemPrompt(),
		"input":             lessonUserPrompt(input),
		"max_output_tokens": 4000,
		"text": map[string]any{
			"format": map[string]string{"type": "json_object"},
		},
	}
	// gpt-5 and gpt-6 spend max_output_tokens on reasoning. Low effort leaves room for the lesson JSON.
	if reasoningModel(g.Model) {
		payload["reasoning"] = map[string]string{"effort": "low"}
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return Content{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.BaseURL+"/responses", bytes.NewReader(body))
	if err != nil {
		return Content{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-key", g.APIKey)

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

	text, err := responsesOutputText(raw)
	if err != nil {
		return Content{}, err
	}

	var content Content
	if err := json.Unmarshal([]byte(text), &content); err != nil {
		return Content{}, fmt.Errorf("decode lesson json: %w", err)
	}
	return content, nil
}

// responsesOutputText extracts the model's text from a Responses API envelope.
// It reads output[].content[] items of type output_text and ignores tool or reasoning items.
func responsesOutputText(raw []byte) (string, error) {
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
		return "", fmt.Errorf("decode ai envelope: %w", err)
	}
	if parsed.Status == "incomplete" {
		return "", errors.New("ai response was cut short")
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
		return "", errors.New("ai provider returned no text")
	}
	return b.String(), nil
}
