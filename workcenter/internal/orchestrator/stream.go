package orchestrator

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strings"
	"time"
)

// ReadStream parses Claude's stream-json output line by line and updates
// agent state in real-time. Each line is a JSON object:
//
//	{"type":"assistant","message":{"content":[{"type":"text","text":"..."}]}}
//	{"type":"tool_use","tool":{"name":"Read","input":{...}}}
//	{"type":"result","result":"...","cost_usd":0.01}
func (o *Orchestrator) ReadStream(agent *RunningAgent, r io.Reader) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 256*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var msg StreamMessage
		if err := json.Unmarshal(line, &msg); err != nil {
			agent.mu.Lock()
			agent.output.Write(line)
			agent.output.WriteByte('\n')
			agent.mu.Unlock()
			continue
		}

		entry := StreamEntry{
			Ts:   time.Now().UTC().Format(time.RFC3339Nano),
			Type: msg.Type,
			Raw:  json.RawMessage(line),
		}

		agent.mu.Lock()
		switch msg.Type {
		case "system":
			// Init event — extract model, session info
			var sysMsg struct {
				Subtype   string `json:"subtype"`
				Model     string `json:"model"`
				SessionID string `json:"session_id"`
			}
			if err := json.Unmarshal(line, &sysMsg); err == nil {
				entry.Summary = fmt.Sprintf("init: model=%s session=%s", sysMsg.Model, sysMsg.SessionID)
			} else {
				entry.Summary = "system init"
			}

		case "assistant":
			agent.State = "working"
			var assistantMsg struct {
				Message struct {
					Content []struct {
						Type  string          `json:"type"`
						Text  string          `json:"text"`
						Name  string          `json:"name,omitempty"`
						ID    string          `json:"id,omitempty"`
						Input json.RawMessage `json:"input,omitempty"`
					} `json:"content"`
				} `json:"message"`
			}
			if err := json.Unmarshal(line, &assistantMsg); err == nil {
				var parts []string
				for _, block := range assistantMsg.Message.Content {
					switch block.Type {
					case "text":
						if block.Text != "" {
							agent.LastText = block.Text
							text := block.Text
							if len(text) > 200 {
								text = text[:200] + "..."
							}
							parts = append(parts, text)
						}
					case "tool_use":
						inputStr := string(block.Input)
						if len(inputStr) > 100 {
							inputStr = inputStr[:100] + "..."
						}
						parts = append(parts, fmt.Sprintf("tool_use: %s(%s)", block.Name, inputStr))
					case "tool_result":
						parts = append(parts, "tool_result")
					}
				}
				entry.Summary = strings.Join(parts, " | ")
			}

		case "tool_use", "tool_result":
			agent.State = "working"
			var toolMsg struct {
				Name  string          `json:"name,omitempty"`
				Input json.RawMessage `json:"input,omitempty"`
			}
			if msg.Type == "tool_use" {
				if err := json.Unmarshal(line, &toolMsg); err == nil {
					entry.Summary = fmt.Sprintf("tool_use: %s", toolMsg.Name)
				} else {
					entry.Summary = "tool_use"
				}
			} else {
				entry.Summary = "tool_result"
			}

		case "result":
			agent.State = "done"
			agent.CostUSD += msg.CostUSD
			if msg.Result != "" {
				agent.LastText = msg.Result
				summary := msg.Result
				if len(summary) > 200 {
					summary = summary[:200] + "..."
				}
				entry.Summary = fmt.Sprintf("completed ($%.4f): %s", msg.CostUSD, summary)
			}

		case "rate_limit_event":
			// Skip broadcasting rate limit events but still log them
			entry.Summary = "rate_limit"

		default:
			agent.State = "working"
			entry.Summary = msg.Type
		}

		// Append to ring buffer
		if len(agent.Stream) >= maxStreamEntries {
			agent.Stream = agent.Stream[1:]
		}
		agent.Stream = append(agent.Stream, entry)
		state := agent.State
		agent.mu.Unlock()

		// Broadcast stream event to dashboard
		o.broadcastStreamEvent(agent, entry)

		// Update team config so the watcher broadcasts state changes
		o.updateTeamConfig(agent.Team, agent.Name, agent.Role, state, agent.PID)
	}

	if err := scanner.Err(); err != nil {
		log.Printf("orchestrator: stream read error for %q: %v", agent.Name, err)
	}
}

// broadcastStreamEvent sends a stream event to the watcher's subscribers
// so it reaches WebSocket/SSE clients on the dashboard.
func (o *Orchestrator) broadcastStreamEvent(agent *RunningAgent, entry StreamEntry) {
	if o.watcher == nil {
		return
	}
	payload, _ := json.Marshal(map[string]interface{}{
		"agent":   agent.Name,
		"team":    agent.Team,
		"ts":      entry.Ts,
		"kind":    entry.Type,
		"summary": entry.Summary,
	})
	// Use the watcher's broadcast mechanism — emit a custom event type
	o.watcher.EmitCustomEvent("agent_stream", agent.Team, payload)
}
