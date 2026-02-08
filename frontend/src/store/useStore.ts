// seon/frontend/src/store/useStore.ts
import { create } from "zustand";
import { Node, Edge } from "reactflow";
import {
  SelectProject,
  IndexProject,
  GetRouteGraph,
  GetSubgraph,
  GetNodeDetails,
  SearchNodes,
  OpenInEditor,
  GetProjectTree,
  GetCategoryNodes,
  GetFileTree,
  GetImpactGraph,
  GetFeatureSlice,
  GetFullGraph,
  GetArchOverview,
  CheckInspectorInstalled,
  StartDevServer,
  StopDevServer,
  GetDevServerStatus,
  DiagnoseInspector,
  InstallInspectorScript,
} from "../../wailsjs/go/main/App";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import type { GraphNode, IndexStatus, ProjectTree, FileTreeEntry, ViewType, DetailTab } from "../types";
import { layoutNodes } from "../lib/layout";
import { buildFolderLayout } from "../lib/folderLayout";
import { buildCategoryLayout } from "../lib/categoryLayout";
import { buildOverviewLayout } from "../lib/overviewLayout";
import type { ArchOverview } from "../types";

// Wails-generated types use `string` where we use narrow unions.
// These loose types accept the Wails output at the boundary.
interface WailsNode {
  id: string;
  type: string;
  filePath: string;
  label: string;
  route?: string;
  category?: string;
  imports: string[];
  dependents: string[];
}
interface WailsEdge {
  id: string;
  source: string;
  target: string;
  type: string;
}

interface AppState {
  // Project
  projectRoot: string | null;

  // React Flow graph
  nodes: Node[];
  edges: Edge[];

  // Selection
  selectedNodeId: string | null;
  nodeDetails: GraphNode | null;

  // Search
  searchQuery: string;
  searchResults: GraphNode[];

  // Index status
  indexStatus: IndexStatus;

  // Filters
  showRoutes: boolean;
  showFiles: boolean;

  // Tree view
  projectTree: ProjectTree | null;
  expandedCategories: Set<string>;

  // File explorer
  fileTree: FileTreeEntry[];

  // View system
  activeView: ViewType;

  // Folder map state
  collapsedFolders: Set<string>;
  hiddenNodes: Set<string>;
  focusedPath: string | null;

  // Detail panel tabs
  detailTab: DetailTab;

  // Browser preview
  showPreview: boolean;
  previewUrl: string;

  // Inspector detection
  inspectorDetected: boolean;

  // Dev server
  devServerStatus: "stopped" | "starting" | "running" | "error";
  devServerUrl: string | null;
  devServerLogs: string[];

  // Inspector diagnostic
  showInspectorDiag: boolean;
  inspectorDiag: { scriptInPublic: boolean; scriptTagFound: boolean; scriptTagFile: string } | null;
  inspectorLastMessage: { filePath: string; matched: boolean } | null;

  // Raw graph data for visibility filtering
  _rawNodes: WailsNode[];
  _rawEdges: WailsEdge[];

  // Actions
  selectProject: () => Promise<void>;
  reindex: () => Promise<void>;
  loadRouteGraph: () => Promise<void>;
  loadProjectTree: () => Promise<void>;
  loadFileTree: () => Promise<void>;
  loadFullGraph: () => Promise<void>;
  loadArchOverview: () => Promise<void>;
  toggleCategory: (name: string) => Promise<void>;
  expandNode: (nodeId: string, depth?: number) => Promise<void>;
  selectNode: (nodeId: string | null) => Promise<void>;
  search: (query: string) => Promise<void>;
  openInEditor: (filePath: string) => Promise<void>;
  setActiveView: (view: ViewType) => void;
  loadImpactGraph: (nodeId: string, depth?: number) => Promise<void>;
  loadFeatureSlice: (nodeId: string) => Promise<void>;
  setShowRoutes: (v: boolean) => void;
  setShowFiles: (v: boolean) => void;
  toggleFolderCollapse: (dirPath: string) => void;
  hideNode: (nodeId: string) => void;
  showAllNodes: () => void;
  showConnectedOnly: (nodeId: string) => void;
  hideOthers: (nodeId: string) => void;
  focusFolder: (filePath: string) => void;
  clearFocus: () => void;
  setDetailTab: (tab: DetailTab) => void;
  revealNode: (nodeId: string) => void;
  setShowPreview: (v: boolean) => void;
  setPreviewUrl: (url: string) => void;
  inspectFile: (filePath: string) => Promise<void>;
  checkInspector: () => Promise<void>;
  startDevServer: () => Promise<void>;
  stopDevServer: () => Promise<void>;
  setShowInspectorDiag: (v: boolean) => void;
  runInspectorDiag: () => Promise<void>;
  installInspector: () => Promise<void>;
  initEvents: () => void;
}

