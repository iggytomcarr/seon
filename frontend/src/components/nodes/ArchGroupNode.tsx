// seon/frontend/src/components/nodes/ArchGroupNode.tsx
import { memo } from "react";
import { NodeProps } from "reactflow";

interface ArchGroupNodeData {
  label: string;
  color: string;
  count: number;
}

export const ArchGroupNode = memo(function ArchGroupNode({
  data,
}: NodeProps<ArchGroupNodeData>) {
  return (
    <div
      className="seon-node--arch-group"
      data-testid="arch-group-node"
      style={{
        background: `${data.color}12`,
        borderColor: `${data.color}40`,
      }}
    >
      <div
        className="seon-node--arch-group__header"
        style={{ background: `${data.color}25` }}
      >
        <span className="seon-node--arch-group__name">{data.label}</span>
        <span className="seon-node--arch-group__count">{data.count}</span>
      </div>
    </div>
  );
});
