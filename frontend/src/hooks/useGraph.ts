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
  const nodes = useStore((s) => s.nodes);
  const edges = useStore((s) => s.edges);

  useEffect(() => {
    initEvents();
  }, [initEvents]);

  const onNodeClick = useCallback(
    (_event: React.MouseEvent, node: { id: string }) => {
      selectNode(node.id);
      expandNode(node.id);
    },
    [selectNode, expandNode]
  );

  return { nodes, edges, onNodeClick };
}
