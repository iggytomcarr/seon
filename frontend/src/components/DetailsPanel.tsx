// seon/frontend/src/components/DetailsPanel.tsx
import { useStore } from "../store/useStore";
import { CATEGORY_COLORS } from "../lib/categoryMeta";

export function DetailsPanel() {
  const nodeDetails = useStore((s) => s.nodeDetails);
  const selectNode = useStore((s) => s.selectNode);
  const openInEditor = useStore((s) => s.openInEditor);
  const detailTab = useStore((s) => s.detailTab);
  const setDetailTab = useStore((s) => s.setDetailTab);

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
    window.dispatchEvent(
      new CustomEvent("seon:focus-node", { detail: { nodeId: id } })
    );
  };

  const categoryColor = CATEGORY_COLORS[nodeDetails.category] || "#484f58";

  return (
    <aside className="details-panel" data-testid="details-panel">
      <div className="details-panel__title" data-testid="details-title">
        {nodeDetails.label}
      </div>

      {/* Tabs */}
      <div className="details-panel__tabs">
        <button
          className={`details-panel__tab${detailTab === "info" ? " details-panel__tab--active" : ""}`}
          onClick={() => setDetailTab("info")}
          data-testid="detail-tab-info"
        >
          Info
        </button>
        <button
          className={`details-panel__tab${detailTab === "imports" ? " details-panel__tab--active" : ""}`}
          onClick={() => setDetailTab("imports")}
          data-testid="detail-tab-imports"
        >
          Imports ({nodeDetails.imports.length})
        </button>
        <button
          className={`details-panel__tab${detailTab === "dependents" ? " details-panel__tab--active" : ""}`}
          onClick={() => setDetailTab("dependents")}
          data-testid="detail-tab-dependents"
        >
          Dependents ({nodeDetails.dependents.length})
        </button>
      </div>

      {/* Info Tab */}
      {detailTab === "info" && (
        <div className="details-panel__tab-content">
          <div className="details-panel__info-row">
            <span
              className="details-panel__category-badge"
              style={{ background: categoryColor }}
            >
              {nodeDetails.category || "other"}
            </span>
            <span className="details-panel__type-badge">
              {nodeDetails.type}
            </span>
          </div>

          {nodeDetails.route && (
            <div className="details-panel__route" data-testid="details-route">
              {nodeDetails.route}
            </div>
          )}

          <div className="details-panel__path" data-testid="details-path">
            {nodeDetails.filePath}
          </div>

          <div className="details-panel__stats-row">
            <span>{nodeDetails.imports.length} imports</span>
            <span>{nodeDetails.dependents.length} dependents</span>
          </div>

          <button
            className="details-panel__open-btn"
            onClick={() => openInEditor(nodeDetails.filePath)}
            data-testid="open-in-editor-btn"
          >
            Open in Editor
          </button>
        </div>
      )}

      {/* Imports Tab */}
      {detailTab === "imports" && (
        <div className="details-panel__tab-content">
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
        </div>
      )}

      {/* Dependents Tab */}
      {detailTab === "dependents" && (
        <div className="details-panel__tab-content">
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
        </div>
      )}
    </aside>
  );
}
