package triggers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/workcenter/workcenter/internal/orchestrator"
)

// GmailPlugin polls Gmail for unread emails matching a filter
// and converts them into objectives.
type GmailPlugin struct {
	accessToken string
	query       string
	seenIDs     map[string]bool
}

// NewGmailPlugin creates a Gmail trigger plugin.
// Requires GMAIL_ACCESS_TOKEN env var. Optional GMAIL_QUERY for filtering.
func NewGmailPlugin() *GmailPlugin {
	query := os.Getenv("GMAIL_QUERY")
	if query == "" {
		query = "is:unread label:workcenter"
	}

	return &GmailPlugin{
		accessToken: os.Getenv("GMAIL_ACCESS_TOKEN"),
		query:       query,
		seenIDs:     make(map[string]bool),
	}
}

func (g *GmailPlugin) Name() string { return "gmail" }

func (g *GmailPlugin) Poll(ctx context.Context) ([]orchestrator.Objective, error) {
	if g.accessToken == "" {
		return nil, nil // Not configured, skip silently
	}

	// List messages matching query
	listURL := fmt.Sprintf("https://gmail.googleapis.com/gmail/v1/users/me/messages?q=%s&maxResults=10",
		strings.ReplaceAll(g.query, " ", "+"))

	req, err := http.NewRequestWithContext(ctx, "GET", listURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+g.accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gmail API error: %w", err)
	}
	defer resp.Body.Close()

	var listResult struct {
		Messages []struct {
			ID       string `json:"id"`
			ThreadID string `json:"threadId"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listResult); err != nil {
		return nil, fmt.Errorf("gmail response parse error: %w", err)
	}

	var objectives []orchestrator.Objective
	for _, msg := range listResult.Messages {
		if g.seenIDs[msg.ID] {
			continue
		}
		g.seenIDs[msg.ID] = true

		// Fetch message details
		obj, err := g.fetchMessage(ctx, msg.ID)
		if err != nil {
			log.Printf("trigger-gmail: failed to fetch message %s: %v", msg.ID, err)
			continue
		}
		if obj != nil {
			objectives = append(objectives, *obj)
		}
	}

	return objectives, nil
}

func (g *GmailPlugin) fetchMessage(ctx context.Context, id string) (*orchestrator.Objective, error) {
	msgURL := fmt.Sprintf("https://gmail.googleapis.com/gmail/v1/users/me/messages/%s?format=metadata&metadataHeaders=Subject&metadataHeaders=From", id)

	req, err := http.NewRequestWithContext(ctx, "GET", msgURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+g.accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var msgResult struct {
		ID      string `json:"id"`
		Snippet string `json:"snippet"`
		Payload struct {
			Headers []struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			} `json:"headers"`
		} `json:"payload"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&msgResult); err != nil {
		return nil, err
	}

	subject := ""
	from := ""
	for _, h := range msgResult.Payload.Headers {
		switch h.Name {
		case "Subject":
			subject = h.Value
		case "From":
			from = h.Value
		}
	}

	if subject == "" {
		return nil, nil
	}

	log.Printf("trigger-gmail: found email from %s: %q", from, subject)

	return &orchestrator.Objective{
		Source:  "gmail",
		Title:   subject,
		Body:    fmt.Sprintf("Email from %s:\n\nSubject: %s\n\n%s", from, subject, msgResult.Snippet),
		ReplyTo: id,
	}, nil
}
