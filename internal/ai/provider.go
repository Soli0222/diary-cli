// Package ai keeps provider-specific APIs behind a common diary prompt interface.
package ai

import "context"

// Message carries a provider-independent role and text before API-specific conversion.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Provider lets the diary workflow use the same prompts with any configured service.
type Provider interface {
	Name() string
	Summarize(ctx context.Context, notes string, systemPrompt string) (string, error)
	GenerateTitle(ctx context.Context, summary string) (string, error)
	Chat(ctx context.Context, messages []Message) (string, error)
}
