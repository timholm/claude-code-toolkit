package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// SlackPlugin
// ---------------------------------------------------------------------------

type SlackPlugin struct {
	token    string
	channels []string
	lastTS   map[string]string
}

func NewSlackPlugin() *SlackPlugin {
	token := os.Getenv("SLACK_BOT_TOKEN")
	chans := os.Getenv("SLACK_CHANNELS")
	if token == "" || chans == "" {
		return nil
	}
	return &SlackPlugin{
		token:    token,
		channels: strings.Split(chans, ","),
		lastTS:   make(map[string]string),
	}
}

func (s *SlackPlugin) Name() string { return "slack" }

func (s *SlackPlugin) Poll(ctx context.Context) ([]Objective, error) {
	var objs []Objective
	for _, ch := range s.channels {
		ch = strings.TrimSpace(ch)
		if ch == "" {
			continue
		}
		msgs, err := s.fetchMessages(ctx, ch)
		if err != nil {
			return nil, fmt.Errorf("channel %s: %w", ch, err)
		}
		for _, m := range msgs {
			text, _ := m["text"].(string)
			ts, _ := m["ts"].(string)
			if ts != "" {
				s.lastTS[ch] = ts
			}
			if !strings.Contains(strings.ToLower(text), "workcenter") && !strings.HasPrefix(text, "!") {
				continue
			}
			objs = append(objs, Objective{
				Source:  "slack",
				Title:   truncate(text, 120),
				Body:    text,
				ReplyTo: fmt.Sprintf("slack:%s:%s", ch, ts),
			})
		}
	}
	return objs, nil
}

func (s *SlackPlugin) fetchMessages(ctx context.Context, channel string) ([]map[string]interface{}, error) {
	u := fmt.Sprintf("https://slack.com/api/conversations.history?channel=%s&limit=20", url.QueryEscape(channel))
	if ts, ok := s.lastTS[channel]; ok {
		u += "&oldest=" + url.QueryEscape(ts)
	}
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		OK       bool                     `json:"ok"`
		Messages []map[string]interface{} `json:"messages"`
		Error    string                   `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if !result.OK {
		return nil, fmt.Errorf("slack API: %s", result.Error)
	}
	return result.Messages, nil
}

// ReplySlack posts a threaded reply. Exported for use by objective processors.
func ReplySlack(token, channel, threadTS, text string) error {
	body, _ := json.Marshal(map[string]string{
		"channel":   channel,
		"text":      text,
		"thread_ts": threadTS,
	})
	req, err := http.NewRequest("POST", "https://slack.com/api/chat.postMessage", strings.NewReader(string(body)))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// ---------------------------------------------------------------------------
// GmailPlugin
// ---------------------------------------------------------------------------

type GmailPlugin struct {
	token        string
	processedIDs map[string]bool
}

func NewGmailPlugin() *GmailPlugin {
	token := os.Getenv("GMAIL_ACCESS_TOKEN")
	if token == "" {
		return nil
	}
	return &GmailPlugin{
		token:        token,
		processedIDs: make(map[string]bool),
	}
}

func (g *GmailPlugin) Name() string { return "gmail" }

func (g *GmailPlugin) Poll(ctx context.Context) ([]Objective, error) {
	ids, err := g.listUnread(ctx)
	if err != nil {
		return nil, err
	}
	var objs []Objective
	for _, id := range ids {
		if g.processedIDs[id] {
			continue
		}
		subject, snippet, err := g.getMessage(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("message %s: %w", id, err)
		}
		g.markRead(ctx, id)
		g.processedIDs[id] = true
		objs = append(objs, Objective{
			Source:  "gmail",
			Title:   subject,
			Body:    snippet,
			ReplyTo: fmt.Sprintf("gmail:%s", id),
		})
	}
	return objs, nil
}

func (g *GmailPlugin) listUnread(ctx context.Context) ([]string, error) {
	u := "https://gmail.googleapis.com/gmail/v1/users/me/messages?q=" +
		url.QueryEscape("label:workcenter is:unread") + "&maxResults=5"
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+g.token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	ids := make([]string, len(result.Messages))
	for i, m := range result.Messages {
		ids[i] = m.ID
	}
	return ids, nil
}

func (g *GmailPlugin) getMessage(ctx context.Context, id string) (subject, snippet string, err error) {
	u := fmt.Sprintf("https://gmail.googleapis.com/gmail/v1/users/me/messages/%s", url.PathEscape(id))
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+g.token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	var msg struct {
		Snippet string `json:"snippet"`
		Payload struct {
			Headers []struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			} `json:"headers"`
		} `json:"payload"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&msg); err != nil {
		return "", "", err
	}
	for _, h := range msg.Payload.Headers {
		if strings.EqualFold(h.Name, "Subject") {
			subject = h.Value
			break
		}
	}
	return subject, msg.Snippet, nil
}

