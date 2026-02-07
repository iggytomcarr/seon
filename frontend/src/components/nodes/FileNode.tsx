// seon/frontend/src/components/nodes/FileNode.tsx
import { memo } from "react";
import { Handle, Position, NodeProps } from "reactflow";

interface FileNodeData {
  label: string;
  filePath: string;
}

export const FileNode = memo(function FileNode({ data }: NodeProps<FileNodeData>) {
  return (
    <div className="seon-node seon-node--file" data-testid="file-node">
      <Handle type="target" position={Position.Top} style={{ background: "#484f58" }} />
      <div className="seon-node__badge seon-node__badge--file">file</div>
      <div className="seon-node__label" title={data.label}>
        {data.label}
      </div>
      <div className="seon-node__path" title={data.filePath}>
        {data.filePath}
      </div>
      <Handle type="source" position={Position.Bottom} style={{ background: "#484f58" }} />
    </div>
  );
});
