package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/workcenter/workcenter/internal/orchestrator"
	"github.com/workcenter/workcenter/internal/watcher"
	"github.com/workcenter/workcenter/internal/ws"
)

// Handler holds references to shared state for API endpoints.
type Handler struct {
	Watcher *watcher.Watcher
	Hub          *ws.Hub
	Orchestrator *orchestrator.Orchestrator

	// SSE subscribers
	sseMu   sync.Mutex
	sseSubs map[chan []byte]struct{}
}

// New creates a new API handler.
func New(w *watcher.Watcher, hub *ws.Hub, orch *orchestrator.Orchestrator) *Handler {
	return &Handler{
		Watcher:      w,
		Hub:          hub,
		Orchestrator: orch,
		sseSubs: make(map[chan []byte]struct{}),
	}
}

// RegisterRoutes wires up all API routes on the given mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// Legacy routes (backwards compatibility)
	mux.HandleFunc("GET /health", h.handleHealth)
	mux.HandleFunc("GET /api/teams", h.handleGetTeams)
	mux.HandleFunc("GET /api/teams/{team}/tasks", h.handleGetTeamTasks)
	mux.HandleFunc("POST /api/spawn", h.handleSpawn)
	mux.HandleFunc("POST /api/nudge", h.handleNudge)
	mux.HandleFunc("DELETE /api/agent", h.handleDeleteAgent)
	mux.HandleFunc("GET /api/events", h.handleSSE)
	mux.HandleFunc("GET /ws", h.Hub.HandleWS)

	// Versioned routes (/api/v1/)
	mux.HandleFunc("GET /api/v1/teams", h.handleGetTeams)
	mux.HandleFunc("GET /api/v1/teams/{team}/tasks", h.handleGetTeamTasks)
	mux.HandleFunc("POST /api/v1/spawn", h.handleSpawn)
	mux.HandleFunc("POST /api/v1/nudge", h.handleNudge)
	mux.HandleFunc("DELETE /api/v1/agent", h.handleDeleteAgent)
	mux.HandleFunc("GET /api/v1/events", h.handleSSE)
	mux.HandleFunc("POST /api/v1/decompose", h.handleDecompose)

	// Full system status (machine-readable, one call gets everything)
	mux.HandleFunc("GET /api/v1/status", h.handleStatus)

	// Auth management
	mux.HandleFunc("GET /api/v1/auth/status", h.handleAuthStatus)
	mux.HandleFunc("POST /api/v1/auth/credentials", h.handleSetCredentials)

	// Agent observability
	mux.HandleFunc("GET /api/v1/agents", h.handleListAgents)
	mux.HandleFunc("GET /api/v1/agents/{name}/stream", h.handleAgentStream)
	mux.HandleFunc("POST /api/v1/agents/{name}/kill", h.handleKillAgent)

	// Deploy webhook (GitHub Actions calls this after image push)
	mux.HandleFunc("POST /api/v1/deploy", h.handleDeploy)

	// DevTools reverse proxy (claude-devtools service)
	devtoolsURL := os.Getenv("DEVTOOLS_URL")
	if devtoolsURL == "" {
		devtoolsURL = "http://devtools.claude-agents.svc:3456"
	}
	if target, err := url.Parse(devtoolsURL); err == nil {
		proxy := httputil.NewSingleHostReverseProxy(target)
		// Serve devtools UI at /devtools/
		devtoolsHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.URL.Path = r.URL.Path[len("/devtools"):]
			if r.URL.Path == "" {
				r.URL.Path = "/"
			}
			proxy.ServeHTTP(w, r)
		})
		mux.Handle("GET /devtools/", devtoolsHandler)
		mux.Handle("POST /devtools/", devtoolsHandler)

		// Devtools frontend uses absolute /api/* paths for its own API calls.
		// Proxy unmatched /api/ requests to devtools. WorkCenter's own routes
		// (e.g. GET /api/teams, POST /api/v1/decompose) are more specific and
		// take priority in Go 1.22's ServeMux.
		devtoolsAPIProxy := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			proxy.ServeHTTP(w, r)
		})
		mux.Handle("GET /api/projects", devtoolsAPIProxy)
		mux.Handle("GET /api/repository-groups", devtoolsAPIProxy)
		mux.Handle("GET /api/config", devtoolsAPIProxy)
		mux.Handle("POST /api/config/", devtoolsAPIProxy)
		mux.Handle("GET /api/notifications", devtoolsAPIProxy)
		mux.Handle("POST /api/notifications/", devtoolsAPIProxy)
		mux.Handle("GET /api/contexts/", devtoolsAPIProxy)
		mux.Handle("GET /api/sessions/", devtoolsAPIProxy)
		mux.Handle("GET /api/version", devtoolsAPIProxy)
		mux.Handle("GET /api/search", devtoolsAPIProxy)
		mux.Handle("GET /api/read-agent-configs", devtoolsAPIProxy)
		mux.Handle("GET /api/read-claude-md", devtoolsAPIProxy)
		mux.Handle("GET /api/read-mentioned-file", devtoolsAPIProxy)
		mux.Handle("GET /api/validate/", devtoolsAPIProxy)
	}

	// Uptime Kuma proxy
	uptimeURL := os.Getenv("UPTIME_KUMA_URL")
	if uptimeURL == "" {
		uptimeURL = "http://uptime-kuma.uptime-kuma.svc:80"
	}
	mux.HandleFunc("GET /api/v1/uptime/health", h.makeUptimeHealthHandler(uptimeURL))
	mux.HandleFunc("GET /api/v1/uptime/status-page/{slug}", h.makeUptimeStatusPageHandler(uptimeURL))

	// Git webhooks (Forgejo + GitHub)
	h.RegisterWebhookRoutes(mux)
}

