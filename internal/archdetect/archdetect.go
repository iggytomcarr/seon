// seon/internal/archdetect/archdetect.go
package archdetect

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"seon/internal/graph"
)

// packageJSON is a minimal representation of package.json for dependency scanning.
type packageJSON struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

// serviceMatch maps a dependency pattern to a detected service.
type serviceMatch struct {
	Prefix string // matched if dependency starts with this
	Exact  string // matched if dependency equals this exactly
	Kind   string
	Label  string
	Group  string
	Icon   string
	Detail string
}

var depMatches = []serviceMatch{
	// Databases
	{Exact: "mongodb", Kind: "database", Label: "MongoDB", Group: "data", Icon: "\U0001F343", Detail: "via mongodb driver"},
	{Exact: "mongoose", Kind: "database", Label: "MongoDB", Group: "data", Icon: "\U0001F343", Detail: "via mongoose"},
	{Exact: "pg", Kind: "database", Label: "PostgreSQL", Group: "data", Icon: "\U0001F418", Detail: "via pg"},
	{Exact: "knex", Kind: "database", Label: "PostgreSQL", Group: "data", Icon: "\U0001F418", Detail: "via knex"},
	{Exact: "typeorm", Kind: "database", Label: "Database", Group: "data", Icon: "\U0001F418", Detail: "via typeorm"},
	{Exact: "mysql2", Kind: "database", Label: "MySQL", Group: "data", Icon: "\U0001F42C", Detail: "via mysql2"},
	{Exact: "@prisma/client", Kind: "database", Label: "Prisma", Group: "data", Icon: "\u25B2", Detail: "ORM"},
	{Exact: "redis", Kind: "database", Label: "Redis", Group: "data", Icon: "\U0001F534", Detail: "cache/store"},
	{Exact: "ioredis", Kind: "database", Label: "Redis", Group: "data", Icon: "\U0001F534", Detail: "via ioredis"},
	{Exact: "better-sqlite3", Kind: "database", Label: "SQLite", Group: "data", Icon: "\U0001F4BE", Detail: "via better-sqlite3"},
	// Auth
	{Exact: "next-auth", Kind: "auth", Label: "NextAuth", Group: "auth", Icon: "\U0001F510", Detail: "session auth"},
	{Exact: "@auth0/nextjs-auth0", Kind: "auth", Label: "Auth0", Group: "auth", Icon: "\U0001F510", Detail: "Auth0"},
	{Exact: "firebase-admin", Kind: "auth", Label: "Firebase Auth", Group: "auth", Icon: "\U0001F525", Detail: "Firebase"},
	{Exact: "@clerk/nextjs", Kind: "auth", Label: "Clerk", Group: "auth", Icon: "\U0001F510", Detail: "Clerk"},
	{Exact: "passport", Kind: "auth", Label: "Passport.js", Group: "auth", Icon: "\U0001F510", Detail: "Passport"},
	// Cloud/Storage
	{Exact: "aws-sdk", Kind: "storage", Label: "AWS", Group: "external", Icon: "\u2601\uFE0F", Detail: "AWS SDK v2"},
	{Prefix: "@aws-sdk/", Kind: "storage", Label: "AWS", Group: "external", Icon: "\u2601\uFE0F", Detail: "AWS SDK v3"},
	{Prefix: "@google-cloud/", Kind: "cloud", Label: "Google Cloud", Group: "external", Icon: "\u2601\uFE0F", Detail: "GCP"},
	{Prefix: "@azure/", Kind: "cloud", Label: "Azure", Group: "external", Icon: "\u2601\uFE0F", Detail: "Azure"},
	// External APIs
	{Exact: "stripe", Kind: "payment", Label: "Stripe", Group: "external", Icon: "\U0001F4B3", Detail: "payments"},
	{Exact: "@sendgrid/mail", Kind: "email", Label: "SendGrid", Group: "external", Icon: "\u2709\uFE0F", Detail: "email"},
	{Exact: "nodemailer", Kind: "email", Label: "Email (SMTP)", Group: "external", Icon: "\u2709\uFE0F", Detail: "SMTP"},
	{Exact: "twilio", Kind: "messaging", Label: "Twilio", Group: "external", Icon: "\U0001F4F1", Detail: "SMS/voice"},
	{Prefix: "@googlemaps/", Kind: "maps", Label: "Google Maps", Group: "external", Icon: "\U0001F5FA\uFE0F", Detail: "maps"},
	{Exact: "google-maps-react", Kind: "maps", Label: "Google Maps", Group: "external", Icon: "\U0001F5FA\uFE0F", Detail: "maps"},
	// Deployment
	{Exact: "@vercel/analytics", Kind: "deploy", Label: "Vercel", Group: "infra", Icon: "\u25B2", Detail: "analytics"},
	{Exact: "@vercel/og", Kind: "deploy", Label: "Vercel OG", Group: "infra", Icon: "\u25B2", Detail: "OG images"},
	// Real-time
	{Exact: "socket.io", Kind: "realtime", Label: "WebSocket", Group: "infra", Icon: "\u26A1", Detail: "socket.io"},
	{Exact: "pusher", Kind: "realtime", Label: "Pusher", Group: "infra", Icon: "\u26A1", Detail: "Pusher"},
	// File transfer
	{Exact: "ssh2-sftp-client", Kind: "transfer", Label: "SFTP", Group: "external", Icon: "\U0001F4C1", Detail: "SFTP"},
	{Exact: "ftp", Kind: "transfer", Label: "FTP", Group: "external", Icon: "\U0001F4C1", Detail: "FTP"},
}

