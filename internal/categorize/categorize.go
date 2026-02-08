// seon/internal/categorize/categorize.go
package categorize

import (
	"path/filepath"
	"strings"
)

// Categorize classifies a file path into a project category.
// The nodeType parameter allows route nodes to be classified as "routes" directly.
func Categorize(filePath string, nodeType string) string {
	if nodeType == "route" {
		return "routes"
	}

	dir := filepath.ToSlash(filepath.Dir(filePath))
	base := filepath.Base(filePath)
	ext := filepath.Ext(base)
	nameNoExt := strings.TrimSuffix(base, ext)

	// Layout/loading/error/template files
	switch nameNoExt {
	case "layout", "loading", "error", "template", "not-found", "global-error":
		return "layouts"
	}

	// High-priority file name patterns (win over directory)
	if strings.Contains(nameNoExt, ".test") || strings.Contains(nameNoExt, ".spec") {
		return "tests"
	}
	if strings.HasSuffix(nameNoExt, ".d") && ext == ".ts" {
		return "types"
	}
	if strings.HasSuffix(nameNoExt, ".config") || strings.HasSuffix(nameNoExt, "rc") {
		return "config"
	}

	// Extension-based
	switch ext {
	case ".css", ".scss", ".sass", ".less":
		return "styles"
	}

	// Directory name matching
	parts := strings.Split(dir, "/")
	for _, p := range parts {
		switch p {
		case "components", "ui":
			return "components"
		case "hooks":
			return "hooks"
		case "api":
			return "api"
		case "lib", "utils", "helpers":
			return "lib"
		case "store", "stores", "state", "context", "contexts":
			return "state"
		case "services":
			return "services"
		case "db", "database", "prisma", "drizzle":
			return "database"
		case "types":
			return "types"
		case "middleware":
			return "middleware"
		case "__tests__", "__test__", "tests", "test":
			return "tests"
		case "styles", "css":
			return "styles"
		}
	}

	// Hook file name pattern (after directory so useStore in store/ → state)
	if strings.HasPrefix(nameNoExt, "use") && (ext == ".ts" || ext == ".tsx" || ext == ".js" || ext == ".jsx") {
		return "hooks"
	}

	// Config files at project root
	if dir == "." || dir == "" {
		switch {
		case strings.Contains(base, "config"):
			return "config"
		case base == "middleware.ts" || base == "middleware.js":
			return "middleware"
		}
	}

	return "other"
}
