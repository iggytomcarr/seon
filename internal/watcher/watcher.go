// seon/internal/watcher/watcher.go
package watcher

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// ChangeCallback is called when a watched file changes.
type ChangeCallback func(relPath string, op string)

// TsconfigCallback is called when tsconfig.json changes (triggers full rebuild).
type TsconfigCallback func()

// Watcher monitors the filesystem for changes and debounces events.
type Watcher struct {
	mu          sync.Mutex
	watcher     *fsnotify.Watcher
	projectRoot string
	onChange    ChangeCallback
	onTsconfig  TsconfigCallback
	done        chan struct{}

	debounceTimer *time.Timer
	pending       map[string]string

	ignoreDirs map[string]bool
}

// New creates a filesystem watcher for the given project root.
func New(projectRoot string, onChange ChangeCallback, onTsconfig TsconfigCallback) (*Watcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &Watcher{
		watcher:     fsw,
		projectRoot: projectRoot,
		onChange:     onChange,
		onTsconfig:  onTsconfig,
		done:        make(chan struct{}),
		pending:     make(map[string]string),
		ignoreDirs: map[string]bool{
			"node_modules": true,
			".next":        true,
			"dist":         true,
			"build":        true,
			"out":          true,
			".turbo":       true,
			".vercel":      true,
			".git":         true,
		},
	}, nil
}

// Start begins watching the project directory tree.
func (w *Watcher) Start() error {
	err := filepath.Walk(w.projectRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			return nil
		}
		if w.ignoreDirs[info.Name()] {
			return filepath.SkipDir
		}
		return w.watcher.Add(path)
	})
	if err != nil {
		return err
	}

	go w.eventLoop()
	return nil
}

// Stop shuts down the watcher.
func (w *Watcher) Stop() {
	close(w.done)
	w.watcher.Close()
}

func (w *Watcher) eventLoop() {
	for {
		select {
		case <-w.done:
			return
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}
			w.handleEvent(event)
		case _, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
		}
	}
}

func (w *Watcher) handleEvent(event fsnotify.Event) {
	path := event.Name
	rel, err := filepath.Rel(w.projectRoot, path)
	if err != nil {
		return
	}
	rel = filepath.ToSlash(rel)

	// Skip files inside ignored directories
	for _, part := range strings.Split(rel, "/") {
		if w.ignoreDirs[part] {
			return
		}
	}

	// tsconfig changes trigger full rebuild
	if filepath.Base(path) == "tsconfig.json" {
		if w.onTsconfig != nil {
			w.onTsconfig()
		}
		return
	}

	ext := filepath.Ext(path)
	if !isWatchable(ext) {
		return
	}

	op := "change"
	if event.Op&fsnotify.Remove != 0 || event.Op&fsnotify.Rename != 0 {
		op = "remove"
	}

	w.mu.Lock()
	w.pending[rel] = op
	if w.debounceTimer != nil {
		w.debounceTimer.Stop()
	}
	w.debounceTimer = time.AfterFunc(200*time.Millisecond, w.flush)
	w.mu.Unlock()
}

func (w *Watcher) flush() {
	w.mu.Lock()
	pending := w.pending
	w.pending = make(map[string]string)
	w.mu.Unlock()

	for path, op := range pending {
		if w.onChange != nil {
			w.onChange(path, op)
		}
	}
}

func isWatchable(ext string) bool {
	switch ext {
	case ".js", ".jsx", ".ts", ".tsx", ".mjs", ".mts":
		return true
	}
	return false
}
