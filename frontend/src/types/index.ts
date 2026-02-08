// seon/frontend/src/types/index.ts

export type ViewType = "overview" | "dependencies" | "routes" | "impact" | "feature";

export type DetailTab = "info" | "imports" | "dependents";

export interface GraphNode {
  id: string;
  type: "file" | "route";
  filePath: string;
  label: string;
  route?: string;
  category: string;
  imports: string[];
  dependents: string[];
}

export interface GraphEdge {
  id: string;
  source: string;
  target: string;
  type: "imports" | "route_uses";
}

export interface Subgraph {
  nodes: GraphNode[];
  edges: GraphEdge[];
}

export interface IndexStatus {
  state: "idle" | "indexing" | "watching" | "error";
  progress: number;
  message: string;
  total: number;
  current: number;
}

export interface CategoryInfo {
  name: string;
  count: number;
  nodeIDs: string[];
}

export interface ProjectTree {
  projectName: string;
  categories: CategoryInfo[];
  totalNodes: number;
  totalEdges: number;
}

export interface FileTreeEntry {
  name: string;
  path: string;
  isDir: boolean;
  children: FileTreeEntry[] | null;
  nodeType?: string;
  category?: string;
}

export interface ArchNode {
  id: string;
  label: string;
  kind: string;
  group: string;
  icon: string;
  detail: string;
}

export interface ArchEdge {
  id: string;
  source: string;
  target: string;
  label: string;
}

export interface ArchGroup {
  id: string;
  label: string;
  color: string;
}

export interface ArchOverview {
  groups: ArchGroup[];
  nodes: ArchNode[];
  edges: ArchEdge[];
}
