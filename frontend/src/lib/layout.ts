// seon/frontend/src/lib/layout.ts
import dagre from "dagre";
import { Node, Edge } from "reactflow";

const NODE_WIDTH = 220;
const NODE_HEIGHT = 60;
const PROJECT_NODE_WIDTH = 280;
const PROJECT_NODE_HEIGHT = 80;
const CATEGORY_NODE_WIDTH = 240;
const CATEGORY_NODE_HEIGHT = 70;

function getNodeDimensions(node: Node): { width: number; height: number } {
  switch (node.type) {
    case "project":
      return { width: PROJECT_NODE_WIDTH, height: PROJECT_NODE_HEIGHT };
    case "category":
      return { width: CATEGORY_NODE_WIDTH, height: CATEGORY_NODE_HEIGHT };
    default:
      return { width: NODE_WIDTH, height: NODE_HEIGHT };
  }
}

/**
 * Runs a dagre layout over the given React Flow nodes and edges.
 * Returns a new array of nodes with computed positions.
 */
export function layoutNodes(nodes: Node[], edges: Edge[]): Node[] {
  if (nodes.length === 0) return nodes;

  const hasTreeNodes = nodes.some((n) => n.type === "project" || n.type === "category");

  const g = new dagre.graphlib.Graph();
  g.setDefaultEdgeLabel(() => ({}));
  g.setGraph({
    rankdir: "TB",
    nodesep: hasTreeNodes ? 60 : 80,
    ranksep: hasTreeNodes ? 120 : 100,
    marginx: 40,
    marginy: 40,
  });

  nodes.forEach((node) => {
    const dims = getNodeDimensions(node);
    g.setNode(node.id, { width: dims.width, height: dims.height });
  });

  edges.forEach((edge) => {
    if (g.hasNode(edge.source) && g.hasNode(edge.target)) {
      g.setEdge(edge.source, edge.target);
    }
  });

  dagre.layout(g);

  return nodes.map((node) => {
    const pos = g.node(node.id);
    if (!pos) return node;
    const dims = getNodeDimensions(node);
    return {
      ...node,
      position: {
        x: pos.x - dims.width / 2,
        y: pos.y - dims.height / 2,
      },
      style: {
        ...node.style,
        transition: "all 0.3s ease",
      },
    };
  });
}
