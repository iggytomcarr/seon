# Changelog

All notable changes to Seon are documented in this file.

---

## [0.4.0] - 2026-02-08 — Browser Preview: Inspector Detection & Built-in Dev Server

### Added

**Inspector Script Detection (Go)**
- `CheckInspectorInstalled()` — checks for `public/seon-inspector.js` via `os.Stat`
- `DiagnoseInspector()` — returns `InspectorDiagnosis` struct with script-in-public and script-tag-in-source checks (scans 12 common Next.js entry files)
- `InstallInspectorScript()` — copies the embedded `inspector/seon-inspector.js` into the target project's `public/` directory using `go:embed`

**Built-in Dev Server (Go)**
- `StartDevServer()` — spawns `npm run dev` in the project root with stdout/stderr piping
- `StopDevServer()` — kills the process tree (Windows `taskkill /T /F` support)
- `GetDevServerStatus()` — returns `"stopped"`, `"starting"`, or `"running"`
- Background goroutine scans stdout for server-ready signals (`localhost:`, `ready`, `started`)
- Auto-extracts detected URL from output (handles port changes like `localhost:3007`)
- Emits `devserver:status` events with status and detected URL
- Emits `devserver:log` events for every line of output (capped at 200 lines)
- `shutdown()` cleans up dev server process on app exit
- Thread-safe with `sync.Mutex` on all dev server state

**Inspector Diagnostic Dialog (Frontend)**
- `InspectorDiagnostic` component — modal dialog with 5 green/red checklist items:
  - Script file exists in `public/`
  - Script tag reference found in source files
  - Dev server running
  - postMessage received from iframe
  - File path matched a graph node
- "Install seon-inspector.js" button copies script to project (only shown when not installed)
- "Re-check" button re-runs backend diagnostics
- Opens by clicking "Inspector Ready" badge or "Add seon-inspector.js to public/" hint in TopBar

**Dev Server Console (Frontend)**
- Collapsible console panel (`>_` toggle) in the preview toolbar
- Streams real-time output from the `npm run dev` process
- Shows dev server status in header
- Auto-scrolls to latest output, capped at 200 lines

**Preview Toolbar Controls**
- Green play button (▶) to start dev server when stopped
- Red stop button (■) when server is running
- Pulsing yellow dot when server is starting
- URL bar auto-syncs when a new port is detected from server output

**Store Additions**
- `inspectorDetected`, `devServerStatus`, `devServerUrl`, `devServerLogs` state
- `inspectorDiag`, `inspectorLastMessage`, `showInspectorDiag` diagnostic state
- `checkInspector()` — called after reindex and on `graph:updated`/`graph:rebuilt` events
- `startDevServer()` / `stopDevServer()` actions
- `installInspector()` — installs script and re-runs diagnostics
- `runInspectorDiag()` — fetches backend diagnosis
- `inspectFile()` now tracks whether the received path matched a graph node
- `devserver:status` and `devserver:log` event listeners in `initEvents()`
- Auto-sets `previewUrl` when server becomes ready with detected URL

**TopBar**
- "Inspector Ready" green badge when inspector detected and preview open
- "Add seon-inspector.js to public/" hint when not detected
- Both clickable to open the diagnostic dialog

**CSS**
- Inspector badge and hint button styles
- Dev server start/stop/status button styles
- Loading spinner animation
- Console panel with dark terminal theme
- Inspector diagnostic dialog with backdrop, rows, dots, action buttons

---

## [0.3.0] - 2026-02-07 — Overview Tab: Architecture Service Map

### Added

**Architecture Detection (Go)**
- New `internal/archdetect` package that scans `package.json` dependencies and `.env` variable names to auto-detect project architecture
- Detects 30+ service types: databases (MongoDB, PostgreSQL, MySQL, Prisma, Redis, SQLite), auth providers (NextAuth, Auth0, Clerk, Passport, Firebase), cloud services (AWS, GCP, Azure), payment (Stripe), email (SendGrid, Nodemailer), real-time (Socket.io, Pusher), and more
- Environment variable scanning confirms services from `.env`, `.env.local`, `.env.example` (reads variable names only, never values)
- Builds internal architecture nodes from indexed category counts (Pages/Routes, Components, API Endpoints, Business Logic, Middleware)
- Auto-generates edges between layers (Frontend -> API -> Database, API -> Auth -> OAuth, etc.)
- 6 architecture groups: Frontend, Server/API, Data Layer, Authentication, External Services, Infrastructure
- Tests: 4 test cases covering package.json detection, env detection, empty projects, and deduplication

