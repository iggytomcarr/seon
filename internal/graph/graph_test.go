// seon/internal/graph/graph_test.go
package graph

import (
	"sort"
	"testing"
)

// TestAddNodeAndRetrieve verifies that a node can be added and retrieved by ID.
func TestAddNodeAndRetrieve(t *testing.T) {
	g := New()
	g.AddNode(Node{ID: "a.ts", Type: "file", FilePath: "a.ts", Label: "a.ts"})

	n := g.GetNodeDetails("a.ts")
	if n == nil {
		t.Fatal("expected node, got nil")
	}
	if n.ID != "a.ts" {
		t.Fatalf("expected ID 'a.ts', got %q", n.ID)
	}
	if n.Type != "file" {
		t.Fatalf("expected type 'file', got %q", n.Type)
	}
}

// TestAddEdgeCreatesRelationship verifies edges link nodes and show in imports/dependents.
func TestAddEdgeCreatesRelationship(t *testing.T) {
	g := New()
	g.AddNode(Node{ID: "a.ts", Type: "file", FilePath: "a.ts", Label: "a.ts"})
	g.AddNode(Node{ID: "b.ts", Type: "file", FilePath: "b.ts", Label: "b.ts"})
	g.AddEdge(Edge{ID: "a->b", Source: "a.ts", Target: "b.ts", Type: "imports"})

	a := g.GetNodeDetails("a.ts")
	if len(a.Imports) != 1 || a.Imports[0] != "b.ts" {
		t.Fatalf("expected a.ts to import b.ts, got %v", a.Imports)
	}
	if len(a.Dependents) != 0 {
		t.Fatalf("expected a.ts to have 0 dependents, got %v", a.Dependents)
	}

	b := g.GetNodeDetails("b.ts")
	if len(b.Dependents) != 1 || b.Dependents[0] != "a.ts" {
		t.Fatalf("expected b.ts dependent to be a.ts, got %v", b.Dependents)
	}
}

// TestRemoveNode verifies removal cleans up both the node and its edges.
func TestRemoveNode(t *testing.T) {
	g := New()
	g.AddNode(Node{ID: "a.ts", Type: "file", FilePath: "a.ts", Label: "a.ts"})
	g.AddNode(Node{ID: "b.ts", Type: "file", FilePath: "b.ts", Label: "b.ts"})
	g.AddEdge(Edge{ID: "a->b", Source: "a.ts", Target: "b.ts", Type: "imports"})

	g.RemoveNode("a.ts")

	if g.GetNodeDetails("a.ts") != nil {
		t.Fatal("expected a.ts to be removed")
	}
	if g.NodeCount() != 1 {
		t.Fatalf("expected 1 node, got %d", g.NodeCount())
	}
	if g.EdgeCount() != 0 {
		t.Fatalf("expected 0 edges after remove, got %d", g.EdgeCount())
	}

	// b.ts should have no dependents now
	b := g.GetNodeDetails("b.ts")
	if len(b.Dependents) != 0 {
		t.Fatalf("expected b.ts to have 0 dependents after removal, got %v", b.Dependents)
	}
}

// TestGetSubgraphDepth verifies BFS respects the depth parameter.
func TestGetSubgraphDepth(t *testing.T) {
	g := New()
	g.AddNode(Node{ID: "a.ts", Type: "route", FilePath: "a.ts", Label: "/"})
	g.AddNode(Node{ID: "b.ts", Type: "file", FilePath: "b.ts", Label: "b.ts"})
	g.AddNode(Node{ID: "c.ts", Type: "file", FilePath: "c.ts", Label: "c.ts"})
	g.AddEdge(Edge{ID: "a->b", Source: "a.ts", Target: "b.ts", Type: "route_uses"})
	g.AddEdge(Edge{ID: "b->c", Source: "b.ts", Target: "c.ts", Type: "imports"})

	// Depth 1 from a.ts: should include a.ts and b.ts, but not c.ts
	sub1 := g.GetSubgraph("a.ts", 1, nil)
	ids := nodeIDs(sub1.Nodes)
	sort.Strings(ids)
	if len(ids) != 2 || ids[0] != "a.ts" || ids[1] != "b.ts" {
		t.Fatalf("depth=1: expected [a.ts b.ts], got %v", ids)
	}

	// Depth 2: should include all three
	sub2 := g.GetSubgraph("a.ts", 2, nil)
	ids2 := nodeIDs(sub2.Nodes)
	sort.Strings(ids2)
	if len(ids2) != 3 {
		t.Fatalf("depth=2: expected 3 nodes, got %v", ids2)
	}
}

