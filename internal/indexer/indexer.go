// seon/internal/indexer/indexer.go
package indexer

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"seon/internal/categorize"
	"seon/internal/graph"
	"seon/internal/nextdetect"
	"seon/internal/resolve"
)

// IndexStatus is emitted during indexing to report progress.
type IndexStatus struct {
	State    string  `json:"state"`
	Progress float64 `json:"progress"`
	Message  string  `json:"message"`
	Total    int     `json:"total"`
	Current  int     `json:"current"`
}

// StatusCallback is called with indexing progress updates.
type StatusCallback func(status IndexStatus)

// Indexer scans a Next.js project and builds a dependency graph.
type Indexer struct {
	mu          sync.Mutex
	ProjectRoot string
	Graph       *graph.Graph
	Resolver    *resolve.Resolver
	OnStatus    StatusCallback

	ignoreDirs map[string]bool
	gitignore  []string
}

// New creates an Indexer for the given project root.
func New(projectRoot string, g *graph.Graph) *Indexer {
	return &Indexer{
		ProjectRoot: projectRoot,
		Graph:       g,
		Resolver:    resolve.New(projectRoot),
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
	}
}

// Index performs a full scan of the project.
func (idx *Indexer) Index() error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	idx.emitStatus("indexing", 0, "Scanning files...", 0, 0)
	idx.Graph.Clear()
	idx.Resolver.Reload()
	idx.loadGitignore()

	files, err := idx.collectFiles()
	if err != nil {
		idx.emitStatus("error", 0, fmt.Sprintf("Scan failed: %v", err), 0, 0)
		return err
	}

	total := len(files)
	idx.emitStatus("indexing", 0, fmt.Sprintf("Indexing %d files...", total), total, 0)

	// Pass 1: create file nodes
	for i, f := range files {
		idx.addFileNode(f)
		progress := float64(i+1) / float64(total) * 0.4
		idx.emitStatus("indexing", progress, fmt.Sprintf("Nodes: %d/%d", i+1, total), total, i+1)
	}

	// Pass 2: detect routes and upgrade matching nodes
	idx.emitStatus("indexing", 0.4, "Detecting routes...", total, total)
	routes := nextdetect.DetectRoutes(idx.ProjectRoot)
	for _, route := range routes {
		idx.Graph.AddNode(graph.Node{
			ID:       route.FilePath,
			Type:     "route",
			FilePath: route.FilePath,
			Label:    route.RoutePath,
			Route:    route.RoutePath,
			Category: categorize.Categorize(route.FilePath, "route"),
		})
	}

	// Pass 3: parse imports and add edges
	for i, f := range files {
		idx.parseAndAddEdges(f)
		progress := 0.4 + float64(i+1)/float64(total)*0.6
		idx.emitStatus("indexing", progress, fmt.Sprintf("Imports: %d/%d", i+1, total), total, i+1)
	}

	idx.emitStatus("watching", 1, fmt.Sprintf("Ready — %d nodes, %d edges", idx.Graph.NodeCount(), idx.Graph.EdgeCount()), total, total)
	return nil
}

// ReindexFile removes a file's node and edges, then re-adds it.
func (idx *Indexer) ReindexFile(relPath string) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	relPath = filepath.ToSlash(relPath)
	idx.Graph.RemoveNode(relPath)

	absPath := filepath.Join(idx.ProjectRoot, relPath)
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return
	}

	idx.addFileNode(relPath)

	routes := nextdetect.DetectRoutes(idx.ProjectRoot)
	for _, route := range routes {
		if route.FilePath == relPath {
			idx.Graph.AddNode(graph.Node{
				ID:       route.FilePath,
				Type:     "route",
				FilePath: route.FilePath,
				Label:    route.RoutePath,
				Route:    route.RoutePath,
				Category: categorize.Categorize(route.FilePath, "route"),
			})
		}
	}

	idx.parseAndAddEdges(relPath)
}

