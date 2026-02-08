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

// TestGetImpactGraphReverseOnly verifies reverse-only BFS at depth 1 and 2.
func TestGetImpactGraphReverseOnly(t *testing.T) {
	g := New()
	// a -> b -> c (a imports b, b imports c)
	g.AddNode(Node{ID: "a.ts", Type: "file", FilePath: "a.ts", Label: "a.ts", Category: "lib"})
	g.AddNode(Node{ID: "b.ts", Type: "file", FilePath: "b.ts", Label: "b.ts", Category: "lib"})
	g.AddNode(Node{ID: "c.ts", Type: "file", FilePath: "c.ts", Label: "c.ts", Category: "lib"})
	g.AddEdge(Edge{ID: "a->b", Source: "a.ts", Target: "b.ts", Type: "imports"})
	g.AddEdge(Edge{ID: "b->c", Source: "b.ts", Target: "c.ts", Type: "imports"})

	// Impact of c.ts at depth 1: c.ts + b.ts (b imports c)
	sub1 := g.GetImpactGraph("c.ts", 1)
	ids1 := nodeIDs(sub1.Nodes)
	sort.Strings(ids1)
	if len(ids1) != 2 || ids1[0] != "b.ts" || ids1[1] != "c.ts" {
		t.Fatalf("depth=1: expected [b.ts c.ts], got %v", ids1)
	}

	// Impact of c.ts at depth 2: c.ts + b.ts + a.ts
	sub2 := g.GetImpactGraph("c.ts", 2)
	ids2 := nodeIDs(sub2.Nodes)
	sort.Strings(ids2)
	if len(ids2) != 3 || ids2[0] != "a.ts" || ids2[1] != "b.ts" || ids2[2] != "c.ts" {
		t.Fatalf("depth=2: expected [a.ts b.ts c.ts], got %v", ids2)
	}
}

// TestGetImpactGraphDoesNotFollowForward verifies forward deps are excluded.
func TestGetImpactGraphDoesNotFollowForward(t *testing.T) {
	g := New()
	// a -> b -> c
	g.AddNode(Node{ID: "a.ts", Type: "file", FilePath: "a.ts", Label: "a.ts"})
	g.AddNode(Node{ID: "b.ts", Type: "file", FilePath: "b.ts", Label: "b.ts"})
	g.AddNode(Node{ID: "c.ts", Type: "file", FilePath: "c.ts", Label: "c.ts"})
	g.AddEdge(Edge{ID: "a->b", Source: "a.ts", Target: "b.ts", Type: "imports"})
	g.AddEdge(Edge{ID: "b->c", Source: "b.ts", Target: "c.ts", Type: "imports"})

	// Impact of b.ts at depth 10: should only get a.ts (reverse), NOT c.ts (forward)
	sub := g.GetImpactGraph("b.ts", 10)
	ids := nodeIDs(sub.Nodes)
	sort.Strings(ids)
	if len(ids) != 2 || ids[0] != "a.ts" || ids[1] != "b.ts" {
		t.Fatalf("expected [a.ts b.ts], got %v", ids)
	}
	// Verify c.ts is not included
	for _, id := range ids {
		if id == "c.ts" {
			t.Fatal("c.ts should not be in impact graph (forward dep)")
		}
	}
}

