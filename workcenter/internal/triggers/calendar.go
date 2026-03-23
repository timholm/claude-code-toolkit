package triggers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/workcenter/workcenter/internal/orchestrator"
)

// CalendarPlugin polls Google Calendar for upcoming events
// and converts them into objectives at their scheduled time.
type CalendarPlugin struct {
	accessToken string
	calendarID  string
	seenIDs     map[string]bool
}

// NewCalendarPlugin creates a Calendar trigger plugin.
// Requires GCAL_ACCESS_TOKEN env var. Optional GCAL_CALENDAR_ID (defaults to primary).
func NewCalendarPlugin() *CalendarPlugin {
	calID := os.Getenv("GCAL_CALENDAR_ID")
	if calID == "" {
		calID = "primary"
	}

	return &CalendarPlugin{
		accessToken: os.Getenv("GCAL_ACCESS_TOKEN"),
		calendarID:  calID,
		seenIDs:     make(map[string]bool),
	}
}

func (c *CalendarPlugin) Name() string { return "calendar" }

func (c *CalendarPlugin) Poll(ctx context.Context) ([]orchestrator.Objective, error) {
	if c.accessToken == "" {
		return nil, nil // Not configured, skip silently
	}

	now := time.Now().UTC()
	// Look 15 minutes ahead for upcoming events
	timeMin := now.Format(time.RFC3339)
	timeMax := now.Add(15 * time.Minute).Format(time.RFC3339)

	eventsURL := fmt.Sprintf(
		"https://www.googleapis.com/calendar/v3/calendars/%s/events?timeMin=%s&timeMax=%s&singleEvents=true&orderBy=startTime&maxResults=10&q=workcenter",
		c.calendarID, timeMin, timeMax,
	)

	req, err := http.NewRequestWithContext(ctx, "GET", eventsURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calendar API error: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Items []struct {
			ID          string `json:"id"`
			Summary     string `json:"summary"`
			Description string `json:"description"`
			Start       struct {
				DateTime string `json:"dateTime"`
			} `json:"start"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("calendar response parse error: %w", err)
	}

	var objectives []orchestrator.Objective
	for _, event := range result.Items {
		if c.seenIDs[event.ID] {
			continue
		}
		c.seenIDs[event.ID] = true

		// Use description as the objective body, fallback to summary
		body := event.Description
		if body == "" {
			body = event.Summary
		}

		log.Printf("trigger-calendar: found event %q at %s", event.Summary, event.Start.DateTime)

		objectives = append(objectives, orchestrator.Objective{
			Source:  "calendar",
			Title:   event.Summary,
			Body:    body,
			ReplyTo: event.ID,
		})
	}

	return objectives, nil
}
