import { StrictMode, useEffect } from "react";
import { createRoot } from "react-dom/client";
import { captureToken, hashForView, token } from "./api/client";
import { useRole } from "./api/dashboard";
import { useEvents } from "./api/events";
import { DuplicateTab } from "./components/DuplicateTab";
import { PipelineBar } from "./components/PipelineBar";
import { TopBar } from "./components/TopBar";
import { useRoute } from "./lib/hooks";
import { Import, Library } from "./screens/Library";
import { BatchImport, Catalog } from "./screens/Batch";
import { Dashboard } from "./screens/Dashboard";
import { SettingsScreen } from "./screens/Settings";
import { Attention } from "./screens/Attention";
import { Profiles } from "./screens/Profiles";
import { Paper } from "./screens/Paper";
import { ConsistencyNotice, TrashPanel } from "./screens/Trash";
import "./app.css";
import "./styles/shell.css";
import "./styles/paper.css";
import "./styles/stage.css";

captureToken();

function App() {
  const route = useRoute();
  // The launcher asks this Dashboard to show a view instead of opening a tab.
  useEvents(["navigate"], (ev) => {
    location.hash = hashForView((ev.data as { view?: string }).view ?? null);
  });
  useEffect(() => {
    document.body.dataset.screen = route.screen === "paper" ? route.tab : route.screen;
    scrollTo(0, 0);
  }, [route.screen, route.screen === "paper" ? route.id + route.tab : ""]);
  if (!token())
    return (
      <main>
        <h1>Paper-EaTER-PANnel</h1>
        <p className="notice error">This tab has no session token. Open the app from the launcher.</p>
      </main>
    );
  return (
    <Profiles>
      {(s, ui) => {
        // Without an active profile only Home can show.
        const screen = ui.forceHome ? "home" : route.screen;
        return (
          <>
            <TopBar route={route} s={s} ui={ui}>
              <PipelineBar selection={s} route={route} />
            </TopBar>
            {screen !== "home" && ui.drawer}
            {screen === "home" ? (
              ui.home
            ) : (
              <main>
                {s.enabled && <ConsistencyNotice />}
                {s.enabled && route.screen === "attention" && <Attention s={s} kind={route.kind} />}
                {route.screen === "dashboard" && <Dashboard selection={s} stage={route.stage} paper={route.paper} />}
                {route.screen === "library" && (
                  <>
                    <Library />
                    {s.enabled && (
                      <>
                        <Catalog />
                        <nav className="workspace-links" aria-label="Workspace sections">
                          <a href="#/dashboard">Open Dashboard</a>
                          <a href="#/settings">Settings and usage</a>
                          <a href="#/trash">Trash</a>
                        </nav>
                      </>
                    )}
                  </>
                )}
                {s.enabled && route.screen === "settings" && <SettingsScreen selection={s} />}
                {s.enabled && route.screen === "trash" && (
                  <>
                    <a className="back" href="#/library">
                      Library
                    </a>
                    <TrashPanel />
                  </>
                )}
                {route.screen === "import" && (s.enabled ? <BatchImport /> : <Import />)}
                {route.screen === "paper" && <Paper id={route.id} tab={route.tab} />}
              </main>
            )}
          </>
        );
      }}
    </Profiles>
  );
}

// Only the page that holds the Dashboard role renders the app.
function Root() {
  const role = useRole();
  if (role === "duplicate") return <DuplicateTab />;
  if (role === "checking") return null;
  return <App />;
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <Root />
  </StrictMode>,
);