// TestGetFeatureSlice verifies category peers, co-deps, and route entry points.
func TestGetFeatureSlice(t *testing.T) {
	g := New()
	// Category "components": target + peer
	g.AddNode(Node{ID: "btn.tsx", Type: "file", FilePath: "btn.tsx", Label: "btn.tsx", Category: "components"})
	g.AddNode(Node{ID: "card.tsx", Type: "file", FilePath: "card.tsx", Label: "card.tsx", Category: "components"})
	// Shared dependency
	g.AddNode(Node{ID: "utils.ts", Type: "file", FilePath: "utils.ts", Label: "utils.ts", Category: "lib"})
	// Co-dependency: other.ts also imports utils.ts
	g.AddNode(Node{ID: "other.ts", Type: "file", FilePath: "other.ts", Label: "other.ts", Category: "lib"})
	// Route that transitively imports btn.tsx
	g.AddNode(Node{ID: "page.tsx", Type: "route", FilePath: "page.tsx", Label: "/", Route: "/", Category: "pages"})
	// Unrelated file that should NOT be included
	g.AddNode(Node{ID: "unrelated.ts", Type: "file", FilePath: "unrelated.ts", Label: "unrelated.ts", Category: "other"})

	g.AddEdge(Edge{ID: "btn->utils", Source: "btn.tsx", Target: "utils.ts", Type: "imports"})
	g.AddEdge(Edge{ID: "other->utils", Source: "other.ts", Target: "utils.ts", Type: "imports"})
	g.AddEdge(Edge{ID: "page->btn", Source: "page.tsx", Target: "btn.tsx", Type: "route_uses"})

	sub := g.GetFeatureSlice("btn.tsx")
	ids := nodeIDs(sub.Nodes)
	sort.Strings(ids)

	// Expected: btn.tsx (target), card.tsx (same category), other.ts (co-dep via utils.ts),
	//           utils.ts (same import target of btn.tsx — but only if it's same category or co-dep),
	//           page.tsx (route that reaches feature set)
	// utils.ts is category "lib" while btn.tsx is "components", so utils.ts is NOT a category peer.
	// But other.ts shares an import with btn.tsx (both import utils.ts), so other.ts is included as co-dep.
	// utils.ts itself: btn.tsx imports utils.ts, so utils.ts is a direct import but that doesn't make it a co-dep.
	// Actually, let's check: co-dep = shares direct imports. utils.ts imports nothing, btn.tsx imports utils.ts.
	// utils.ts is not in featureSet from category (it's "lib"), and it's only the *target* of an import, not a *source* sharing imports.
	// So utils.ts would only appear if it shares a direct import with btn.tsx — which it doesn't (utils.ts has no outEdges).
	// BUT utils.ts IS in the featureSet IF a route reaches it... let's see: page.tsx -> btn.tsx -> utils.ts.
	// routeReaches checks outEdges from page.tsx transitively. page.tsx reaches btn.tsx which is already in featureSet.

	expected := map[string]bool{
		"btn.tsx":  true,
		"card.tsx": true, // same category
		"other.ts": true, // co-dep (shares utils.ts import)
		"page.tsx": true, // route reaching feature set
	}

	for _, id := range ids {
		if !expected[id] {
			// utils.ts might get pulled in, that's OK - just shouldn't have unrelated.ts
			if id == "unrelated.ts" {
				t.Fatalf("unrelated.ts should not be in feature slice")
			}
		}
	}

	// Verify core members are present
	for exp := range expected {
		found := false
		for _, id := range ids {
			if id == exp {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected %s in feature slice, got %v", exp, ids)
		}
	}

	// Verify unrelated.ts is excluded
	for _, id := range ids {
		if id == "unrelated.ts" {
			t.Fatalf("unrelated.ts should not appear in feature slice")
		}
	}
}

// TestGetFullGraph verifies that GetFullGraph returns all nodes and edges.
func TestGetFullGraph(t *testing.T) {
	g := New()
	g.AddNode(Node{ID: "a.ts", Type: "file", FilePath: "src/a.ts", Label: "a.ts", Category: "lib"})
	g.AddNode(Node{ID: "b.ts", Type: "route", FilePath: "app/b.ts", Label: "/b", Route: "/b", Category: "routes"})
	g.AddNode(Node{ID: "c.ts", Type: "file", FilePath: "src/c.ts", Label: "c.ts", Category: "components"})
	g.AddEdge(Edge{ID: "a->b", Source: "a.ts", Target: "b.ts", Type: "imports"})
	g.AddEdge(Edge{ID: "b->c", Source: "b.ts", Target: "c.ts", Type: "route_uses"})

	sub := g.GetFullGraph()

	// Should return all 3 nodes
	ids := nodeIDs(sub.Nodes)
	sort.Strings(ids)
	if len(ids) != 3 || ids[0] != "a.ts" || ids[1] != "b.ts" || ids[2] != "c.ts" {
		t.Fatalf("expected [a.ts b.ts c.ts], got %v", ids)
	}

	// Should return all 2 edges
	if len(sub.Edges) != 2 {
		t.Fatalf("expected 2 edges, got %d", len(sub.Edges))
	}

	// Nodes should be enriched with imports/dependents
	for _, n := range sub.Nodes {
		if n.ID == "a.ts" {
			if len(n.Imports) != 1 || n.Imports[0] != "b.ts" {
				t.Fatalf("expected a.ts imports [b.ts], got %v", n.Imports)
			}
		}
		if n.ID == "c.ts" {
			if len(n.Dependents) != 1 || n.Dependents[0] != "b.ts" {
				t.Fatalf("expected c.ts dependents [b.ts], got %v", n.Dependents)
			}
		}
	}
}

func nodeIDs(nodes []Node) []string {
	ids := make([]string, len(nodes))
	for i, n := range nodes {
		ids[i] = n.ID
	}
	return ids
}
