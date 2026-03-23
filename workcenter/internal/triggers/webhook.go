package triggers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/workcenter/workcenter/internal/orchestrator"
)

// WebhookHandler handles incoming webhooks from Git forges (Forgejo, GitHub)
// and converts them into objectives.
type WebhookHandler struct {
	orch        *orchestrator.Orchestrator
	triggersDir string
}

// NewWebhookHandler creates a webhook handler.
func NewWebhookHandler(orch *orchestrator.Orchestrator, triggersDir string) *WebhookHandler {
	return &WebhookHandler{
		orch:        orch,
		triggersDir: triggersDir,
	}
}

// RegisterRoutes adds webhook endpoints to the mux.
func (wh *WebhookHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/webhooks/git", wh.handleGitWebhook)
}

// forgejoEvent is the common structure for Forgejo/Gitea webhook payloads.
type forgejoEvent struct {
	Action     string `json:"action"`
	Number     int    `json:"number,omitempty"`
	Repository struct {
		FullName string `json:"full_name"`
		HTMLURL  string `json:"html_url"`
	} `json:"repository"`
	Issue *struct {
		Number int    `json:"number"`
		Title  string `json:"title"`
		Body   string `json:"body"`
		HTMLURL string `json:"html_url"`
	} `json:"issue,omitempty"`
	PullRequest *struct {
		Number int    `json:"number"`
		Title  string `json:"title"`
		Body   string `json:"body"`
		HTMLURL string `json:"html_url"`
	} `json:"pull_request,omitempty"`
	Ref    string `json:"ref,omitempty"`
	After  string `json:"after,omitempty"`
	Sender struct {
		Login string `json:"login"`
	} `json:"sender"`
}

func (wh *WebhookHandler) handleGitWebhook(w http.ResponseWriter, r *http.Request) {
	eventType := r.Header.Get("X-Forgejo-Event")
	if eventType == "" {
		eventType = r.Header.Get("X-GitHub-Event")
	}
	if eventType == "" {
		eventType = r.Header.Get("X-Gitea-Event")
	}

	var payload forgejoEvent
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}

	var trigger *TriggerFile

	switch eventType {
	case "issues":
		if payload.Action == "opened" && payload.Issue != nil {
			trigger = &TriggerFile{
				ID:     fmt.Sprintf("git-issue-%d-%d", payload.Issue.Number, time.Now().Unix()),
				Source: "git",
				Title:  fmt.Sprintf("Issue #%d: %s", payload.Issue.Number, payload.Issue.Title),
				Body:   fmt.Sprintf("New issue opened in %s:\n\n**%s**\n\n%s\n\nURL: %s", payload.Repository.FullName, payload.Issue.Title, payload.Issue.Body, payload.Issue.HTMLURL),
				Metadata: map[string]string{
					"repo":   payload.Repository.FullName,
					"number": fmt.Sprintf("%d", payload.Issue.Number),
					"url":    payload.Issue.HTMLURL,
					"type":   "issue",
				},
			}
		}

	case "pull_request":
		if payload.Action == "opened" && payload.PullRequest != nil {
			trigger = &TriggerFile{
				ID:     fmt.Sprintf("git-pr-%d-%d", payload.PullRequest.Number, time.Now().Unix()),
				Source: "git",
				Title:  fmt.Sprintf("PR #%d: %s", payload.PullRequest.Number, payload.PullRequest.Title),
				Body:   fmt.Sprintf("New PR opened in %s:\n\n**%s**\n\n%s\n\nURL: %s", payload.Repository.FullName, payload.PullRequest.Title, payload.PullRequest.Body, payload.PullRequest.HTMLURL),
				Metadata: map[string]string{
					"repo":   payload.Repository.FullName,
					"number": fmt.Sprintf("%d", payload.PullRequest.Number),
					"url":    payload.PullRequest.HTMLURL,
					"type":   "pull_request",
				},
			}
		}

	case "push":
		// Only trigger on pushes to main/master
		if payload.Ref == "refs/heads/main" || payload.Ref == "refs/heads/master" {
			trigger = &TriggerFile{
				ID:     fmt.Sprintf("git-push-%s-%d", payload.After[:8], time.Now().Unix()),
				Source: "git",
				Title:  fmt.Sprintf("Push to %s in %s", payload.Ref, payload.Repository.FullName),
				Body:   fmt.Sprintf("New push to %s in %s by %s (commit %s)", payload.Ref, payload.Repository.FullName, payload.Sender.Login, payload.After),
				Metadata: map[string]string{
					"repo":   payload.Repository.FullName,
					"ref":    payload.Ref,
					"commit": payload.After,
					"type":   "push",
				},
			}
		}
	}

	if trigger == nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ignored", "event": eventType, "action": payload.Action})
		return
	}

	// Write trigger file (file watcher will pick it up)
	if err := WriteTrigger(wh.triggersDir, *trigger); err != nil {
		log.Printf("webhook: failed to write trigger: %v", err)
		http.Error(w, `{"error":"failed to write trigger"}`, http.StatusInternalServerError)
		return
	}

	// Also submit directly to orchestrator for immediate processing
	wh.orch.SubmitObjective(trigger.ToObjective())

	log.Printf("webhook: created trigger [%s] %q", trigger.Source, trigger.Title)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"status":    "accepted",
		"triggerID": trigger.ID,
	})
}
