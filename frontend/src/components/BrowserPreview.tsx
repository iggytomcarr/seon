// seon/frontend/src/components/BrowserPreview.tsx
import { useCallback, useEffect, useRef, useState } from "react";
import { useStore } from "../store/useStore";

export function BrowserPreview() {
  const previewUrl = useStore((s) => s.previewUrl);
  const setPreviewUrl = useStore((s) => s.setPreviewUrl);
  const inspectFile = useStore((s) => s.inspectFile);

  const iframeRef = useRef<HTMLIFrameElement>(null);
  const [urlInput, setUrlInput] = useState(previewUrl);
  const [loadError, setLoadError] = useState(false);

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
      </div>

      <div className="browser-preview__content">
        {loadError ? (
          <div className="browser-preview__empty" data-testid="preview-empty-state">
            <div className="browser-preview__empty-icon">&#x1f310;</div>
            <div className="browser-preview__empty-text">
              Could not load preview
            </div>
            <div className="browser-preview__empty-hint">
              Start your Next.js dev server first, then click refresh.
            </div>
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

      <div className="browser-preview__hint">
        Alt+Click in preview to inspect component
      </div>
    </div>
  );
}
