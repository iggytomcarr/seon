// seon/frontend/src/components/AppShell.tsx
import { TopBar } from "./TopBar";
import { Sidebar } from "./Sidebar";
import { GraphCanvas } from "./GraphCanvas";
import { DetailsPanel } from "./DetailsPanel";
import { IndexingModal } from "./IndexingModal";
import { BrowserPreview } from "./BrowserPreview";
import { InspectorDiagnostic } from "./InspectorDiagnostic";
import { useStore } from "../store/useStore";

export function AppShell() {
  const showPreview = useStore((s) => s.showPreview);

  return (
    <div className="app-shell" data-testid="app-shell">
      <TopBar />
      <div className="app-body">
        <Sidebar />
        {showPreview && <BrowserPreview />}
        <GraphCanvas />
        <DetailsPanel />
      </div>
      <IndexingModal />
      <InspectorDiagnostic />
    </div>
  );
}
