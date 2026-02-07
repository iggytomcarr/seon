// seon/app.go
package main

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	goRuntime "runtime"

	"seon/internal/graph"
	"seon/internal/indexer"
	"seon/internal/nextdetect"
	"seon/internal/watcher"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App is the main application struct exposed to the frontend via Wails bindings.
type App struct {
	ctx         context.Context
	graph       *graph.Graph
	indexer     *indexer.Indexer
	watcher     *watcher.Watcher
	projectRoot string
}

// NewApp creates a new App instance.
func NewApp() *App {
	return &App{
		graph: graph.New(),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) shutdown(_ context.Context) {
	if a.watcher != nil {
		a.watcher.Stop()
	}
}

// SelectProject opens a directory picker and validates it as a Next.js project.
func (a *App) SelectProject() (string, error) {
	dir, err := wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select Next.js Project",
	})
	if err != nil {
		return "", err
	}
	if dir == "" {
		return "", fmt.Errorf("no directory selected")
	}
	if !nextdetect.IsNextProject(dir) {
		return "", fmt.Errorf("not a Next.js project: missing next dependency or next.config.*")
	}
	return dir, nil
}

// IndexProject indexes the given project root directory, building the full dependency graph.
func (a *App) IndexProject(root string) error {
	if a.watcher != nil {
		a.watcher.Stop()
		a.watcher = nil
	}

	a.projectRoot = root
	a.graph = graph.New()
	a.indexer = indexer.New(root, a.graph)

	a.indexer.OnStatus = func(status indexer.IndexStatus) {
		wailsRuntime.EventsEmit(a.ctx, "index:status", status)
	}

	if err := a.indexer.Index(); err != nil {
		return err
	}

	w, err := watcher.New(root,
		func(relPath string, op string) {
			if op == "remove" {
				a.graph.RemoveNode(relPath)
			} else {
				a.indexer.ReindexFile(relPath)
			}
			wailsRuntime.EventsEmit(a.ctx, "graph:updated", relPath)
		},
		func() {
			_ = a.indexer.Index()
			wailsRuntime.EventsEmit(a.ctx, "graph:rebuilt", nil)
		},
	)
	if err == nil {
		a.watcher = w
		_ = w.Start()
	}

	return nil
}

// GetSubgraph returns a subgraph rooted at nodeID with the given traversal depth.
func (a *App) GetSubgraph(nodeID string, depth int, edgeTypes []string) graph.Subgraph {
	if a.graph == nil {
		return graph.Subgraph{Nodes: []graph.Node{}, Edges: []graph.Edge{}}
	}
	return a.graph.GetSubgraph(nodeID, depth, edgeTypes)
}

// GetRouteGraph returns all route nodes and their 1-hop neighbourhood.
func (a *App) GetRouteGraph() graph.Subgraph {
	if a.graph == nil {
		return graph.Subgraph{Nodes: []graph.Node{}, Edges: []graph.Edge{}}
	}
	return a.graph.GetRouteSubgraph(1)
}

// SearchNodes returns nodes matching the query string.
func (a *App) SearchNodes(query string) []graph.Node {
	if a.graph == nil {
		return []graph.Node{}
	}
	results := a.graph.SearchNodes(query)
	if results == nil {
		return []graph.Node{}
	}
	return results
}

// GetNodeDetails returns full details for a single node.
func (a *App) GetNodeDetails(nodeID string) *graph.Node {
	if a.graph == nil {
		return nil
	}
	return a.graph.GetNodeDetails(nodeID)
}

// OpenInEditor opens the given file in the system default editor.
func (a *App) OpenInEditor(filePath string) error {
	if a.projectRoot == "" {
		return fmt.Errorf("no project open")
	}

	absPath := filepath.Join(a.projectRoot, filePath)

	var cmd *exec.Cmd
	switch goRuntime.GOOS {
	case "darwin":
		cmd = exec.Command("open", absPath)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", absPath)
	default:
		cmd = exec.Command("xdg-open", absPath)
	}

	return cmd.Start()
}

// GetProjectRoot returns the currently open project root path.
func (a *App) GetProjectRoot() string {
	return a.projectRoot
}