const defaultStatus: IndexStatus = {
  state: "idle",
  progress: 0,
  message: "No project open",
  total: 0,
  current: 0,
};

function rebuildFolderLayout(state: {
  _rawNodes: WailsNode[];
  _rawEdges: WailsEdge[];
  hiddenNodes: Set<string>;
  focusedPath: string | null;
  collapsedFolders: Set<string>;
}): { nodes: Node[]; edges: Edge[] } {
  let filteredNodes = state._rawNodes;
  let filteredEdges = state._rawEdges;

  // Apply hidden filter
  if (state.hiddenNodes.size > 0) {
    filteredNodes = filteredNodes.filter((n) => !state.hiddenNodes.has(n.id));
    const visibleIds = new Set(filteredNodes.map((n) => n.id));
    filteredEdges = filteredEdges.filter(
      (e) => visibleIds.has(e.source) && visibleIds.has(e.target)
    );
  }

  // Apply focus filter
  if (state.focusedPath) {
    const focusDir = state.focusedPath;
    filteredNodes = filteredNodes.filter((n) =>
      n.filePath.startsWith(focusDir + "/") || n.filePath === focusDir
    );
    const visibleIds = new Set(filteredNodes.map((n) => n.id));
    filteredEdges = filteredEdges.filter(
      (e) => visibleIds.has(e.source) && visibleIds.has(e.target)
    );
  }

  return buildFolderLayout(filteredNodes, filteredEdges, {
    collapsedFolders: state.collapsedFolders,
  });
}

