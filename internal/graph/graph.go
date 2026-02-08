// seon/internal/graph/graph.go
package graph

import (
	"sort"
	"strings"
	"sync"
)

// Node represents a file or route in the dependency graph.
type Node struct {
	ID         string   `json:"id"`
	Type       string   `json:"type"`
	FilePath   string   `json:"filePath"`
	Label      string   `json:"label"`
	Route      string   `json:"route,omitempty"`
	Category   string   `json:"category"`
	Imports    []string `json:"imports"`
	Dependents []string `json:"dependents"`
}

// Edge represents a dependency relationship between two nodes.
type Edge struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Target string `json:"target"`
	Type   string `json:"type"`
}

// Subgraph is a subset of the full graph returned to the frontend.
type Subgraph struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

// ArchNode represents a service or component in the architecture overview.
type ArchNode struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Kind   string `json:"kind"`
	Group  string `json:"group"`
	Icon   string `json:"icon"`
	Detail string `json:"detail"`
}

// ArchEdge represents a connection between architecture nodes.
type ArchEdge struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Target string `json:"target"`
	Label  string `json:"label"`
}

// ArchGroup represents a grouping of architecture nodes.
type ArchGroup struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Color string `json:"color"`
}

// ArchOverview is the high-level architecture diagram data.
type ArchOverview struct {
	Groups []ArchGroup `json:"groups"`
	Nodes  []ArchNode  `json:"nodes"`
	Edges  []ArchEdge  `json:"edges"`
}

// Graph is a thread-safe directed graph of file and route nodes.
type Graph struct {
	mu       sync.RWMutex
	nodes    map[string]*Node
	edges    map[string]*Edge
	outEdges map[string]map[string]bool
	inEdges  map[string]map[string]bool
}

// New creates an empty graph.
func New() *Graph {
	return &Graph{
		nodes:    make(map[string]*Node),
		edges:    make(map[string]*Edge),
		outEdges: make(map[string]map[string]bool),
		inEdges:  make(map[string]map[string]bool),
	}
}

// AddNode inserts or replaces a node. Existing adjacency lists are preserved.
func (g *Graph) AddNode(node Node) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.nodes[node.ID] = &node
	if g.outEdges[node.ID] == nil {
		g.outEdges[node.ID] = make(map[string]bool)
	}
	if g.inEdges[node.ID] == nil {
		g.inEdges[node.ID] = make(map[string]bool)
	}
}

// AddEdge inserts an edge. If target node doesn't exist the edge is still stored.
func (g *Graph) AddEdge(edge Edge) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.edges[edge.ID] = &edge
	if g.outEdges[edge.Source] == nil {
		g.outEdges[edge.Source] = make(map[string]bool)
	}
	g.outEdges[edge.Source][edge.ID] = true
	if g.inEdges[edge.Target] == nil {
		g.inEdges[edge.Target] = make(map[string]bool)
	}
	g.inEdges[edge.Target][edge.ID] = true
}

// RemoveNode deletes a node and all its connected edges.
func (g *Graph) RemoveNode(nodeID string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for edgeID := range g.outEdges[nodeID] {
		if edge, ok := g.edges[edgeID]; ok {
			delete(g.inEdges[edge.Target], edgeID)
		}
		delete(g.edges, edgeID)
	}
	for edgeID := range g.inEdges[nodeID] {
		if edge, ok := g.edges[edgeID]; ok {
			delete(g.outEdges[edge.Source], edgeID)
		}
		delete(g.edges, edgeID)
	}
	delete(g.outEdges, nodeID)
	delete(g.inEdges, nodeID)
	delete(g.nodes, nodeID)
}

