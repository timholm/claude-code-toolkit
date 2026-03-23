package watcher

import (
	"bufio"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"
)

// Event represents a filesystem change mapped to a domain event.
type Event struct {
	Type string          `json:"type"`
	Team string          `json:"team,omitempty"`
	Data json.RawMessage `json:"data"`
}

// TeamConfig represents ~/.claude/teams/{team}/config.json
type TeamConfig struct {
	Name      string          `json:"name"`
	Members   []Member        `json:"members"`
	CreatedAt json.RawMessage `json:"createdAt,omitempty"`
}

type Member struct {
	Name      string `json:"name"`
	Role      string `json:"role"`
	State     string `json:"state"` // idle, working, waiting, done
	PID       int    `json:"pid,omitempty"`
	StartedAt string `json:"startedAt,omitempty"`
	LastSeen  string `json:"lastSeen,omitempty"`
}

// TaskFile represents ~/.claude/tasks/{team}/{id}.json
type TaskFile struct {
	ID          string   `json:"id"`
	Subject     string   `json:"subject"`
	Description string   `json:"description,omitempty"`
	Status      string   `json:"status"` // pending, in_progress, completed, blocked
	Owner       string   `json:"owner,omitempty"`
	BlockedBy   []string `json:"blockedBy,omitempty"`
	Blocks      []string `json:"blocks,omitempty"`
	CreatedAt   string   `json:"createdAt,omitempty"`
	UpdatedAt   string   `json:"updatedAt,omitempty"`
}

// Message represents a line in ~/.claude/teams/{team}/messages.jsonl
type Message struct {
	From string `json:"from"`
	To   string `json:"to"`
	Body string `json:"body"`
	Ts   string `json:"ts"`
}

// Subscriber receives events from the watcher.
type Subscriber func(Event)

// Watcher monitors ~/.claude/teams/ and ~/.claude/tasks/ for changes.
type Watcher struct {
	baseDir  string
	teamsDir string
	tasksDir string
	fsw      *fsnotify.Watcher

	mu   sync.RWMutex
	subs []Subscriber

	// Cached state
	stateMu sync.RWMutex
	teams   map[string]*TeamConfig // team name -> config
	tasks   map[string][]TaskFile  // team name -> tasks

	// Track message file sizes for append detection
	msgSizes map[string]int64
}

// New creates a Watcher for the given base directory (e.g. ~/.claude).
func New(baseDir string) (*Watcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	teamsDir := filepath.Join(baseDir, "teams")
	tasksDir := filepath.Join(baseDir, "tasks")

	// Ensure top-level directories exist
	for _, d := range []string{teamsDir, tasksDir} {
		if err := os.MkdirAll(d, 0755); err != nil {
			fsw.Close()
			return nil, err
		}
	}

	w := &Watcher{
		baseDir:  baseDir,
		teamsDir: teamsDir,
		tasksDir: tasksDir,
		fsw:      fsw,
		teams:    make(map[string]*TeamConfig),
		tasks:    make(map[string][]TaskFile),
		msgSizes: make(map[string]int64),
	}

	// Initial scan
	w.scanAll()

	// Watch top-level directories (new team/task subdirs)
	for _, d := range []string{teamsDir, tasksDir} {
		if err := fsw.Add(d); err != nil {
			fsw.Close()
			return nil, err
		}
	}

	// Watch existing subdirectories
	w.watchSubdirs(teamsDir)
	w.watchSubdirs(tasksDir)

	return w, nil
}

// BaseDir returns the base .claude directory path.
func (w *Watcher) BaseDir() string {
	return w.baseDir
}

// Subscribe registers a callback for watcher events.
func (w *Watcher) Subscribe(fn Subscriber) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.subs = append(w.subs, fn)
}

// Teams returns the current cached team state.
func (w *Watcher) Teams() map[string]*TeamConfig {
	w.stateMu.RLock()
	defer w.stateMu.RUnlock()
	cp := make(map[string]*TeamConfig, len(w.teams))
	for k, v := range w.teams {
		cp[k] = v
	}
	return cp
}

