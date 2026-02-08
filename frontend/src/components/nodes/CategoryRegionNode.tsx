// seon/frontend/src/components/nodes/CategoryRegionNode.tsx
import { memo } from "react";
import { NodeProps } from "reactflow";

interface CategoryRegionNodeData {
  label: string;
  color: string;
  icon: string;
  count: number;
}

export const CategoryRegionNode = memo(function CategoryRegionNode({
  data,
}: NodeProps<CategoryRegionNodeData>) {
  return (
    <div
      className="seon-node--region"
      data-testid="category-region-node"
      style={{
        background: `${data.color}15`,
        borderColor: `${data.color}40`,
      }}
    >
      <div className="seon-node--region__header">
        <span className="seon-node--region__icon">{data.icon}</span>
        <span className="seon-node--region__name">{data.label}</span>
        <span className="seon-node--region__count">{data.count}</span>
      </div>
    </div>
  );
});
