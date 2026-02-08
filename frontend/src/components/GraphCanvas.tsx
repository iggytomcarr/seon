// seon/frontend/src/components/GraphCanvas.tsx
import { useCallback, useMemo, useEffect } from "react";
import ReactFlow, {
  Controls,
  Background,
  MiniMap,
  BackgroundVariant,
  useNodesState,
  useEdgesState,
  NodeChange,
  EdgeChange,
  Node,
  ReactFlowProvider,
  useReactFlow,
} from "reactflow";
import "reactflow/dist/style.css";
import { useStore } from "../store/useStore";
import { useGraph } from "../hooks/useGraph";
import { FileNode } from "./nodes/FileNode";
import { RouteNode } from "./nodes/RouteNode";
import { ProjectNode } from "./nodes/ProjectNode";
import { CategoryNode } from "./nodes/CategoryNode";
import { FolderNode } from "./nodes/FolderNode";
import { CategoryRegionNode } from "./nodes/CategoryRegionNode";
import { ArchGroupNode } from "./nodes/ArchGroupNode";
import { ArchServiceNode } from "./nodes/ArchServiceNode";

const nodeTypes = {
  file: FileNode,
  route: RouteNode,
  project: ProjectNode,
  category: CategoryNode,
  folder: FolderNode,
  categoryRegion: CategoryRegionNode,
  archGroup: ArchGroupNode,
  archService: ArchServiceNode,
};

function minimapNodeColor(node: Node): string {
  switch (node.type) {
    case "project":
      return "#58a6ff";
    case "category":
      return "#8b949e";
    case "route":
      return "#3fb950";
    case "folder":
      return "#21262d";
    case "archGroup":
      return "#30363d";
    case "archService":
      return "#58a6ff";
    default:
      return "#484f58";
  }
}

function GraphCanvasInner() {
  const { nodes, edges, onNodeClick } = useGraph();
  const projectRoot = useStore((s) => s.projectRoot);
  const toggleCategory = useStore((s) => s.toggleCategory);
  const toggleFolderCollapse = useStore((s) => s.toggleFolderCollapse);
  const hiddenNodes = useStore((s) => s.hiddenNodes);
  const focusedPath = useStore((s) => s.focusedPath);
  const showAllNodes = useStore((s) => s.showAllNodes);
  const activeView = useStore((s) => s.activeView);
  const reactFlow = useReactFlow();

  const [rfNodes, setNodes, onNodesChange] = useNodesState(nodes);
  const [rfEdges, , onEdgesChange] = useEdgesState(edges);

  // Sync store changes into local state
  useMemo(() => {
    setNodes(nodes);
  }, [nodes, setNodes]);

  useMemo(() => {
    // Edge state updates via store
  }, [edges]);

  // Listen for seon:focus-node events from sidebar
  useEffect(() => {
    const handler = (e: Event) => {
      const custom = e as CustomEvent<{ nodeId: string }>;
      const nodeId = custom.detail?.nodeId;
      if (!nodeId || !reactFlow) return;

      // Small delay to let React Flow finish layout updates
      setTimeout(() => {
        const node = reactFlow.getNode(nodeId);
        if (node) {
          // Use positionAbsolute for nodes nested inside folder containers
          const absPos = node.positionAbsolute || node.position;
          reactFlow.setCenter(
            absPos.x + (node.width || 160) / 2,
            absPos.y + (node.height || 44) / 2,
            { duration: 400, zoom: 1.5 }
          );
        }
      }, 50);
    };
    window.addEventListener("seon:focus-node", handler);
    return () => window.removeEventListener("seon:focus-node", handler);
  }, [reactFlow]);

  const handleNodesChange = useCallback(
    (changes: NodeChange[]) => {
      onNodesChange(changes);
    },
    [onNodesChange]
  );

  const handleEdgesChange = useCallback(
    (changes: EdgeChange[]) => {
      onEdgesChange(changes);
    },
    [onEdgesChange]
  );

  const handleNodeClick = useCallback(
    (_event: React.MouseEvent, node: Node) => {
      if (node.type === "category") {
        toggleCategory(node.data.label);
        return;
      }
      if (node.type === "folder") {
        toggleFolderCollapse(node.data.dirPath);
        return;
      }
      if (node.type === "project" || node.type === "archGroup" || node.type === "archService") {
        return;
      }
      onNodeClick(_event, node);
    },
    [onNodeClick, toggleCategory, toggleFolderCollapse]
  );

  const hasFilters = hiddenNodes.size > 0 || focusedPath !== null;

  const viewEmptyMessage: Record<string, string> = {
    impact: "Select a file to see its change impact",
    feature: "Select a file to see its feature slice",
  };

  if (!projectRoot) {
    return (
      <div className="graph-canvas" data-testid="graph-canvas">
        <div className="empty-state">
          <div className="empty-state__icon">&#x25C9;</div>
          <div className="empty-state__text">
            Open a Next.js project to begin
          </div>
        </div>
      </div>
    );
  }

  if (rfNodes.length === 0 && viewEmptyMessage[activeView]) {
    return (
      <div className="graph-canvas" data-testid="graph-canvas">
        <div className="empty-state">
          <div className="empty-state__icon">&#x25C9;</div>
          <div className="empty-state__text">
            {viewEmptyMessage[activeView]}
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="graph-canvas" data-testid="graph-canvas">
      {hasFilters && activeView === "dependencies" && (
        <div className="canvas-reset-bar" data-testid="canvas-reset-bar">
          <span>{hiddenNodes.size} hidden</span>
          {focusedPath && <span> | Focused: {focusedPath}</span>}
          <button onClick={showAllNodes} data-testid="show-all-btn">
            Show All
          </button>
        </div>
      )}
      <ReactFlow
        nodes={rfNodes}
        edges={edges}
        nodeTypes={nodeTypes}
        onNodesChange={handleNodesChange}
        onEdgesChange={handleEdgesChange}
        onNodeClick={handleNodeClick}
        fitView
        fitViewOptions={{ padding: 0.2 }}
        minZoom={0.1}
        maxZoom={2}
        proOptions={{ hideAttribution: true }}
      >
        <Controls />
        <Background variant={BackgroundVariant.Dots} gap={20} size={1} color="#21262d" />
        <MiniMap
          nodeColor={minimapNodeColor}
          maskColor="rgba(13, 17, 23, 0.7)"
          style={{ background: "#161b22" }}
          zoomable
          pannable
        />
      </ReactFlow>
    </div>
  );
}

export function GraphCanvas() {
  return (
    <ReactFlowProvider>
      <GraphCanvasInner />
    </ReactFlowProvider>
  );
}
