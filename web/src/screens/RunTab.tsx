// Run: progress of the latest run, elapsed time and Cancel for the running call.
import { useEffect, useState } from "react";
import { ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import { useEvents } from "../api/events";
import type { Lifecycle, PaperDetail } from "../api/types";
import { clock, href, shortCall, shortRun } from "../lib/hooks";

const stateText: Record<string, string> = {
  queued: "Queued",
  dispatching: "Starting",
  running: "Running",
  paused: "Paused",
  change_paused: "Paused: the CLI changed",
  hard_limit: "Paused: limit reached",
  provider_quota: "Paused: provider quota",
  finished: "Finished",
  interrupted: "Interrupted",
};

export function RunTab({ paper }: { paper: PaperDetail }) {
  // Skip draft runs: an unapproved draft must not hide an active run.
  const run = [...paper.runs].reverse().find((r) => r.state !== "draft") ?? paper.runs[paper.runs.length - 1];
  const [life, setLife] = useState<{ state: Lifecycle; at: number }>();
  const [now, setNow] = useState(Date.now());
  const [error, setError] = useState("");
  useEffect(() => {
    ep.lifecycle().then(
      (state) => setLife({ state, at: Date.now() }),
      () => {},
    );
  }, [run?.runId, run?.state]);
  useEvents(["lifecycle"], (ev) => setLife({ state: ev.data as Lifecycle, at: Date.now() }));
  const active = !!run && !["draft", "finished", "interrupted"].includes(run.state);
  // One tick per second while the run is active.
  useEffect(() => {
    if (!active) return;
    const t = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(t);
  }, [active]);

  const plan = href({ screen: "paper", id: paper.digest, tab: "plan" });
  if (!run || run.state === "draft")
    return (
      <section className="panel">
        <h2>Run</h2>
        <p>
          {run ? "The plan is not approved. Nothing runs before approval." : "No run yet."} Go to <a href={plan}>Plan</a>.
        </p>
      </section>
    );

  const processing = life?.state.phase === "processing";
  // LLM-Proposed: lifecycle progress is global. It shows here only when its current call belongs to this run.
  const current = life?.state.current && life.state.current.startsWith(run.runId) ? life.state.current : "";
  const since = life ? Math.max(0, now - life.at) / 1000 : 0;
  const elapsed = life && active && processing && current ? life.state.elapsedS + since : undefined;
  const callElapsed = life && current ? life.state.callElapsedS + since : undefined;

  const cancel = async () => {
    if (!current || !confirm(`Cancel the current call ${shortCall(current)}?`)) return;
    setError("");
    try {
      await ep.cancelCall(current);
    } catch (e) {
      setError(e instanceof ApiError && e.conflict ? "This call is no longer cancellable." : "Could not cancel the current call.");
    }
  };

  return (
    <section className="panel">
      <h2>Run</h2>
      <dl className="run-facts">
        <dt>Run</dt>
        <dd className="mono">{shortRun(run.runId)}</dd>
        <dt>State</dt>
        <dd>{stateText[run.state] ?? run.state}</dd>
        <dt>Current call</dt>
        <dd className="mono">{current ? shortCall(current) : "—"}</dd>
        <dt>Elapsed</dt>
        <dd className="mono">{elapsed === undefined ? "—" : clock(elapsed)}</dd>
        <dt>This call</dt>
        <dd className="mono">{callElapsed === undefined ? "—" : clock(callElapsed)}</dd>
      </dl>
      <div className="actions">
        <button type="button" disabled={!active || !current} onClick={() => void cancel()}>
          Cancel current call…
        </button>
        {run.state === "change_paused" && <a href="#/attention/pauses">Decide about the paused calls</a>}
      </div>
      {error && (
        <p className="notice error" role="alert">
          {error}
        </p>
      )}
      {run.state === "finished" && (
        <p>
          The run has finished. Go to <a href={href({ screen: "paper", id: paper.digest, tab: "review" })}>Review</a>.
        </p>
      )}
      {run.state === "interrupted" && (
        <p className="notice error">
          The run was interrupted. Re-run it from <a href={href({ screen: "paper", id: paper.digest, tab: "review" })}>Review</a>.
        </p>
      )}
    </section>
  );
}