// BroadcastEvent sends a watcher event to both WebSocket and SSE clients.
func (h *Handler) BroadcastEvent(ev watcher.Event) {
	// WebSocket
	h.Hub.Broadcast(ev)

	// SSE (flatten to match frontend's expected format)
	msg, err := ws.FlattenEvent(ev)
	if err != nil {
		return
	}
	h.sseMu.Lock()
	for ch := range h.sseSubs {
		select {
		case ch <- msg:
		default:
			// Drop if subscriber is slow
		}
	}
	h.sseMu.Unlock()
}

// --- GET /health ---

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// --- GET /api/v1/status ---
// Returns complete system state in a single call. Designed for machine consumption
// (Claude agents, scripts, monitoring). No clicking or browsing required.

func (h *Handler) handleStatus(w http.ResponseWriter, r *http.Request) {
	teams := h.Watcher.Teams()
	allTasks := h.Watcher.Tasks("")

	type agentInfo struct {
		Name  string `json:"name"`
		Role  string `json:"role"`
		State string `json:"state"`
	}
	type taskInfo struct {
		ID        string   `json:"id"`
		Subject   string   `json:"subject"`
		Status    string   `json:"status"`
		Owner     string   `json:"owner,omitempty"`
		BlockedBy []string `json:"blockedBy,omitempty"`
	}
	type teamInfo struct {
		Name   string      `json:"name"`
		Agents []agentInfo `json:"agents"`
		Tasks  []taskInfo  `json:"tasks"`
	}

	var teamList []teamInfo
	totalAgents, totalTasks, activeTasks, doneTasks, blockedTasks := 0, 0, 0, 0, 0
	for name, tc := range teams {
		var agents []agentInfo
		for _, m := range tc.Members {
			agents = append(agents, agentInfo{Name: m.Name, Role: m.Role, State: m.State})
			totalAgents++
		}
		var tasks []taskInfo
		for _, t := range allTasks[name] {
			tasks = append(tasks, taskInfo{ID: t.ID, Subject: t.Subject, Status: t.Status, Owner: t.Owner, BlockedBy: t.BlockedBy})
			totalTasks++
			switch t.Status {
			case "in_progress":
				activeTasks++
			case "completed":
				doneTasks++
			case "blocked":
				blockedTasks++
			}
		}
		teamList = append(teamList, teamInfo{Name: name, Agents: agents, Tasks: tasks})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":       "ok",
		"teams":        teamList,
		"totalAgents":  totalAgents,
		"totalTasks":   totalTasks,
		"activeTasks":  activeTasks,
		"doneTasks":    doneTasks,
		"blockedTasks": blockedTasks,
	})
}

// --- GET /api/teams ---

type teamSummary struct {
	Name        string           `json:"name"`
	Members     []watcher.Member `json:"members"`
	TaskCount   int              `json:"taskCount"`
	ActiveTasks int              `json:"activeTasks"`
}

