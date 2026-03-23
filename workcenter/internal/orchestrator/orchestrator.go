package orchestrator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/workcenter/workcenter/internal/watcher"
)

// StreamMessage represents a line from Claude's --output-format stream-json.
type StreamMessage struct {
	Type    string          `json:"type"`
	Message json.RawMessage `json:"message,omitempty"`
	Result  string          `json:"result,omitempty"`
	CostUSD float64         `json:"cost_usd,omitempty"`
}

// StreamEntry is a single event in an agent's stream log.
type StreamEntry struct {
	Ts      string          `json:"ts"`
	Type    string          `json:"type"`    // assistant, tool_use, tool_result, result, system
	Summary string          `json:"summary"` // human-readable one-liner
	Raw     json.RawMessage `json:"raw,omitempty"`
}

const maxStreamEntries = 500

type RunningAgent struct {
	Name     string    `json:"name"`
	Team     string    `json:"team"`
	Role     string    `json:"role"`
	State    string    `json:"state"` // starting, working, idle, done, error
	TaskID   string    `json:"taskId,omitempty"`
	PID      int       `json:"pid"`
	Started  time.Time `json:"started"`
	CostUSD  float64   `json:"costUsd"`
	LastText string    `json:"lastText,omitempty"`

	mu     sync.Mutex
	cmd    *exec.Cmd
	cancel context.CancelFunc
	done   chan struct{}
	output bytes.Buffer
	err    error

	// Stream log — ring buffer of recent events for observability
	Stream []StreamEntry `json:"-"`
}

type Orchestrator struct {
	claudeDir    string
	claudeBin    string
	anthropicKey string
	pollInterval time.Duration
	mu           sync.Mutex
	agents       map[string]*RunningAgent
	watcher      *watcher.Watcher
	plugins      []Plugin
	objectives   chan Objective
	stopCh       chan struct{}
}

func New(claudeDir string, w *watcher.Watcher) *Orchestrator {
	claudeBin := "claude"
	if p, err := exec.LookPath("claude"); err == nil {
		claudeBin = p
	}
	return &Orchestrator{
		claudeDir:    claudeDir,
		claudeBin:    claudeBin,
		pollInterval: 30 * time.Second,
		agents:       make(map[string]*RunningAgent),
		watcher:      w,
		objectives:   make(chan Objective, 64),
		stopCh:       make(chan struct{}),
	}
}

func NewFromConfig(cfg Config, w *watcher.Watcher) *Orchestrator {
	o := New(cfg.ClaudeDir, w)
	o.anthropicKey = cfg.AnthropicKey
	if cfg.PollInterval > 0 {
		o.pollInterval = cfg.PollInterval
	}
	return o
}

func (o *Orchestrator) Spawn(team, name, role, prompt string) (*RunningAgent, error) {
	o.mu.Lock()
	if _, exists := o.agents[name]; exists {
		o.mu.Unlock()
		return nil, fmt.Errorf("agent %q already running", name)
	}
	o.mu.Unlock()

	teamDir := filepath.Join(o.claudeDir, "teams", team)
	tasksDir := filepath.Join(o.claudeDir, "tasks", team)
	os.MkdirAll(teamDir, 0755)
	os.MkdirAll(tasksDir, 0755)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	// Set working directory so claude-devtools can find sessions
	// (project dir name derived from cwd — "/" encodes to "-" which devtools rejects)
	workDir := filepath.Join(o.claudeDir, "workspace")
	os.MkdirAll(workDir, 0755)

	cmd := exec.CommandContext(ctx, o.claudeBin,
		"--print",
		"--output-format", "stream-json",
		"--verbose",
		"-p", prompt,
	)
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(), "CLAUDE_CODE_ENTRYPOINT=workcenter")

	// Pipe stdout for stream-json parsing
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}
	cmd.Stderr = &bytes.Buffer{}

	agent := &RunningAgent{
		Name: name, Team: team, Role: role, State: "starting",
		Started: time.Now(), cmd: cmd, cancel: cancel,
		done: make(chan struct{}),
	}

	if err := cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to start claude: %w", err)
	}
	agent.PID = cmd.Process.Pid
	agent.mu.Lock()
	agent.State = "working"
	agent.mu.Unlock()

	o.mu.Lock()
	o.agents[name] = agent
	o.mu.Unlock()

	o.updateTeamConfig(team, name, role, "working", agent.PID)
	log.Printf("orchestrator: spawned %q (PID %d) team=%q", name, agent.PID, team)

	// Parse stream-json output in background
	go o.ReadStream(agent, stdout)

	// Wait for process completion
	go func() {
		agent.err = cmd.Wait()
		close(agent.done)

		agent.mu.Lock()
		if agent.err != nil {
			if agent.State != "done" {
				agent.State = "error"
			}
			log.Printf("orchestrator: %q exited with error: %v", name, agent.err)
		} else {
			if agent.State != "error" {
				agent.State = "done"
			}
			log.Printf("orchestrator: %q completed (cost=$%.4f)", name, agent.CostUSD)
		}
		state := agent.State
		agent.mu.Unlock()

		o.updateTeamConfig(team, name, role, state, 0)
		if agent.TaskID != "" && state == "done" {
			o.updateTaskStatus(team, agent.TaskID, "completed", name)
		}
		// Keep agent in memory briefly for stream access, then clean up
		time.AfterFunc(30*time.Second, func() {
			o.mu.Lock()
			delete(o.agents, name)
			o.mu.Unlock()
			// Remove completed/errored agent from team config so it leaves the graph
			o.removeAgentFromTeam(team, name)
		})
		go o.checkReadyTasks(team)
	}()

	return agent, nil
}

