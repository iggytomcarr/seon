// seon/frontend/src/components/AppShell.tsx
import { TopBar } from "./TopBar";
import { Sidebar } from "./Sidebar";
import { GraphCanvas } from "./GraphCanvas";
import { DetailsPanel } from "./DetailsPanel";

export function AppShell() {
  return (
    <div className="app-shell" data-testid="app-shell">
      <TopBar />
      <div className="app-body">
        <Sidebar />
        <GraphCanvas />
        <DetailsPanel />
      </div>
    </div>
  );
}
