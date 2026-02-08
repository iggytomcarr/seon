// seon/frontend/src/lib/folderLayout.ts
import dagre from "dagre";
import type { Node, Edge } from "reactflow";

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

// Layout constants
const FILE_W = 160;
const FILE_H = 44;
const FOLDER_PAD = 16;
const HEADER_H = 34;
const GAP = 10;
const MAX_COLS = 5;
// Auto-collapse folders deeper than this on initial load
const AUTO_COLLAPSE_DEPTH = 2;

interface DirTree {
  files: WailsNode[];
  subdirs: Map<string, DirTree>;
}

function buildDirTree(nodes: WailsNode[]): Map<string, DirTree> {
  const root = new Map<string, DirTree>();

  for (const node of nodes) {
    const parts = node.filePath.split("/");
    if (parts.length === 1) {
      if (!root.has("__root__")) {
        root.set("__root__", { files: [], subdirs: new Map() });
      }
      root.get("__root__")!.files.push(node);
      continue;
    }

    const topDir = parts[0];
    if (!root.has(topDir)) {
      root.set(topDir, { files: [], subdirs: new Map() });
    }

    let cur = root.get(topDir)!;
    for (let i = 1; i < parts.length - 1; i++) {
      const seg = parts[i];
      if (!cur.subdirs.has(seg)) {
        cur.subdirs.set(seg, { files: [], subdirs: new Map() });
      }
      cur = cur.subdirs.get(seg)!;
    }
    cur.files.push(node);
  }

  return root;
}

interface SizedFolder {
  id: string;
  path: string;
  name: string;
  width: number;
  height: number;
  fileCount: number;
  children: SizedFolder[];
  fileNodes: WailsNode[];
}

function sizeFolder(
  name: string,
  path: string,
  tree: DirTree,
  collapsedFolders: Set<string>,
  depth: number
): SizedFolder {
  const id = `__dir__${path}`;
  const totalFiles = countFiles(tree);

  // Auto-collapse deep folders or explicitly collapsed ones
  const isCollapsed =
    collapsedFolders.has(path) ||
    (!collapsedFolders.has(`__expanded__${path}`) && depth >= AUTO_COLLAPSE_DEPTH && totalFiles > 4);

  // Recursively size subdirs
  const children: SizedFolder[] = [];
  if (!isCollapsed) {
    for (const [subName, subTree] of tree.subdirs) {
      const subPath = path ? `${path}/${subName}` : subName;
      children.push(sizeFolder(subName, subPath, subTree, collapsedFolders, depth + 1));
    }
  }

  if (isCollapsed) {
    return {
      id,
      path,
      name,
      width: Math.max(180, name.length * 8 + 100),
      height: HEADER_H,
      fileCount: totalFiles,
      children: [],
      fileNodes: [],
    };
  }

  // Size file grid
  const fileCount = tree.files.length;
  const cols = Math.min(fileCount, MAX_COLS);
  const rows = Math.ceil(fileCount / Math.max(cols, 1));
  const fileGridW = cols > 0 ? cols * (FILE_W + GAP) - GAP : 0;
  const fileGridH = rows > 0 ? rows * (FILE_H + GAP) - GAP : 0;

  // Arrange subdirs in a wrapping grid (max 3 per row) instead of one long row
  const maxSubCols = 3;
  const subRows: SizedFolder[][] = [];
  for (let i = 0; i < children.length; i += maxSubCols) {
    subRows.push(children.slice(i, i + maxSubCols));
  }

  let subdirTotalW = 0;
  let subdirTotalH = 0;
  for (const row of subRows) {
    let rowW = 0;
    let rowH = 0;
    for (const child of row) {
      rowW += child.width + GAP;
      rowH = Math.max(rowH, child.height);
    }
    if (row.length > 0) rowW -= GAP;
    subdirTotalW = Math.max(subdirTotalW, rowW);
    subdirTotalH += rowH + GAP;
  }
  if (subRows.length > 0) subdirTotalH -= GAP;

  const contentW = Math.max(fileGridW, subdirTotalW);
  const contentH =
    fileGridH + (fileGridH > 0 && subdirTotalH > 0 ? GAP : 0) + subdirTotalH;

  const width = Math.max(contentW + FOLDER_PAD * 2, 180);
  const height = HEADER_H + contentH + FOLDER_PAD;

  return {
    id,
    path,
    name,
    width,
    height,
    fileCount: totalFiles,
    children,
    fileNodes: tree.files,
  };
}

function countFiles(tree: DirTree): number {
  let count = tree.files.length;
  for (const sub of tree.subdirs.values()) {
    count += countFiles(sub);
  }
  return count;
}

