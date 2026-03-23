package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/workcenter/workcenter/internal/orchestrator"
	"github.com/workcenter/workcenter/internal/watcher"
)

func main() {
	addr := flag.String("addr", ":8081", "listen address")
	claudeDir := flag.String("claude-dir", defaultClaudeDir(), "path to .claude state directory")
	dashboardURL := flag.String("dashboard-url", "http://localhost:8080", "dashboard API base URL")
	pollInterval := flag.Duration("poll-interval", 30*time.Second, "plugin poll interval")
	flag.Parse()

	anthropicKey := os.Getenv("ANTHROPIC_API_KEY")

	w, err := watcher.New(*claudeDir)
	if err != nil {
		log.Fatalf("watcher: %v", err)
	}
	go w.Run()

	orch := orchestrator.NewFromConfig(orchestrator.Config{
		ClaudeDir:    *claudeDir,
		AnthropicKey: anthropicKey,
		DashboardURL: *dashboardURL,
		PollInterval: *pollInterval,
	}, w)

	if p := orchestrator.NewSelfBuildPlugin(".", *dashboardURL, anthropicKey); p != nil {
		orch.RegisterPlugin(p)
		log.Printf("plugin enabled: %s", p.Name())
	}
	if p := orchestrator.NewSlackPlugin(); p != nil {
		orch.RegisterPlugin(p)
		log.Printf("plugin enabled: %s", p.Name())
	}
	if p := orchestrator.NewGmailPlugin(); p != nil {
		orch.RegisterPlugin(p)
		log.Printf("plugin enabled: %s", p.Name())
	}
	if p := orchestrator.NewCalendarPlugin(); p != nil {
		orch.RegisterPlugin(p)
		log.Printf("plugin enabled: %s", p.Name())
	}
	if p := orchestrator.NewGitHubPlugin(); p != nil {
		orch.RegisterPlugin(p)
		log.Printf("plugin enabled: %s", p.Name())
	}

	// Bootstrap: submit initial self-improvement objective on startup
	go func() {
		time.Sleep(5 * time.Second)
		orch.SubmitObjective(orchestrator.Objective{
			Source: "bootstrap",
			Title:  "Self-improve workcenter",
			Body:   "Review the workcenter codebase. Find TODO stubs and missing implementations. Implement the single most impactful improvement.",
		})
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(rw, `{"status":"ok","agents":%d}`, orch.AgentCount())
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("shutting down...")
		cancel()
	}()

	go func() {
		log.Printf("orchestrator HTTP on %s", *addr)
		if err := http.ListenAndServe(*addr, mux); err != nil {
			log.Fatalf("http: %v", err)
		}
	}()

	log.Printf("orchestrator starting (watching %s, dashboard %s)", *claudeDir, *dashboardURL)
	orch.Run(ctx)
}

func defaultClaudeDir() string {
	home, _ := os.UserHomeDir()
	if home == "" {
		return filepath.Join(".", ".claude")
	}
	return filepath.Join(home, ".claude")
}
