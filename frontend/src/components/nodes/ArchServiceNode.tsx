// seon/frontend/src/components/nodes/ArchServiceNode.tsx
import { memo } from "react";
import { Handle, Position, NodeProps } from "reactflow";

interface ArchServiceNodeData {
  label: string;
  icon: string;
  detail: string;
  kind: string;
  groupColor: string;
}

export const ArchServiceNode = memo(function ArchServiceNode({
  data,
}: NodeProps<ArchServiceNodeData>) {
  return (
    <div
      className="seon-node--arch-service"
      data-testid="arch-service-node"
      style={{ borderLeftColor: data.groupColor }}
    >
      <Handle type="target" position={Position.Left} style={{ opacity: 0 }} />
      <div className="seon-node--arch-service__row">
        <span className="seon-node--arch-service__icon">{data.icon}</span>
        <div className="seon-node--arch-service__text">
          <span className="seon-node--arch-service__label">{data.label}</span>
          <span className="seon-node--arch-service__detail">{data.detail}</span>
        </div>
      </div>
      <Handle type="source" position={Position.Right} style={{ opacity: 0 }} />
    </div>
  );
});
