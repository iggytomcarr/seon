# Sēon

**Sēon** 
(SAY-on) 
(Old English: *to see, to perceive, to understand by looking*)
is a desktop tool for revealing the structure of a **Next.js** codebase.

Sēon does not analyse your code to judge it.
Sēon reveals the relationships that already exist — files, routes, and dependencies — and makes them visible.

---

## What Sēon Is For

Sēon is designed for moments like these:

- You've just opened a large Next.js project for the first time
- You know *what* the code does, but not *how it hangs together*
- You're afraid to change something because you don't know what it touches
- You want to understand architecture, not syntax

Sēon answers questions like:
- *Where does this route really lead?*
- *What depends on this file?*
- *What happens if I change this?*

---

## Core Philosophy

> **The structure is already there. Seon helps you see it.**

- No overwhelming full-repo explosions
- Progressive disclosure only
- Relationships first, details second
- Seeing before editing

---

## Features (MVP)

- **Project picker** — open any local Next.js project
- **Import graph** — every JS/TS file and its dependencies as nodes and edges
- **Route detection** — App Router (`app/**/page.*`) and Pages Router (`pages/**`)
- **Alias resolution** — `tsconfig.json` `baseUrl` and `paths` support
- **Interactive graph** — click to expand, search to jump, zoom and pan
- **Node details** — imports, dependents, file path, open-in-editor button
- **File watcher** — incremental updates via `fsnotify`
- **Filters** — toggle routes and files independently

---

## Architecture

```
seon/
├── main.go                        Wails entry point
├── app.go                         Bound methods exposed to frontend
├── wails.json                     Wails project config
├── go.mod
│
├── internal/
│   ├── graph/graph.go             Thread-safe directed graph
│   ├── indexer/indexer.go          File scanner + import parser
│   ├── resolve/resolve.go         Import path resolution + aliases
│   ├── nextdetect/nextdetect.go   App/Pages Router route detection
│   └── watcher/watcher.go         fsnotify watcher with debounce
│
├── internal/graph/graph_test.go   Go unit tests
│
├── frontend/
│   ├── package.json
│   ├── vite.config.ts
│   ├── index.html
│   │
│   ├── src/
│   │   ├── main.tsx               React entry
│   │   ├── App.tsx
│   │   ├── App.css                All component styles
│   │   ├── index.css              Global reset + variables
│   │   │
│   │   ├── types/index.ts         Shared TypeScript types
│   │   ├── store/useStore.ts      Zustand state management
│   │   ├── hooks/useGraph.ts      Graph interaction hook
│   │   ├── lib/layout.ts          dagre layout helper
│   │   │
│   │   └── components/
│   │       ├── AppShell.tsx        Root layout
│   │       ├── TopBar.tsx          Status + reindex
│   │       ├── Sidebar.tsx         Project picker, search, filters
│   │       ├── GraphCanvas.tsx     React Flow canvas
│   │       ├── DetailsPanel.tsx    Node detail inspector
│   │       └── nodes/
│   │           ├── FileNode.tsx    Custom file node
│   │           └── RouteNode.tsx   Custom route node
│   │
│   ├── wailsjs/                   Wails binding stubs
│   │   ├── runtime/
│   │   │   ├── runtime.js
│   │   │   └── runtime.d.ts
│   │   └── go/main/
│   │       ├── App.js
│   │       └── App.d.ts
│   │
│   └── tests/                     Playwright e2e tests
│       └── app.spec.ts
│
└── tests/                         (reserved for integration tests)
```

---

## Graph Rules

### Nodes

| Type    | Source                                     |
|---------|--------------------------------------------|
| `file`  | Every `.js`, `.jsx`, `.ts`, `.tsx` module   |
| `route` | `app/**/page.*` or `pages/**` (excl. `_*`) |

### Edges

| Type         | Meaning               |
|--------------|-----------------------|
| `imports`    | file imports file     |
| `route_uses` | route page imports file |

### Behaviour

- Default view: all routes + 1-hop dependencies
- Click a node: expand its neighbourhood
- Search: jump and zoom to the matched node

---

## Tech Stack

| Layer    | Technology              |
|----------|-------------------------|
| Backend  | Go (Wails v2)           |
| Frontend | React + TypeScript (Vite) |
| Graph    | React Flow              |
| Layout   | dagre                   |
| State    | Zustand                 |
| Parsing  | Regex-based (MVP)       |
| Watching | fsnotify                |

---

## Prerequisites

- [Go](https://go.dev/dl/) 1.21+
- [Node.js](https://nodejs.org/) 18+
- [Wails CLI](https://wails.io/docs/gettingstarted/installation) v2

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

---

## Setup

```bash
# Clone
git clone <repo-url> seon
cd seon

# Install frontend dependencies
cd frontend && npm install && cd ..

# Resolve Go modules
go mod tidy

# Run in development mode
wails dev
```

---

## Build

```bash
wails build
```

The built binary appears in `build/bin/`.

---

## Testing

### Go unit tests

```bash
go test ./internal/...
```

### Playwright e2e tests

```bash
cd frontend
npx playwright install
npx playwright test
```

---

## Accepted Scope (MVP)

1. User selects a Next.js project
2. Seon indexes it and displays route nodes
3. Import relationships are visible and expandable
4. Search works
5. File watcher updates graph on changes
6. Files can be opened from the UI

---

## What's Not Included Yet

- Tree-sitter / full AST parsing
- SQLite persistence
- Multi-project support
- Layout presets
- Export / sharing

---

## License

MIT
