import { StrictMode, useEffect } from "react";
import { createRoot } from "react-dom/client";
import { captureToken, token } from "./api/client";
import { TopBar } from "./components/TopBar";
import { useRoute } from "./lib/hooks";
import { Import, Library } from "./screens/Library";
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
    <>
      <TopBar />
      <main>
        {route.screen === "library" && <Library />}
        {route.screen === "import" && <Import />}
        {route.screen === "paper" && <Paper id={route.id} tab={route.tab} />}
      </main>
    </>
  );
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
