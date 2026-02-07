// seon/frontend/src/components/TopBar.tsx
import { useStore } from "../store/useStore";

export function TopBar() {
  const indexStatus = useStore((s) => s.indexStatus);
  const reindex = useStore((s) => s.reindex);
  const projectRoot = useStore((s) => s.projectRoot);

  const isIndexing = indexStatus.state === "indexing";
  const progressPct = Math.round(indexStatus.progress * 100);

  return (
    <header className="top-bar" data-testid="top-bar">
      <span className="top-bar__title">Seon</span>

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
