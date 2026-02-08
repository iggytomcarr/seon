// seon/app.go
package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goRuntime "runtime"
	"strings"
	"sync"

	"seon/internal/archdetect"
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

	devCmd      *exec.Cmd
	devCancel   context.CancelFunc
	devStatus   string
	devStatusMu sync.Mutex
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
	_ = a.StopDevServer()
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

// GetImpactGraph returns a reverse-dependency subgraph from nodeID up to depth hops.
func (a *App) GetImpactGraph(nodeID string, depth int) graph.Subgraph {
	if a.graph == nil {
		return graph.Subgraph{Nodes: []graph.Node{}, Edges: []graph.Edge{}}
	}
	return a.graph.GetImpactGraph(nodeID, depth)
}

// GetFeatureSlice returns a subgraph of files forming a feature around nodeID.
func (a *App) GetFeatureSlice(nodeID string) graph.Subgraph {
	if a.graph == nil {
		return graph.Subgraph{Nodes: []graph.Node{}, Edges: []graph.Edge{}}
	}
	return a.graph.GetFeatureSlice(nodeID)
}

// GetFullGraph returns every node and edge in the graph.
func (a *App) GetFullGraph() graph.Subgraph {
	if a.graph == nil {
		return graph.Subgraph{Nodes: []graph.Node{}, Edges: []graph.Edge{}}
	}
	return a.graph.GetFullGraph()
}

// GetProjectTree returns a category-grouped overview of the indexed project.
func (a *App) GetProjectTree() graph.ProjectTree {
	if a.graph == nil {
		return graph.ProjectTree{Categories: []graph.CategoryInfo{}}
	}
	name := filepath.Base(a.projectRoot)
	return a.graph.GetProjectTree(name)
}

// GetCategoryNodes returns all nodes in a category with their inter-edges.
func (a *App) GetCategoryNodes(category string) graph.Subgraph {
	if a.graph == nil {
		return graph.Subgraph{Nodes: []graph.Node{}, Edges: []graph.Edge{}}
	}
	return a.graph.GetCategoryNodes(category)
}

// GetFileTree returns the file tree structure from indexed nodes.
func (a *App) GetFileTree() []graph.FileTreeEntry {
	if a.graph == nil {
		return []graph.FileTreeEntry{}
	}
	return a.graph.GetFileTree()
}

// GetArchOverview returns the high-level architecture overview for the current project.
func (a *App) GetArchOverview() graph.ArchOverview {
	if a.graph == nil {
		return graph.ArchOverview{Groups: []graph.ArchGroup{}, Nodes: []graph.ArchNode{}, Edges: []graph.ArchEdge{}}
	}
	counts := a.graph.GetCategoryCounts()
	return archdetect.Detect(a.projectRoot, counts)
}

// GetProjectRoot returns the currently open project root path.
func (a *App) GetProjectRoot() string {
	return a.projectRoot
}

// InspectorDiagnosis holds the results of inspector setup checks.
type InspectorDiagnosis struct {
	ScriptInPublic bool   `json:"scriptInPublic"`
	ScriptTagFound bool   `json:"scriptTagFound"`
	ScriptTagFile  string `json:"scriptTagFile"`
}

// DiagnoseInspector runs checks on the inspector setup and returns results.
func (a *App) DiagnoseInspector() InspectorDiagnosis {
	result := InspectorDiagnosis{}
	if a.projectRoot == "" {
		return result
	}

	// Check 1: public/seon-inspector.js exists
	_, err := os.Stat(filepath.Join(a.projectRoot, "public", "seon-inspector.js"))
	result.ScriptInPublic = err == nil

	// Check 2: Search common entry files for a seon-inspector script reference
	candidates := []string{
		"src/app/layout.tsx", "src/app/layout.jsx", "app/layout.tsx", "app/layout.jsx",
		"src/pages/_app.tsx", "src/pages/_app.jsx", "pages/_app.tsx", "pages/_app.jsx",
		"src/pages/_document.tsx", "src/pages/_document.jsx", "pages/_document.tsx", "pages/_document.jsx",
	}
	for _, candidate := range candidates {
		fullPath := filepath.Join(a.projectRoot, candidate)
		data, readErr := os.ReadFile(fullPath)
		if readErr != nil {
			continue
		}
		if strings.Contains(string(data), "seon-inspector") {
			result.ScriptTagFound = true
			result.ScriptTagFile = candidate
			break
		}
	}

	return result
}

