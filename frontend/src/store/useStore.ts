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
} from "../../wailsjs/go/main/App";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import type { GraphNode, GraphEdge, IndexStatus } from "../types";
import { layoutNodes } from "../lib/layout";

// Wails-generated types use `string` where we use narrow unions.
// These loose types accept the Wails output at the boundary.
interface WailsNode {
  id: string;
  type: string;
  filePath: string;
  label: string;
  route?: string;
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

  // Actions
  selectProject: () => Promise<void>;
  reindex: () => Promise<void>;
  loadRouteGraph: () => Promise<void>;
  expandNode: (nodeId: string, depth?: number) => Promise<void>;
  selectNode: (nodeId: string | null) => Promise<void>;
  search: (query: string) => Promise<void>;
  openInEditor: (filePath: string) => Promise<void>;
  setShowRoutes: (v: boolean) => void;
  setShowFiles: (v: boolean) => void;
  initEvents: () => void;
}

const defaultStatus: IndexStatus = {
  state: "idle",
  progress: 0,
  message: "No project open",
  total: 0,
  current: 0,
};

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
      await get().loadRouteGraph();
    } catch (err) {
      console.error("IndexProject failed:", err);
    }
  },

  loadRouteGraph: async () => {
    try {
      const sub = await GetRouteGraph();
      const rfNodes = toReactFlowNodes(sub.nodes || [], get().showRoutes, get().showFiles);
      const rfEdges = toReactFlowEdges(sub.edges || []);
      const laid = layoutNodes(rfNodes, rfEdges);
      set({ nodes: laid, edges: rfEdges });
    } catch (err) {
      console.error("GetRouteGraph failed:", err);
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
    set({ selectedNodeId: nodeId, nodeDetails: null });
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

  setShowRoutes: (v) => set({ showRoutes: v }),
  setShowFiles: (v) => set({ showFiles: v }),

  initEvents: () => {
    EventsOn("index:status", (status: IndexStatus) => {
      set({ indexStatus: status });
    });
    EventsOn("graph:updated", () => {
      get().loadRouteGraph();
    });
    EventsOn("graph:rebuilt", () => {
      get().loadRouteGraph();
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