func (idx *Indexer) collectFiles() ([]string, error) {
	var files []string

	err := filepath.Walk(idx.ProjectRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if idx.ignoreDirs[info.Name()] {
				return filepath.SkipDir
			}
			return nil
		}

		ext := filepath.Ext(info.Name())
		if !isIndexable(ext) {
			return nil
		}

		rel, _ := filepath.Rel(idx.ProjectRoot, path)
		rel = filepath.ToSlash(rel)

		if idx.isGitignored(rel) {
			return nil
		}

		files = append(files, rel)
		return nil
	})

	return files, err
}

func (idx *Indexer) addFileNode(relPath string) {
	idx.Graph.AddNode(graph.Node{
		ID:       relPath,
		Type:     "file",
		FilePath: relPath,
		Label:    filepath.Base(relPath),
		Category: categorize.Categorize(relPath, "file"),
	})
}

// Import-detection regexes.
var (
	importFromRe    = regexp.MustCompile(`(?:import|export)\s+.*?from\s+['"]([^'"]+)['"]`)
	fromOnlyRe      = regexp.MustCompile(`}\s*from\s+['"]([^'"]+)['"]`)
	importSideRe    = regexp.MustCompile(`import\s+['"]([^'"]+)['"]`)
	dynamicImportRe = regexp.MustCompile(`import\(\s*['"]([^'"]+)['"]\s*\)`)
	requireRe       = regexp.MustCompile(`require\(\s*['"]([^'"]+)['"]\s*\)`)
)

func (idx *Indexer) parseAndAddEdges(relPath string) {
	absPath := filepath.Join(idx.ProjectRoot, relPath)
	imports := parseImports(absPath)

	for _, imp := range imports {
		resolved := idx.Resolver.Resolve(imp, relPath)
		if resolved == "" {
			continue
		}

		edgeType := "imports"
		if node := idx.Graph.GetNodeDetails(relPath); node != nil && node.Type == "route" {
			edgeType = "route_uses"
		}

		idx.Graph.AddEdge(graph.Edge{
			ID:     relPath + " -> " + resolved,
			Source: relPath,
			Target: resolved,
			Type:   edgeType,
		})
	}
}

func parseImports(filePath string) []string {
	file, err := os.Open(filePath)
	if err != nil {
		return nil
	}
	defer file.Close()

	var imports []string
	seen := make(map[string]bool)
	patterns := []*regexp.Regexp{importFromRe, fromOnlyRe, importSideRe, dynamicImportRe, requireRe}

	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		for _, re := range patterns {
			for _, match := range re.FindAllStringSubmatch(line, -1) {
				if len(match) >= 2 && !seen[match[1]] {
					imports = append(imports, match[1])
					seen[match[1]] = true
				}
			}
		}
	}

	return imports
}

func (idx *Indexer) loadGitignore() {
	idx.gitignore = nil
	path := filepath.Join(idx.ProjectRoot, ".gitignore")
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx.gitignore = append(idx.gitignore, line)
	}
}

func (idx *Indexer) isGitignored(relPath string) bool {
	for _, pattern := range idx.gitignore {
		p := strings.TrimSuffix(pattern, "/")
		if strings.HasPrefix(relPath, p+"/") || relPath == p {
			return true
		}
		if matched, _ := filepath.Match(pattern, filepath.Base(relPath)); matched {
			return true
		}
	}
	return false
}

func (idx *Indexer) emitStatus(state string, progress float64, message string, total, current int) {
	if idx.OnStatus != nil {
		idx.OnStatus(IndexStatus{
			State:    state,
			Progress: progress,
			Message:  message,
			Total:    total,
			Current:  current,
		})
	}
}

func isIndexable(ext string) bool {
	switch ext {
	case ".js", ".jsx", ".ts", ".tsx", ".mjs", ".mts":
		return true
	}
	return false
}