**Architecture Types (Go)**
- `ArchNode` — service node with id, label, kind, group, icon, detail
- `ArchEdge` — connection with label (e.g. "reads/writes", "authenticates")
- `ArchGroup` — group container with id, label, color
- `ArchOverview` — top-level structure holding groups, nodes, edges
- `GetCategoryCounts()` method on Graph for feeding category data to architecture detection

**App Binding**
- `GetArchOverview()` — new Wails binding that runs architecture detection against the current project

**Overview Layout (Frontend)**
- New `overviewLayout.ts` — positions architecture groups left-to-right using dagre LR layout
- Service nodes arranged in a grid inside group containers (max 3 columns)
- Animated edges with labels between services

**Overview Components (Frontend)**
- `ArchGroupNode` — group container with colored translucent background and header bar
- `ArchServiceNode` — service node with emoji icon, label, detail text, and colored left accent border
- Both use `data-testid` attributes for Playwright compatibility

**Overview Tab Wiring**
- "Overview" added as the first tab in the TopBar
- `loadArchOverview()` store action fetches and layouts architecture data
- `setActiveView("overview")` triggers architecture load
- `archGroup` and `archService` registered as React Flow node types
- Minimap colors for architecture nodes
- Architecture nodes are non-interactive (no file selection on click)

**Frontend Types**
- `"overview"` added to `ViewType` union
- `ArchNode`, `ArchEdge`, `ArchGroup`, `ArchOverview` TypeScript interfaces

**CSS**
- `.seon-node--arch-group` — group container styling
- `.seon-node--arch-service` — service node with icon row, label, detail text

---

## [0.2.0] - 2026-02-07 — Views, Folder Map & Interactions

### Added

**Change Impact View**
- New "Change Impact" tab showing reverse-dependency analysis
- `GetImpactGraph(nodeID, depth)` — reverse-only BFS following inEdges to find all files that depend on the target
- Default 3-hop traversal depth
- Category-grouped layout with region containers

**Feature Slice View**
- New "Feature Slice" tab that maps out related files for a feature
- `GetFeatureSlice(nodeID)` — collects category peers, co-dependencies (files sharing imports), and route entry points that transitively reach the feature set
- Category-grouped layout

**Dependencies View (Folder Map)**
- `folderLayout.ts` — hierarchical folder map with nested containers
- Auto-collapse folders at depth >= 2 with > 4 files
- Manual expand/collapse toggles (persisted across rebuilds)
- Wrapping grid: max 3 folders per row, max 5 files per row
- `FolderNode` component with collapsible header (icon, name, count, toggle)

**Category Layout System**
- `categoryLayout.ts` — groups nodes by category into colored region containers
- dagre positions regions based on cross-region edges
- Grid layout inside regions (max 4 columns)
- Used by Routes, Impact, and Feature Slice views

**Category Metadata**
- `categoryMeta.ts` — 14 category icons and colors (GitHub dark theme palette)
- Categories: routes, layouts, components, hooks, api, lib, state, services, database, types, config, styles, middleware, tests, other

**File Categorization (Go)**
- New `internal/categorize` package with 14-category classification system
- Priority-based classification: route type -> special filenames -> patterns -> extensions -> directory -> hooks -> config -> other

**Node Toolbar**
- Toolbar appears on hover for file/route nodes in Dependencies view
- 4 actions: Show Connected, Hide Node, Hide Others, Focus Folder

**Visibility Filtering**
- Hide individual nodes from the graph
- Show Connected Only — isolate a node's direct imports + dependents
- Focus Folder — filter to all files in a directory
- Canvas Reset Bar shows filter state with "Show All" button

**Category Region Node**
- `CategoryRegionNode` component — colored container with header (icon, name, count)
- Used in Routes, Impact, Feature views

**Project Node & Category Node**
- `ProjectNode` — displays project name, total nodes, total edges
- `CategoryNode` — expandable category with name, count, toggle state

