// seon/frontend/src/components/nodes/RouteNode.tsx
import { memo } from "react";
import { Handle, Position, NodeProps } from "reactflow";

interface RouteNodeData {
  label: string;
  filePath: string;
  route?: string;
}

export const RouteNode = memo(function RouteNode({ data }: NodeProps<RouteNodeData>) {
  return (
    <div className="seon-node seon-node--route" data-testid="route-node">
      <Handle type="target" position={Position.Top} style={{ background: "#3fb950" }} />
      <div className="seon-node__badge seon-node__badge--route">route</div>
      <div className="seon-node__label" title={data.route || data.label}>
        {data.route || data.label}
      </div>
      <div className="seon-node__path" title={data.filePath}>
        {data.filePath}
      </div>
      <Handle type="source" position={Position.Bottom} style={{ background: "#3fb950" }} />
    </div>
  );
});