// envPatterns maps env variable name prefixes/patterns to confirmations.
type envPattern struct {
	Prefix string
	Kind   string
	Label  string
	Group  string
	Icon   string
	Detail string
}

var envPatterns = []envPattern{
	{Prefix: "DATABASE_URL", Kind: "database", Label: "Database", Group: "data", Icon: "\U0001F4BE", Detail: "from DATABASE_URL"},
	{Prefix: "MONGODB_URI", Kind: "database", Label: "MongoDB", Group: "data", Icon: "\U0001F343", Detail: "from env"},
	{Prefix: "NEXTAUTH_SECRET", Kind: "auth", Label: "NextAuth", Group: "auth", Icon: "\U0001F510", Detail: "session auth"},
	{Prefix: "NEXTAUTH_URL", Kind: "auth", Label: "NextAuth", Group: "auth", Icon: "\U0001F510", Detail: "session auth"},
	{Prefix: "AWS_ACCESS_KEY_ID", Kind: "storage", Label: "AWS", Group: "external", Icon: "\u2601\uFE0F", Detail: "from env"},
	{Prefix: "GOOGLE_CLIENT_ID", Kind: "oauth", Label: "Google OAuth", Group: "auth", Icon: "\U0001F310", Detail: "OAuth provider"},
	{Prefix: "GITHUB_ID", Kind: "oauth", Label: "GitHub OAuth", Group: "auth", Icon: "\U0001F310", Detail: "OAuth provider"},
	{Prefix: "S3_BUCKET", Kind: "storage", Label: "AWS S3", Group: "external", Icon: "\U0001F4E6", Detail: "object storage"},
	{Prefix: "SMTP_HOST", Kind: "email", Label: "Email (SMTP)", Group: "external", Icon: "\u2709\uFE0F", Detail: "SMTP"},
	{Prefix: "REDIS_URL", Kind: "database", Label: "Redis", Group: "data", Icon: "\U0001F534", Detail: "from env"},
	{Prefix: "STRIPE_", Kind: "payment", Label: "Stripe", Group: "external", Icon: "\U0001F4B3", Detail: "from env"},
}

var groupDefs = map[string]graph.ArchGroup{
	"frontend": {ID: "frontend", Label: "Frontend", Color: "#58a6ff"},
	"backend":  {ID: "backend", Label: "Server / API", Color: "#f0883e"},
	"data":     {ID: "data", Label: "Data Layer", Color: "#ffa657"},
	"auth":     {ID: "auth", Label: "Authentication", Color: "#d2a8ff"},
	"external": {ID: "external", Label: "External Services", Color: "#79c0ff"},
	"infra":    {ID: "infra", Label: "Infrastructure", Color: "#8b949e"},
}

