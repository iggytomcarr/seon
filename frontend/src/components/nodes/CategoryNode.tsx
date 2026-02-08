// seon/frontend/src/components/nodes/CategoryNode.tsx
import { memo } from "react";
import { Handle, Position, NodeProps } from "reactflow";
import { CATEGORY_ICONS } from "../../lib/categoryMeta";

interface CategoryNodeData {
  label: string;
  count: number;
  expanded: boolean;
}

export const CategoryNode = memo(function CategoryNode({ data }: NodeProps<CategoryNodeData>) {
  const icon = CATEGORY_ICONS[data.label] || "\u2026";

  return (
    <div className="seon-node seon-node--category" data-testid="category-node">
      <Handle type="target" position={Position.Top} style={{ background: "#58a6ff" }} />
      <div className="seon-node--category__header">
        <span className="seon-node--category__icon">{icon}</span>
        <span className="seon-node__label" title={data.label}>
          {data.label}
        </span>
        <span className="seon-node--category__count">{data.count}</span>
      </div>
      <div className="seon-node--category__expand">
        {data.expanded ? "\u25BC" : "\u25B6"} {data.expanded ? "Collapse" : "Expand"}
      </div>
      <Handle type="source" position={Position.Bottom} style={{ background: "#58a6ff" }} />
    </div>
  );
});
