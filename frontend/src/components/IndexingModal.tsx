// seon/frontend/src/components/IndexingModal.tsx
import { useEffect, useState } from "react";
import { useStore } from "../store/useStore";

export function IndexingModal() {
  const indexStatus = useStore((s) => s.indexStatus);
  const projectRoot = useStore((s) => s.projectRoot);
  const [showDone, setShowDone] = useState(false);
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    if (indexStatus.state === "indexing") {
      setVisible(true);
      setShowDone(false);
    } else if (indexStatus.state === "watching" && visible) {
      setShowDone(true);
      const timer = setTimeout(() => {
        setVisible(false);
        setShowDone(false);
      }, 1200);
      return () => clearTimeout(timer);
    }
  }, [indexStatus.state, visible]);

  if (!visible) return null;

  const projectName = projectRoot ? projectRoot.split(/[/\\]/).pop() : "Project";
  const pct = Math.round(indexStatus.progress * 100);

  return (
    <div
      className={`indexing-modal ${showDone ? "indexing-modal--done" : ""}`}
      data-testid="indexing-modal"
    >
      <div className="indexing-modal__card" data-testid="indexing-modal-card">
        <div className="indexing-modal__project">{projectName}</div>
        <div className="indexing-modal__message" data-testid="indexing-modal-message">
          {showDone ? "Indexing complete" : indexStatus.message}
        </div>
        <div className="indexing-modal__bar">
          <div
            className="indexing-modal__bar-fill"
            style={{ width: `${showDone ? 100 : pct}%` }}
          />
        </div>
        <div className="indexing-modal__stats" data-testid="indexing-modal-stats">
          <span>Files scanned: {indexStatus.current}</span>
          <span>Total: {indexStatus.total}</span>
          <span>{pct}%</span>
        </div>
      </div>
    </div>
  );
}
