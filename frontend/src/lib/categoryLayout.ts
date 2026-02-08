// seon/frontend/src/lib/categoryLayout.ts
import dagre from "dagre";
import type { Node, Edge } from "reactflow";
import { CATEGORY_COLORS, CATEGORY_ICONS } from "./categoryMeta";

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

const FILE_W = 180;
const FILE_H = 50;
const REGION_PAD = 20;
const HEADER_H = 36;
const GAP = 12;
const MAX_COLS = 4;

export function buildCategoryLayout(
  graphNodes: WailsNode[],
  graphEdges: WailsEdge[]
): { nodes: Node[]; edges: Edge[] } {
  if (graphNodes.length === 0) {
    return { nodes: [], edges: [] };
  }

  // Group nodes by category
  const groups = new Map<string, WailsNode[]>();
  for (const node of graphNodes) {
    const cat = node.category || "other";
    if (!groups.has(cat)) groups.set(cat, []);
    groups.get(cat)!.push(node);
  }

  const outNodes: Node[] = [];

  // Size and emit each region
  const regionSizes = new Map<string, { width: number; height: number }>();

  for (const [cat, files] of groups) {
    const regionId = `__region__${cat}`;
    const color = CATEGORY_COLORS[cat] || "#484f58";
    const icon = CATEGORY_ICONS[cat] || "\u2026";

    const cols = Math.min(files.length, MAX_COLS);
    const rows = Math.ceil(files.length / Math.max(cols, 1));
    const gridW = cols * (FILE_W + GAP) - GAP;
    const gridH = rows * (FILE_H + GAP) - GAP;
    const width = Math.max(gridW + REGION_PAD * 2, 200);
    const height = HEADER_H + gridH + REGION_PAD;

    regionSizes.set(regionId, { width, height });

    // Emit region container
    outNodes.push({
      id: regionId,
      type: "categoryRegion",
      position: { x: 0, y: 0 },
      data: {
        label: cat,
        color,
        icon,
        count: files.length,
      },
      style: { width, height },
    });

    // Emit file nodes inside region
    files.forEach((file, i) => {
      const col = i % Math.max(cols, 1);
      const row = Math.floor(i / Math.max(cols, 1));
      outNodes.push({
        id: file.id,
        type: file.type === "route" ? "route" : "file",
        position: {
          x: REGION_PAD + col * (FILE_W + GAP),
          y: HEADER_H + row * (FILE_H + GAP),
        },
        parentNode: regionId,
        extent: "parent" as const,
        data: {
          label: file.label,
          filePath: file.filePath,
          route: file.route,
          nodeType: file.type,
          category: file.category,
        },
      });
    });
  }

  // Position regions using dagre
  const g = new dagre.graphlib.Graph();
  g.setDefaultEdgeLabel(() => ({}));
  g.setGraph({ rankdir: "TB", nodesep: 50, ranksep: 80, marginx: 40, marginy: 40 });

  for (const [regionId, size] of regionSizes) {
    g.setNode(regionId, { width: size.width, height: size.height });
  }

  // Cross-region edges for layout
  const nodeToCat = new Map<string, string>();
  for (const [cat, files] of groups) {
    const regionId = `__region__${cat}`;
    for (const file of files) {
      nodeToCat.set(file.id, regionId);
    }
  }

  const regionEdges = new Set<string>();
  for (const edge of graphEdges) {
    const srcRegion = nodeToCat.get(edge.source);
    const tgtRegion = nodeToCat.get(edge.target);
    if (srcRegion && tgtRegion && srcRegion !== tgtRegion) {
      const key = `${srcRegion}->${tgtRegion}`;
      if (!regionEdges.has(key)) {
        regionEdges.add(key);
        g.setEdge(srcRegion, tgtRegion);
      }
    }
  }

  dagre.layout(g);

  for (const [regionId, size] of regionSizes) {
    const pos = g.node(regionId);
    if (!pos) continue;
    const regionNode = outNodes.find((n) => n.id === regionId);
    if (regionNode) {
      regionNode.position = {
        x: pos.x - size.width / 2,
        y: pos.y - size.height / 2,
      };
    }
  }

  // Build edges
  const visibleIds = new Set(outNodes.map((n) => n.id));
  const edges: Edge[] = graphEdges
    .filter((e) => visibleIds.has(e.source) && visibleIds.has(e.target))
    .map((e) => ({
      id: e.id,
      source: e.source,
      target: e.target,
      type: "smoothstep",
      animated: e.type === "route_uses",
      style: {
        stroke: e.type === "route_uses" ? "#3fb950" : "#484f58",
        strokeWidth: e.type === "route_uses" ? 2 : 1,
      },
    }));

  return { nodes: outNodes, edges };
}