// InstallInspectorScript copies the embedded seon-inspector.js into the project's public/ directory.
func (a *App) InstallInspectorScript() error {
	if a.projectRoot == "" {
		return fmt.Errorf("no project open")
	}
	publicDir := filepath.Join(a.projectRoot, "public")
	// Ensure public/ directory exists
	if err := os.MkdirAll(publicDir, 0755); err != nil {
		return fmt.Errorf("failed to create public directory: %w", err)
	}
	dest := filepath.Join(publicDir, "seon-inspector.js")
	if err := os.WriteFile(dest, inspectorScript, 0644); err != nil {
		return fmt.Errorf("failed to write inspector script: %w", err)
	}
	return nil
}

// CheckInspectorInstalled checks if seon-inspector.js exists in the project's public directory.
func (a *App) CheckInspectorInstalled() bool {
	if a.projectRoot == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(a.projectRoot, "public", "seon-inspector.js"))
	return err == nil
}

// StartDevServer spawns `npm run dev` in the project root directory.
func (a *App) StartDevServer() error {
	a.devStatusMu.Lock()
	if a.devCmd != nil {
		a.devStatusMu.Unlock()
		return fmt.Errorf("dev server already running")
	}
	a.devStatusMu.Unlock()

	if a.projectRoot == "" {
		return fmt.Errorf("no project open")
	}

	ctx, cancel := context.WithCancel(context.Background())

	var cmd *exec.Cmd
	switch goRuntime.GOOS {
	case "windows":
		cmd = exec.CommandContext(ctx, "cmd", "/c", "npm", "run", "dev")
	default:
		cmd = exec.CommandContext(ctx, "npm", "run", "dev")
	}
	cmd.Dir = a.projectRoot

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}
	cmd.Stderr = cmd.Stdout // merge stderr into stdout

	if err := cmd.Start(); err != nil {
		cancel()
		return fmt.Errorf("failed to start dev server: %w", err)
	}

	a.devStatusMu.Lock()
	a.devCmd = cmd
	a.devCancel = cancel
	a.devStatus = "starting"
	a.devStatusMu.Unlock()

	wailsRuntime.EventsEmit(a.ctx, "devserver:status", map[string]string{
		"status": "starting",
	})

	// Scan output in background to detect when server is ready
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			// Emit every line to the frontend console
			wailsRuntime.EventsEmit(a.ctx, "devserver:log", line)

			lower := strings.ToLower(line)
			if strings.Contains(lower, "localhost:") || strings.Contains(lower, "ready") || strings.Contains(lower, "started") {
				// Extract URL from line if present
				url := extractURL(line)
				a.devStatusMu.Lock()
				a.devStatus = "running"
				a.devStatusMu.Unlock()
				payload := map[string]string{"status": "running"}
				if url != "" {
					payload["url"] = url
				}
				wailsRuntime.EventsEmit(a.ctx, "devserver:status", payload)
			}
		}

		if err := scanner.Err(); err != nil {
			wailsRuntime.EventsEmit(a.ctx, "devserver:log", "[error reading output: "+err.Error()+"]")
		}

		// Process exited
		a.devStatusMu.Lock()
		a.devCmd = nil
		a.devCancel = nil
		a.devStatus = "stopped"
		a.devStatusMu.Unlock()
		wailsRuntime.EventsEmit(a.ctx, "devserver:log", "[process exited]")
		wailsRuntime.EventsEmit(a.ctx, "devserver:status", map[string]string{
			"status": "stopped",
		})
	}()

	return nil
}

// StopDevServer kills the running dev server process.
func (a *App) StopDevServer() error {
	a.devStatusMu.Lock()
	defer a.devStatusMu.Unlock()

	if a.devCancel != nil {
		a.devCancel()
	}
	if a.devCmd != nil && a.devCmd.Process != nil {
		// On Windows, kill the process group
		if goRuntime.GOOS == "windows" {
			_ = exec.Command("taskkill", "/T", "/F", "/PID",
				fmt.Sprintf("%d", a.devCmd.Process.Pid)).Run()
		} else {
			_ = a.devCmd.Process.Kill()
		}
	}
	a.devCmd = nil
	a.devCancel = nil
	a.devStatus = "stopped"
	return nil
}

// GetDevServerStatus returns the current dev server status: "stopped", "starting", or "running".
func (a *App) GetDevServerStatus() string {
	a.devStatusMu.Lock()
	defer a.devStatusMu.Unlock()
	if a.devStatus == "" {
		return "stopped"
	}
	return a.devStatus
}

// extractURL tries to find a URL like http://localhost:NNNN in a log line.
func extractURL(line string) string {
	idx := strings.Index(line, "http://localhost:")
	if idx == -1 {
		idx = strings.Index(line, "http://0.0.0.0:")
	}
	if idx == -1 {
		return ""
	}
	// Extract from http:// up to first whitespace or end of line
	rest := line[idx:]
	end := strings.IndexAny(rest, " \t\n\r")
	if end == -1 {
		return rest
	}
	return rest[:end]
}