// Tasks returns cached tasks for a specific team, or all tasks if team is empty.
func (w *Watcher) Tasks(team string) map[string][]TaskFile {
	w.stateMu.RLock()
	defer w.stateMu.RUnlock()
	if team != "" {
		result := make(map[string][]TaskFile)
		if tasks, ok := w.tasks[team]; ok {
			result[team] = tasks
		}
		return result
	}
	cp := make(map[string][]TaskFile, len(w.tasks))
	for k, v := range w.tasks {
		cp[k] = v
	}
	return cp
}

// Run starts the watcher loop. Blocks until Stop is called.
func (w *Watcher) Run() {
	for {
		select {
		case event, ok := <-w.fsw.Events:
			if !ok {
				return
			}
			w.handleEvent(event)
		case err, ok := <-w.fsw.Errors:
			if !ok {
				return
			}
			log.Printf("watcher error: %v", err)
		}
	}
}

// Stop shuts down the watcher.
func (w *Watcher) Stop() error {
	return w.fsw.Close()
}

func (w *Watcher) handleEvent(ev fsnotify.Event) {
	// New subdirectory created — start watching it
	if ev.Has(fsnotify.Create) {
		if info, err := os.Stat(ev.Name); err == nil && info.IsDir() {
			w.fsw.Add(ev.Name)
			return
		}
	}

	// Only process .json and .jsonl files
	ext := filepath.Ext(ev.Name)
	if ext != ".json" && ext != ".jsonl" {
		return
	}

	// Determine which tree we're in
	rel, err := filepath.Rel(w.baseDir, ev.Name)
	if err != nil {
		return
	}
	parts := strings.SplitN(rel, string(filepath.Separator), 3)
	if len(parts) < 3 {
		return
	}

	topDir := parts[0] // "teams" or "tasks"
	teamName := parts[1]
	fileName := parts[2]

	switch topDir {
	case "teams":
		if fileName == "config.json" {
			w.handleTeamConfigChange(teamName, ev)
		} else if fileName == "messages.jsonl" {
			w.handleMessageChange(teamName, ev.Name)
		}
	case "tasks":
		if ext == ".json" {
			w.handleTaskChange(teamName, ev)
		}
	}
}

func (w *Watcher) handleTeamConfigChange(team string, ev fsnotify.Event) {
	if ev.Has(fsnotify.Remove) || ev.Has(fsnotify.Rename) {
		w.stateMu.Lock()
		delete(w.teams, team)
		w.stateMu.Unlock()

		payload, _ := json.Marshal(map[string]interface{}{
			"team":    team,
			"members": []interface{}{},
			"tasks":   []string{},
		})
		w.broadcast(Event{Type: "team_update", Team: team, Data: payload})
		return
	}

	tc, err := readJSON[TeamConfig](ev.Name)
	if err != nil {
		log.Printf("error reading team config %s: %v", ev.Name, err)
		return
	}

	// Detect agent state changes for agent_status events
	w.stateMu.RLock()
	oldTeam := w.teams[team]
	w.stateMu.RUnlock()

	w.stateMu.Lock()
	w.teams[team] = tc
	w.stateMu.Unlock()

	// Emit agent_status for state changes
	if oldTeam != nil {
		oldStates := make(map[string]string)
		for _, m := range oldTeam.Members {
			oldStates[m.Name] = m.State
		}
		for _, m := range tc.Members {
			if oldState, exists := oldStates[m.Name]; !exists || oldState != m.State {
				statusPayload, _ := json.Marshal(map[string]string{
					"team":  team,
					"agent": m.Name,
					"state": m.State,
				})
				w.broadcast(Event{Type: "agent_status", Team: team, Data: statusPayload})
			}
		}
	}

	// Build task ID list
	w.stateMu.RLock()
	taskIDs := make([]string, 0)
	for _, t := range w.tasks[team] {
		taskIDs = append(taskIDs, t.ID)
	}
	w.stateMu.RUnlock()

	payload, _ := json.Marshal(map[string]interface{}{
		"team":    tc.Name,
		"members": tc.Members,
		"tasks":   taskIDs,
	})
	w.broadcast(Event{Type: "team_update", Team: team, Data: payload})
}

