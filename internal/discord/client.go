// Package discord sends opt-in diary summaries to a Discord webhook.
package discord

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

// Client sends embeds to a single configured webhook.
type Client struct {
	webhookURL string
	httpClient *http.Client
}

const maxDescriptionLength = 4096

type webhookMessage struct {
	Username string         `json:"username,omitempty"`
	Embeds   []discordEmbed `json:"embeds,omitempty"`
}

type discordEmbed struct {
	Title       string         `json:"title,omitempty"`
	Description string         `json:"description,omitempty"`
	Color       int            `json:"color,omitempty"`
	Timestamp   string         `json:"timestamp,omitempty"`
	Fields      []discordField `json:"fields,omitempty"`
}

type discordField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

// NewClient gives webhook requests a 30-second timeout.
func NewClient(webhookURL string) *Client {
	return &Client{
		webhookURL: webhookURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// PostSummary truncates the summary to the embed description limit before sending it.
func (c *Client) PostSummary(date string, noteCount int, title, summary string) error {
	payload := webhookMessage{
		Username: "diary-cli",
		Embeds: []discordEmbed{{
			Title:       fmt.Sprintf("%s のMisskeyサマリー", date),
			Description: truncate(summary, maxDescriptionLength),
			Color:       0x86b300,
			Timestamp:   time.Now().Format(time.RFC3339),
			Fields: []discordField{
				{Name: "タイトル", Value: title},
				{Name: "ノート数", Value: fmt.Sprintf("%d", noteCount), Inline: true},
			},
		}},
	}
	return c.send(payload)
}

func truncate(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	if limit <= 3 {
		return string(runes[:limit])
	}
	return string(runes[:limit-3]) + "..."
}

func (c *Client) send(message webhookMessage) error {
	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal webhook payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, c.webhookURL, bytes.NewReader(body))
	if err != nil {
		return errors.New("invalid Discord webhook URL")
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// Transport errors can include the webhook token in the request URL.
		if netErr, ok := errors.AsType[net.Error](err); ok && netErr.Timeout() {
			return errors.New("Discord webhook request timed out")
		}
		return errors.New("Discord webhook request failed")
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("discord API error: HTTP %d", resp.StatusCode)
	}
	return nil
}
