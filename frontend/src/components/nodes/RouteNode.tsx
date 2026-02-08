// seon/frontend/src/components/nodes/RouteNode.tsx
import { memo } from "react";
import { Handle, Position, NodeProps, NodeToolbar } from "reactflow";
import { useStore } from "../../store/useStore";

interface RouteNodeData {
  label: string;
  filePath: string;
  route?: string;
}

export const RouteNode = memo(function RouteNode({ id, selected, data }: NodeProps<RouteNodeData>) {
  const showConnectedOnly = useStore((s) => s.showConnectedOnly);
  const hideNode = useStore((s) => s.hideNode);
  const hideOthers = useStore((s) => s.hideOthers);
  const focusFolder = useStore((s) => s.focusFolder);
  const activeView = useStore((s) => s.activeView);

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
