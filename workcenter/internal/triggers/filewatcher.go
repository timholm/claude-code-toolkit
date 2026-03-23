package triggers

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
	"github.com/workcenter/workcenter/internal/orchestrator"
)

// FileWatcher watches ~/.claude/tasks/triggers/ for new trigger files
// and submits them as objectives to the orchestrator.
type FileWatcher struct {
	dir  string
	orch *orchestrator.Orchestrator
	fsw  *fsnotify.Watcher
}

// NewFileWatcher creates a trigger file watcher.
func NewFileWatcher(triggersDir string, orch *orchestrator.Orchestrator) (*FileWatcher, error) {
	if err := os.MkdirAll(triggersDir, 0755); err != nil {
		return nil, err
	}

	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	if err := fsw.Add(triggersDir); err != nil {
		fsw.Close()
		return nil, err
	}

	return &FileWatcher{
		dir:  triggersDir,
		orch: orch,
		fsw:  fsw,
	}, nil
}

// Run starts watching for new trigger files. Blocks until Stop is called.
func (fw *FileWatcher) Run() {
	log.Printf("trigger-watcher: watching %s for new triggers", fw.dir)

	// Process any existing trigger files on startup
	fw.processExisting()

	for {
		select {
		case event, ok := <-fw.fsw.Events:
			if !ok {
				return
			}
			if event.Has(fsnotify.Create) || event.Has(fsnotify.Write) {
				if filepath.Ext(event.Name) == ".json" {
					fw.processFile(event.Name)
				}
			}
		case err, ok := <-fw.fsw.Errors:
			if !ok {
				return
			}
			log.Printf("trigger-watcher: error: %v", err)
		}
	}
}

// Stop shuts down the file watcher.
func (fw *FileWatcher) Stop() error {
	return fw.fsw.Close()
}

func (fw *FileWatcher) processExisting() {
	entries, err := os.ReadDir(fw.dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".json" {
			fw.processFile(filepath.Join(fw.dir, e.Name()))
		}
	}
}

func (fw *FileWatcher) processFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("trigger-watcher: failed to read %s: %v", path, err)
		return
	}

	var tf TriggerFile
	if err := json.Unmarshal(data, &tf); err != nil {
		log.Printf("trigger-watcher: failed to parse %s: %v", path, err)
		return
	}

	log.Printf("trigger-watcher: processing trigger [%s] %q from %s", tf.Source, tf.Title, filepath.Base(path))

	// Submit as objective
	fw.orch.SubmitObjective(tf.ToObjective())

	// Move to processed directory to avoid re-processing
	processedDir := filepath.Join(fw.dir, "processed")
	os.MkdirAll(processedDir, 0755)
	dest := filepath.Join(processedDir, filepath.Base(path))
	if err := os.Rename(path, dest); err != nil {
		// If rename fails, delete to prevent re-processing
		os.Remove(path)
	}
}
