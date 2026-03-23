package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/workcenter/workcenter/internal/triggers"
)

// RegisterWebhookRoutes wires webhook endpoints into the mux.
func (h *Handler) RegisterWebhookRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/webhook/forgejo", h.handleForgejoWebhook)
	mux.HandleFunc("POST /api/webhook/github", h.handleGitHubWebhook)
}

func (h *Handler) triggersDir() string {
	return filepath.Join(h.Watcher.BaseDir(), "tasks", "triggers")
}

// --- POST /api/webhook/forgejo ---

func (h *Handler) handleForgejoWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)) // 1MB limit
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}

	if !verifySignature(r.Header.Get("X-Forgejo-Signature"), body) {
		http.Error(w, `{"error":"invalid signature"}`, http.StatusForbidden)
		return
	}

	event := r.Header.Get("X-Forgejo-Event")
	if event == "" {
		event = r.Header.Get("X-Gitea-Event")
	}

	var trigger *triggers.TriggerFile

	switch event {
	case "push":
		trigger = h.parseForgejoRefPush(body)
	case "issues":
		trigger = h.parseForgejoIssue(body)
	case "pull_request":
		trigger = h.parseForgejoPR(body)
	default:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"ok": "true", "action": "ignored", "event": event})
		return
	}

	if trigger == nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"ok": "true", "action": "skipped"})
		return
	}

	if err := triggers.WriteTrigger(h.triggersDir(), *trigger); err != nil {
		log.Printf("webhook: failed to write trigger: %v", err)
		http.Error(w, `{"error":"failed to write trigger"}`, http.StatusInternalServerError)
		return
	}

	log.Printf("webhook: forgejo %s -> trigger %q", event, trigger.Title)

	// Check for self-build: if the repo is workcenter itself, submit a review objective
	if trigger.Metadata["repo"] != "" && strings.Contains(trigger.Metadata["repo"], "workcenter") && event == "push" {
		selfTrigger := triggers.TriggerFile{
			Source: "self-build",
			Title:  fmt.Sprintf("Review self-build push to %s", trigger.Metadata["ref"]),
			Body:   "Review and validate changes pushed to the workcenter repository. Run tests, check for regressions, and merge if safe.",
			Metadata: map[string]string{
				"repo":  trigger.Metadata["repo"],
				"ref":   trigger.Metadata["ref"],
				"event": "self-build",
			},
		}
		triggers.WriteTrigger(h.triggersDir(), selfTrigger)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"ok": "true", "trigger": trigger.ID})
}