// GetSubgraph performs a BFS from nodeID up to depth hops, optionally filtering by edge types.
func (g *Graph) GetSubgraph(nodeID string, depth int, edgeTypes []string) Subgraph {
	g.mu.RLock()
	defer g.mu.RUnlock()

	typeSet := make(map[string]bool)
	for _, t := range edgeTypes {
		typeSet[t] = true
	}
	allTypes := len(typeSet) == 0

	visited := make(map[string]bool)
	edgesIncluded := make(map[string]bool)

	type item struct {
		id string
		d  int
	}
	queue := []item{{nodeID, 0}}
	visited[nodeID] = true

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if curr.d >= depth {
			continue
		}
		for edgeID := range g.outEdges[curr.id] {
			edge := g.edges[edgeID]
			if edge == nil {
				continue
			}
			if !allTypes && !typeSet[edge.Type] {
				continue
			}
			edgesIncluded[edgeID] = true
			if !visited[edge.Target] {
				visited[edge.Target] = true
				queue = append(queue, item{edge.Target, curr.d + 1})
			}
		}
		for edgeID := range g.inEdges[curr.id] {
			edge := g.edges[edgeID]
			if edge == nil {
				continue
			}
			if !allTypes && !typeSet[edge.Type] {
				continue
			}
			edgesIncluded[edgeID] = true
			if !visited[edge.Source] {
				visited[edge.Source] = true
				queue = append(queue, item{edge.Source, curr.d + 1})
			}
		}
	}

	result := Subgraph{
		Nodes: make([]Node, 0, len(visited)),
		Edges: make([]Edge, 0, len(edgesIncluded)),
	}
	for id := range visited {
		if node, ok := g.nodes[id]; ok {
			result.Nodes = append(result.Nodes, g.enrichNode(node))
		}
	}
	for id := range edgesIncluded {
		if edge, ok := g.edges[id]; ok {
			result.Edges = append(result.Edges, *edge)
		}
	}
	return result
}

// GetRouteSubgraph returns all route nodes plus depth hops of neighbours.
func (g *Graph) GetRouteSubgraph(depth int) Subgraph {
	g.mu.RLock()
	defer g.mu.RUnlock()

	visited := make(map[string]bool)
	edgesIncluded := make(map[string]bool)

	type item struct {
		id string
		d  int
	}
	var queue []item

	for _, node := range g.nodes {
		if node.Type == "route" {
			visited[node.ID] = true
			queue = append(queue, item{node.ID, 0})
		}
	}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if curr.d >= depth {
			continue
		}
		for edgeID := range g.outEdges[curr.id] {
			edge := g.edges[edgeID]
			if edge == nil {
				continue
			}
			edgesIncluded[edgeID] = true
			if !visited[edge.Target] {
				visited[edge.Target] = true
				queue = append(queue, item{edge.Target, curr.d + 1})
			}
		}
		for edgeID := range g.inEdges[curr.id] {
			edge := g.edges[edgeID]
			if edge == nil {
				continue
			}
			edgesIncluded[edgeID] = true
			if !visited[edge.Source] {
				visited[edge.Source] = true
				queue = append(queue, item{edge.Source, curr.d + 1})
			}
		}
	}

	result := Subgraph{
		Nodes: make([]Node, 0, len(visited)),
		Edges: make([]Edge, 0, len(edgesIncluded)),
	}
	for id := range visited {
		if node, ok := g.nodes[id]; ok {
			result.Nodes = append(result.Nodes, g.enrichNode(node))
		}
	}
	for id := range edgesIncluded {
		if edge, ok := g.edges[id]; ok {
			result.Edges = append(result.Edges, *edge)
		}
	}
	return result
}

// enrichNode fills in the Imports and Dependents slices from adjacency data.
func (g *Graph) enrichNode(node *Node) Node {
	n := *node
	n.Imports = make([]string, 0)
	n.Dependents = make([]string, 0)
	for edgeID := range g.outEdges[node.ID] {
		if edge, ok := g.edges[edgeID]; ok {
			n.Imports = append(n.Imports, edge.Target)
		}
	}
	for edgeID := range g.inEdges[node.ID] {
		if edge, ok := g.edges[edgeID]; ok {
			n.Dependents = append(n.Dependents, edge.Source)
		}
	}
	return n
}

