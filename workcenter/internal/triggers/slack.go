package triggers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/workcenter/workcenter/internal/orchestrator"
)

// SlackPlugin polls Slack for messages mentioning a trigger keyword
// and converts them into objectives.
type SlackPlugin struct {
	token      string
	channel    string
	keywords   []string
	lastCheck  time.Time
	seenTS     map[string]bool // track processed message timestamps
}

// NewSlackPlugin creates a Slack trigger plugin.
// Requires SLACK_BOT_TOKEN and SLACK_CHANNEL env vars.
func NewSlackPlugin() *SlackPlugin {
	keywords := []string{"@workcenter", "!work", "!task"}
	if kw := os.Getenv("SLACK_KEYWORDS"); kw != "" {
		keywords = strings.Split(kw, ",")
	}

	return &SlackPlugin{
		token:    os.Getenv("SLACK_BOT_TOKEN"),
		channel:  os.Getenv("SLACK_CHANNEL"),
		keywords: keywords,
		lastCheck: time.Now().UTC(),
		seenTS:   make(map[string]bool),
	}
}

func (s *SlackPlugin) Name() string { return "slack" }

func (s *SlackPlugin) Poll(ctx context.Context) ([]orchestrator.Objective, error) {
	if s.token == "" || s.channel == "" {
		return nil, nil // Not configured, skip silently
	}

	oldest := fmt.Sprintf("%d", s.lastCheck.Unix())
	s.lastCheck = time.Now().UTC()

	// Call conversations.history
	params := url.Values{
		"channel": {s.channel},
		"oldest":  {oldest},
		"limit":   {"20"},
	}

	req, err := http.NewRequestWithContext(ctx, "GET",
		"https://slack.com/api/conversations.history?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("slack API error: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		OK       bool `json:"ok"`
		Messages []struct {
			TS      string `json:"ts"`
			Text    string `json:"text"`
			User    string `json:"user"`
			BotID   string `json:"bot_id"`
			Channel string `json:"channel"`
		} `json:"messages"`
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("slack response parse error: %w", err)
	}
	if !result.OK {
		return nil, fmt.Errorf("slack API error: %s", result.Error)
	}

	var objectives []orchestrator.Objective
	for _, msg := range result.Messages {
		// Skip bot messages and already-seen messages
		if msg.BotID != "" || s.seenTS[msg.TS] {
			continue
		}

		// Check if message contains any trigger keyword
		matched := false
		for _, kw := range s.keywords {
			if strings.Contains(strings.ToLower(msg.Text), strings.ToLower(kw)) {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}

		s.seenTS[msg.TS] = true

		// Clean the trigger keyword from the text for the objective
		text := msg.Text
		for _, kw := range s.keywords {
			text = strings.ReplaceAll(text, kw, "")
		}
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}

		objectives = append(objectives, orchestrator.Objective{
			Source:  "slack",
			Title:   truncate(text, 80),
			Body:    text,
			ReplyTo: fmt.Sprintf("%s:%s", s.channel, msg.TS), // channel:thread_ts
		})

		log.Printf("trigger-slack: found objective from user %s: %q", msg.User, truncate(text, 50))
	}

	return objectives, nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