**File Explorer**
- `FileExplorer` component — hierarchical file tree in sidebar
- Expand/collapse directories, auto-expand top-level
- Route nodes highlighted in green
- Click behavior adapts per view (reveal, impact, feature, expand)

**Indexing Modal**
- `IndexingModal` component — overlay during project indexing
- Shows project name, progress bar, status message, file count stats
- Auto-dismisses 1.2s after completion with fade-out animation

**Details Panel Tabs**
- 3-tab layout: Info, Imports, Dependents
- Info tab: category badge (color-coded), type badge, route path, file path, stats, Open in Editor
- Imports/Dependents tabs: clickable lists that select + pan to node

**Node Focus Events**
- `seon:focus-node` custom DOM event — pans and zooms canvas to a specific node
- Used by DetailsPanel import/dependent clicks and FileExplorer clicks

**Reveal Node**
- `revealNode(nodeId)` — expands all ancestor folders so a deeply nested file becomes visible

**View-Specific Node Clicks**
- Dependencies: select node (folder map shows all)
- Impact: click file -> load impact graph
- Feature: click file -> load feature slice
- Routes: expand node neighbourhood

**Graph Methods (Go)**
- `GetFullGraph()` — returns every node and edge
- `GetCategoryNodes(category)` — subgraph of a single category with intra-edges
- `GetProjectTree(projectName)` — category-grouped overview with counts
- `GetFileTree()` — hierarchical directory tree built from indexed nodes

**App Bindings**
- `GetImpactGraph`, `GetFeatureSlice`, `GetFullGraph`, `GetProjectTree`, `GetCategoryNodes`, `GetFileTree`, `GetProjectRoot`

**CSS**
- Folder node styles (header, collapsed state)
- Category region node styles
- Node toolbar styles
- Canvas reset bar
- Details panel tabs and badges
- File explorer tree styles
- Indexing modal with animations
- Empty state styling

### Changed

- TopBar now shows 5 view tabs (was static)
- Store expanded from basic graph loading to full multi-view state management
- Layout system now supports animated node transitions (0.3s ease)
- Node dimensions vary by type in dagre (project: 280x80, category: 240x70, default: 220x60)
- Sidebar shows project path and file explorer alongside search

---

## [0.1.0] - 2026-02-07 — Initial MVP

### Added

**Core Graph Engine**
- Thread-safe directed graph (`internal/graph`) with nodes, edges, adjacency lists
- BFS subgraph traversal with configurable depth and edge type filtering
- Route subgraph extraction (all routes + N-hop neighbourhood)
- Node search (case-insensitive across label, path, route)
- Node details with enriched imports/dependents lists

**Project Indexer**
- 3-pass indexing: file discovery -> route detection -> import parsing
- 5 regex patterns for import detection (import/export from, side-effect import, dynamic import, require)
- .gitignore support
- Progress callbacks with state/progress/message

**Path Resolution**
- tsconfig.json-aware import resolver (`internal/resolve`)
- Relative imports, path aliases, baseUrl resolution
- Extension probing (.ts, .tsx, .js, .jsx, .mjs, .mts)
- Index file resolution

**Next.js Detection**
- App Router + Pages Router route detection (`internal/nextdetect`)
- Route group stripping, dynamic segment conversion
- Project validation (next.config.* + package.json)

**File Watching**
- fsnotify-based watcher with 200ms debounce (`internal/watcher`)
- Single-file hot reindex on change
- Full reindex on tsconfig.json changes

**Wails App**
- `SelectProject()` — directory picker with Next.js validation
- `IndexProject(root)` — full indexing with event emission
- `GetSubgraph()`, `GetRouteGraph()`, `SearchNodes()`, `GetNodeDetails()`, `OpenInEditor()`
- Events: `index:status`, `graph:updated`, `graph:rebuilt`

**Frontend**
- React + TypeScript + Vite
- React Flow graph canvas with controls, background, minimap
- Zustand store with project/graph/search/filter state
- File and Route node components
- Sidebar with project button, search, and filters
- Details panel showing node info
- Top bar with status and reindex button
- Dark theme (GitHub-inspired CSS variables)

**Testing**
- Go tests for graph, indexer, resolver, nextdetect packages
- Playwright test infrastructure with `data-testid` convention
