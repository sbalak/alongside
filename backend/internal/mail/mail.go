// Package mail sends transactional email for authentication.
// Message bodies may include a one-time sign-in link. Do not log email addresses or tokens.
package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Message is one outbound email.
type Message struct {
	To      string
	Subject string
	Text    string
}

// Sender delivers transactional email.
type Sender interface {
	Send(ctx context.Context, message Message) error
}

// ConsoleSender writes a redacted notice to the process log.
// Intended for local development. It never prints the recipient address.
type ConsoleSender struct{}

func (ConsoleSender) Send(_ context.Context, message Message) error {
	slog.Info("mail console delivery", "subject", message.Subject, "body_chars", len(message.Text))
	// Print the body so a local developer can open the magic link without a mailbox.
	fmt.Println(message.Text)
	return nil
}

// ResendSender posts to the Resend API.
type ResendSender struct {
	APIKey     string
	From       string
	HTTPClient *http.Client
}

func NewResendSender(apiKey, from string) *ResendSender {
	return &ResendSender{
		APIKey: apiKey,
		From:   from,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (s *ResendSender) Send(ctx context.Context, message Message) error {
	if strings.TrimSpace(s.APIKey) == "" || strings.TrimSpace(s.From) == "" {
		return fmt.Errorf("resend is not configured")
	}
	payload, err := json.Marshal(map[string]any{
		"from":    s.From,
		"to":      []string{message.To},
		"subject": message.Subject,
		"text":    message.Text,
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("email request failed")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("email provider returned status %d", resp.StatusCode)
	}
	return nil
}

// DisabledSender refuses outbound email. Used when auth is password/social only.
type DisabledSender struct{}

func (DisabledSender) Send(context.Context, Message) error {
	return fmt.Errorf("email delivery is not configured")
}

// NewSender builds a Sender from provider settings.
func NewSender(provider, apiKey, from string) (Sender, error) {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "", "none":
		return DisabledSender{}, nil
	case "console":
		return ConsoleSender{}, nil
	case "resend":
		if strings.TrimSpace(apiKey) == "" || strings.TrimSpace(from) == "" {
			return nil, fmt.Errorf("EMAIL_FROM and RESEND_API_KEY are required when EMAIL_PROVIDER=resend")
		}
		return NewResendSender(apiKey, from), nil
	default:
		return nil, fmt.Errorf("EMAIL_PROVIDER must be none, console, or resend")
	}
}