// SearchNodes returns all nodes whose label, path, or route contain the query.
func (g *Graph) SearchNodes(query string) []Node {
	g.mu.RLock()
	defer g.mu.RUnlock()

	q := strings.ToLower(query)
	var results []Node
	for _, node := range g.nodes {
		if strings.Contains(strings.ToLower(node.Label), q) ||
			strings.Contains(strings.ToLower(node.FilePath), q) ||
			strings.Contains(strings.ToLower(node.Route), q) {
			results = append(results, g.enrichNode(node))
		}
	}
	return results
}

// GetNodeDetails returns full details for a single node, or nil if not found.
func (g *Graph) GetNodeDetails(nodeID string) *Node {
	g.mu.RLock()
	defer g.mu.RUnlock()
	node, ok := g.nodes[nodeID]
	if !ok {
		return nil
	}
	enriched := g.enrichNode(node)
	return &enriched
}

// GetRouteNodes returns all nodes with Type == "route".
func (g *Graph) GetRouteNodes() []Node {
	g.mu.RLock()
	defer g.mu.RUnlock()
	var routes []Node
	for _, node := range g.nodes {
		if node.Type == "route" {
			routes = append(routes, g.enrichNode(node))
		}
	}
	return routes
}

// FileTreeEntry represents a file or directory in the project tree.
type FileTreeEntry struct {
	Name     string          `json:"name"`
	Path     string          `json:"path"`
	IsDir    bool            `json:"isDir"`
	Children []FileTreeEntry `json:"children"`
	NodeType string          `json:"nodeType,omitempty"`
	Category string          `json:"category,omitempty"`
}

// GetFileTree builds a directory tree from all indexed nodes.
func (g *Graph) GetFileTree() []FileTreeEntry {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Intermediate structure for building the tree
	type dirEntry struct {
		children map[string]*dirEntry
		files    []FileTreeEntry
		isDir    bool
	}

	root := &dirEntry{children: make(map[string]*dirEntry), isDir: true}

	for _, node := range g.nodes {
		parts := strings.Split(node.FilePath, "/")
		cur := root
		for i, part := range parts {
			if i == len(parts)-1 {
				// Leaf file
				cur.files = append(cur.files, FileTreeEntry{
					Name:     part,
					Path:     node.FilePath,
					IsDir:    false,
					Children: nil,
					NodeType: node.Type,
					Category: node.Category,
				})
			} else {
				// Directory segment
				if cur.children[part] == nil {
					cur.children[part] = &dirEntry{children: make(map[string]*dirEntry), isDir: true}
				}
				cur = cur.children[part]
			}
		}
	}

	// Recursively convert to FileTreeEntry slice
	var build func(d *dirEntry, prefix string) []FileTreeEntry
	build = func(d *dirEntry, prefix string) []FileTreeEntry {
		var entries []FileTreeEntry

		// Collect directories
		dirNames := make([]string, 0, len(d.children))
		for name := range d.children {
			dirNames = append(dirNames, name)
		}
		sort.Strings(dirNames)

		for _, name := range dirNames {
			child := d.children[name]
			path := name
			if prefix != "" {
				path = prefix + "/" + name
			}
			entries = append(entries, FileTreeEntry{
				Name:     name,
				Path:     path,
				IsDir:    true,
				Children: build(child, path),
			})
		}

		// Collect files, sorted alphabetically
		sort.Slice(d.files, func(i, j int) bool {
			return d.files[i].Name < d.files[j].Name
		})
		entries = append(entries, d.files...)

		return entries
	}

	return build(root, "")
}

// CategoryInfo holds a category name with its node count and IDs.
type CategoryInfo struct {
	Name    string   `json:"name"`
	Count   int      `json:"count"`
	NodeIDs []string `json:"nodeIDs"`
}

