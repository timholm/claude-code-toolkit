package triggers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/workcenter/workcenter/internal/orchestrator"
)

// TriggerFile is the JSON schema written to ~/.claude/tasks/triggers/.
// Any process (webhook handler, cron, external script) can write one of these
// to create an objective that the orchestrator picks up.
type TriggerFile struct {
	ID        string    `json:"id"`
	Source    string    `json:"source"`              // slack, gmail, calendar, git, manual
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	ReplyTo   string    `json:"replyTo,omitempty"`   // channel/thread/email to reply to
	CreatedAt time.Time `json:"createdAt"`
	Metadata  map[string]string `json:"metadata,omitempty"` // source-specific metadata
}

// WriteTrigger writes a trigger file that the orchestrator will pick up.
func WriteTrigger(triggersDir string, t TriggerFile) error {
	if err := os.MkdirAll(triggersDir, 0755); err != nil {
		return err
	}

	if t.CreatedAt.IsZero() {
		t.CreatedAt = time.Now().UTC()
	}
	if t.ID == "" {
		t.ID = time.Now().UTC().Format("20060102-150405")
	}

	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}

	path := filepath.Join(triggersDir, t.ID+".json")
	return os.WriteFile(path, data, 0644)
}

// ToObjective converts a TriggerFile to an orchestrator Objective.
func (t TriggerFile) ToObjective() orchestrator.Objective {
	return orchestrator.Objective{
		Source:  t.Source,
		Title:   t.Title,
		Body:    t.Body,
		ReplyTo: t.ReplyTo,
	}
}