func (h *Handler) handleGetTeams(w http.ResponseWriter, r *http.Request) {
	teams := h.Watcher.Teams()
	allTasks := h.Watcher.Tasks("")

	var summaries []teamSummary
	for name, tc := range teams {
		tasks := allTasks[name]
		active := 0
		for _, t := range tasks {
			if t.Status == "in_progress" {
				active++
			}
		}
		summaries = append(summaries, teamSummary{
			Name:        tc.Name,
			Members:     tc.Members,
			TaskCount:   len(tasks),
			ActiveTasks: active,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"teams": summaries,
	})
}

// --- GET /api/teams/{team}/tasks ---

func (h *Handler) handleGetTeamTasks(w http.ResponseWriter, r *http.Request) {
	team := r.PathValue("team")
	if team == "" {
		http.Error(w, `{"error":"team is required"}`, http.StatusBadRequest)
		return
	}

	tasks := h.Watcher.Tasks(team)
	teamTasks := tasks[team]

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"tasks": teamTasks,
	})
}

// --- POST /api/spawn ---

type SpawnRequest struct {
	Team   string `json:"team"`
	Role   string `json:"role"`
	Name   string `json:"name,omitempty"`
	Prompt string `json:"prompt"`
}

func (h *Handler) handleSpawn(w http.ResponseWriter, r *http.Request) {
	var req SpawnRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}
	if req.Team == "" || req.Prompt == "" {
		http.Error(w, `{"error":"team and prompt are required"}`, http.StatusBadRequest)
		return
	}
	if req.Role == "" {
		req.Role = "worker"
	}
	if req.Name == "" {
		req.Name = fmt.Sprintf("%s-%s-%d", req.Team, req.Role, time.Now().UnixMilli()%10000)
	}

	agent, err := h.Orchestrator.Spawn(req.Team, req.Name, req.Role, req.Prompt)
	if err != nil {
		log.Printf("spawn error: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"agent": agent.Name,
		"team":  agent.Team,
		"role":  agent.Role,
		"state": "working",
		"pid":   agent.PID,
	})
}

// --- POST /api/nudge ---

type NudgeRequest struct {
	Agent   string `json:"agent"`
	Team    string `json:"team"`
	Message string `json:"message"`
}

func (h *Handler) handleNudge(w http.ResponseWriter, r *http.Request) {
	var req NudgeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}
	if req.Agent == "" || req.Message == "" {
		http.Error(w, `{"error":"agent and message are required"}`, http.StatusBadRequest)
		return
	}

	if req.Team == "" {
		req.Team = "default"
	}
	if err := h.Orchestrator.Nudge(req.Team, req.Agent, req.Message); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"ok": "true"})
}

// --- DELETE /api/agent ---

type DeleteAgentRequest struct {
	Agent string `json:"agent"`
	Team  string `json:"team"`
}

func (h *Handler) handleDeleteAgent(w http.ResponseWriter, r *http.Request) {
	var req DeleteAgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}
	if req.Agent == "" {
		http.Error(w, `{"error":"agent is required"}`, http.StatusBadRequest)
		return
	}

	if err := h.Orchestrator.Kill(req.Agent); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"ok": "true"})
}

// --- POST /api/v1/decompose ---


func (h *Handler) handleDecompose(w http.ResponseWriter, r *http.Request) {
	var req DecomposeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}
	if req.Objective == "" {
		http.Error(w, `{"error":"objective is required"}`, http.StatusBadRequest)
		return
	}
	if req.Team == "" {
		req.Team = "default"
	}
	tasks, err := h.Orchestrator.DecomposeAndExecute(req.Team, req.Objective, "")
	if err != nil {
		log.Printf("decompose error: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"team": req.Team, "tasks": tasks})
}

type DecomposeRequest struct {
	Objective string `json:"objective"`
	Team      string `json:"team,omitempty"`
}

func (h *Handler) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan []byte, 64)

	h.sseMu.Lock()
	h.sseSubs[ch] = struct{}{}
	h.sseMu.Unlock()

	defer func() {
		h.sseMu.Lock()
		delete(h.sseSubs, ch)
		h.sseMu.Unlock()
		close(ch)
	}()

	// Send initial keepalive
	fmt.Fprintf(w, ": connected\n\n")
	flusher.Flush()

	// Keepalive ticker
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-ch:
			fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		case <-ticker.C:
			fmt.Fprintf(w, ": keepalive\n\n")
			flusher.Flush()
		}
	}
}

// --- GET /api/v1/auth/status ---

