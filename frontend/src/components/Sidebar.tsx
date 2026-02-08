// seon/frontend/src/components/Sidebar.tsx
import { useState, useCallback } from "react";
import { useStore } from "../store/useStore";
import { FileExplorer } from "./FileExplorer";

export function Sidebar() {
  const selectProject = useStore((s) => s.selectProject);
  const search = useStore((s) => s.search);
  const searchResults = useStore((s) => s.searchResults);
  const selectNode = useStore((s) => s.selectNode);
  const expandNode = useStore((s) => s.expandNode);
  const projectRoot = useStore((s) => s.projectRoot);
  const showRoutes = useStore((s) => s.showRoutes);
  const showFiles = useStore((s) => s.showFiles);
  const setShowRoutes = useStore((s) => s.setShowRoutes);
  const setShowFiles = useStore((s) => s.setShowFiles);
  const loadRouteGraph = useStore((s) => s.loadRouteGraph);

  const [query, setQuery] = useState("");

  const handleSearch = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      const q = e.target.value;
      setQuery(q);
      search(q);
    },
    [search]
  );

  const handleResultClick = useCallback(
    (nodeId: string) => {
      selectNode(nodeId);
      expandNode(nodeId);
    },
    [selectNode, expandNode]
  );

  const activeView = useStore((s) => s.activeView);

  const handleFilterChange = useCallback(
    (type: "routes" | "files", checked: boolean) => {
      if (type === "routes") setShowRoutes(checked);
      else setShowFiles(checked);
      if (activeView === "routes") {
        setTimeout(() => loadRouteGraph(), 0);
      }
    },
    [setShowRoutes, setShowFiles, loadRouteGraph, activeView]
  );

  return (
    <aside className="sidebar" data-testid="sidebar">
      {/* Project picker */}
      <div className="sidebar__section">
        <div className="sidebar__section-title">Project</div>
        <button
          className="sidebar__btn"
          onClick={selectProject}
          data-testid="open-project-btn"
        >
          {projectRoot ? "Change Project" : "Open Project"}
        </button>
        {projectRoot && (
          <div
            style={{
              fontSize: 11,
              color: "var(--text-muted)",
              marginTop: 6,
              wordBreak: "break-all",
            }}
          >
            {projectRoot}
          </div>
        )}
      </div>

      {/* Explorer */}
      {projectRoot && (
        <div className="sidebar__section">
          <div className="sidebar__section-title">Explorer</div>
          <FileExplorer />
        </div>
      )}

      {/* Search */}
      <div className="sidebar__section">
        <div className="sidebar__section-title">Search</div>
        <input
          className="sidebar__search"
          type="text"
          placeholder="File or route..."
          value={query}
          onChange={handleSearch}
          data-testid="search-input"
        />
        {searchResults.length > 0 && (
          <ul className="sidebar__results" data-testid="search-results">
            {searchResults.slice(0, 50).map((node) => (
              <li
                key={node.id}
                className={`sidebar__result-item ${
                  node.type === "route" ? "sidebar__result-item--route" : ""
                }`}
                onClick={() => handleResultClick(node.id)}
                title={node.filePath}
                data-testid="search-result-item"
              >
                {node.type === "route" ? node.route : node.filePath}
              </li>
            ))}
          </ul>
        )}
      </div>

      {/* Filters */}
      <div className="sidebar__section">
        <div className="sidebar__section-title">Filters</div>
        <label className="sidebar__filter">
          <input
            type="checkbox"
            checked={showRoutes}
            onChange={(e) => handleFilterChange("routes", e.target.checked)}
            data-testid="filter-routes"
          />
          Routes
        </label>
        <label className="sidebar__filter">
          <input
            type="checkbox"
            checked={showFiles}
            onChange={(e) => handleFilterChange("files", e.target.checked)}
            data-testid="filter-files"
          />
          Files
        </label>
      </div>
    </aside>
  );
}