export const useStore = create<AppState>((set, get) => ({
  projectRoot: null,
  nodes: [],
  edges: [],
  selectedNodeId: null,
  nodeDetails: null,
  searchQuery: "",
  searchResults: [],
  indexStatus: defaultStatus,
  showRoutes: true,
  showFiles: true,
  projectTree: null,
  expandedCategories: new Set<string>(),
  fileTree: [],
  activeView: "dependencies",
  collapsedFolders: new Set<string>(),
  hiddenNodes: new Set<string>(),
  focusedPath: null,
  detailTab: "info",
  showPreview: false,
  previewUrl: "http://localhost:3000",
  inspectorDetected: false,
  devServerStatus: "stopped",
  devServerUrl: null,
  devServerLogs: [],
  showInspectorDiag: false,
  inspectorDiag: null,
  inspectorLastMessage: null,
  _rawNodes: [],
  _rawEdges: [],

  selectProject: async () => {
    try {
      const root = await SelectProject();
      set({ projectRoot: root });
      await get().reindex();
    } catch (err) {
      console.error("SelectProject failed:", err);
    }
  },

  reindex: async () => {
    const root = get().projectRoot;
    if (!root) return;
    try {
      await IndexProject(root);
      await get().loadFileTree();
      await get().checkInspector();
      // Load the default view after indexing
      get().setActiveView(get().activeView);
    } catch (err) {
      console.error("IndexProject failed:", err);
    }
  },

  loadFullGraph: async () => {
    try {
      const sub = await GetFullGraph();
      const rawNodes = (sub.nodes || []) as WailsNode[];
      const rawEdges = (sub.edges || []) as WailsEdge[];
      set({ _rawNodes: rawNodes, _rawEdges: rawEdges });

      const { hiddenNodes, focusedPath, collapsedFolders } = get();
      const result = rebuildFolderLayout({
        _rawNodes: rawNodes,
        _rawEdges: rawEdges,
        hiddenNodes,
        focusedPath,
        collapsedFolders,
      });
      set({ nodes: result.nodes, edges: result.edges });
    } catch (err) {
      console.error("GetFullGraph failed:", err);
    }
  },

  loadArchOverview: async () => {
    try {
      const overview = (await GetArchOverview()) as ArchOverview;
      const result = buildOverviewLayout(overview);
      set({ nodes: result.nodes, edges: result.edges });
    } catch (err) {
      console.error("GetArchOverview failed:", err);
    }
  },

  loadRouteGraph: async () => {
    try {
      const sub = await GetRouteGraph();
      const rawNodes = (sub.nodes || []) as WailsNode[];
      const rawEdges = (sub.edges || []) as WailsEdge[];
      const result = buildCategoryLayout(rawNodes, rawEdges);
      set({ nodes: result.nodes, edges: result.edges });
    } catch (err) {
      console.error("GetRouteGraph failed:", err);
    }
  },

  loadProjectTree: async () => {
    try {
      const tree = await GetProjectTree();
      set({ projectTree: tree, expandedCategories: new Set<string>() });

      // Build tree view: root node + category nodes
      const rootId = "__project__";
      const rfNodes: Node[] = [
        {
          id: rootId,
          type: "project",
          position: { x: 0, y: 0 },
          data: {
            label: tree.projectName,
            totalNodes: tree.totalNodes,
            totalEdges: tree.totalEdges,
          },
        },
      ];

      const rfEdges: Edge[] = [];

      const sortedCats = [...(tree.categories || [])].sort((a, b) => b.count - a.count);
      for (const cat of sortedCats) {
        const catId = `__cat__${cat.name}`;
        rfNodes.push({
          id: catId,
          type: "category",
          position: { x: 0, y: 0 },
          data: {
            label: cat.name,
            count: cat.count,
            expanded: false,
          },
        });
        rfEdges.push({
          id: `${rootId}->${catId}`,
          source: rootId,
          target: catId,
          type: "smoothstep",
          style: { stroke: "#58a6ff", strokeWidth: 1.5 },
        });
      }

      const laid = layoutNodes(rfNodes, rfEdges);
      set({ nodes: laid, edges: rfEdges });
    } catch (err) {
      console.error("GetProjectTree failed:", err);
    }
  },

  loadFileTree: async () => {
    try {
      const tree = await GetFileTree();
      set({ fileTree: (tree || []) as FileTreeEntry[] });
    } catch (err) {
      console.error("GetFileTree failed:", err);
    }
  },

  toggleCategory: async (name: string) => {
    const { expandedCategories, nodes, edges } = get();
    const catId = `__cat__${name}`;
    const isExpanded = expandedCategories.has(name);

    if (isExpanded) {
      const newExpanded = new Set(expandedCategories);
      newExpanded.delete(name);

      const categoryFileIds = new Set(
        nodes
          .filter((n) => n.data._parentCategory === name)
          .map((n) => n.id)
      );
      const newNodes = nodes.map((n) =>
        n.id === catId ? { ...n, data: { ...n.data, expanded: false } } : n
      ).filter((n) => !categoryFileIds.has(n.id));
      const newEdges = edges.filter(
        (e) => !categoryFileIds.has(e.source) && !categoryFileIds.has(e.target)
      );

      const laid = layoutNodes(newNodes, newEdges);
      set({ nodes: laid, edges: newEdges, expandedCategories: newExpanded });
    } else {
      try {
        const sub = await GetCategoryNodes(name);
        const newExpanded = new Set(expandedCategories);
        newExpanded.add(name);

        const existingIds = new Set(nodes.map((n) => n.id));
        const fileNodes: Node[] = (sub.nodes || [])
          .filter((n) => !existingIds.has(n.id))
          .map((n) => ({
            id: n.id,
            type: n.type === "route" ? "route" : "file",
            position: { x: 0, y: 0 },
            data: {
              label: n.label,
              filePath: n.filePath,
              route: n.route,
              nodeType: n.type,
              _parentCategory: name,
            },
          }));

        const catFileEdges: Edge[] = fileNodes.map((n) => ({
          id: `${catId}->${n.id}`,
          source: catId,
          target: n.id,
          type: "smoothstep",
          style: { stroke: "#484f58", strokeWidth: 1 },
        }));

        const interEdges: Edge[] = toReactFlowEdges(
          (sub.edges || []).filter(
            (e) => !edges.some((ex) => ex.id === e.id)
          ) as WailsEdge[]
        );

        const updatedNodes = nodes.map((n) =>
          n.id === catId ? { ...n, data: { ...n.data, expanded: true } } : n
        );
        const allNodes = [...updatedNodes, ...fileNodes];
        const allEdges = [...edges, ...catFileEdges, ...interEdges];
        const laid = layoutNodes(allNodes, allEdges);
        set({ nodes: laid, edges: allEdges, expandedCategories: newExpanded });
      } catch (err) {
        console.error("GetCategoryNodes failed:", err);
      }
    }
  },

  expandNode: async (nodeId, depth = 1) => {
    try {
      const sub = await GetSubgraph(nodeId, depth, []);
      const { nodes: prev, edges: prevEdges } = get();
      const existingIds = new Set(prev.map((n) => n.id));
      const existingEdgeIds = new Set(prevEdges.map((e) => e.id));

      const newRfNodes = toReactFlowNodes(
        (sub.nodes || []).filter((n) => !existingIds.has(n.id)),
        get().showRoutes,
        get().showFiles
      );
      const newRfEdges = toReactFlowEdges(
        (sub.edges || []).filter((e) => !existingEdgeIds.has(e.id))
      );

      const allNodes = [...prev, ...newRfNodes];
      const allEdges = [...prevEdges, ...newRfEdges];
      const laid = layoutNodes(allNodes, allEdges);
      set({ nodes: laid, edges: allEdges });
    } catch (err) {
      console.error("GetSubgraph failed:", err);
    }
  },

  selectNode: async (nodeId) => {
    set({ selectedNodeId: nodeId, nodeDetails: null, detailTab: "info" });
    if (nodeId) {
      try {
        const details = await GetNodeDetails(nodeId);
        set({ nodeDetails: details as GraphNode | null });
      } catch (err) {
        console.error("GetNodeDetails failed:", err);
      }
    }
  },

  search: async (query) => {
    set({ searchQuery: query });
    if (!query.trim()) {
      set({ searchResults: [] });
      return;
    }
    try {
      const results = await SearchNodes(query);
      set({ searchResults: (results || []) as GraphNode[] });
    } catch (err) {
      console.error("SearchNodes failed:", err);
    }
  },

  openInEditor: async (filePath) => {
    try {
      await OpenInEditor(filePath);
    } catch (err) {
      console.error("OpenInEditor failed:", err);
    }
  },

  setActiveView: (view) => {
    set({ activeView: view });
    const { projectRoot, selectedNodeId } = get();
    if (!projectRoot) return;
    switch (view) {
      case "overview":
        get().loadArchOverview();
        break;
      case "dependencies":
        get().loadFullGraph();
        break;
      case "routes":
        get().loadRouteGraph();
        break;
      case "impact":
        if (selectedNodeId) get().loadImpactGraph(selectedNodeId);
        else set({ nodes: [], edges: [] });
        break;
      case "feature":
        if (selectedNodeId) get().loadFeatureSlice(selectedNodeId);
        else set({ nodes: [], edges: [] });
        break;
    }
  },

  loadImpactGraph: async (nodeId, depth = 3) => {
    try {
      const sub = await GetImpactGraph(nodeId, depth);
      const rawNodes = (sub.nodes || []) as WailsNode[];
      const rawEdges = (sub.edges || []) as WailsEdge[];
      const result = buildCategoryLayout(rawNodes, rawEdges);
      set({ nodes: result.nodes, edges: result.edges });
    } catch (err) {
      console.error("GetImpactGraph failed:", err);
    }
  },

  loadFeatureSlice: async (nodeId) => {
    try {
      const sub = await GetFeatureSlice(nodeId);
      const rawNodes = (sub.nodes || []) as WailsNode[];
      const rawEdges = (sub.edges || []) as WailsEdge[];
      const result = buildCategoryLayout(rawNodes, rawEdges);
      set({ nodes: result.nodes, edges: result.edges });
    } catch (err) {
      console.error("GetFeatureSlice failed:", err);
    }
  },

  setShowRoutes: (v) => set({ showRoutes: v }),
  setShowFiles: (v) => set({ showFiles: v }),

  toggleFolderCollapse: (dirPath) => {
    const { collapsedFolders } = get();
    const newCollapsed = new Set(collapsedFolders);
    const expandKey = `__expanded__${dirPath}`;

    if (newCollapsed.has(dirPath)) {
      // Was explicitly collapsed → expand it
      newCollapsed.delete(dirPath);
      newCollapsed.add(expandKey); // mark as user-expanded so auto-collapse skips it
    } else if (newCollapsed.has(expandKey)) {
      // Was user-expanded → re-collapse it
      newCollapsed.delete(expandKey);
      newCollapsed.add(dirPath);
    } else {
      // Was auto-collapsed (not in set) → expand it
      newCollapsed.add(expandKey);
    }
    set({ collapsedFolders: newCollapsed });

    const { _rawNodes, _rawEdges, hiddenNodes, focusedPath } = get();
    const result = rebuildFolderLayout({
      _rawNodes,
      _rawEdges,
      hiddenNodes,
      focusedPath,
      collapsedFolders: newCollapsed,
    });
    set({ nodes: result.nodes, edges: result.edges });
  },

  hideNode: (nodeId) => {
    const { hiddenNodes, _rawNodes, _rawEdges, focusedPath, collapsedFolders } = get();
    const newHidden = new Set(hiddenNodes);
    newHidden.add(nodeId);
    set({ hiddenNodes: newHidden });

    const result = rebuildFolderLayout({
      _rawNodes,
      _rawEdges,
      hiddenNodes: newHidden,
      focusedPath,
      collapsedFolders,
    });
    set({ nodes: result.nodes, edges: result.edges });
  },

  showAllNodes: () => {
    const { _rawNodes, _rawEdges, collapsedFolders } = get();
    set({ hiddenNodes: new Set<string>(), focusedPath: null });

    const result = rebuildFolderLayout({
      _rawNodes,
      _rawEdges,
      hiddenNodes: new Set<string>(),
      focusedPath: null,
      collapsedFolders,
    });
    set({ nodes: result.nodes, edges: result.edges });
  },

  showConnectedOnly: (nodeId) => {
    const { _rawNodes, _rawEdges, collapsedFolders } = get();
    const target = _rawNodes.find((n) => n.id === nodeId);
    if (!target) return;

    const connectedIds = new Set<string>([nodeId]);
    for (const imp of target.imports || []) connectedIds.add(imp);
    for (const dep of target.dependents || []) connectedIds.add(dep);

    const newHidden = new Set<string>();
    for (const n of _rawNodes) {
      if (!connectedIds.has(n.id)) newHidden.add(n.id);
    }
    set({ hiddenNodes: newHidden, focusedPath: null });

    const result = rebuildFolderLayout({
      _rawNodes,
      _rawEdges,
      hiddenNodes: newHidden,
      focusedPath: null,
      collapsedFolders,
    });
    set({ nodes: result.nodes, edges: result.edges });
  },

  hideOthers: (nodeId) => {
    get().showConnectedOnly(nodeId);
  },

  focusFolder: (filePath) => {
    const parts = filePath.split("/");
    const dirPath = parts.slice(0, -1).join("/");
    if (!dirPath) return;

    const { _rawNodes, _rawEdges, hiddenNodes, collapsedFolders } = get();
    set({ focusedPath: dirPath });

    const result = rebuildFolderLayout({
      _rawNodes,
      _rawEdges,
      hiddenNodes,
      focusedPath: dirPath,
      collapsedFolders,
    });
    set({ nodes: result.nodes, edges: result.edges });
  },

  clearFocus: () => {
    const { _rawNodes, _rawEdges, hiddenNodes, collapsedFolders } = get();
    set({ focusedPath: null });

    const result = rebuildFolderLayout({
      _rawNodes,
      _rawEdges,
      hiddenNodes,
      focusedPath: null,
      collapsedFolders,
    });
    set({ nodes: result.nodes, edges: result.edges });
  },

  setDetailTab: (tab) => set({ detailTab: tab }),

  setShowPreview: (v) => set({ showPreview: v }),
  setPreviewUrl: (url) => set({ previewUrl: url }),

  checkInspector: async () => {
    try {
      const detected = await CheckInspectorInstalled();
      set({ inspectorDetected: detected });
    } catch (err) {
      console.error("CheckInspectorInstalled failed:", err);
    }
  },

  startDevServer: async () => {
    try {
      set({ devServerStatus: "starting", devServerLogs: [] });
      await StartDevServer();
    } catch (err) {
      console.error("StartDevServer failed:", err);
      set({ devServerStatus: "error" });
    }
  },

  stopDevServer: async () => {
    try {
      await StopDevServer();
      set({ devServerStatus: "stopped", devServerUrl: null });
    } catch (err) {
      console.error("StopDevServer failed:", err);
    }
  },

  setShowInspectorDiag: (v) => set({ showInspectorDiag: v }),

  runInspectorDiag: async () => {
    try {
      const diag = await DiagnoseInspector();
      set({ inspectorDiag: diag as { scriptInPublic: boolean; scriptTagFound: boolean; scriptTagFile: string } });
    } catch (err) {
      console.error("DiagnoseInspector failed:", err);
    }
  },

  installInspector: async () => {
    try {
      await InstallInspectorScript();
      // Re-run diagnostics and inspector check after install
      await get().runInspectorDiag();
      await get().checkInspector();
    } catch (err) {
      console.error("InstallInspectorScript failed:", err);
    }
  },

  inspectFile: async (filePath) => {
    const { projectRoot, _rawNodes } = get();
    // Normalize: strip absolute project root prefix if present
    let normalized = filePath.replace(/\\/g, "/");
    if (projectRoot) {
      const root = projectRoot.replace(/\\/g, "/").replace(/\/$/, "");
      if (normalized.startsWith(root + "/")) {
        normalized = normalized.slice(root.length + 1);
      }
    }
    // Strip leading ./ if present
    normalized = normalized.replace(/^\.\//, "");

    // Track whether this path matches a known node
    const matched = _rawNodes.some((n) => n.id === normalized || n.filePath === normalized);
    set({ inspectorLastMessage: { filePath: normalized, matched } });

    // Select the node and switch to feature view
    await get().selectNode(normalized);
    get().setActiveView("feature");
    await get().loadFeatureSlice(normalized);
  },

  revealNode: (nodeId) => {
    // Find the file in raw data to get its filePath
    const { _rawNodes, _rawEdges, collapsedFolders, hiddenNodes, focusedPath } = get();
    const target = _rawNodes.find((n) => n.id === nodeId);
    if (!target) return;

    // Build list of ancestor directory paths that need expanding
    const parts = target.filePath.split("/");
    const newCollapsed = new Set(collapsedFolders);
    let pathSoFar = "";
    for (let i = 0; i < parts.length - 1; i++) {
      pathSoFar = i === 0 ? parts[i] : `${pathSoFar}/${parts[i]}`;
      // Remove any explicit collapse and add explicit expand
      newCollapsed.delete(pathSoFar);
      newCollapsed.add(`__expanded__${pathSoFar}`);
    }

    set({ collapsedFolders: newCollapsed });
    const result = rebuildFolderLayout({
      _rawNodes,
      _rawEdges,
      hiddenNodes,
      focusedPath,
      collapsedFolders: newCollapsed,
    });
    set({ nodes: result.nodes, edges: result.edges });
  },

  initEvents: () => {
    EventsOn("index:status", (status: IndexStatus) => {
      set({ indexStatus: status });
    });
    EventsOn("graph:updated", () => {
      get().loadFileTree();
      get().checkInspector();
      const view = get().activeView;
      if (view === "dependencies") {
        get().loadFullGraph();
      } else {
        get().setActiveView(view);
      }
    });
    EventsOn("graph:rebuilt", () => {
      get().loadFileTree();
      get().checkInspector();
      const view = get().activeView;
      if (view === "dependencies") {
        get().loadFullGraph();
      } else {
        get().setActiveView(view);
      }
    });
    EventsOn("devserver:status", (data: { status: string; url?: string }) => {
      const status = data.status as "stopped" | "starting" | "running" | "error";
      set({ devServerStatus: status });
      if (data.url) {
        set({ devServerUrl: data.url });
        // Auto-set preview URL when server becomes ready
        if (status === "running" && get().showPreview) {
          set({ previewUrl: data.url });
        }
      }
    });
    EventsOn("devserver:log", (line: string) => {
      set({ devServerLogs: [...get().devServerLogs, line].slice(-200) });
    });
  },
}));

function toReactFlowNodes(
  graphNodes: WailsNode[],
  showRoutes: boolean,
  showFiles: boolean
): Node[] {
  return graphNodes
    .filter((n) => {
      if (n.type === "route" && !showRoutes) return false;
      if (n.type === "file" && !showFiles) return false;
      return true;
    })
    .map((n) => ({
      id: n.id,
      type: n.type === "route" ? "route" : "file",
      position: { x: 0, y: 0 },
      data: {
        label: n.label,
        filePath: n.filePath,
        route: n.route,
        nodeType: n.type,
      },
    }));
}

function toReactFlowEdges(graphEdges: WailsEdge[]): Edge[] {
  return graphEdges.map((e) => ({
    id: e.id,
    source: e.source,
    target: e.target,
    type: "smoothstep",
    animated: e.type === "route_uses",
    style: {
      stroke: e.type === "route_uses" ? "#3fb950" : "#484f58",
      strokeWidth: e.type === "route_uses" ? 2 : 1,
    },
    label: e.type === "route_uses" ? "uses" : undefined,
    labelStyle: { fill: "#8b949e", fontSize: 10 },
  }));
}
