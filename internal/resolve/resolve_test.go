// seon/internal/resolve/resolve_test.go
package resolve

import (
	"os"
	"path/filepath"
	"testing"
)

// TestResolveRelativeWithExtension verifies direct relative imports.
func TestResolveRelativeWithExtension(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "src/utils.ts", "export const x = 1;")

	r := New(dir)
	got := r.Resolve("./utils", "src/index.ts")
	if got != "src/utils.ts" {
		t.Fatalf("expected 'src/utils.ts', got %q", got)
	}
}

// TestResolveIndexFile verifies directory imports resolve to index files.
func TestResolveIndexFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "src/components/index.tsx", "export default function() {}")

	r := New(dir)
	got := r.Resolve("./components", "src/app.tsx")
	if got != "src/components/index.tsx" {
		t.Fatalf("expected 'src/components/index.tsx', got %q", got)
	}
}

// TestResolveTsconfigAlias verifies @/ alias resolution.
func TestResolveTsconfigAlias(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "tsconfig.json", `{
		"compilerOptions": {
			"baseUrl": ".",
			"paths": {
				"@/*": ["./src/*"]
			}
		}
	}`)
	writeFile(t, dir, "src/lib/utils.ts", "export const x = 1;")

	r := New(dir)
	got := r.Resolve("@/lib/utils", "app/page.tsx")
	if got != "src/lib/utils.ts" {
		t.Fatalf("expected 'src/lib/utils.ts', got %q", got)
	}
}

// TestResolveBaseUrl verifies baseUrl resolution.
func TestResolveBaseUrl(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "tsconfig.json", `{
		"compilerOptions": {
			"baseUrl": "src"
		}
	}`)
	writeFile(t, dir, "src/helpers/math.ts", "export const add = (a:number,b:number) => a+b;")

	r := New(dir)
	got := r.Resolve("helpers/math", "src/app.tsx")
	if got != "src/helpers/math.ts" {
		t.Fatalf("expected 'src/helpers/math.ts', got %q", got)
	}
}

// TestResolveExternalPackageReturnsEmpty verifies npm packages are skipped.
func TestResolveExternalPackageReturnsEmpty(t *testing.T) {
	dir := t.TempDir()
	r := New(dir)
	got := r.Resolve("react", "src/app.tsx")
	if got != "" {
		t.Fatalf("expected empty for external package, got %q", got)
	}
}

// TestResolveParentDirectory verifies ../ imports.
func TestResolveParentDirectory(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "lib/shared.ts", "export const shared = true;")

	r := New(dir)
	got := r.Resolve("../lib/shared", "src/app.tsx")
	if got != "lib/shared.ts" {
		t.Fatalf("expected 'lib/shared.ts', got %q", got)
	}
}

func writeFile(t *testing.T, root, relPath, content string) {
	t.Helper()
	absPath := filepath.Join(root, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(absPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
