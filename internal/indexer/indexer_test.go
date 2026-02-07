// seon/internal/indexer/indexer_test.go
package indexer

import (
	"os"
	"path/filepath"
	"testing"

	"seon/internal/graph"
)

// TestIndexProjectCreatesNodesAndEdges verifies a full index pass builds the expected graph.
func TestIndexProjectCreatesNodesAndEdges(t *testing.T) {
	dir := setupTestProject(t)

	g := graph.New()
	idx := New(dir, g)

	if err := idx.Index(); err != nil {
		t.Fatalf("Index() failed: %v", err)
	}

	// Should have at least 3 files: page.tsx, layout.tsx, utils.ts
	if g.NodeCount() < 3 {
		t.Fatalf("expected at least 3 nodes, got %d", g.NodeCount())
	}

	// page.tsx should be a route node
	page := g.GetNodeDetails("app/page.tsx")
	if page == nil {
		t.Fatal("expected app/page.tsx node")
	}
	if page.Type != "route" {
		t.Fatalf("expected page type 'route', got %q", page.Type)
	}

	// page.tsx imports utils.ts via relative path
	if len(page.Imports) == 0 {
		t.Fatal("expected page.tsx to have imports")
	}
}

// TestReindexFileUpdatesGraph verifies incremental reindexing.
func TestReindexFileUpdatesGraph(t *testing.T) {
	dir := setupTestProject(t)

	g := graph.New()
	idx := New(dir, g)
	if err := idx.Index(); err != nil {
		t.Fatal(err)
	}

	// Modify utils.ts to import a new file and create helper.ts
	writeFile(t, dir, "lib/utils.ts", `import { helper } from './helper';\nexport const greet = () => "hi";`)
	writeFile(t, dir, "lib/helper.ts", `export const helper = true;`)

	idx.ReindexFile("lib/utils.ts")

	// After reindex, utils.ts should have an edge to helper.ts
	utils := g.GetNodeDetails("lib/utils.ts")
	if utils == nil {
		t.Fatal("expected lib/utils.ts node after reindex")
	}

	found := false
	for _, imp := range utils.Imports {
		if imp == "lib/helper.ts" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected lib/utils.ts to import lib/helper.ts, got imports: %v", utils.Imports)
	}
}

// TestParseImportsHandlesVariousFormats verifies the regex import parser.
func TestParseImportsHandlesVariousFormats(t *testing.T) {
	dir := t.TempDir()
	content := `
import React from 'react';
import { useState } from 'react';
import './styles.css';
export { default } from './Component';
const Lazy = dynamic(() => import('./Lazy'));
const mod = require('./legacy');
`
	writeFile(t, dir, "test.tsx", content)

	imports := parseImports(filepath.Join(dir, "test.tsx"))

	expected := map[string]bool{
		"react":        true,
		"./styles.css": true,
		"./Component":  true,
		"./Lazy":       true,
		"./legacy":     true,
	}

	for _, imp := range imports {
		delete(expected, imp)
	}

	if len(expected) > 0 {
		missing := make([]string, 0, len(expected))
		for k := range expected {
			missing = append(missing, k)
		}
		t.Fatalf("parser missed imports: %v", missing)
	}
}

// TestGitignoreRespected verifies ignored paths are excluded.
func TestGitignoreRespected(t *testing.T) {
	dir := setupTestProject(t)
	writeFile(t, dir, ".gitignore", "lib/secret/\n")
	writeFile(t, dir, "lib/secret/keys.ts", "export const KEY = 'xxx';")

	g := graph.New()
	idx := New(dir, g)
	if err := idx.Index(); err != nil {
		t.Fatal(err)
	}

	if g.GetNodeDetails("lib/secret/keys.ts") != nil {
		t.Fatal("expected lib/secret/keys.ts to be gitignored")
	}
}

func setupTestProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	writeFile(t, dir, "package.json", `{"dependencies":{"next":"14.0.0","react":"18.2.0"}}`)
	writeFile(t, dir, "next.config.js", `module.exports = {};`)
	writeFile(t, dir, "tsconfig.json", `{"compilerOptions":{"baseUrl":".","paths":{"@/*":["./lib/*"]}}}`)

	writeFile(t, dir, "app/page.tsx", `
import { greet } from '../lib/utils';
export default function Home() { return <div>{greet()}</div>; }
`)
	writeFile(t, dir, "app/layout.tsx", `
export default function Layout({ children }) { return <html><body>{children}</body></html>; }
`)
	writeFile(t, dir, "lib/utils.ts", `
export const greet = () => "hello";
`)

	return dir
}

func writeFile(t *testing.T, root, relPath, content string) {
	t.Helper()
	abs := filepath.Join(root, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
