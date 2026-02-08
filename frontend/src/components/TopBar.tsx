// seon/frontend/src/components/TopBar.tsx
import { useStore } from "../store/useStore";
import type { ViewType } from "../types";

const VIEW_TABS: { id: ViewType; label: string }[] = [
  { id: "overview", label: "Overview" },
  { id: "dependencies", label: "Dependencies" },
  { id: "routes", label: "Routes" },
  { id: "impact", label: "Change Impact" },
  { id: "feature", label: "Feature Slice" },
];

export function TopBar() {
  const indexStatus = useStore((s) => s.indexStatus);
  const reindex = useStore((s) => s.reindex);
  const projectRoot = useStore((s) => s.projectRoot);
  const activeView = useStore((s) => s.activeView);
  const setActiveView = useStore((s) => s.setActiveView);
  const showPreview = useStore((s) => s.showPreview);
  const setShowPreview = useStore((s) => s.setShowPreview);
  const inspectorDetected = useStore((s) => s.inspectorDetected);
  const setShowInspectorDiag = useStore((s) => s.setShowInspectorDiag);

  const isIndexing = indexStatus.state === "indexing";
  const progressPct = Math.round(indexStatus.progress * 100);

  return (
    <header className="top-bar" data-testid="top-bar">
      <span className="top-bar__title">S&#x113;on</span>

      {projectRoot && (
        <nav className="top-bar__tabs" data-testid="view-tabs">
          {VIEW_TABS.map((tab) => (
            <button
              key={tab.id}
              className={`top-bar__tab${activeView === tab.id ? " top-bar__tab--active" : ""}`}
              onClick={() => setActiveView(tab.id)}
              data-testid={`view-tab-${tab.id}`}
            >
              {tab.label}
            </button>
          ))}
        </nav>
      )}

      {projectRoot && (
        <div className="top-bar__preview-group">
          <button
            className={`top-bar__btn top-bar__btn--preview${showPreview ? " top-bar__btn--active" : ""}`}
            onClick={() => setShowPreview(!showPreview)}
            title={showPreview ? "Hide browser preview" : "Show browser preview"}
            data-testid="preview-toggle-btn"
          >
            {showPreview ? "Hide Preview" : "Preview"}
          </button>
          {showPreview && inspectorDetected && (
            <button
              className="top-bar__inspector-badge"
              onClick={() => setShowInspectorDiag(true)}
              data-testid="inspector-ready-badge"
            >
              Inspector Ready
            </button>
          )}
          {showPreview && !inspectorDetected && (
            <button
              className="top-bar__inspector-hint"
              onClick={() => setShowInspectorDiag(true)}
              data-testid="inspector-hint"
            >
              Add seon-inspector.js to public/
            </button>
          )}
        </div>
      )}

      <span className="top-bar__status" data-testid="index-status">
        {indexStatus.message}
      </span>

      {isIndexing && (
        <div className="top-bar__progress" data-testid="progress-bar">
          <div
            className="top-bar__progress-fill"
            style={{ width: `${progressPct}%` }}
          />
        </div>
      )}

      <button
        className="top-bar__btn"
        onClick={reindex}
        disabled={!projectRoot || isIndexing}
        data-testid="reindex-btn"
      >
        {isIndexing ? "Indexing..." : "Reindex"}
      </button>
    </header>
  );
}