func (h *Handler) parseForgejoRefPush(body []byte) *triggers.TriggerFile {
	var payload struct {
		Ref     string `json:"ref"`
		Pusher  struct{ Login string `json:"login"` } `json:"pusher"`
		Repo    struct{ FullName string `json:"full_name"` } `json:"repository"`
		Commits []struct {
			Message string `json:"message"`
		} `json:"commits"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil
	}

	branch := strings.TrimPrefix(payload.Ref, "refs/heads/")
	var messages []string
	for _, c := range payload.Commits {
		msg := strings.SplitN(c.Message, "\n", 2)[0]
		messages = append(messages, msg)
	}

	return &triggers.TriggerFile{
		Source: "forgejo",
		Title:  fmt.Sprintf("Push to %s/%s by %s", payload.Repo.FullName, branch, payload.Pusher.Login),
		Body:   fmt.Sprintf("Review and test push to %s by %s.\n\nCommits:\n- %s", branch, payload.Pusher.Login, strings.Join(messages, "\n- ")),
		Metadata: map[string]string{
			"repo":   payload.Repo.FullName,
			"ref":    branch,
			"event":  "push",
			"pusher": payload.Pusher.Login,
		},
	}
}

func (h *Handler) parseForgejoIssue(body []byte) *triggers.TriggerFile {
	var payload struct {
		Action string `json:"action"`
		Issue  struct {
			Number int    `json:"number"`
			Title  string `json:"title"`
			Body   string `json:"body"`
		} `json:"issue"`
		Repo struct{ FullName string `json:"full_name"` } `json:"repository"`
	}
	if err := json.Unmarshal(body, &payload); err != nil || payload.Action != "opened" {
		return nil
	}

	return &triggers.TriggerFile{
		Source:  "forgejo",
		Title:   fmt.Sprintf("Issue #%d: %s", payload.Issue.Number, payload.Issue.Title),
		Body:    fmt.Sprintf("Handle issue #%d in %s: %s\n\n%s", payload.Issue.Number, payload.Repo.FullName, payload.Issue.Title, payload.Issue.Body),
		ReplyTo: fmt.Sprintf("forgejo:%s#%d", payload.Repo.FullName, payload.Issue.Number),
		Metadata: map[string]string{
			"repo":   payload.Repo.FullName,
			"event":  "issues",
			"action": payload.Action,
			"number": fmt.Sprintf("%d", payload.Issue.Number),
		},
	}
}

func (h *Handler) parseForgejoPR(body []byte) *triggers.TriggerFile {
	var payload struct {
		Action      string `json:"action"`
		PullRequest struct {
			Number int    `json:"number"`
			Title  string `json:"title"`
			Body   string `json:"body"`
		} `json:"pull_request"`
		Repo struct{ FullName string `json:"full_name"` } `json:"repository"`
	}
	if err := json.Unmarshal(body, &payload); err != nil || payload.Action != "opened" {
		return nil
	}

	return &triggers.TriggerFile{
		Source:  "forgejo",
		Title:   fmt.Sprintf("PR #%d: %s", payload.PullRequest.Number, payload.PullRequest.Title),
		Body:    fmt.Sprintf("Review PR #%d in %s: %s\n\n%s", payload.PullRequest.Number, payload.Repo.FullName, payload.PullRequest.Title, payload.PullRequest.Body),
		ReplyTo: fmt.Sprintf("forgejo:%s!%d", payload.Repo.FullName, payload.PullRequest.Number),
		Metadata: map[string]string{
			"repo":   payload.Repo.FullName,
			"event":  "pull_request",
			"action": payload.Action,
			"number": fmt.Sprintf("%d", payload.PullRequest.Number),
		},
	}
}

// --- POST /api/webhook/github ---

func (h *Handler) handleGitHubWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}

	if !verifyHubSignature(r.Header.Get("X-Hub-Signature-256"), body) {
		http.Error(w, `{"error":"invalid signature"}`, http.StatusForbidden)
		return
	}

	event := r.Header.Get("X-GitHub-Event")

	var trigger *triggers.TriggerFile

	switch event {
	case "push":
		trigger = h.parseGitHubPush(body)
	case "issues":
		trigger = h.parseGitHubIssue(body)
	case "pull_request":
		trigger = h.parseGitHubPR(body)
	default:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"ok": "true", "action": "ignored", "event": event})
		return
	}

	if trigger == nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"ok": "true", "action": "skipped"})
		return
	}

	if err := triggers.WriteTrigger(h.triggersDir(), *trigger); err != nil {
		log.Printf("webhook: failed to write trigger: %v", err)
		http.Error(w, `{"error":"failed to write trigger"}`, http.StatusInternalServerError)
		return
	}

	log.Printf("webhook: github %s -> trigger %q", event, trigger.Title)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"ok": "true", "trigger": trigger.ID})
}

func (h *Handler) parseGitHubPush(body []byte) *triggers.TriggerFile {
	var payload struct {
		Ref    string `json:"ref"`
		Pusher struct{ Name string `json:"name"` } `json:"pusher"`
		Repo   struct{ FullName string `json:"full_name"` } `json:"repository"`
		Commits []struct {
			Message string `json:"message"`
		} `json:"commits"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil
	}

	branch := strings.TrimPrefix(payload.Ref, "refs/heads/")
	var messages []string
	for _, c := range payload.Commits {
		msg := strings.SplitN(c.Message, "\n", 2)[0]
		messages = append(messages, msg)
	}

	return &triggers.TriggerFile{
		Source: "github",
		Title:  fmt.Sprintf("Push to %s/%s by %s", payload.Repo.FullName, branch, payload.Pusher.Name),
		Body:   fmt.Sprintf("Review push to %s by %s.\n\nCommits:\n- %s", branch, payload.Pusher.Name, strings.Join(messages, "\n- ")),
		Metadata: map[string]string{
			"repo":   payload.Repo.FullName,
			"ref":    branch,
			"event":  "push",
			"pusher": payload.Pusher.Name,
		},
	}
}