func (o *Orchestrator) SpawnForTask(team string, task watcher.TaskFile) (*RunningAgent, error) {
	name := task.Owner
	if name == "" {
		name = fmt.Sprintf("%s-worker-%s", team, task.ID)
	}
	prompt := fmt.Sprintf("You are an autonomous agent for team %q.\n\nTask: %s\nDescription: %s\n\nComplete this task. You have access to all tools.", team, task.Subject, task.Description)
	o.updateTaskStatus(team, task.ID, "in_progress", name)
	agent, err := o.Spawn(team, name, "worker", prompt)
	if err != nil {
		o.updateTaskStatus(team, task.ID, "pending", "")
		return nil, err
	}
	agent.TaskID = task.ID
	return agent, nil
}

func (o *Orchestrator) Nudge(team, agent, message string) error {
	teamDir := filepath.Join(o.claudeDir, "teams", team)
	os.MkdirAll(teamDir, 0755)
	msg := map[string]string{"from": "orchestrator", "to": agent, "body": message, "ts": time.Now().UTC().Format(time.RFC3339)}
	data, _ := json.Marshal(msg)
	f, err := os.OpenFile(filepath.Join(teamDir, "messages.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(data, '\n'))
	return err
}

func (o *Orchestrator) Kill(name string) error {
	o.mu.Lock()
	agent, exists := o.agents[name]
	o.mu.Unlock()
	if !exists {
		return fmt.Errorf("agent %q not found", name)
	}
	agent.cancel()
	<-agent.done
	o.mu.Lock()
	delete(o.agents, name)
	o.mu.Unlock()
	o.updateTeamConfig(agent.Team, name, agent.Role, "idle", 0)
	if agent.TaskID != "" {
		o.updateTaskStatus(agent.Team, agent.TaskID, "pending", "")
	}
	return nil
}

// AgentSnapshot is a safe, exported copy of agent state.
type AgentSnapshot struct {
	Name    string  `json:"name"`
	Team    string  `json:"team"`
	Role    string  `json:"role"`
	State   string  `json:"state"`
	TaskID  string  `json:"taskId,omitempty"`
	PID     int     `json:"pid"`
	CostUSD float64 `json:"costUsd"`
	Last    string  `json:"lastText,omitempty"`
}

// GetAgent returns a snapshot of the named agent, or nil.
func (o *Orchestrator) GetAgent(name string) *AgentSnapshot {
	o.mu.Lock()
	agent, exists := o.agents[name]
	o.mu.Unlock()
	if !exists {
		return nil
	}
	agent.mu.Lock()
	defer agent.mu.Unlock()
	return &AgentSnapshot{
		Name: agent.Name, Team: agent.Team, Role: agent.Role, State: agent.State,
		TaskID: agent.TaskID, PID: agent.PID, CostUSD: agent.CostUSD, Last: agent.LastText,
	}
}

// GetAgentStream returns the stream log for the named agent.
func (o *Orchestrator) GetAgentStream(name string) []StreamEntry {
	o.mu.Lock()
	agent, exists := o.agents[name]
	o.mu.Unlock()
	if !exists {
		return nil
	}
	agent.mu.Lock()
	defer agent.mu.Unlock()
	cp := make([]StreamEntry, len(agent.Stream))
	copy(cp, agent.Stream)
	return cp
}

// ListAgents returns snapshots of all running agents.
func (o *Orchestrator) ListAgents() []AgentSnapshot {
	o.mu.Lock()
	defer o.mu.Unlock()
	agents := make([]AgentSnapshot, 0, len(o.agents))
	for _, a := range o.agents {
		a.mu.Lock()
		agents = append(agents, AgentSnapshot{
			Name: a.Name, Team: a.Team, Role: a.Role, State: a.State,
			TaskID: a.TaskID, PID: a.PID, CostUSD: a.CostUSD, Last: a.LastText,
		})
		a.mu.Unlock()
	}
	return agents
}

type DecomposedTask struct {
	ID          string   `json:"id"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Status      string   `json:"status"`
	BlockedBy   []string `json:"blockedBy,omitempty"`
	Blocks      []string `json:"blocks,omitempty"`
}

func (o *Orchestrator) DecomposeAndExecute(team, objective, apiKey string) ([]DecomposedTask, error) {
	tasks, err := o.callDecompose(objective, apiKey)
	if err != nil {
		return nil, err
	}
	if err := o.writeTasks(team, tasks); err != nil {
		return nil, err
	}
	o.updateTeamConfig(team, "", "", "", 0)
	log.Printf("orchestrator: decomposed into %d tasks for %q", len(tasks), team)
	go o.checkReadyTasks(team)
	return tasks, nil
}

func (o *Orchestrator) RunAutoPilot() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	log.Println("orchestrator: auto-pilot started")
	for {
		select {
		case <-o.stopCh:
			return
		case <-ticker.C:
			for team, tasks := range o.watcher.Tasks("") {
				o.processTeamTasks(team, tasks)
			}
		}
	}
}

func (o *Orchestrator) Stop() {
	close(o.stopCh)
	o.mu.Lock()
	agents := make([]*RunningAgent, 0, len(o.agents))
	for _, a := range o.agents {
		agents = append(agents, a)
	}
	o.mu.Unlock()
	for _, a := range agents {
		a.cancel()
		<-a.done
	}
}

func (o *Orchestrator) checkReadyTasks(team string) {
	if tasks, ok := o.watcher.Tasks(team)[team]; ok {
		o.processTeamTasks(team, tasks)
	}
}

func (o *Orchestrator) processTeamTasks(team string, tasks []watcher.TaskFile) {
	completed := make(map[string]bool)
	for _, t := range tasks {
		if t.Status == "completed" {
			completed[t.ID] = true
		}
	}
	o.mu.Lock()
	active := 0
	assigned := make(map[string]bool)
	for _, a := range o.agents {
		if a.Team == team {
			active++
			if a.TaskID != "" {
				assigned[a.TaskID] = true
			}
		}
	}
	o.mu.Unlock()
	for _, t := range tasks {
		if active >= 4 || t.Status != "pending" || assigned[t.ID] {
			continue
		}
		blocked := false
		for _, bid := range t.BlockedBy {
			if !completed[bid] {
				blocked = true
				break
			}
		}
		if blocked {
			continue
		}
		log.Printf("orchestrator: auto-spawning for task %q in %q", t.ID, team)
		if _, err := o.SpawnForTask(team, t); err != nil {
			log.Printf("orchestrator: spawn failed for %q: %v", t.ID, err)
		} else {
			active++
		}
	}
}

func (o *Orchestrator) removeAgentFromTeam(team, agentName string) {
	teamDir := filepath.Join(o.claudeDir, "teams", team)
	configPath := filepath.Join(teamDir, "config.json")
	var tc watcher.TeamConfig
	if data, err := os.ReadFile(configPath); err == nil {
		json.Unmarshal(data, &tc)
	}
	filtered := tc.Members[:0]
	for _, m := range tc.Members {
		if m.Name != agentName {
			filtered = append(filtered, m)
		}
	}
	tc.Members = filtered
	data, _ := json.MarshalIndent(tc, "", "  ")
	os.WriteFile(configPath, data, 0644)
	log.Printf("orchestrator: removed %q from team %q config", agentName, team)
}

func (o *Orchestrator) updateTeamConfig(team, agentName, role, state string, pid int) {
	teamDir := filepath.Join(o.claudeDir, "teams", team)
	os.MkdirAll(teamDir, 0755)
	configPath := filepath.Join(teamDir, "config.json")
	var tc watcher.TeamConfig
	if data, err := os.ReadFile(configPath); err == nil {
		json.Unmarshal(data, &tc)
	}
	if tc.Name == "" {
		tc.Name = team
	}
	if agentName == "" {
		data, _ := json.MarshalIndent(tc, "", "  ")
		os.WriteFile(configPath, data, 0644)
		return
	}
	now := time.Now().UTC().Format(time.RFC3339)
	found := false
	for i := range tc.Members {
		if tc.Members[i].Name == agentName {
			tc.Members[i].State = state
			tc.Members[i].PID = pid
			tc.Members[i].LastSeen = now
			found = true
			break
		}
	}
	if !found {
		tc.Members = append(tc.Members, watcher.Member{Name: agentName, Role: role, State: state, PID: pid, StartedAt: now, LastSeen: now})
	}
	data, _ := json.MarshalIndent(tc, "", "  ")
	os.WriteFile(configPath, data, 0644)
}

func (o *Orchestrator) updateTaskStatus(team, taskID, status, owner string) {
	taskPath := filepath.Join(o.claudeDir, "tasks", team, taskID+".json")
	// If completed, remove the task file after a delay so it fades from the graph
	if status == "completed" {
		var tf watcher.TaskFile
		if data, err := os.ReadFile(taskPath); err == nil {
			json.Unmarshal(data, &tf)
		} else {
			tf.ID = taskID
		}
		tf.Status = status
		if owner != "" {
			tf.Owner = owner
		}
		tf.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		data, _ := json.MarshalIndent(tf, "", "  ")
		os.WriteFile(taskPath, data, 0644)
		// Remove completed task file after 60s
		time.AfterFunc(60*time.Second, func() {
			os.Remove(taskPath)
			log.Printf("orchestrator: removed completed task %q from %q", taskID, team)
		})
		return
	}
	var tf watcher.TaskFile
	if data, err := os.ReadFile(taskPath); err == nil {
		json.Unmarshal(data, &tf)
	} else {
		tf.ID = taskID
	}
	tf.Status = status
	if owner != "" {
		tf.Owner = owner
	}
	tf.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	data, _ := json.MarshalIndent(tf, "", "  ")
	os.WriteFile(taskPath, data, 0644)
}

func (o *Orchestrator) writeTasks(team string, tasks []DecomposedTask) error {
	dir := filepath.Join(o.claudeDir, "tasks", team)
	os.MkdirAll(dir, 0755)
	now := time.Now().UTC().Format(time.RFC3339)
	for _, t := range tasks {
		tf := watcher.TaskFile{ID: t.ID, Subject: t.Label, Description: t.Description, Status: "pending", BlockedBy: t.BlockedBy, Blocks: t.Blocks, CreatedAt: now, UpdatedAt: now}
		data, _ := json.MarshalIndent(tf, "", "  ")
		if err := os.WriteFile(filepath.Join(dir, t.ID+".json"), data, 0644); err != nil {
			return err
		}
	}
	return nil
}

func (o *Orchestrator) callDecompose(objective, _ string) ([]DecomposedTask, error) {
	prompt := fmt.Sprintf(`Decompose this objective into concrete tasks. Return ONLY a JSON array, no markdown fences, no explanation.

Objective: %q

Format: [{"id":"short-id","label":"Title","description":"Details","status":"pending","blockedBy":["dep-id"]}]

Rules: 3-8 tasks, short kebab-case IDs, first tasks have no blockedBy, use blockedBy for ordering.`, objective)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	workDir := filepath.Join(o.claudeDir, "workspace")
	os.MkdirAll(workDir, 0755)
	cmd := exec.CommandContext(ctx, o.claudeBin, "--print", "-p", prompt)
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(), "CLAUDE_CODE_ENTRYPOINT=workcenter")
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("claude CLI failed: %s", string(exitErr.Stderr))
		}
		return nil, fmt.Errorf("claude CLI error: %w", err)
	}

	text := strings.TrimSpace(string(out))
	// Strip markdown fences if present
	if strings.HasPrefix(text, "```") {
		lines := strings.Split(text, "\n")
		text = strings.Join(lines[1:len(lines)-1], "\n")
	}
	var tasks []DecomposedTask
	if err := json.Unmarshal([]byte(text), &tasks); err != nil {
		return nil, fmt.Errorf("parse error: %w\nraw output: %s", err, text)
	}
	return tasks, nil
}
