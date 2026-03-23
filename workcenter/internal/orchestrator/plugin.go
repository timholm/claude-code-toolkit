package orchestrator

import (
	"context"
	"fmt"
	"log"
	"time"
)

// Objective represents work submitted to the orchestrator (from plugins or API).
type Objective struct {
	Source  string `json:"source"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	ReplyTo string `json:"replyTo,omitempty"`
}

// Plugin polls an external source for objectives.
type Plugin interface {
	Name() string
	Poll(ctx context.Context) ([]Objective, error)
}

// Config holds orchestrator construction parameters.
type Config struct {
	ClaudeDir    string
	AnthropicKey string
	DashboardURL string
	PollInterval time.Duration
}

// RegisterPlugin adds an objective source.
func (o *Orchestrator) RegisterPlugin(p Plugin) {
	o.plugins = append(o.plugins, p)
}

// SubmitObjective queues an objective for processing.
func (o *Orchestrator) SubmitObjective(obj Objective) {
	select {
	case o.objectives <- obj:
		log.Printf("orchestrator: objective queued: [%s] %s", obj.Source, obj.Title)
	default:
		log.Printf("orchestrator: objective queue full, dropping: %s", obj.Title)
	}
}

// AgentCount returns the number of active agents.
func (o *Orchestrator) AgentCount() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.agents)
}

// Agents returns a snapshot of all running agents.
func (o *Orchestrator) Agents() map[string]*RunningAgent {
	o.mu.Lock()
	defer o.mu.Unlock()
	cp := make(map[string]*RunningAgent, len(o.agents))
	for k, v := range o.agents {
		cp[k] = v
	}
	return cp
}

// Run is the main orchestrator loop. It starts plugin pollers, the auto-pilot,
// and processes incoming objectives. Blocks until ctx is cancelled.
func (o *Orchestrator) Run(ctx context.Context) {
	for _, p := range o.plugins {
		go o.runPlugin(ctx, p)
	}

	go o.RunAutoPilot()

	log.Println("orchestrator: main loop started")

	for {
		select {
		case <-ctx.Done():
			o.Stop()
			return
		case obj := <-o.objectives:
			o.processObjective(obj)
		}
	}
}

func (o *Orchestrator) processObjective(obj Objective) {
	teamName := fmt.Sprintf("auto-%d", time.Now().Unix())
	log.Printf("orchestrator: processing objective [%s] %q -> team %s", obj.Source, obj.Title, teamName)

	if o.anthropicKey == "" {
		log.Printf("orchestrator: no ANTHROPIC_API_KEY, writing objective as single task")
		o.writeTasks(teamName, []DecomposedTask{{
			ID:          "task-1",
			Label:       obj.Title,
			Description: obj.Body,
			Status:      "pending",
		}})
		o.updateTeamConfig(teamName, "", "", "", 0)
		go o.checkReadyTasks(teamName)
		return
	}

	if _, err := o.DecomposeAndExecute(teamName, obj.Body, o.anthropicKey); err != nil {
		log.Printf("orchestrator: decompose failed: %v", err)
	}
}

func (o *Orchestrator) runPlugin(ctx context.Context, p Plugin) {
	log.Printf("orchestrator: plugin %s starting (interval %s)", p.Name(), o.pollInterval)
	ticker := time.NewTicker(o.pollInterval)
	defer ticker.Stop()

	o.pollPlugin(ctx, p)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			o.pollPlugin(ctx, p)
		}
	}
}

func (o *Orchestrator) pollPlugin(ctx context.Context, p Plugin) {
	objs, err := p.Poll(ctx)
	if err != nil {
		log.Printf("orchestrator: plugin %s poll error: %v", p.Name(), err)
		return
	}
	for _, obj := range objs {
		o.SubmitObjective(obj)
	}
}
