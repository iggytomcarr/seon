// seon/frontend/src/components/InspectorDiagnostic.tsx
import { useEffect } from "react";
import { useStore } from "../store/useStore";

function CheckRow({ pass, label, detail }: { pass: boolean; label: string; detail?: string }) {
  return (
    <div className="inspector-diag__row" data-testid={`diag-check-${label.toLowerCase().replace(/\s+/g, "-")}`}>
      <span className={`inspector-diag__dot ${pass ? "inspector-diag__dot--pass" : "inspector-diag__dot--fail"}`} />
      <span className="inspector-diag__label">{label}</span>
      {detail && <span className="inspector-diag__detail">{detail}</span>}
    </div>
  );
}

export function InspectorDiagnostic() {
  const showInspectorDiag = useStore((s) => s.showInspectorDiag);
  const setShowInspectorDiag = useStore((s) => s.setShowInspectorDiag);
  const inspectorDiag = useStore((s) => s.inspectorDiag);
  const inspectorLastMessage = useStore((s) => s.inspectorLastMessage);
  const runInspectorDiag = useStore((s) => s.runInspectorDiag);
  const installInspector = useStore((s) => s.installInspector);
  const devServerStatus = useStore((s) => s.devServerStatus);

  useEffect(() => {
    if (showInspectorDiag) {
      runInspectorDiag();
    }
  }, [showInspectorDiag, runInspectorDiag]);

  if (!showInspectorDiag) return null;

  const diag = inspectorDiag;
  const serverRunning = devServerStatus === "running";

  return (
    <div className="inspector-diag__backdrop" onClick={() => setShowInspectorDiag(false)} data-testid="inspector-diag-backdrop">
      <div className="inspector-diag__dialog" onClick={(e) => e.stopPropagation()} data-testid="inspector-diag-dialog">
        <div className="inspector-diag__header">
          <span className="inspector-diag__title">Inspector Diagnostic</span>
          <button
            className="inspector-diag__close"
            onClick={() => setShowInspectorDiag(false)}
            data-testid="inspector-diag-close"
          >
            &times;
          </button>
        </div>

        <div className="inspector-diag__body">
          <div className="inspector-diag__section-title">Setup Checks</div>

          <CheckRow
            pass={diag?.scriptInPublic ?? false}
            label="Script file exists"
            detail={diag?.scriptInPublic ? "public/seon-inspector.js found" : "Copy seon-inspector.js to your project's public/ folder"}
          />

          <CheckRow
            pass={diag?.scriptTagFound ?? false}
            label="Script tag in source"
            detail={
              diag?.scriptTagFound
                ? `Reference found in ${diag.scriptTagFile}`
                : 'Add <script src="/seon-inspector.js"> to layout.tsx or _app.tsx'
            }
          />

          <CheckRow
            pass={serverRunning}
            label="Dev server running"
            detail={serverRunning ? "Server is up" : "Start the dev server to enable preview"}
          />

          {!diag?.scriptInPublic && (
            <div className="inspector-diag__action-row">
              <button
                className="inspector-diag__install-btn"
                onClick={installInspector}
                data-testid="inspector-diag-install"
              >
                Install seon-inspector.js
              </button>
              <span className="inspector-diag__action-hint">
                Copies the script to your project's public/ folder
              </span>
            </div>
          )}

          <div className="inspector-diag__section-title">Runtime Status</div>

          <CheckRow
            pass={inspectorLastMessage !== null}
            label="Message received"
            detail={
              inspectorLastMessage
                ? `Last: ${inspectorLastMessage.filePath}`
                : "No Alt+Click message received yet"
            }
          />

          <CheckRow
            pass={inspectorLastMessage?.matched ?? false}
            label="File matched graph node"
            detail={
              inspectorLastMessage
                ? inspectorLastMessage.matched
                  ? `${inspectorLastMessage.filePath} found in graph`
                  : `${inspectorLastMessage.filePath} not found in indexed files`
                : "Waiting for first inspect message"
            }
          />
        </div>

        <div className="inspector-diag__footer">
          <button
            className="inspector-diag__recheck"
            onClick={runInspectorDiag}
            data-testid="inspector-diag-recheck"
          >
            Re-check
          </button>
        </div>
      </div>
    </div>
  );
}
