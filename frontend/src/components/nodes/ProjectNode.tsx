// seon/frontend/src/components/nodes/ProjectNode.tsx
import { memo } from "react";
import { Handle, Position, NodeProps } from "reactflow";

interface ProjectNodeData {
  label: string;
  totalNodes: number;
  totalEdges: number;
}

export const ProjectNode = memo(function ProjectNode({ data }: NodeProps<ProjectNodeData>) {
  return (
    <div className="seon-node seon-node--project" data-testid="project-node">
      <div className="seon-node__label" title={data.label}>
        {data.label}
      </div>
      <div className="seon-node__stats">
        {data.totalNodes} files &middot; {data.totalEdges} edges
      </div>
      <Handle type="source" position={Position.Bottom} style={{ background: "#58a6ff" }} />
    </div>
  );
});