// Detect scans the project root and category counts to produce an ArchOverview.
func Detect(projectRoot string, categoryCounts map[string]int) graph.ArchOverview {
	detected := make(map[string]graph.ArchNode) // keyed by label to deduplicate
	groupsUsed := make(map[string]bool)

	// 1. Scan package.json
	scanPackageJSON(projectRoot, detected, groupsUsed)

	// 2. Scan env files
	for _, envFile := range []string{".env", ".env.local", ".env.example"} {
		scanEnvFile(filepath.Join(projectRoot, envFile), detected, groupsUsed)
	}

	// 3. Build internal nodes from category counts
	addInternalNodes(categoryCounts, detected, groupsUsed)

	// Build groups list (only used groups)
	var groups []graph.ArchGroup
	for gid, gdef := range groupDefs {
		if groupsUsed[gid] {
			groups = append(groups, gdef)
		}
	}

	// Collect nodes
	var nodes []graph.ArchNode
	for _, n := range detected {
		nodes = append(nodes, n)
	}

	// Build edges
	edges := buildEdges(detected)

	if groups == nil {
		groups = []graph.ArchGroup{}
	}
	if nodes == nil {
		nodes = []graph.ArchNode{}
	}
	if edges == nil {
		edges = []graph.ArchEdge{}
	}

	return graph.ArchOverview{
		Groups: groups,
		Nodes:  nodes,
		Edges:  edges,
	}
}

func scanPackageJSON(root string, detected map[string]graph.ArchNode, groupsUsed map[string]bool) {
	data, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return
	}
	var pkg packageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return
	}

	allDeps := make(map[string]bool)
	for dep := range pkg.Dependencies {
		allDeps[dep] = true
	}
	for dep := range pkg.DevDependencies {
		allDeps[dep] = true
	}

	for dep := range allDeps {
		for _, m := range depMatches {
			matched := false
			if m.Exact != "" && dep == m.Exact {
				matched = true
			} else if m.Prefix != "" && strings.HasPrefix(dep, m.Prefix) {
				matched = true
			}
			if matched {
				if _, exists := detected[m.Label]; !exists {
					detected[m.Label] = graph.ArchNode{
						ID:     fmt.Sprintf("arch-%s", strings.ToLower(strings.ReplaceAll(m.Label, " ", "-"))),
						Label:  m.Label,
						Kind:   m.Kind,
						Group:  m.Group,
						Icon:   m.Icon,
						Detail: m.Detail,
					}
				}
				groupsUsed[m.Group] = true
				break
			}
		}
	}
}

func scanEnvFile(path string, detected map[string]graph.ArchNode, groupsUsed map[string]bool) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		varName := strings.TrimSpace(parts[0])

		for _, ep := range envPatterns {
			if strings.HasPrefix(varName, ep.Prefix) {
				if _, exists := detected[ep.Label]; !exists {
					detected[ep.Label] = graph.ArchNode{
						ID:     fmt.Sprintf("arch-%s", strings.ToLower(strings.ReplaceAll(ep.Label, " ", "-"))),
						Label:  ep.Label,
						Kind:   ep.Kind,
						Group:  ep.Group,
						Icon:   ep.Icon,
						Detail: ep.Detail,
					}
				}
				groupsUsed[ep.Group] = true
				break
			}
		}
	}
}

