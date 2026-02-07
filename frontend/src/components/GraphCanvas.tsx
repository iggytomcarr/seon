// seon/frontend/src/components/GraphCanvas.tsx
import { useCallback, useMemo } from "react";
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
} from "reactflow";
import "reactflow/dist/style.css";
import { useStore } from "../store/useStore";
import { useGraph } from "../hooks/useGraph";
import { FileNode } from "./nodes/FileNode";
import { RouteNode } from "./nodes/RouteNode";

const nodeTypes = {
  file: FileNode,
  route: RouteNode,
};

export function GraphCanvas() {
  const { nodes, edges, onNodeClick } = useGraph();
  const projectRoot = useStore((s) => s.projectRoot);

  const [rfNodes, setNodes, onNodesChange] = useNodesState(nodes);
  const [rfEdges, , onEdgesChange] = useEdgesState(edges);

  // Sync store changes into local state
  useMemo(() => {
    setNodes(nodes);
  }, [nodes, setNodes]);

  useMemo(() => {
    // Edge state updates via store
  }, [edges]);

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
      onNodeClick(_event, node);
    },
    [onNodeClick]
  );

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

  return (
    <div className="graph-canvas" data-testid="graph-canvas">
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
          nodeColor={(node) =>
            node.type === "route" ? "#3fb950" : "#484f58"
          }
          maskColor="rgba(13, 17, 23, 0.7)"
          style={{ background: "#161b22" }}
        />
      </ReactFlow>
    </div>
  );
}
