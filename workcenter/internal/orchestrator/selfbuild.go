package orchestrator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// SelfBuildPlugin scans the workcenter codebase for improvement signals and
// submits objectives to improve itself.
type SelfBuildPlugin struct {
	repoDir      string
	dashboardURL string
	anthropicKey string
	lastObjective time.Time
	cooldown     time.Duration
	mu           sync.Mutex
	recent       []string
}

// NewSelfBuildPlugin creates a self-improvement plugin. Returns nil if no API key.
func NewSelfBuildPlugin(repoDir, dashboardURL, anthropicKey string) *SelfBuildPlugin {
	if anthropicKey == "" {
		return nil
	}
	return &SelfBuildPlugin{
		repoDir:      repoDir,
		dashboardURL: dashboardURL,
		anthropicKey: anthropicKey,
		cooldown:     10 * time.Minute,
		recent:       make([]string, 0),
	}
}

func (s *SelfBuildPlugin) Name() string { return "self-build" }

func (s *SelfBuildPlugin) Poll(ctx context.Context) ([]Objective, error) {
	s.mu.Lock()
	if time.Since(s.lastObjective) < s.cooldown {
		s.mu.Unlock()
		return nil, nil
	}
	s.mu.Unlock()

	todos := s.scanTodos()
	stubs := s.scanStubs()
	missing := s.scanMissingTests()

	if len(todos) == 0 && len(stubs) == 0 && len(missing) == 0 {
		return nil, nil
	}

	objective, err := s.analyze(ctx, todos, stubs, missing)
	if err != nil {
		return nil, fmt.Errorf("self-build analyze: %w", err)
	}

	objective = strings.TrimSpace(objective)
	if objective == "" {
		return nil, nil
	}

	s.mu.Lock()
	for _, r := range s.recent {
		if r == objective {
			s.mu.Unlock()
			return nil, nil
		}
	}
	s.recent = append(s.recent, objective)
	if len(s.recent) > 20 {
		s.recent = s.recent[len(s.recent)-20:]
	}
	s.lastObjective = time.Now()
	s.mu.Unlock()

	return []Objective{{
		Source: "self-build",
		Title:  objective,
		Body:   objective,
	}}, nil
}

// scanTodos walks Go files looking for // TODO comments.
func (s *SelfBuildPlugin) scanTodos() []string {
	var results []string
	filepath.Walk(s.repoDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		for i, line := range strings.Split(string(data), "\n") {
			if strings.Contains(line, "// TODO") {
				rel, _ := filepath.Rel(s.repoDir, path)
				results = append(results, fmt.Sprintf("%s:%d: %s", rel, i+1, strings.TrimSpace(line)))
			}
		}
		return nil
	})
	return results
}

// scanStubs walks Go files looking for stub markers.
func (s *SelfBuildPlugin) scanStubs() []string {
	var results []string
	filepath.Walk(s.repoDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		content := string(data)
		for i, line := range strings.Split(content, "\n") {
			lower := strings.ToLower(line)
			if strings.Contains(lower, "not yet implemented") || strings.Contains(lower, "stub") {
				rel, _ := filepath.Rel(s.repoDir, path)
				results = append(results, fmt.Sprintf("%s:%d: %s", rel, i+1, strings.TrimSpace(line)))
			}
		}
		return nil
	})
	return results
}

// scanMissingTests checks for packages that have Go files but no test files.
func (s *SelfBuildPlugin) scanMissingTests() []string {
	pkgs := make(map[string]bool) // dir -> has test file
	filepath.Walk(s.repoDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		dir := filepath.Dir(path)
		if strings.HasSuffix(path, "_test.go") {
			pkgs[dir] = true
		} else if _, ok := pkgs[dir]; !ok {
			pkgs[dir] = false
		}
		return nil
	})
	var results []string
	for dir, hasTest := range pkgs {
		if !hasTest {
			rel, _ := filepath.Rel(s.repoDir, dir)
			results = append(results, rel)
		}
	}
	return results
}

// analyze calls the Anthropic API to pick the highest-impact improvement.
func (s *SelfBuildPlugin) analyze(ctx context.Context, todos, stubs, missing []string) (string, error) {
	s.mu.Lock()
	recentCopy := make([]string, len(s.recent))
	copy(recentCopy, s.recent)
	s.mu.Unlock()

	userMsg := fmt.Sprintf(
		"TODOs found:\n%s\n\nStubs:\n%s\n\nPackages without tests:\n%s\n\nRecent improvements (avoid duplicates):\n%s",
		strings.Join(todos, "\n"),
		strings.Join(stubs, "\n"),
		strings.Join(missing, "\n"),
		strings.Join(recentCopy, "\n"),
	)

	body, _ := json.Marshal(map[string]interface{}{
		"model":      "claude-sonnet-4-20250514",
		"max_tokens": 256,
		"system":     "You are a senior Go engineer reviewing a codebase. Given the following signals, identify the single highest-impact improvement. Return a one-sentence objective.",
		"messages":   []map[string]string{{"role": "user", "content": userMsg}},
	})

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", s.anthropicKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("anthropic API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("anthropic API returned %d", resp.StatusCode)
	}

	var cr struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if len(cr.Content) == 0 {
		return "", fmt.Errorf("empty response from API")
	}

	return cr.Content[0].Text, nil
}

// CommitAndPush stages all changes, commits, and pushes to origin main.
func (s *SelfBuildPlugin) CommitAndPush(repoDir string, message string) error {
	add := exec.Command("git", "-C", repoDir, "add", "-A")
	if out, err := add.CombinedOutput(); err != nil {
		return fmt.Errorf("git add: %s: %w", out, err)
	}

	commit := exec.Command("git", "-C", repoDir, "commit", "-m", "auto: "+message)
	if out, err := commit.CombinedOutput(); err != nil {
		if strings.Contains(string(out), "nothing to commit") {
			log.Printf("self-build: nothing to commit")
			return nil
		}
		return fmt.Errorf("git commit: %s: %w", out, err)
	}

	push := exec.Command("git", "-C", repoDir, "push", "origin", "main")
	if out, err := push.CombinedOutput(); err != nil {
		return fmt.Errorf("git push: %s: %w", out, err)
	}

	log.Printf("self-build: committed and pushed: %s", message)
	return nil
}
