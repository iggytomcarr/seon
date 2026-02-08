// seon/inspector/seon-inspector.js
// Drop-in script for Next.js apps — Alt+Click any component to inspect it in Seon.
// Usage: <script src="/seon-inspector.js"></script> in your _app.tsx or layout.tsx (dev only)
(function () {
  "use strict";

  if (typeof window === "undefined") return;

  var HIGHLIGHT_DURATION = 600;
  var MESSAGE_TYPE = "seon:inspect";

  /**
   * Walk from a DOM element up the React Fiber tree to find the nearest
   * component with _debugSource (file/line info from JSX transform).
   */
  function findDebugSource(element) {
    // React attaches fiber data with a key like __reactFiber$xxx or __reactInternalInstance$xxx
    var keys = Object.keys(element);
    var fiberKey = null;
    for (var i = 0; i < keys.length; i++) {
      if (
        keys[i].startsWith("__reactFiber$") ||
        keys[i].startsWith("__reactInternalInstance$")
      ) {
        fiberKey = keys[i];
        break;
      }
    }
    if (!fiberKey) return null;

    var fiber = element[fiberKey];
    while (fiber) {
      if (fiber._debugSource) {
        return {
          fileName: fiber._debugSource.fileName,
          lineNumber: fiber._debugSource.lineNumber || 1,
          columnNumber: fiber._debugSource.columnNumber || 0,
        };
      }
      fiber = fiber.return;
    }
    return null;
  }

  /**
   * Strip common path prefixes to produce a project-relative path.
   * Handles webpack-internal://, turbopack, and absolute paths.
   */
  function normalizePath(fileName) {
    // Remove webpack/turbopack prefixes
    var path = fileName
      .replace(/^webpack-internal:\/\/\//, "")
      .replace(/^\(app-pages-browser\)\//, "")
      .replace(/^\(ssr\)\//, "")
      .replace(/^\(sc_client\)\//, "")
      .replace(/^\(sc_server\)\//, "")
      .replace(/^\.\//, "");

    // Convert backslash to forward slash (Windows)
    path = path.replace(/\\/g, "/");

    return path;
  }

  /**
   * Briefly highlight the clicked element with a blue outline.
   */
  function flashHighlight(element) {
    var prev = element.style.outline;
    var prevTransition = element.style.transition;
    element.style.transition = "outline 0.15s ease";
    element.style.outline = "2px solid #58a6ff";
    setTimeout(function () {
      element.style.outline = prev;
      element.style.transition = prevTransition;
    }, HIGHLIGHT_DURATION);
  }

  /**
   * Handle Alt+Click (or Option+Click on Mac).
   */
  function handleClick(e) {
    if (!e.altKey) return;

    e.preventDefault();
    e.stopPropagation();

    var target = e.target;
    var source = findDebugSource(target);
    if (!source) {
      console.warn("[seon-inspector] No React _debugSource found for clicked element.");
      return;
    }

    var filePath = normalizePath(source.fileName);
    flashHighlight(target);

    var payload = {
      type: MESSAGE_TYPE,
      filePath: filePath,
      line: source.lineNumber,
      column: source.columnNumber,
    };

    // If inside an iframe (Seon embed), send to parent via postMessage
    if (window.parent && window.parent !== window) {
      window.parent.postMessage(payload, "*");
    }

    console.log("[seon-inspector] Inspecting:", filePath, "line", source.lineNumber);
  }

  document.addEventListener("click", handleClick, true);

  console.log("[seon-inspector] Ready — Alt+Click any component to inspect in Seon.");
})();
