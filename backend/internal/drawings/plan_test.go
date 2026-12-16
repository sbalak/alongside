package drawings

import (
	"strings"
	"testing"
)

func TestParseDecision(t *testing.T) {
	got, err := ParseDecision("```json\n{\"in_their_hands\": false, \"subject\": \"the Moon\"}\n```")
	if err != nil {
		t.Fatal(err)
	}
	if got.InRoom || got.Subject != "the Moon" {
		t.Fatalf("decision = %+v", got)
	}

	room, err := ParseDecision(`{"in_their_hands": true, "subject": ""}`)
	if err != nil {
		t.Fatal(err)
	}
	if !room.InRoom || room.Subject != "" {
		t.Fatalf("room decision = %+v", room)
	}
}

func TestInkPromptStaysNeutral(t *testing.T) {
	prompt := inkPrompt("an aqueduct")
	for _, want := range []string{"e-ink", "No colour", "no text", "an aqueduct"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt %q missing %q", prompt, want)
		}
	}
}
