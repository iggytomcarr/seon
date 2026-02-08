// seon/frontend/src/components/BrowserPreview.tsx
import { useCallback, useEffect, useRef, useState } from "react";
import { useStore } from "../store/useStore";

export function BrowserPreview() {
  const previewUrl = useStore((s) => s.previewUrl);
  const setPreviewUrl = useStore((s) => s.setPreviewUrl);
  const inspectFile = useStore((s) => s.inspectFile);
  const devServerStatus = useStore((s) => s.devServerStatus);
  const startDevServer = useStore((s) => s.startDevServer);
  const stopDevServer = useStore((s) => s.stopDevServer);
  const devServerLogs = useStore((s) => s.devServerLogs);

  const iframeRef = useRef<HTMLIFrameElement>(null);
  const consoleRef = useRef<HTMLDivElement>(null);
  const [urlInput, setUrlInput] = useState(previewUrl);
  const [loadError, setLoadError] = useState(false);
  const [showConsole, setShowConsole] = useState(false);

  // Sync URL input when store previewUrl changes (e.g. auto-detected port)
  useEffect(() => {
    setUrlInput(previewUrl);
  }, [previewUrl]);

  // Auto-scroll console to bottom
  useEffect(() => {
    if (consoleRef.current) {
      consoleRef.current.scrollTop = consoleRef.current.scrollHeight;
    }
  }, [devServerLogs]);

  // Listen for seon:inspect messages from the inspector script
  useEffect(() => {
    function handleMessage(e: MessageEvent) {
      if (e.data && e.data.type === "seon:inspect" && e.data.filePath) {
        inspectFile(e.data.filePath);
      }
    }
    window.addEventListener("message", handleMessage);
    return () => window.removeEventListener("message", handleMessage);
  }, [inspectFile]);

  const handleNavigate = useCallback(
    (e: React.FormEvent) => {
      e.preventDefault();
      let url = urlInput.trim();
      if (url && !url.startsWith("http")) {
        url = "http://" + url;
      }
      setPreviewUrl(url);
      setLoadError(false);
    },
    [urlInput, setPreviewUrl],
  );

  const handleRefresh = useCallback(() => {
    if (iframeRef.current) {
      setLoadError(false);
      // Force reload by toggling src
      const src = iframeRef.current.src;
      iframeRef.current.src = "";
      setTimeout(() => {
        if (iframeRef.current) iframeRef.current.src = src;
      }, 50);
    }
  }, []);

  return (
    <div className="browser-preview" data-testid="browser-preview">
      <div className="browser-preview__toolbar">
        <button
          className="browser-preview__btn"
          onClick={handleRefresh}
          title="Refresh"
          data-testid="preview-refresh-btn"
        >
          &#x21bb;
        </button>
        <form
          className="browser-preview__url-form"
          onSubmit={handleNavigate}
        >
          <input
            className="browser-preview__url-input"
            type="text"
            value={urlInput}
            onChange={(e) => setUrlInput(e.target.value)}
            placeholder="http://localhost:3000"
            data-testid="preview-url-input"
          />
        </form>
        {devServerStatus === "running" ? (
          <button
            className="browser-preview__btn browser-preview__btn--stop"
            onClick={stopDevServer}
            title="Stop dev server"
            data-testid="stop-dev-server-btn"
          >
            &#x25A0;
          </button>
        ) : devServerStatus === "starting" ? (
          <span className="browser-preview__status-dot browser-preview__status-dot--starting" data-testid="dev-server-starting" />
        ) : (
          <button
            className="browser-preview__btn browser-preview__btn--start"
            onClick={startDevServer}
            title="Start dev server"
            data-testid="start-dev-server-btn"
          >
            &#x25B6;
          </button>
        )}
        <button
          className={`browser-preview__btn${showConsole ? " browser-preview__btn--console-active" : ""}`}
          onClick={() => setShowConsole(!showConsole)}
          title={showConsole ? "Hide console" : "Show console"}
          data-testid="toggle-console-btn"
        >
          &gt;_
        </button>
      </div>

      <div className="browser-preview__content">
        {devServerStatus === "starting" ? (
          <div className="browser-preview__empty" data-testid="preview-starting-state">
            <div className="browser-preview__spinner" />
            <div className="browser-preview__empty-text">
              Starting dev server...
            </div>
            <div className="browser-preview__empty-hint">
              Waiting for Next.js to be ready
            </div>
          </div>
        ) : loadError ? (
          <div className="browser-preview__empty" data-testid="preview-empty-state">
            <div className="browser-preview__empty-icon">&#x1f310;</div>
            <div className="browser-preview__empty-text">
              Could not load preview
            </div>
            <div className="browser-preview__empty-hint">
              Start your Next.js dev server, or launch it from here.
            </div>
            <button
              className="browser-preview__start-btn"
              onClick={startDevServer}
              data-testid="start-dev-server-btn"
            >
              Start Dev Server
            </button>
          </div>
        ) : (
          <iframe
            ref={iframeRef}
            className="browser-preview__iframe"
            src={previewUrl}
            title="App Preview"
            sandbox="allow-scripts allow-same-origin allow-forms allow-popups"
            onError={() => setLoadError(true)}
            data-testid="preview-iframe"
          />
        )}
      </div>

      {showConsole && (
        <div className="browser-preview__console" data-testid="dev-server-console">
          <div className="browser-preview__console-header">
            <span>Dev Server Console</span>
            <span className="browser-preview__console-status">
              {devServerStatus}
            </span>
          </div>
          <div className="browser-preview__console-output" ref={consoleRef}>
            {devServerLogs.length === 0 ? (
              <div className="browser-preview__console-empty">No output yet</div>
            ) : (
              devServerLogs.map((line, i) => (
                <div key={i} className="browser-preview__console-line">{line}</div>
              ))
            )}
          </div>
        </div>
      )}

      <div className="browser-preview__hint">
        Alt+Click in preview to inspect component
      </div>
    </div>
  );
}
