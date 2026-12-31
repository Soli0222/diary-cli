package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	openai "github.com/openai/openai-go/v4"
	openaioption "github.com/openai/openai-go/v4/option"
)

func TestOpenAIMessages(t *testing.T) {
	messages := []Message{
		{Role: "system", Content: "system prompt"},
		{Role: "developer", Content: "developer prompt"},
		{Role: "user", Content: "user prompt"},
		{Role: "assistant", Content: "assistant reply"},
		{Role: "other", Content: "fallback user"},
		{Role: "user", Content: "   "},
	}

	got := openAIMessages(messages)

	if len(got) != 5 {
		t.Fatalf("len(messages) = %d, want 5", len(got))
	}

	if got[0].OfDeveloper == nil || got[0].OfDeveloper.Content.OfString.Value != "system prompt" {
		t.Fatalf("message[0] = %#v", got[0])
	}
	if got[1].OfDeveloper == nil || got[1].OfDeveloper.Content.OfString.Value != "developer prompt" {
		t.Fatalf("message[1] = %#v", got[1])
	}
	if got[2].OfUser == nil || got[2].OfUser.Content.OfString.Value != "user prompt" {
		t.Fatalf("message[2] = %#v", got[2])
	}
	if got[3].OfAssistant == nil || got[3].OfAssistant.Content.OfString.Value != "assistant reply" {
		t.Fatalf("message[3] = %#v", got[3])
	}
	if got[4].OfUser == nil || got[4].OfUser.Content.OfString.Value != "fallback user" {
		t.Fatalf("message[4] = %#v", got[4])
	}
}

func TestOpenAIChat(t *testing.T) {
	type message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("request = %s %s, want POST /v1/chat/completions", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("request is missing the expected test authorization")
		}
		var request struct {
			Model    string    `json:"model"`
			Messages []message `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		want := []message{{Role: "developer", Content: "instructions"}, {Role: "user", Content: "notes"}}
		if request.Model != "gpt-5.4-mini" || !slices.Equal(request.Messages, want) {
			t.Errorf("request = %+v, want gpt-5.4-mini and messages %+v", request, want)
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":" first "}},{"message":{"role":"assistant","content":"second"}}]}`); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)

	provider := NewOpenAIProvider("test-key", "")
	provider.client = openai.NewClient(
		openaioption.WithAPIKey("test-key"),
		openaioption.WithBaseURL(server.URL+"/v1"),
		openaioption.WithHTTPClient(server.Client()),
	)
	got, err := provider.Summarize(t.Context(), "notes", "instructions")
	if err != nil {
		t.Fatal(err)
	}
	if got != "first" {
		t.Fatalf("summary = %q, want first", got)
	}
}
