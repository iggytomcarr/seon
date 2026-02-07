// seon/internal/nextdetect/nextdetect_test.go
package nextdetect

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// TestDetectAppRouterRoutes verifies app router page detection.
func TestDetectAppRouterRoutes(t *testing.T) {
	dir := t.TempDir()
	mkFile(t, dir, "app/page.tsx")
	mkFile(t, dir, "app/about/page.tsx")
	mkFile(t, dir, "app/blog/[slug]/page.tsx")
	mkFile(t, dir, "app/(marketing)/pricing/page.tsx")

	routes := DetectRoutes(dir)
	routePaths := extractRoutePaths(routes)
	sort.Strings(routePaths)

	expected := []string{"/", "/about", "/blog/:slug", "/pricing"}
	sort.Strings(expected)

	if len(routePaths) != len(expected) {
		t.Fatalf("expected %d routes, got %d: %v", len(expected), len(routePaths), routePaths)
	}
	for i, r := range routePaths {
		if r != expected[i] {
			t.Fatalf("route[%d]: expected %q, got %q", i, expected[i], r)
		}
	}
}

// TestDetectPagesRouterRoutes verifies pages router detection.
func TestDetectPagesRouterRoutes(t *testing.T) {
	dir := t.TempDir()
	mkFile(t, dir, "pages/index.tsx")
	mkFile(t, dir, "pages/about.tsx")
	mkFile(t, dir, "pages/posts/[id].tsx")
	mkFile(t, dir, "pages/_app.tsx")
	mkFile(t, dir, "pages/_document.tsx")

	routes := DetectRoutes(dir)
	routePaths := extractRoutePaths(routes)
	sort.Strings(routePaths)

	// _app and _document should be excluded
	expected := []string{"/", "/about", "/posts/:id"}
	sort.Strings(expected)

	if len(routePaths) != len(expected) {
		t.Fatalf("expected %d routes, got %d: %v", len(expected), len(routePaths), routePaths)
	}
	for i, r := range routePaths {
		if r != expected[i] {
			t.Fatalf("route[%d]: expected %q, got %q", i, expected[i], r)
		}
	}
}

// TestDetectSrcAppRouter verifies routes under src/app/.
func TestDetectSrcAppRouter(t *testing.T) {
	dir := t.TempDir()
	mkFile(t, dir, "src/app/page.tsx")
	mkFile(t, dir, "src/app/settings/page.tsx")

	routes := DetectRoutes(dir)
	routePaths := extractRoutePaths(routes)
	sort.Strings(routePaths)

	if len(routePaths) != 2 {
		t.Fatalf("expected 2 routes, got %v", routePaths)
	}
}

// TestIsNextProject verifies detection by package.json and next.config.
func TestIsNextProject(t *testing.T) {
	// With next.config.js
	dir1 := t.TempDir()
	mkFile(t, dir1, "next.config.js")
	if !IsNextProject(dir1) {
		t.Fatal("expected IsNextProject=true with next.config.js")
	}

	// With package.json containing "next"
	dir2 := t.TempDir()
	writeContent(t, dir2, "package.json", `{"dependencies":{"next":"14.0.0"}}`)
	if !IsNextProject(dir2) {
		t.Fatal("expected IsNextProject=true with next in package.json")
	}

	// Empty dir
	dir3 := t.TempDir()
	if IsNextProject(dir3) {
		t.Fatal("expected IsNextProject=false for empty dir")
	}
}

func mkFile(t *testing.T, root, relPath string) {
	t.Helper()
	abs := filepath.Join(root, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, []byte("// placeholder"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeContent(t *testing.T, root, relPath, content string) {
	t.Helper()
	abs := filepath.Join(root, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func extractRoutePaths(routes []RouteInfo) []string {
	paths := make([]string, len(routes))
	for i, r := range routes {
		paths[i] = r.RoutePath
	}
	return paths
}
