// seon/frontend/src/components/nodes/FolderNode.tsx
import { memo } from "react";
import { NodeProps } from "reactflow";

interface FolderNodeData {
  label: string;
  fileCount: number;
  collapsed: boolean;
  dirPath: string;
}

export const FolderNode = memo(function FolderNode({
  data,
}: NodeProps<FolderNodeData>) {
  const isCollapsed = data.collapsed;

  return (
    <div
      className={`seon-node--folder${isCollapsed ? " seon-node--folder--collapsed" : ""}`}
      data-testid="folder-node"
    >
      <div className="seon-node--folder__header">
        <span className="seon-node--folder__icon">{"\uD83D\uDCC1"}</span>
        <span className="seon-node--folder__name" title={data.dirPath}>
          {data.label}
        </span>
        <span className="seon-node--folder__count">{data.fileCount}</span>
        <span className="seon-node--folder__toggle">
          {isCollapsed ? "\u25B6" : "\u25BC"}
        </span>
      </div>
    </div>
  );
});
