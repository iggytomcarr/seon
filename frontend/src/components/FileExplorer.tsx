// seon/frontend/src/components/FileExplorer.tsx
import { useState, useCallback } from "react";
import { useStore } from "../store/useStore";
import type { FileTreeEntry } from "../types";

function FileTreeItem({
  entry,
  depth,
  selectedPath,
  onFileClick,
}: {
  entry: FileTreeEntry;
  depth: number;
  selectedPath: string | null;
  onFileClick: (path: string) => void;
}) {
  const [expanded, setExpanded] = useState(depth < 1);

  const handleClick = useCallback(() => {
    if (entry.isDir) {
      setExpanded((prev) => !prev);
    } else {
      onFileClick(entry.path);
    }
  }, [entry, onFileClick]);

  const isRoute = entry.nodeType === "route";
  const isSelected = !entry.isDir && entry.path === selectedPath;

  return (
    <>
      <div
        className={[
          "file-tree-item",
          entry.isDir ? "file-tree-item--dir" : "file-tree-item--file",
          isSelected ? "file-tree-item--selected" : "",
          isRoute ? "file-tree-item--route" : "",
        ]
          .filter(Boolean)
          .join(" ")}
        style={{ paddingLeft: depth * 16 + 8 }}
        onClick={handleClick}
        title={entry.path}
        data-testid={entry.isDir ? "file-tree-dir" : "file-tree-file"}
      >
        <span className="file-tree-item__icon">
          {entry.isDir ? (expanded ? "\u25BC" : "\u25B6") : "\u00B7"}
        </span>
        <span className="file-tree-item__name">{entry.name}</span>
      </div>
      {entry.isDir && expanded && entry.children && (
        <>
          {entry.children.map((child) => (
            <FileTreeItem
              key={child.path}
              entry={child}
              depth={depth + 1}
              selectedPath={selectedPath}
              onFileClick={onFileClick}
            />
          ))}
        </>
      )}
    </>
  );
}

export function FileExplorer() {
  const fileTree = useStore((s) => s.fileTree);
  const selectNode = useStore((s) => s.selectNode);
  const expandNode = useStore((s) => s.expandNode);
  const loadImpactGraph = useStore((s) => s.loadImpactGraph);
  const loadFeatureSlice = useStore((s) => s.loadFeatureSlice);
  const revealNode = useStore((s) => s.revealNode);
  const activeView = useStore((s) => s.activeView);
  const selectedNodeId = useStore((s) => s.selectedNodeId);

  const handleFileClick = useCallback(
    (path: string) => {
      selectNode(path);

      switch (activeView) {
        case "impact":
          loadImpactGraph(path);
          break;
        case "feature":
          loadFeatureSlice(path);
          break;
        case "dependencies":
          // Expand ancestor folders so the node becomes visible, then pan
          revealNode(path);
          // Delay the focus event so React Flow can render the newly-revealed node
          setTimeout(() => {
            window.dispatchEvent(
              new CustomEvent("seon:focus-node", { detail: { nodeId: path } })
            );
          }, 100);
          break;
        default:
          expandNode(path);
          break;
      }
    },
    [selectNode, expandNode, loadImpactGraph, loadFeatureSlice, revealNode, activeView]
  );

  if (!fileTree || fileTree.length === 0) {
    return null;
  }

  return (
    <div className="file-explorer" data-testid="file-explorer">
      {fileTree.map((entry) => (
        <FileTreeItem
          key={entry.path}
          entry={entry}
          depth={0}
          selectedPath={selectedNodeId}
          onFileClick={handleFileClick}
        />
      ))}
    </div>
  );
}
