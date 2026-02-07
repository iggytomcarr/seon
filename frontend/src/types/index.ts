// seon/frontend/src/types/index.ts

export interface GraphNode {
  id: string;
  type: "file" | "route";
  filePath: string;
  label: string;
  route?: string;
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
