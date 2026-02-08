// seon/frontend/src/components/nodes/FileNode.tsx
import { memo } from "react";
import { Handle, Position, NodeProps, NodeToolbar } from "reactflow";
import { useStore } from "../../store/useStore";

interface FileNodeData {
  label: string;
  filePath: string;
}

export const FileNode = memo(function FileNode({ id, selected, data }: NodeProps<FileNodeData>) {
  const showConnectedOnly = useStore((s) => s.showConnectedOnly);
  const hideNode = useStore((s) => s.hideNode);
  const hideOthers = useStore((s) => s.hideOthers);
  const focusFolder = useStore((s) => s.focusFolder);
  const activeView = useStore((s) => s.activeView);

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
      {selected && activeView === "dependencies" && (
        <NodeToolbar isVisible={selected} position={Position.Top}>
          <div className="node-toolbar" data-testid="node-toolbar">
            <button
              className="node-toolbar__btn"
              title="Show Connected"
              onClick={(e) => { e.stopPropagation(); showConnectedOnly(id); }}
            >
              {"\uD83D\uDD17"}
            </button>
            <button
              className="node-toolbar__btn"
              title="Hide"
              onClick={(e) => { e.stopPropagation(); hideNode(id); }}
            >
              {"\uD83D\uDEAB"}
            </button>
            <button
              className="node-toolbar__btn"
              title="Hide Others"
              onClick={(e) => { e.stopPropagation(); hideOthers(id); }}
            >
              {"\uD83D\uDCCC"}
            </button>
            <button
              className="node-toolbar__btn"
              title="Focus Folder"
              onClick={(e) => { e.stopPropagation(); focusFolder(data.filePath); }}
            >
              {"\uD83D\uDCC1"}
            </button>
          </div>
        </NodeToolbar>
      )}
    </div>
  );
});
