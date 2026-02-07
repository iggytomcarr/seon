// seon/internal/nextdetect/nextdetect.go
package nextdetect

import (
	"os"
	"path/filepath"
	"strings"
)

// RouteInfo describes a detected Next.js route.
type RouteInfo struct {
	FilePath  string // relative to project root
	RoutePath string // URL path
	Router    string // "app" or "pages"
}

// DetectRoutes scans a Next.js project for App Router and Pages Router routes.
func DetectRoutes(projectRoot string) []RouteInfo {
	var routes []RouteInfo

	// App Router: app/ and src/app/
	for _, dir := range []string{
		filepath.Join(projectRoot, "app"),
		filepath.Join(projectRoot, "src", "app"),
	} {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			routes = append(routes, detectAppRoutes(projectRoot, dir)...)
		}
	}

	// Pages Router: pages/ and src/pages/
	for _, dir := range []string{
		filepath.Join(projectRoot, "pages"),
		filepath.Join(projectRoot, "src", "pages"),
	} {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			routes = append(routes, detectPagesRoutes(projectRoot, dir)...)
		}
	}

	return routes
}

func detectAppRoutes(projectRoot, appDir string) []RouteInfo {
	var routes []RouteInfo

	_ = filepath.Walk(appDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		ext := filepath.Ext(info.Name())
		base := strings.TrimSuffix(info.Name(), ext)

		if !isJSExt(ext) || base != "page" {
			return nil
		}

		rel, _ := filepath.Rel(projectRoot, path)
		rel = filepath.ToSlash(rel)

		dir, _ := filepath.Rel(appDir, filepath.Dir(path))
		dir = filepath.ToSlash(dir)

		routePath := "/"
		if dir != "." {
			routePath = "/" + dir
		}

		// Strip route groups like (marketing)
		parts := strings.Split(routePath, "/")
		var filtered []string
		for _, p := range parts {
			if strings.HasPrefix(p, "(") && strings.HasSuffix(p, ")") {
				continue
			}
			filtered = append(filtered, p)
		}
		routePath = strings.Join(filtered, "/")
		if routePath == "" {
			routePath = "/"
		}

		// Dynamic segments: [slug] → :slug
		routePath = strings.ReplaceAll(routePath, "[", ":")
		routePath = strings.ReplaceAll(routePath, "]", "")

		routes = append(routes, RouteInfo{
			FilePath:  rel,
			RoutePath: routePath,
			Router:    "app",
		})

		return nil
	})

	return routes
}

func detectPagesRoutes(projectRoot, pagesDir string) []RouteInfo {
	var routes []RouteInfo

	skipBases := map[string]bool{
		"_app": true, "_document": true, "_error": true,
	}

	_ = filepath.Walk(pagesDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if info.Name() == "api" {
			return filepath.SkipDir
		}

		ext := filepath.Ext(info.Name())
		base := strings.TrimSuffix(info.Name(), ext)

		if !isJSExt(ext) || skipBases[base] {
			return nil
		}

		rel, _ := filepath.Rel(projectRoot, path)
		rel = filepath.ToSlash(rel)

		relToPages, _ := filepath.Rel(pagesDir, path)
		relToPages = filepath.ToSlash(relToPages)
		relToPages = strings.TrimSuffix(relToPages, ext)

		routePath := "/" + relToPages
		if strings.HasSuffix(routePath, "/index") {
			routePath = strings.TrimSuffix(routePath, "/index")
			if routePath == "" {
				routePath = "/"
			}
		}

		routePath = strings.ReplaceAll(routePath, "[", ":")
		routePath = strings.ReplaceAll(routePath, "]", "")

		routes = append(routes, RouteInfo{
			FilePath:  rel,
			RoutePath: routePath,
			Router:    "pages",
		})

		return nil
	})

	return routes
}

func isJSExt(ext string) bool {
	switch ext {
	case ".js", ".jsx", ".ts", ".tsx", ".mjs", ".mts":
		return true
	}
	return false
}

// IsNextProject checks if a directory contains a Next.js project.
func IsNextProject(dir string) bool {
	for _, name := range []string{"next.config.js", "next.config.mjs", "next.config.ts"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return true
		}
	}

	pkgData, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return false
	}
	return strings.Contains(string(pkgData), "\"next\"")
}
