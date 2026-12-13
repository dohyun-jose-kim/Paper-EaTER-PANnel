// CLI change pauses (decision A, 2026-12-13). A change detected before a
// call starts pauses that CLI's calls in the run. The user continues with
// the CLI state shown here, or cancels the paused calls. Neither is preset.
import { useEffect, useState } from "react";
import { ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import type { ChangePause } from "../api/types";

const messages: Record<string, string> = {
  cli_changed_again: "The CLI changed again. The reason now shows its current state; decide again.",
  no_open_pause: "This pause is already resolved.",
};

export function PauseStrip({ paused }: { paused: number }) {
  const [list, setList] = useState<ChangePause[]>([]);
  const [busy, setBusy] = useState(0);
  const [message, setMessage] = useState<Record<number, string>>({});
  const load = () => void ep.pauses().then(setList, () => {});

  useEffect(load, [paused]);

  const decide = async (p: ChangePause, decision: "continue" | "cancel") => {
    if (decision === "cancel" && !confirm(`Cancel ${p.calls} paused ${p.cli} calls? They are recorded as missing outputs.`)) return;
    setBusy(p.id);
    setMessage((m) => ({ ...m, [p.id]: "" }));
    try {
      setList(await ep.resolvePause(p.id, decision));
    } catch (e) {
      const text = e instanceof ApiError ? (messages[e.message] ?? e.message) : "Could not apply the decision.";
      setMessage((m) => ({ ...m, [p.id]: text }));
      load();
    } finally {
      setBusy(0);
    }
  };

  return (
    <>
      {list.map((p) => (
        <div key={p.id} className="strip attention" role="status" data-testid="pause-strip">
          <strong>
            {p.cli} calls paused <span className="mono">({p.calls})</span>
          </strong>{" "}
          — the CLI changed after you approved the plan: <span className="mono">{p.reasons.join("; ")}</span>. Continue runs the paused calls
          with the CLI as it is now; Cancel records them as missing outputs.{" "}
          <button type="button" disabled={busy === p.id} onClick={() => void decide(p, "continue")}>
            Continue with current CLI
          </button>{" "}
          <button type="button" disabled={busy === p.id} onClick={() => void decide(p, "cancel")}>
            Cancel these calls
          </button>
          {message[p.id] && <span role="alert"> {message[p.id]}</span>}
        </div>
      ))}
    </>
  );
}