// ProjectTree is a high-level overview of the indexed project.
type ProjectTree struct {
	ProjectName string         `json:"projectName"`
	Categories  []CategoryInfo `json:"categories"`
	TotalNodes  int            `json:"totalNodes"`
	TotalEdges  int            `json:"totalEdges"`
}

// GetProjectTree returns a tree overview grouped by category.
func (g *Graph) GetProjectTree(projectName string) ProjectTree {
	g.mu.RLock()
	defer g.mu.RUnlock()

	cats := make(map[string][]string)
	for _, node := range g.nodes {
		cat := node.Category
		if cat == "" {
			cat = "other"
		}
		cats[cat] = append(cats[cat], node.ID)
	}

	var categories []CategoryInfo
	for name, ids := range cats {
		categories = append(categories, CategoryInfo{
			Name:    name,
			Count:   len(ids),
			NodeIDs: ids,
		})
	}

	return ProjectTree{
		ProjectName: projectName,
		Categories:  categories,
		TotalNodes:  len(g.nodes),
		TotalEdges:  len(g.edges),
	}
}

// GetCategoryNodes returns a subgraph of all nodes in the given category
// plus edges between them.
func (g *Graph) GetCategoryNodes(category string) Subgraph {
	g.mu.RLock()
	defer g.mu.RUnlock()

	nodeIDs := make(map[string]bool)
	for _, node := range g.nodes {
		cat := node.Category
		if cat == "" {
			cat = "other"
		}
		if cat == category {
			nodeIDs[node.ID] = true
		}
	}

	var nodes []Node
	for id := range nodeIDs {
		if node, ok := g.nodes[id]; ok {
			nodes = append(nodes, g.enrichNode(node))
		}
	}

	var edges []Edge
	for _, edge := range g.edges {
		if nodeIDs[edge.Source] && nodeIDs[edge.Target] {
			edges = append(edges, *edge)
		}
	}

	if nodes == nil {
		nodes = []Node{}
	}
	if edges == nil {
		edges = []Edge{}
	}

	return Subgraph{Nodes: nodes, Edges: edges}
}

// GetImpactGraph performs a reverse-only BFS from nodeID, following only inEdges
// (files that depend on the target). Returns a Subgraph of impacted nodes.
func (g *Graph) GetImpactGraph(nodeID string, depth int) Subgraph {
	g.mu.RLock()
	defer g.mu.RUnlock()

	visited := make(map[string]bool)
	edgesIncluded := make(map[string]bool)

	type item struct {
		id string
		d  int
	}
	queue := []item{{nodeID, 0}}
	visited[nodeID] = true

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if curr.d >= depth {
			continue
		}
		// Reverse only: follow inEdges (files that import curr)
		for edgeID := range g.inEdges[curr.id] {
			edge := g.edges[edgeID]
			if edge == nil {
				continue
			}
			edgesIncluded[edgeID] = true
			if !visited[edge.Source] {
				visited[edge.Source] = true
				queue = append(queue, item{edge.Source, curr.d + 1})
			}
		}
	}

	result := Subgraph{
		Nodes: make([]Node, 0, len(visited)),
		Edges: make([]Edge, 0, len(edgesIncluded)),
	}
	for id := range visited {
		if node, ok := g.nodes[id]; ok {
			result.Nodes = append(result.Nodes, g.enrichNode(node))
		}
	}
	for id := range edgesIncluded {
		if edge, ok := g.edges[id]; ok {
			result.Edges = append(result.Edges, *edge)
		}
	}
	return result
}

