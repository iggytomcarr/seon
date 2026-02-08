// seon/internal/archdetect/archdetect_test.go
package archdetect

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetect_PackageJSON(t *testing.T) {
	dir := t.TempDir()

	pkgJSON := `{
  "dependencies": {
    "next": "14.0.0",
    "mongoose": "^7.0.0",
    "next-auth": "^4.24.0",
    "stripe": "^14.0.0"
  },
  "devDependencies": {
    "@prisma/client": "^5.0.0"
  }
}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(pkgJSON), 0644); err != nil {
		t.Fatal(err)
	}

	counts := map[string]int{
		"routes":     5,
		"components": 10,
		"api":        3,
		"hooks":      2,
	}

	result := Detect(dir, counts)

	// Should have nodes detected
	if len(result.Nodes) == 0 {
		t.Fatal("expected nodes, got none")
	}

	nodeLabels := make(map[string]bool)
	for _, n := range result.Nodes {
		nodeLabels[n.Label] = true
	}

	// Check that key services were detected
	for _, expected := range []string{"MongoDB", "NextAuth", "Stripe", "Prisma"} {
		if !nodeLabels[expected] {
			t.Errorf("expected node %q not found; got labels: %v", expected, nodeLabels)
		}
	}

	// Check internal nodes from category counts
	for _, expected := range []string{"Pages / Routes", "Components", "API Endpoints", "Business Logic"} {
		if !nodeLabels[expected] {
			t.Errorf("expected internal node %q not found; got labels: %v", expected, nodeLabels)
		}
	}

	// Should have groups
	if len(result.Groups) == 0 {
		t.Fatal("expected groups, got none")
	}

	// Should have edges
	if len(result.Edges) == 0 {
		t.Fatal("expected edges, got none")
	}
}

func TestDetect_EnvFile(t *testing.T) {
	dir := t.TempDir()

	// Minimal package.json
	pkgJSON := `{"dependencies": {"next": "14.0.0"}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(pkgJSON), 0644); err != nil {
		t.Fatal(err)
	}

	// .env.example with service hints
	envContent := `# Database
DATABASE_URL=postgresql://localhost/mydb
NEXTAUTH_SECRET=some-secret
NEXTAUTH_URL=http://localhost:3000
GOOGLE_CLIENT_ID=xxx
GITHUB_ID=yyy
S3_BUCKET=my-bucket
STRIPE_SECRET_KEY=sk_test_xxx
`
	if err := os.WriteFile(filepath.Join(dir, ".env.example"), []byte(envContent), 0644); err != nil {
		t.Fatal(err)
	}

	counts := map[string]int{"routes": 2, "components": 5}

	result := Detect(dir, counts)

	nodeLabels := make(map[string]bool)
	for _, n := range result.Nodes {
		nodeLabels[n.Label] = true
	}

	for _, expected := range []string{"Database", "NextAuth", "Google OAuth", "GitHub OAuth", "AWS S3", "Stripe"} {
		if !nodeLabels[expected] {
			t.Errorf("expected env-detected node %q not found; got labels: %v", expected, nodeLabels)
		}
	}
}

func TestDetect_Empty(t *testing.T) {
	dir := t.TempDir()
	counts := map[string]int{}

	result := Detect(dir, counts)

	// Should return valid empty slices, not nil
	if result.Groups == nil {
		t.Error("Groups should not be nil")
	}
	if result.Nodes == nil {
		t.Error("Nodes should not be nil")
	}
	if result.Edges == nil {
		t.Error("Edges should not be nil")
	}
}

func TestDetect_NoDuplicates(t *testing.T) {
	dir := t.TempDir()

	// Both package.json and .env detect the same service
	pkgJSON := `{"dependencies": {"mongoose": "^7.0.0"}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(pkgJSON), 0644); err != nil {
		t.Fatal(err)
	}
	envContent := `MONGODB_URI=mongodb://localhost/test`
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(envContent), 0644); err != nil {
		t.Fatal(err)
	}

	counts := map[string]int{"routes": 1}
	result := Detect(dir, counts)

	// Count how many MongoDB nodes there are
	count := 0
	for _, n := range result.Nodes {
		if n.Label == "MongoDB" {
			count++
		}
	}
	if count > 1 {
		t.Errorf("expected at most 1 MongoDB node, got %d", count)
	}
}
