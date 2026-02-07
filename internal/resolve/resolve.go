// seon/internal/resolve/resolve.go
package resolve

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

var jsExtensions = []string{".ts", ".tsx", ".js", ".jsx", ".mjs", ".mts"}

// TsconfigInfo holds the relevant compiler options from tsconfig.json.
type TsconfigInfo struct {
	BaseURL string
	Paths   map[string][]string
}

// Resolver resolves JS/TS import paths to project-relative file paths.
type Resolver struct {
	ProjectRoot string
	Tsconfig    *TsconfigInfo
}

// New creates a Resolver and loads tsconfig.json if present.
func New(projectRoot string) *Resolver {
	r := &Resolver{ProjectRoot: projectRoot}
	r.loadTsconfig()
	return r
}

// Reload re-reads tsconfig.json (call after tsconfig changes).
func (r *Resolver) Reload() {
	r.Tsconfig = nil
	r.loadTsconfig()
}

func (r *Resolver) loadTsconfig() {
	tsconfigPath := filepath.Join(r.ProjectRoot, "tsconfig.json")
	data, err := os.ReadFile(tsconfigPath)
	if err != nil {
		return
	}

	var config struct {
		CompilerOptions struct {
			BaseURL string              `json:"baseUrl"`
			Paths   map[string][]string `json:"paths"`
		} `json:"compilerOptions"`
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return
	}

	r.Tsconfig = &TsconfigInfo{
		BaseURL: config.CompilerOptions.BaseURL,
		Paths:   config.CompilerOptions.Paths,
	}
}

// Resolve turns an import specifier into a project-relative file path.
// Returns "" for external packages or unresolvable paths.
func (r *Resolver) Resolve(importPath string, fromFile string) string {
	if isRelative(importPath) {
		return r.resolveRelative(importPath, fromFile)
	}

	// Try tsconfig path aliases
	if r.Tsconfig != nil {
		if resolved := r.resolveAlias(importPath); resolved != "" {
			return resolved
		}
	}

	// Try baseUrl resolution
	if r.Tsconfig != nil && r.Tsconfig.BaseURL != "" {
		baseDir := filepath.Join(r.ProjectRoot, r.Tsconfig.BaseURL)
		if resolved := r.tryResolve(filepath.Join(baseDir, importPath)); resolved != "" {
			rel, _ := filepath.Rel(r.ProjectRoot, resolved)
			return filepath.ToSlash(rel)
		}
	}

	return ""
}

func isRelative(p string) bool {
	return strings.HasPrefix(p, "./") || strings.HasPrefix(p, "../") || strings.HasPrefix(p, "/")
}

func (r *Resolver) resolveRelative(importPath string, fromFile string) string {
	fromDir := filepath.Dir(filepath.Join(r.ProjectRoot, fromFile))
	absPath := filepath.Join(fromDir, importPath)

	if resolved := r.tryResolve(absPath); resolved != "" {
		rel, _ := filepath.Rel(r.ProjectRoot, resolved)
		return filepath.ToSlash(rel)
	}
	return ""
}

func (r *Resolver) resolveAlias(importPath string) string {
	if r.Tsconfig == nil || r.Tsconfig.Paths == nil {
		return ""
	}

	for pattern, mappings := range r.Tsconfig.Paths {
		if len(mappings) == 0 {
			continue
		}

		if strings.HasSuffix(pattern, "/*") {
			prefix := strings.TrimSuffix(pattern, "/*")
			if strings.HasPrefix(importPath, prefix+"/") {
				rest := strings.TrimPrefix(importPath, prefix+"/")
				for _, mapping := range mappings {
					mappingBase := strings.TrimSuffix(mapping, "/*")
					baseDir := r.ProjectRoot
					if r.Tsconfig.BaseURL != "" {
						baseDir = filepath.Join(r.ProjectRoot, r.Tsconfig.BaseURL)
					}
					candidate := filepath.Join(baseDir, mappingBase, rest)
					if resolved := r.tryResolve(candidate); resolved != "" {
						rel, _ := filepath.Rel(r.ProjectRoot, resolved)
						return filepath.ToSlash(rel)
					}
				}
			}
		} else if pattern == importPath {
			for _, mapping := range mappings {
				baseDir := r.ProjectRoot
				if r.Tsconfig.BaseURL != "" {
					baseDir = filepath.Join(r.ProjectRoot, r.Tsconfig.BaseURL)
				}
				candidate := filepath.Join(baseDir, mapping)
				if resolved := r.tryResolve(candidate); resolved != "" {
					rel, _ := filepath.Rel(r.ProjectRoot, resolved)
					return filepath.ToSlash(rel)
				}
			}
		}
	}

	return ""
}

// tryResolve attempts to find a real file at absPath, trying extensions and index files.
func (r *Resolver) tryResolve(absPath string) string {
	if fileExists(absPath) && !isDir(absPath) {
		return absPath
	}

	for _, ext := range jsExtensions {
		candidate := absPath + ext
		if fileExists(candidate) {
			return candidate
		}
	}

	if isDir(absPath) {
		for _, ext := range jsExtensions {
			candidate := filepath.Join(absPath, "index"+ext)
			if fileExists(candidate) {
				return candidate
			}
		}
	}

	return ""
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