// GetFeatureSlice collects files forming a "feature" around the given node:
// 1. All files in the same category as the target
// 2. Files sharing direct imports with the target (co-dependencies)
// 3. Route entry points that transitively import any file in the set
func (g *Graph) GetFeatureSlice(nodeID string) Subgraph {
	g.mu.RLock()
	defer g.mu.RUnlock()

	targetNode, ok := g.nodes[nodeID]
	if !ok {
		return Subgraph{Nodes: []Node{}, Edges: []Edge{}}
	}

	featureSet := make(map[string]bool)
	featureSet[nodeID] = true

	// 1. Category peers: all nodes with same category
	targetCat := targetNode.Category
	if targetCat == "" {
		targetCat = "other"
	}
	for _, node := range g.nodes {
		cat := node.Category
		if cat == "" {
			cat = "other"
		}
		if cat == targetCat {
			featureSet[node.ID] = true
		}
	}

	// 2. Co-dependencies: files that share direct imports with the target
	// Get what the target imports (outEdges)
	targetImports := make(map[string]bool)
	for edgeID := range g.outEdges[nodeID] {
		if edge, ok := g.edges[edgeID]; ok {
			targetImports[edge.Target] = true
		}
	}
	// Find other nodes that also import the same targets
	for candidateID, node := range g.nodes {
		if featureSet[candidateID] {
			continue
		}
		_ = node
		for edgeID := range g.outEdges[candidateID] {
			if edge, ok := g.edges[edgeID]; ok {
				if targetImports[edge.Target] {
					featureSet[candidateID] = true
					break
				}
			}
		}
	}

	// 3. Route entry points that transitively reach any file in the feature set
	for _, node := range g.nodes {
		if node.Type != "route" || featureSet[node.ID] {
			continue
		}
		if g.routeReaches(node.ID, featureSet) {
			featureSet[node.ID] = true
		}
	}

	// Collect intra-set edges
	var nodes []Node
	for id := range featureSet {
		if node, ok := g.nodes[id]; ok {
			nodes = append(nodes, g.enrichNode(node))
		}
	}

	var edges []Edge
	for _, edge := range g.edges {
		if featureSet[edge.Source] && featureSet[edge.Target] {
			edges = append(edges, *edge)
		}
	}

	if nodes == nil {
		nodes = []Node{}
	}
	if edges == nil {
		edges = []Edge{}
	}

	return Subgraph{Nodes: nodes, Edges: edges}
}

// routeReaches performs BFS from startID following outEdges to check if it
// reaches any node in the targetSet.
func (g *Graph) routeReaches(startID string, targetSet map[string]bool) bool {
	visited := make(map[string]bool)
	queue := []string{startID}
	visited[startID] = true

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for edgeID := range g.outEdges[curr] {
			edge := g.edges[edgeID]
			if edge == nil {
				continue
			}
			if targetSet[edge.Target] {
				return true
			}
			if !visited[edge.Target] {
				visited[edge.Target] = true
				queue = append(queue, edge.Target)
			}
		}
	}
	return false
}

// GetFullGraph returns every node (enriched) and every edge in the graph.
func (g *Graph) GetFullGraph() Subgraph {
	g.mu.RLock()
	defer g.mu.RUnlock()

	nodes := make([]Node, 0, len(g.nodes))
	for _, node := range g.nodes {
		nodes = append(nodes, g.enrichNode(node))
	}

	edges := make([]Edge, 0, len(g.edges))
	for _, edge := range g.edges {
		edges = append(edges, *edge)
	}

	return Subgraph{Nodes: nodes, Edges: edges}
}

// Clear removes all nodes and edges.
func (g *Graph) Clear() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.nodes = make(map[string]*Node)
	g.edges = make(map[string]*Edge)
	g.outEdges = make(map[string]map[string]bool)
	g.inEdges = make(map[string]map[string]bool)
}

// NodeCount returns the number of nodes.
func (g *Graph) NodeCount() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.nodes)
}

// EdgeCount returns the number of edges.
func (g *Graph) EdgeCount() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.edges)
}

// GetCategoryCounts returns a map of category name to node count.
func (g *Graph) GetCategoryCounts() map[string]int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	counts := make(map[string]int)
	for _, node := range g.nodes {
		cat := node.Category
		if cat == "" {
			cat = "other"
		}
		counts[cat]++
	}
	return counts
}
