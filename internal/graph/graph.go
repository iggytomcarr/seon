// seon/internal/graph/graph.go
package graph

import (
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
