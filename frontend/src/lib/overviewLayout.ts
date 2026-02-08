// seon/frontend/src/lib/overviewLayout.ts
import dagre from "dagre";
import type { Node, Edge } from "reactflow";
import type { ArchOverview } from "../types";

const SERVICE_W = 180;
const SERVICE_H = 60;
const GROUP_PAD = 20;
const HEADER_H = 36;
const GAP = 14;
const MAX_COLS = 3;

export function buildOverviewLayout(overview: ArchOverview): {
  nodes: Node[];
  edges: Edge[];
} {
  if (overview.nodes.length === 0) {
    return { nodes: [], edges: [] };
  }

  // Build group color map
  const groupColorMap = new Map<string, string>();
  for (const g of overview.groups) {
    groupColorMap.set(g.id, g.color);
  }

  // Group arch nodes by their group ID
  const groupedNodes = new Map<string, typeof overview.nodes>();
  for (const node of overview.nodes) {
    if (!groupedNodes.has(node.group)) groupedNodes.set(node.group, []);
    groupedNodes.get(node.group)!.push(node);
  }

  const outNodes: Node[] = [];
  const groupSizes = new Map<string, { width: number; height: number }>();

  // For each group, create a container + service nodes inside
  for (const group of overview.groups) {
    const members = groupedNodes.get(group.id) || [];
    if (members.length === 0) continue;

    const regionId = `__arch-group__${group.id}`;
    const cols = Math.min(members.length, MAX_COLS);
    const rows = Math.ceil(members.length / Math.max(cols, 1));
    const gridW = cols * (SERVICE_W + GAP) - GAP;
    const gridH = rows * (SERVICE_H + GAP) - GAP;
    const width = Math.max(gridW + GROUP_PAD * 2, 220);
    const height = HEADER_H + gridH + GROUP_PAD;

    groupSizes.set(regionId, { width, height });

    outNodes.push({
      id: regionId,
      type: "archGroup",
      position: { x: 0, y: 0 },
      data: {
        label: group.label,
        color: group.color,
        count: members.length,
      },
      style: { width, height },
    });

    members.forEach((member, i) => {
      const col = i % Math.max(cols, 1);
      const row = Math.floor(i / Math.max(cols, 1));
      outNodes.push({
        id: member.id,
        type: "archService",
        position: {
          x: GROUP_PAD + col * (SERVICE_W + GAP),
          y: HEADER_H + row * (SERVICE_H + GAP),
        },
        parentNode: regionId,
        extent: "parent" as const,
        data: {
          label: member.label,
          icon: member.icon,
          detail: member.detail,
          kind: member.kind,
          groupColor: group.color,
        },
      });
    });
  }

  // Position groups using dagre (left-to-right flow)
  const g = new dagre.graphlib.Graph();
  g.setDefaultEdgeLabel(() => ({}));
  g.setGraph({
    rankdir: "LR",
    nodesep: 60,
    ranksep: 100,
    marginx: 40,
    marginy: 40,
  });

  for (const [regionId, size] of groupSizes) {
    g.setNode(regionId, { width: size.width, height: size.height });
  }

  // Map node ID → group region ID for edge routing
  const nodeToGroup = new Map<string, string>();
  for (const group of overview.groups) {
    const regionId = `__arch-group__${group.id}`;
    const members = groupedNodes.get(group.id) || [];
    for (const m of members) {
      nodeToGroup.set(m.id, regionId);
    }
  }

  // Add cross-group edges to dagre for layout
  const regionEdges = new Set<string>();
  for (const edge of overview.edges) {
    const srcGroup = nodeToGroup.get(edge.source);
    const tgtGroup = nodeToGroup.get(edge.target);
    if (srcGroup && tgtGroup && srcGroup !== tgtGroup) {
      const key = `${srcGroup}->${tgtGroup}`;
      if (!regionEdges.has(key)) {
        regionEdges.add(key);
        g.setEdge(srcGroup, tgtGroup);
      }
    }
  }

  dagre.layout(g);

  // Apply dagre positions to group containers
  for (const [regionId, size] of groupSizes) {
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

  // Build edges between service nodes
  const visibleIds = new Set(outNodes.map((n) => n.id));
  const edges: Edge[] = overview.edges
    .filter((e) => visibleIds.has(e.source) && visibleIds.has(e.target))
    .map((e) => ({
      id: e.id,
      source: e.source,
      target: e.target,
      type: "smoothstep",
      animated: true,
      style: { stroke: "#58a6ff", strokeWidth: 1.5 },
      label: e.label,
      labelStyle: { fill: "#8b949e", fontSize: 10 },
    }));

  return { nodes: outNodes, edges };
}