func (h *Handler) parseGitHubIssue(body []byte) *triggers.TriggerFile {
	var payload struct {
		Action string `json:"action"`
		Issue  struct {
			Number int    `json:"number"`
			Title  string `json:"title"`
			Body   string `json:"body"`
			Labels []struct{ Name string `json:"name"` } `json:"labels"`
		} `json:"issue"`
		Repo struct{ FullName string `json:"full_name"` } `json:"repository"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil
	}

	// Only process opened issues, or labeled issues with "auto" label
	if payload.Action == "opened" {
		// Accept all opened issues
	} else if payload.Action == "labeled" {
		hasAuto := false
		for _, l := range payload.Issue.Labels {
			if l.Name == "auto" {
				hasAuto = true
				break
			}
		}
		if !hasAuto {
			return nil
		}
	} else {
		return nil
	}

	return &triggers.TriggerFile{
		Source:  "github",
		Title:   fmt.Sprintf("Issue #%d: %s", payload.Issue.Number, payload.Issue.Title),
		Body:    fmt.Sprintf("Handle issue #%d in %s: %s\n\n%s", payload.Issue.Number, payload.Repo.FullName, payload.Issue.Title, payload.Issue.Body),
		ReplyTo: fmt.Sprintf("github:%s#%d", payload.Repo.FullName, payload.Issue.Number),
		Metadata: map[string]string{
			"repo":   payload.Repo.FullName,
			"event":  "issues",
			"action": payload.Action,
			"number": fmt.Sprintf("%d", payload.Issue.Number),
		},
	}
}

func (h *Handler) parseGitHubPR(body []byte) *triggers.TriggerFile {
	var payload struct {
		Action      string `json:"action"`
		PullRequest struct {
			Number int    `json:"number"`
			Title  string `json:"title"`
			Body   string `json:"body"`
		} `json:"pull_request"`
		Repo struct{ FullName string `json:"full_name"` } `json:"repository"`
	}
	if err := json.Unmarshal(body, &payload); err != nil || payload.Action != "opened" {
		return nil
	}

	return &triggers.TriggerFile{
		Source:  "github",
		Title:   fmt.Sprintf("PR #%d: %s", payload.PullRequest.Number, payload.PullRequest.Title),
		Body:    fmt.Sprintf("Review PR #%d in %s: %s\n\n%s", payload.PullRequest.Number, payload.Repo.FullName, payload.PullRequest.Title, payload.PullRequest.Body),
		ReplyTo: fmt.Sprintf("github:%s#%d", payload.Repo.FullName, payload.PullRequest.Number),
		Metadata: map[string]string{
			"repo":   payload.Repo.FullName,
			"event":  "pull_request",
			"action": payload.Action,
			"number": fmt.Sprintf("%d", payload.PullRequest.Number),
		},
	}
}

// --- Signature verification ---

func verifySignature(signature string, body []byte) bool {
	secret := os.Getenv("WEBHOOK_SECRET")
	if secret == "" {
		return true // No secret configured, allow all
	}
	if signature == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expected))
}

func verifyHubSignature(signature string, body []byte) bool {
	secret := os.Getenv("WEBHOOK_SECRET")
	if secret == "" {
		return true // No secret configured, allow all
	}
	if signature == "" || !strings.HasPrefix(signature, "sha256=") {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expected))
}
