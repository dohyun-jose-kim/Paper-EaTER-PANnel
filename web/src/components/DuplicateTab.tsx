import { useState } from "react";
import { claim } from "../api/dashboard";

// Shown instead of the Dashboard when another page holds the working role.
// This page sends no commands and opens no event stream.
export function DuplicateTab() {
  const [busy, setBusy] = useState(false);
  const [again, setAgain] = useState(false);
  const retry = async () => {
    setBusy(true);
    const r = await claim();
    setAgain(r === "duplicate");
    setBusy(false);
  };
  return (
    <main>
      <h1>Paper-EaTER-PANnel</h1>
      <p className="notice attention" role="status" data-testid="duplicate-tab">
        The Dashboard is already open in another tab or window. Use that tab. This tab cannot change anything.
      </p>
      <p>If you closed the other tab, try again.</p>
      <button type="button" disabled={busy} onClick={() => void retry()}>
        Try again
      </button>
      {again && <p role="status">The Dashboard is still open elsewhere.</p>}
    </main>
  );
}