function emitFolderNodes(
  folder: SizedFolder,
  parentId: string | undefined,
  collapsedFolders: Set<string>,
  outNodes: Node[],
  depth: number
): void {
  const totalFiles = folder.fileCount;
  const isCollapsed = folder.fileNodes.length === 0 && folder.children.length === 0 && totalFiles > 0;

  const folderNode: Node = {
    id: folder.id,
    type: "folder",
    position: { x: 0, y: 0 },
    data: {
      label: folder.name,
      fileCount: folder.fileCount,
      collapsed: isCollapsed,
      dirPath: folder.path,
    },
    style: {
      width: folder.width,
      height: folder.height,
    },
    ...(parentId ? { parentNode: parentId, extent: "parent" as const } : {}),
  };
  outNodes.push(folderNode);

  if (isCollapsed) return;

  // Emit file nodes inside this folder
  const cols = Math.min(folder.fileNodes.length, MAX_COLS);
  folder.fileNodes.forEach((file, i) => {
    const col = i % Math.max(cols, 1);
    const row = Math.floor(i / Math.max(cols, 1));
    outNodes.push({
      id: file.id,
      type: file.type === "route" ? "route" : "file",
      position: {
        x: FOLDER_PAD + col * (FILE_W + GAP),
        y: HEADER_H + row * (FILE_H + GAP),
      },
      parentNode: folder.id,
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

  // Emit child folders in a wrapping grid
  const fileRows = Math.ceil(
    folder.fileNodes.length / Math.max(Math.min(folder.fileNodes.length, MAX_COLS), 1)
  );
  const fileGridH =
    folder.fileNodes.length > 0 ? fileRows * (FILE_H + GAP) - GAP : 0;
  let yStart = HEADER_H + fileGridH + (fileGridH > 0 ? GAP : 0);

  const maxSubCols = 3;
  for (let i = 0; i < folder.children.length; i += maxSubCols) {
    const rowChildren = folder.children.slice(i, i + maxSubCols);
    let xCursor = FOLDER_PAD;
    let rowHeight = 0;

    for (const child of rowChildren) {
      emitFolderNodes(child, folder.id, collapsedFolders, outNodes, depth + 1);
      const childFolderNode = outNodes.find((n) => n.id === child.id);
      if (childFolderNode) {
        childFolderNode.position = { x: xCursor, y: yStart };
      }
      xCursor += child.width + GAP;
      rowHeight = Math.max(rowHeight, child.height);
    }
    yStart += rowHeight + GAP;
  }
}

export function buildFolderLayout(
  graphNodes: WailsNode[],
  graphEdges: WailsEdge[],
  options: { collapsedFolders: Set<string> }
): { nodes: Node[]; edges: Edge[] } {
  if (graphNodes.length === 0) {
    return { nodes: [], edges: [] };
  }

  const dirTree = buildDirTree(graphNodes);

  // Size all top-level folders
  const topFolders: SizedFolder[] = [];
  for (const [name, tree] of dirTree) {
    topFolders.push(sizeFolder(name, name, tree, options.collapsedFolders, 0));
  }

  // Emit all folder + file nodes
  const outNodes: Node[] = [];
  for (const folder of topFolders) {
    emitFolderNodes(folder, undefined, options.collapsedFolders, outNodes, 0);
  }

  // Use dagre to position top-level folders
  const g = new dagre.graphlib.Graph();
  g.setDefaultEdgeLabel(() => ({}));
  g.setGraph({ rankdir: "TB", nodesep: 60, ranksep: 80, marginx: 40, marginy: 40 });

  for (const folder of topFolders) {
    g.setNode(folder.id, { width: folder.width, height: folder.height });
  }

  // Add edges between top-level folders based on cross-folder dependencies
  const fileToTopFolder = new Map<string, string>();
  for (const folder of topFolders) {
    collectFileIds(folder, folder.id, fileToTopFolder);
  }

  const folderEdges = new Set<string>();
  for (const edge of graphEdges) {
    const srcFolder = fileToTopFolder.get(edge.source);
    const tgtFolder = fileToTopFolder.get(edge.target);
    if (srcFolder && tgtFolder && srcFolder !== tgtFolder) {
      const key = `${srcFolder}->${tgtFolder}`;
      if (!folderEdges.has(key)) {
        folderEdges.add(key);
        g.setEdge(srcFolder, tgtFolder);
      }
    }
  }

  dagre.layout(g);

  // Apply dagre positions to top-level folder nodes
  for (const folder of topFolders) {
    const pos = g.node(folder.id);
    if (!pos) continue;
    const folderNode = outNodes.find((n) => n.id === folder.id);
    if (folderNode) {
      folderNode.position = {
        x: pos.x - folder.width / 2,
        y: pos.y - folder.height / 2,
      };
    }
  }

  // Build edges — only between nodes that exist and are visible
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

function collectFileIds(
  folder: SizedFolder,
  topFolderId: string,
  map: Map<string, string>
): void {
  for (const file of folder.fileNodes) {
    map.set(file.id, topFolderId);
  }
  for (const child of folder.children) {
    collectFileIds(child, topFolderId, map);
  }
}
