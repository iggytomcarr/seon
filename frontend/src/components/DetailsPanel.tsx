// seon/frontend/src/components/DetailsPanel.tsx
import { useStore } from "../store/useStore";

export function DetailsPanel() {
  const nodeDetails = useStore((s) => s.nodeDetails);
  const selectNode = useStore((s) => s.selectNode);
  const expandNode = useStore((s) => s.expandNode);
  const openInEditor = useStore((s) => s.openInEditor);

  if (!nodeDetails) {
    return (
      <aside className="details-panel" data-testid="details-panel">
        <div className="details-panel__empty">
          Click a node to see details
        </div>
      </aside>
    );
  }

  const handleDepClick = (id: string) => {
    selectNode(id);
    expandNode(id);
  };

  return (
    <aside className="details-panel" data-testid="details-panel">
      <div className="details-panel__title" data-testid="details-title">
        {nodeDetails.label}
      </div>

      {nodeDetails.route && (
        <div className="details-panel__route" data-testid="details-route">
          {nodeDetails.route}
        </div>
      )}

      <div className="details-panel__path" data-testid="details-path">
        {nodeDetails.filePath}
      </div>

      {/* Imports */}
      <div className="details-panel__section-title">
        Imports ({nodeDetails.imports.length})
      </div>
      <ul className="details-panel__list" data-testid="details-imports">
        {nodeDetails.imports.map((imp) => (
          <li
            key={imp}
            className="details-panel__list-item"
            onClick={() => handleDepClick(imp)}
            title={imp}
          >
            {imp}
          </li>
        ))}
        {nodeDetails.imports.length === 0 && (
          <li
            className="details-panel__list-item"
            style={{ color: "var(--text-muted)", cursor: "default" }}
          >
            None
          </li>
        )}
      </ul>

      {/* Dependents */}
      <div className="details-panel__section-title">
        Dependents ({nodeDetails.dependents.length})
      </div>
      <ul className="details-panel__list" data-testid="details-dependents">
        {nodeDetails.dependents.map((dep) => (
          <li
            key={dep}
            className="details-panel__list-item"
            onClick={() => handleDepClick(dep)}
            title={dep}
          >
            {dep}
          </li>
        ))}
        {nodeDetails.dependents.length === 0 && (
          <li
            className="details-panel__list-item"
            style={{ color: "var(--text-muted)", cursor: "default" }}
          >
            None
          </li>
        )}
      </ul>

      {/* Open in Editor */}
      <button
        className="details-panel__open-btn"
        onClick={() => openInEditor(nodeDetails.filePath)}
        data-testid="open-in-editor-btn"
      >
        Open in Editor
      </button>
    </aside>
  );
}
