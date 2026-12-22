// Run: the run spec before approval and the progress of the run after it, on one screen.
import { useEffect, useRef, useState } from "react";
import { ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import { useEvents } from "../api/events";
import type { DraftResponse, Lifecycle, PaperDetail, RunState } from "../api/types";
import { clock, href, shortCall, shortId, shortRun } from "../lib/hooks";
import { dropDraft, holdDraft, useHeldDraft, type HeldDraft } from "../lib/planDraft";
import { modeLabel } from "./Plan";
import { paperLabel } from "../components/PaperSideList";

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
  // The run that the user approved on this screen, as approvePlan returned it.
  // It is shown until paper.runs lists that run past its draft state.
  const [approved, setApproved] = useState<RunState>();
  const listed = approved && paper.runs.find((r) => r.runId === approved.runId && r.state !== "draft");
  // Skip draft runs: an unapproved draft must not hide an active run.
  const run =
    (approved && !listed ? approved : undefined) ??
    [...paper.runs].reverse().find((r) => r.state !== "draft") ??
    paper.runs[paper.runs.length - 1];
  const [life, setLife] = useState<{ state: Lifecycle; at: number }>();
  const [now, setNow] = useState(Date.now());
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const held = useHeldDraft(paper.digest);
  // The spec stays on screen after approval: Preview and Running are one screen (U2b, 2026-12-22).
  const [shown, setShown] = useState<HeldDraft>();
  useEffect(() => {
    if (held) setShown(held);
  }, [held]);
  const spec = held ?? shown;
  // After a reload no draft is held: read the frozen plan back from the server, once per run.
  const newest = paper.runs[paper.runs.length - 1];
  const restoreId = !held && !shown ? (newest?.state === "draft" ? newest.runId : run?.runId) : undefined;
  const restoreDraft = !held && !shown && newest?.state === "draft";
  const fetched = useRef("");
  useEffect(() => {
    const key = restoreId + String(restoreDraft);
    if (!restoreId || fetched.current === key) return;
    fetched.current = key;
    let live = true;
    ep.getPlan(restoreId).then(
      (draft) => {
        if (!live) return;
        if (restoreDraft) holdDraft(paper.digest, { draft, papers: [paper.digest] }, { restored: true });
        else setShown({ draft, papers: [paper.digest] });
      },
      () => {}, // keep "—"
    );
    return () => {
      live = false;
    };
  }, [restoreId, restoreDraft, paper.digest]);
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
  const activeRun = !!run && !["draft", "finished", "interrupted"].includes(run.state);

  const approve = async () => {
    if (!held) return;
    setError("");
    setBusy(true);
    try {
      setApproved(await ep.approvePlan(held.draft.runId, held.draft.digest));
      dropDraft(paper.digest);
    } catch (e) {
      setError(
        e instanceof ApiError && e.conflict
          ? "The plan changed after it was shown. Build it again and check the route."
          : e instanceof Error
            ? e.message
            : "Could not approve the plan.",
      );
    } finally {
      setBusy(false);
    }
  };

  const preview = !!held && !activeRun;
  const processing = life?.state.phase === "processing";
  // During a preview an earlier run is not this screen's run.
  const live = !preview && run && run.state !== "draft" ? run : undefined;
  // LLM-Proposed: lifecycle progress is global. It shows here only when its current call belongs to this run.
  const current = live && life?.state.current && life.state.current.startsWith(live.runId) ? life.state.current : "";
  const since = life ? Math.max(0, now - life.at) / 1000 : 0;
  const elapsed = life && active && processing && current ? life.state.elapsedS + since : undefined;
  const callElapsed = life && current ? life.state.callElapsedS + since : undefined;
  // State value: "Run - Preview" before approval, "Run - Running" while the run is active, the run state after.
  const state = preview
    ? "Run - Preview"
    : live && ["queued", "dispatching", "running"].includes(live.state)
      ? "Run - Running"
      : live
        ? (stateText[live.state] ?? live.state)
        : "—";
  const calls = spec?.draft.callCount ?? 0;

  const cancel = async () => {
    if (!current || !confirm(`Cancel the current call ${shortCall(current)}?`)) return;
    setError("");
    try {
      await ep.cancelCall(current);
    } catch (e) {
      setError(e instanceof ApiError && e.conflict ? "This call is no longer cancellable." : "Could not cancel the current call.");
    }
  };

  const used = spec?.draft.prompt;
  return (
    <section className="panel run-screen">
      {/* Facts first; the putative title and the prompt replace the Scope and Prompt lines (2026-12-22). */}
      <dl className="run-facts">
        <dt>Putative title</dt>
        <dd>{paperLabel(paper)}</dd>
        <dt>Prompt</dt>
        <dd>
          {!spec ? (
            "—"
          ) : used ? (
            <>
              <strong>{used.name ?? spec.prompt?.name ?? "Custom prompt"}</strong> ({modeLabel[used.mode]}) · base version{" "}
              <span className="mono">{used.baseVersion}</span>
            </>
          ) : (
            "Standard prompt"
          )}
        </dd>
        <dt>State</dt>
        <dd>{state}</dd>
        <dt>Run</dt>
        <dd className="mono">{live ? shortRun(live.runId) : "—"}</dd>
        <dt>Current call</dt>
        <dd className="mono">{current ? shortCall(current) : "—"}</dd>
        <dt>Elapsed</dt>
        <dd className="mono">{elapsed === undefined ? "—" : clock(elapsed)}</dd>
        <dt>This call</dt>
        <dd className="mono">{callElapsed === undefined ? "—" : clock(callElapsed)}</dd>
      </dl>
      <Routes draft={spec?.draft} digest={live?.digest} />
      <div className="actions">
        <button type="button" className="primary" disabled={!preview || busy} onClick={() => void approve()}>
          Approve and run ({calls || "—"} LLM {calls === 1 ? "call" : "calls"})
        </button>
        <button type="button" disabled={!active || !current} onClick={() => void cancel()}>
          Cancel current call…
        </button>
        <a href={plan}>Back to Plan</a>
      </div>
      {error && (
        <p className="notice error" role="alert">
          {error}
        </p>
      )}
      {!preview && !live && (
        <p>
          {run ? "The plan is not approved. Build it again in " : "No run yet. Go to "}
          <a href={plan}>Plan</a>.
        </p>
      )}
      {live?.state === "change_paused" && (
        <p>
          <a href="#/attention/pauses">Decide about the paused calls</a>
        </p>
      )}
      {live?.state === "finished" && (
        <p>
          The run has finished. Go to <a href={href({ screen: "paper", id: paper.digest, tab: "review" })}>Review</a>.
        </p>
      )}
      {live?.state === "interrupted" && (
        <p className="notice error">
          The run was interrupted. Re-run it from <a href={href({ screen: "paper", id: paper.digest, tab: "review" })}>Review</a>.
        </p>
      )}
    </section>
  );
}

function Routes({ draft, digest }: { draft?: DraftResponse; digest?: string }) {
  // LLM-Proposed: when the plan cannot be read back, only the plan digest of the run record shows.
  if (!draft)
    return (
      <p className="meta">
        Plan digest <span className="mono">{digest ? shortId(digest) : "—"}</span>
      </p>
    );
  return (
    <>
      {draft.prompt?.warning && <p className="notice attention">{draft.prompt.warning}</p>}
      <div className="table-scroll">
        <table>
          <thead>
            <tr>
              <th scope="col">Route</th>
              <th scope="col" className="num">
                Calls
              </th>
            </tr>
          </thead>
          <tbody>
            {draft.calls.map((c) => (
              <tr key={c.kind + c.cli + c.model}>
                <td className="mono">
                  {c.cli} · {c.model}
                  {c.effort ? " · " + c.effort : ""}
                  <small className="meta"> {c.accountVersion}</small>
                </td>
                <td className="num mono">{c.count}</td>
              </tr>
            ))}
            <tr>
              <th scope="row">Total</th>
              <td className="num mono">{draft.callCount}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p className="meta">
        Plan digest <span className="mono">{shortId(draft.digest)}</span>
      </p>
    </>
  );
}