// TestGetSubgraphEdgeFilter verifies edge type filtering.
func TestGetSubgraphEdgeFilter(t *testing.T) {
	g := New()
	g.AddNode(Node{ID: "a.ts", Type: "route", FilePath: "a.ts", Label: "/"})
	g.AddNode(Node{ID: "b.ts", Type: "file", FilePath: "b.ts", Label: "b.ts"})
	g.AddNode(Node{ID: "c.ts", Type: "file", FilePath: "c.ts", Label: "c.ts"})
	g.AddEdge(Edge{ID: "a->b", Source: "a.ts", Target: "b.ts", Type: "route_uses"})
	g.AddEdge(Edge{ID: "a->c", Source: "a.ts", Target: "c.ts", Type: "imports"})

	// Filter only route_uses: should exclude c.ts
	sub := g.GetSubgraph("a.ts", 1, []string{"route_uses"})
	ids := nodeIDs(sub.Nodes)
	sort.Strings(ids)
	if len(ids) != 2 || ids[0] != "a.ts" || ids[1] != "b.ts" {
		t.Fatalf("edge filter: expected [a.ts b.ts], got %v", ids)
	}
}

// TestGetRouteSubgraph verifies the multi-root route BFS.
func TestGetRouteSubgraph(t *testing.T) {
	g := New()
	g.AddNode(Node{ID: "page.ts", Type: "route", FilePath: "app/page.ts", Label: "/"})
	g.AddNode(Node{ID: "about.ts", Type: "route", FilePath: "app/about/page.ts", Label: "/about"})
	g.AddNode(Node{ID: "utils.ts", Type: "file", FilePath: "lib/utils.ts", Label: "utils.ts"})
	g.AddNode(Node{ID: "deep.ts", Type: "file", FilePath: "lib/deep.ts", Label: "deep.ts"})
	g.AddEdge(Edge{ID: "p->u", Source: "page.ts", Target: "utils.ts", Type: "route_uses"})
	g.AddEdge(Edge{ID: "u->d", Source: "utils.ts", Target: "deep.ts", Type: "imports"})

	sub := g.GetRouteSubgraph(1)
	ids := nodeIDs(sub.Nodes)
	sort.Strings(ids)
	// depth=1: routes + direct deps (utils.ts) but not deep.ts
	if len(ids) != 3 {
		t.Fatalf("route subgraph: expected 3 nodes (2 routes + utils), got %v", ids)
	}
}

// TestSearchNodes verifies case-insensitive search across label, path, and route.
func TestSearchNodes(t *testing.T) {
	g := New()
	g.AddNode(Node{ID: "page.ts", Type: "route", FilePath: "app/page.ts", Label: "/", Route: "/"})
	g.AddNode(Node{ID: "utils.ts", Type: "file", FilePath: "lib/utils.ts", Label: "utils.ts"})

	results := g.SearchNodes("utils")
	if len(results) != 1 || results[0].ID != "utils.ts" {
		t.Fatalf("search 'utils': expected [utils.ts], got %v", nodeIDs(results))
	}

	results = g.SearchNodes("PAGE")
	if len(results) != 1 || results[0].ID != "page.ts" {
		t.Fatalf("search 'PAGE': expected [page.ts], got %v", nodeIDs(results))
	}
}

// TestClear verifies the graph is fully emptied.
func TestClear(t *testing.T) {
	g := New()
	g.AddNode(Node{ID: "a.ts", Type: "file", FilePath: "a.ts", Label: "a.ts"})
	g.AddEdge(Edge{ID: "e", Source: "a.ts", Target: "a.ts", Type: "imports"})

	g.Clear()
	if g.NodeCount() != 0 {
		t.Fatalf("expected 0 nodes after clear, got %d", g.NodeCount())
	}
	if g.EdgeCount() != 0 {
		t.Fatalf("expected 0 edges after clear, got %d", g.EdgeCount())
	}
}

// TestNodeUpgradeToRoute verifies adding a route node overwrites a file node.
func TestNodeUpgradeToRoute(t *testing.T) {
	g := New()
	g.AddNode(Node{ID: "app/page.tsx", Type: "file", FilePath: "app/page.tsx", Label: "page.tsx"})
	g.AddNode(Node{ID: "app/page.tsx", Type: "route", FilePath: "app/page.tsx", Label: "/", Route: "/"})

	n := g.GetNodeDetails("app/page.tsx")
	if n.Type != "route" {
		t.Fatalf("expected type 'route' after upgrade, got %q", n.Type)
	}
	if n.Route != "/" {
		t.Fatalf("expected route '/', got %q", n.Route)
	}
	if g.NodeCount() != 1 {
		t.Fatalf("expected 1 node (overwritten), got %d", g.NodeCount())
	}
}

func nodeIDs(nodes []Node) []string {
	ids := make([]string, len(nodes))
	for i, n := range nodes {
		ids[i] = n.ID
	}
	return ids
}
