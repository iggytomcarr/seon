// seon/frontend/src/hooks/useGraph.ts
import { useCallback, useEffect } from "react";
import { useStore } from "../store/useStore";

/**
 * Hook that wires up Wails events and provides graph actions to components.
 */
export function useGraph() {
  const initEvents = useStore((s) => s.initEvents);
  const selectNode = useStore((s) => s.selectNode);
  const expandNode = useStore((s) => s.expandNode);
  const loadImpactGraph = useStore((s) => s.loadImpactGraph);
  const loadFeatureSlice = useStore((s) => s.loadFeatureSlice);
  const activeView = useStore((s) => s.activeView);
  const nodes = useStore((s) => s.nodes);
  const edges = useStore((s) => s.edges);

  useEffect(() => {
    initEvents();
  }, [initEvents]);

  const onNodeClick = useCallback(
    (_event: React.MouseEvent, node: { id: string }) => {
      selectNode(node.id);
      switch (activeView) {
        case "dependencies":
          // Folder map shows everything — just select, no expand
          break;
        case "impact":
          loadImpactGraph(node.id);
          break;
        case "feature":
          loadFeatureSlice(node.id);
          break;
        default:
          expandNode(node.id);
          break;
      }
    },
    [selectNode, expandNode, loadImpactGraph, loadFeatureSlice, activeView]
  );

  return { nodes, edges, onNodeClick };
}
