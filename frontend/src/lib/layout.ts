// seon/frontend/src/lib/layout.ts
import dagre from "dagre";
import { Node, Edge } from "reactflow";

const NODE_WIDTH = 220;
const NODE_HEIGHT = 60;

/**
 * Runs a dagre layout over the given React Flow nodes and edges.
 * Returns a new array of nodes with computed positions.
 */
export function layoutNodes(nodes: Node[], edges: Edge[]): Node[] {
  if (nodes.length === 0) return nodes;

  const g = new dagre.graphlib.Graph();
  g.setDefaultEdgeLabel(() => ({}));
  g.setGraph({ rankdir: "TB", nodesep: 80, ranksep: 100, marginx: 40, marginy: 40 });

  nodes.forEach((node) => {
    g.setNode(node.id, { width: NODE_WIDTH, height: NODE_HEIGHT });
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
    return {
      ...node,
      position: {
        x: pos.x - NODE_WIDTH / 2,
        y: pos.y - NODE_HEIGHT / 2,
      },
      style: {
        ...node.style,
        transition: "all 0.3s ease",
      },
    };
  });
}