func (h *Handler) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	credPath := filepath.Join(h.Watcher.BaseDir(), ".credentials.json")
	w.Header().Set("Content-Type", "application/json")

	data, err := os.ReadFile(credPath)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"authenticated": false,
			"error":         "No credentials found",
		})
		return
	}

	var creds struct {
		ClaudeAiOauth struct {
			ExpiresAt        int64  `json:"expiresAt"`
			SubscriptionType string `json:"subscriptionType"`
			RateLimitTier    string `json:"rateLimitTier"`
		} `json:"claudeAiOauth"`
	}
	if err := json.Unmarshal(data, &creds); err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"authenticated": false,
			"error":         "Invalid credentials format",
		})
		return
	}

	expiresAt := time.UnixMilli(creds.ClaudeAiOauth.ExpiresAt)
	expired := time.Now().After(expiresAt)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"authenticated":    !expired,
		"subscriptionType": creds.ClaudeAiOauth.SubscriptionType,
		"rateLimitTier":    creds.ClaudeAiOauth.RateLimitTier,
		"expiresAt":        creds.ClaudeAiOauth.ExpiresAt,
		"expired":          expired,
	})
}

// --- POST /api/v1/auth/credentials ---
// Accepts Claude OAuth credentials JSON and writes to the credentials file.
// This lets users paste credentials from their local machine into the dashboard.

func (h *Handler) handleSetCredentials(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}

	// Validate it's proper JSON with the expected structure
	var creds struct {
		ClaudeAiOauth struct {
			AccessToken  string `json:"accessToken"`
			RefreshToken string `json:"refreshToken"`
		} `json:"claudeAiOauth"`
	}
	if err := json.Unmarshal(body, &creds); err != nil || creds.ClaudeAiOauth.AccessToken == "" {
		http.Error(w, `{"error":"invalid credentials format, expected {claudeAiOauth: {accessToken, refreshToken, ...}}"}`, http.StatusBadRequest)
		return
	}

	credPath := filepath.Join(h.Watcher.BaseDir(), ".credentials.json")
	if err := os.WriteFile(credPath, body, 0600); err != nil {
		log.Printf("auth: failed to write credentials: %v", err)
		http.Error(w, `{"error":"failed to save credentials"}`, http.StatusInternalServerError)
		return
	}

	log.Printf("auth: credentials updated (subscription=%s)", creds.ClaudeAiOauth.AccessToken[:20]+"...")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"ok": "true"})
}

// --- POST /api/v1/deploy ---
// Called by GitHub Actions after pushing a new image.
// Validates the deploy token, then gracefully exits so K8s restarts with the new image.

func (h *Handler) handleDeploy(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	expected := os.Getenv("DEPLOY_TOKEN")
	if expected == "" || token != "Bearer "+expected {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"ok": "true", "action": "restarting"})

	log.Printf("deploy: received deploy webhook, restarting in 2s...")
	go func() {
		time.Sleep(2 * time.Second)
		os.Exit(0)
	}()
}

// --- GET /api/v1/agents ---
// Lists all running agents with their current state.

func (h *Handler) handleListAgents(w http.ResponseWriter, r *http.Request) {
	agents := h.Orchestrator.ListAgents()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"agents": agents})
}

// --- GET /api/v1/agents/{name}/stream ---
// Returns the stream log for an agent — every thought, tool call, and result.

func (h *Handler) handleAgentStream(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		http.Error(w, `{"error":"agent name required"}`, http.StatusBadRequest)
		return
	}
	stream := h.Orchestrator.GetAgentStream(name)
	if stream == nil {
		http.Error(w, `{"error":"agent not found"}`, http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"agent": name, "stream": stream})
}

// --- POST /api/v1/agents/{name}/kill ---
// Stops a running agent.

func (h *Handler) handleKillAgent(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		http.Error(w, `{"error":"agent name required"}`, http.StatusBadRequest)
		return
	}
	if err := h.Orchestrator.Kill(name); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"ok": "true", "killed": name})
}

// --- Uptime Kuma proxy handlers ---

func (h *Handler) makeUptimeHealthHandler(baseURL string) http.HandlerFunc {
	client := &http.Client{Timeout: 5 * time.Second}
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := client.Get(baseURL + "/api/entry-page")
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			json.NewEncoder(w).Encode(map[string]interface{}{"reachable": false, "error": err.Error()})
			return
		}
		resp.Body.Close()
		json.NewEncoder(w).Encode(map[string]interface{}{"reachable": resp.StatusCode < 400, "statusCode": resp.StatusCode})
	}
}

func (h *Handler) makeUptimeStatusPageHandler(baseURL string) http.HandlerFunc {
	client := &http.Client{Timeout: 5 * time.Second}
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		if slug == "" {
			slug = "default"
		}
		resp, err := client.Get(baseURL + "/api/status-page/heartbeat/" + slug)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		w.WriteHeader(resp.StatusCode)
		w.Write(body)
	}
}