func addInternalNodes(counts map[string]int, detected map[string]graph.ArchNode, groupsUsed map[string]bool) {
	routeCount := counts["routes"]
	componentCount := counts["components"] + counts["layouts"]
	apiCount := counts["api"]
	logicCount := counts["hooks"] + counts["lib"] + counts["state"]
	middlewareCount := counts["middleware"]

	if routeCount > 0 || componentCount > 0 {
		detected["Pages / Routes"] = graph.ArchNode{
			ID:     "arch-pages",
			Label:  "Pages / Routes",
			Kind:   "frontend",
			Group:  "frontend",
			Icon:   "\U0001F4C4",
			Detail: fmt.Sprintf("%d routes", routeCount),
		}
		groupsUsed["frontend"] = true
	}

	if componentCount > 0 {
		detected["Components"] = graph.ArchNode{
			ID:     "arch-components",
			Label:  "Components",
			Kind:   "frontend",
			Group:  "frontend",
			Icon:   "\U0001F9E9",
			Detail: fmt.Sprintf("%d components", componentCount),
		}
		groupsUsed["frontend"] = true
	}

	if apiCount > 0 {
		detected["API Endpoints"] = graph.ArchNode{
			ID:     "arch-api",
			Label:  "API Endpoints",
			Kind:   "api",
			Group:  "backend",
			Icon:   "\u26A1",
			Detail: fmt.Sprintf("%d endpoints", apiCount),
		}
		groupsUsed["backend"] = true
	}

	if logicCount > 0 {
		detected["Business Logic"] = graph.ArchNode{
			ID:     "arch-logic",
			Label:  "Business Logic",
			Kind:   "logic",
			Group:  "backend",
			Icon:   "\u2699\uFE0F",
			Detail: fmt.Sprintf("%d modules", logicCount),
		}
		groupsUsed["backend"] = true
	}

	if middlewareCount > 0 {
		detected["Middleware"] = graph.ArchNode{
			ID:     "arch-middleware",
			Label:  "Middleware",
			Kind:   "middleware",
			Group:  "backend",
			Icon:   "\u25B8",
			Detail: fmt.Sprintf("%d files", middlewareCount),
		}
		groupsUsed["backend"] = true
	}
}

func buildEdges(detected map[string]graph.ArchNode) []graph.ArchEdge {
	var edges []graph.ArchEdge
	edgeID := 0

	has := func(label string) bool {
		_, ok := detected[label]
		return ok
	}
	nodeID := func(label string) string {
		if n, ok := detected[label]; ok {
			return n.ID
		}
		return ""
	}
	addEdge := func(srcLabel, tgtLabel, label string) {
		src := nodeID(srcLabel)
		tgt := nodeID(tgtLabel)
		if src != "" && tgt != "" {
			edges = append(edges, graph.ArchEdge{
				ID:     fmt.Sprintf("arch-edge-%d", edgeID),
				Source: src,
				Target: tgt,
				Label:  label,
			})
			edgeID++
		}
	}

	// Frontend → API
	if has("Pages / Routes") && has("API Endpoints") {
		addEdge("Pages / Routes", "API Endpoints", "calls")
	}

	// API → Databases
	for _, dbLabel := range []string{"MongoDB", "PostgreSQL", "MySQL", "Prisma", "Redis", "SQLite", "Database"} {
		if has("API Endpoints") && has(dbLabel) {
			addEdge("API Endpoints", dbLabel, "reads/writes")
		} else if has("Business Logic") && has(dbLabel) {
			addEdge("Business Logic", dbLabel, "reads/writes")
		}
	}

	// API → Auth
	for _, authLabel := range []string{"NextAuth", "Auth0", "Firebase Auth", "Clerk", "Passport.js"} {
		if has("API Endpoints") && has(authLabel) {
			addEdge("API Endpoints", authLabel, "authenticates")
		}
	}

	// Auth → OAuth providers
	for _, authLabel := range []string{"NextAuth", "Auth0", "Firebase Auth", "Clerk", "Passport.js"} {
		if has(authLabel) {
			for _, oauthLabel := range []string{"Google OAuth", "GitHub OAuth"} {
				if has(oauthLabel) {
					addEdge(authLabel, oauthLabel, "OAuth")
				}
			}
		}
	}

	// API/Logic → External services
	srcLabel := "API Endpoints"
	if !has(srcLabel) {
		srcLabel = "Business Logic"
	}
	if has(srcLabel) {
		for _, extLabel := range []string{"Stripe", "SendGrid", "Email (SMTP)", "Twilio", "Google Maps", "AWS", "AWS S3", "Google Cloud", "Azure", "SFTP", "FTP"} {
			if has(extLabel) {
				addEdge(srcLabel, extLabel, "uses")
			}
		}
	}

	// Middleware → API
	if has("Middleware") && has("API Endpoints") {
		addEdge("Middleware", "API Endpoints", "guards")
	}

	return edges
}