func (g *GmailPlugin) markRead(ctx context.Context, id string) {
	u := fmt.Sprintf("https://gmail.googleapis.com/gmail/v1/users/me/messages/%s/modify", url.PathEscape(id))
	body, _ := json.Marshal(map[string][]string{"removeLabelIds": {"UNREAD"}})
	req, _ := http.NewRequestWithContext(ctx, "POST", u, strings.NewReader(string(body)))
	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	resp.Body.Close()
}

// ---------------------------------------------------------------------------
// CalendarPlugin
// ---------------------------------------------------------------------------

type CalendarPlugin struct {
	token        string
	processedIDs map[string]bool
}

func NewCalendarPlugin() *CalendarPlugin {
	token := os.Getenv("GCAL_ACCESS_TOKEN")
	if token == "" {
		return nil
	}
	return &CalendarPlugin{
		token:        token,
		processedIDs: make(map[string]bool),
	}
}

func (c *CalendarPlugin) Name() string { return "calendar" }

func (c *CalendarPlugin) Poll(ctx context.Context) ([]Objective, error) {
	now := time.Now().UTC()
	timeMin := now.Format(time.RFC3339)
	timeMax := now.Add(30 * time.Minute).Format(time.RFC3339)

	u := fmt.Sprintf(
		"https://www.googleapis.com/calendar/v3/calendars/primary/events?timeMin=%s&timeMax=%s&singleEvents=true",
		url.QueryEscape(timeMin), url.QueryEscape(timeMax),
	)
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Items []struct {
			ID          string `json:"id"`
			Summary     string `json:"summary"`
			Description string `json:"description"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	var objs []Objective
	for _, ev := range result.Items {
		if c.processedIDs[ev.ID] {
			continue
		}
		if !strings.Contains(ev.Summary, "[auto]") {
			continue
		}
		c.processedIDs[ev.ID] = true
		objs = append(objs, Objective{
			Source:  "calendar",
			Title:   ev.Summary,
			Body:    ev.Description,
			ReplyTo: fmt.Sprintf("calendar:%s", ev.ID),
		})
	}
	return objs, nil
}

// ---------------------------------------------------------------------------
// GitHubPlugin
// ---------------------------------------------------------------------------

type GitHubPlugin struct {
	token        string
	owner        string
	repo         string
	processedIDs map[int]bool
}

func NewGitHubPlugin() *GitHubPlugin {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		return nil
	}
	owner := os.Getenv("GITHUB_OWNER")
	if owner == "" {
		owner = "timholm"
	}
	repo := os.Getenv("GITHUB_REPO")
	if repo == "" {
		repo = "workcenter"
	}
	return &GitHubPlugin{
		token:        token,
		owner:        owner,
		repo:         repo,
		processedIDs: make(map[int]bool),
	}
}

func (g *GitHubPlugin) Name() string { return "github" }

func (g *GitHubPlugin) Poll(ctx context.Context) ([]Objective, error) {
	u := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues?labels=auto&state=open&per_page=10",
		url.PathEscape(g.owner), url.PathEscape(g.repo))
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var issues []struct {
		Number int    `json:"number"`
		Title  string `json:"title"`
		Body   string `json:"body"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&issues); err != nil {
		return nil, err
	}

	var objs []Objective
	for _, iss := range issues {
		if g.processedIDs[iss.Number] {
			continue
		}
		g.processedIDs[iss.Number] = true
		objs = append(objs, Objective{
			Source:  "github",
			Title:   iss.Title,
			Body:    iss.Body,
			ReplyTo: fmt.Sprintf("github:%s/%s#%d", g.owner, g.repo, iss.Number),
		})
		go g.commentAndClose(iss.Number)
	}
	return objs, nil
}

func (g *GitHubPlugin) commentAndClose(number int) {
	base := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues/%d",
		url.PathEscape(g.owner), url.PathEscape(g.repo), number)

	// Post completion comment
	commentBody, _ := json.Marshal(map[string]string{
		"body": "WorkCenter received this objective and is processing it.",
	})
	req, err := http.NewRequest("POST", base+"/comments", strings.NewReader(string(commentBody)))
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	resp.Body.Close()

	// Close the issue
	closeBody, _ := json.Marshal(map[string]string{"state": "closed"})
	req, err = http.NewRequest("PATCH", base, strings.NewReader(string(closeBody)))
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	resp.Body.Close()
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

