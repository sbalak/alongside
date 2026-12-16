package drawings

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Renderer calls the image model for one e-ink PNG.
type Renderer struct {
	APIKey     string
	Model      string
	BaseURL    string
	HTTPClient *http.Client
}

func NewRenderer(baseURL, apiKey, model string) *Renderer {
	return &Renderer{
		APIKey:     apiKey,
		Model:      model,
		BaseURL:    strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		HTTPClient: &http.Client{Timeout: 90 * time.Second},
	}
}

func (r *Renderer) Render(ctx context.Context, subject string) ([]byte, error) {
	subject = cleanSubject(subject)
	if subject == "" {
		return nil, errors.New("ink drawing subject is empty")
	}
	if strings.TrimSpace(r.APIKey) == "" || strings.TrimSpace(r.BaseURL) == "" || strings.TrimSpace(r.Model) == "" {
		return nil, errors.New("image model is not configured")
	}
	payload := map[string]any{
		"model":         r.Model,
		"prompt":        inkPrompt(subject),
		"size":          "1024x1024",
		"quality":       "low",
		"output_format": "png",
		"n":             1,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.BaseURL+"/images/generations", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-key", r.APIKey)
	resp, err := r.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ink drawing request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("read ink drawing: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("ink drawing returned status %d", resp.StatusCode)
	}
	png, err := decodePNG(raw)
	if err != nil {
		return nil, err
	}
	return png, nil
}

func inkPrompt(subject string) string {
	return fmt.Sprintf("A single colour-neutral e-ink line drawing of %s. Black ink outlines only, on warm off-white paper. No colour, no grey shading, no text, no letters, no labels, no watermark, no border. Simple shapes a young child can recognise. Wide empty margin.", subject)
}

func decodePNG(raw []byte) ([]byte, error) {
	var parsed struct {
		Data []struct {
			B64 string `json:"b64_json"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("decode ink drawing response: %w", err)
	}
	if len(parsed.Data) == 0 || strings.TrimSpace(parsed.Data[0].B64) == "" {
		return nil, errors.New("ink drawing response had no image")
	}
	png, err := base64.StdEncoding.DecodeString(parsed.Data[0].B64)
	if err != nil {
		return nil, fmt.Errorf("decode ink drawing bytes: %w", err)
	}
	if len(png) < 8 || string(png[:8]) != "\x89PNG\r\n\x1a\n" {
		return nil, errors.New("ink drawing was not a png")
	}
	return png, nil
}