func (w *Watcher) handleTaskChange(team string, ev fsnotify.Event) {
	if ev.Has(fsnotify.Remove) || ev.Has(fsnotify.Rename) {
		// Rescan team tasks
		w.scanTeamTasks(team)
		return
	}

	tf, err := readJSON[TaskFile](ev.Name)
	if err != nil {
		log.Printf("error reading task file %s: %v", ev.Name, err)
		return
	}

	// Update cache
	w.stateMu.Lock()
	tasks := w.tasks[team]
	found := false
	for i, t := range tasks {
		if t.ID == tf.ID {
			tasks[i] = *tf
			found = true
			break
		}
	}
	if !found {
		tasks = append(tasks, *tf)
	}
	w.tasks[team] = tasks
	w.stateMu.Unlock()

	payload, _ := json.Marshal(map[string]interface{}{
		"taskId":    tf.ID,
		"team":      team,
		"subject":   tf.Subject,
		"status":    tf.Status,
		"owner":     tf.Owner,
		"blockedBy": tf.BlockedBy,
		"blocks":    tf.Blocks,
	})
	w.broadcast(Event{Type: "task_update", Team: team, Data: payload})
}

func (w *Watcher) handleMessageChange(team string, path string) {
	info, err := os.Stat(path)
	if err != nil {
		return
	}

	prevSize := w.msgSizes[path]
	newSize := info.Size()
	if newSize <= prevSize {
		w.msgSizes[path] = newSize
		return
	}

	// Read new lines from prevSize offset
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	if _, err := f.Seek(prevSize, 0); err != nil {
		return
	}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var msg Message
		if err := json.Unmarshal(line, &msg); err != nil {
			continue
		}
		payload, _ := json.Marshal(map[string]interface{}{
			"team": team,
			"from": msg.From,
			"to":   msg.To,
			"body": msg.Body,
			"ts":   msg.Ts,
		})
		w.broadcast(Event{Type: "message", Team: team, Data: payload})
	}

	w.msgSizes[path] = newSize
}

func (w *Watcher) broadcast(ev Event) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	for _, fn := range w.subs {
		fn(ev)
	}
}

// EmitCustomEvent allows other packages (e.g. orchestrator) to broadcast
// events through the watcher's subscriber system.
func (w *Watcher) EmitCustomEvent(eventType, team string, data json.RawMessage) {
	w.broadcast(Event{Type: eventType, Team: team, Data: data})
}

func (w *Watcher) scanAll() {
	entries, err := os.ReadDir(w.teamsDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		team := e.Name()
		configPath := filepath.Join(w.teamsDir, team, "config.json")
		if tc, err := readJSON[TeamConfig](configPath); err == nil {
			w.teams[team] = tc
		}
		// Track message file size
		msgPath := filepath.Join(w.teamsDir, team, "messages.jsonl")
		if info, err := os.Stat(msgPath); err == nil {
			w.msgSizes[msgPath] = info.Size()
		}
	}

	w.scanAllTasks()
}

func (w *Watcher) scanAllTasks() {
	entries, err := os.ReadDir(w.tasksDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		w.scanTeamTasks(e.Name())
	}
}

func (w *Watcher) scanTeamTasks(team string) {
	dir := filepath.Join(w.tasksDir, team)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	var tasks []TaskFile
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		tf, err := readJSON[TaskFile](filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		tasks = append(tasks, *tf)
	}

	w.stateMu.Lock()
	w.tasks[team] = tasks
	w.stateMu.Unlock()
}

func (w *Watcher) watchSubdirs(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			subdir := filepath.Join(dir, e.Name())
			w.fsw.Add(subdir)
		}
	}
}

func readJSON[T any](path string) (*T, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}
