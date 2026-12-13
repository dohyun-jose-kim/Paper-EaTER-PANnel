import { StrictMode, useEffect } from "react";
import { createRoot } from "react-dom/client";
import { captureToken, token } from "./api/client";
import { TopBar } from "./components/TopBar";
import { useRoute } from "./lib/hooks";
import { Import, Library } from "./screens/Library";
import { BatchImport, Catalog } from "./screens/Batch";
import { Settings } from "./screens/Settings";
import { Attention } from "./screens/Attention";
import { Profiles } from "./screens/Profiles";
import { Paper } from "./screens/Paper";
import "./app.css";

captureToken();

function App() {
  const route = useRoute();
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
      {(s) => (
        <>
          <TopBar />
          <main>
            {s.enabled && route.screen === "attention" && <Attention s={s} kind={route.kind} />}
            {route.screen === "library" && (
              <>
                <Library />
                {s.enabled && (
                  <>
                    <Catalog />
                    <Settings selection={s} />
                  </>
                )}
              </>
            )}
            {route.screen === "import" && (s.enabled ? <BatchImport /> : <Import />)}
            {route.screen === "paper" && <Paper id={route.id} tab={route.tab} />}
          </main>
        </>
      )}
    </Profiles>
  );
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
