package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
)

func TestAnthropicMessages(t *testing.T) {
	messages := []Message{
		{Role: "system", Content: "system prompt"},
		{Role: "developer", Content: "developer prompt"},
		{Role: "user", Content: "user prompt"},
		{Role: "assistant", Content: "assistant reply"},
		{Role: "other", Content: "fallback user"},
		{Role: "user", Content: "   "},
	}

	system, got := anthropicMessages(messages)

	if len(system) != 1 {
		t.Fatalf("len(system) = %d, want 1", len(system))
	}
	if system[0].Text != "system prompt\n\ndeveloper prompt" {
		t.Fatalf("system[0].Text = %q", system[0].Text)
	}

	if len(got) != 3 {
		t.Fatalf("len(messages) = %d, want 3", len(got))
	}

	assertAnthropicMessage(t, got[0], "user", "user prompt")
	assertAnthropicMessage(t, got[1], "assistant", "assistant reply")
	assertAnthropicMessage(t, got[2], "user", "fallback user")
}

func assertAnthropicMessage(t *testing.T, message anthropic.MessageParam, wantRole, wantText string) {
	t.Helper()

	data, err := json.Marshal(message)
	if err != nil {
		t.Fatalf("marshal message: %v", err)
	}
	var got struct {
		Role    string `json:"role"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("decode message: %v", err)
	}
	if got.Role != wantRole {
		t.Fatalf("role = %q, want %q", got.Role, wantRole)
	}
	if len(got.Content) != 1 {
		t.Fatalf("len(content) = %d, want 1", len(got.Content))
	}
	if got.Content[0].Type != "text" {
		t.Fatalf("content[0].type = %q, want text", got.Content[0].Type)
	}
	if got.Content[0].Text != wantText {
		t.Fatalf("text = %q, want %q", got.Content[0].Text, wantText)
	}
}

func TestClaudeChat(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/messages" {
			t.Errorf("request = %s %s, want POST /v1/messages", r.Method, r.URL.Path)
		}
		if version := r.Header.Get("anthropic-version"); version != "2026-10-21" {
			t.Errorf("anthropic-version = %q, want 2026-10-21", version)
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := fmt.Fprint(w, `{"content":[{"type":"text","text":"first"},{"type":"thinking","thinking":"ignore"},{"type":"text","text":"second"}]}`); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	t.Setenv("ANTHROPIC_BASE_URL", server.URL)

	got, err := NewClaudeProvider("test-key", "").Summarize(t.Context(), "test notes", "test instructions")
	if err != nil {
		t.Fatal(err)
	}
	if got != "first\nsecond" {
		t.Fatalf("summary = %q, want first followed by second", got)
	}
}
