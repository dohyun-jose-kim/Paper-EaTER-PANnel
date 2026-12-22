// Finalize: the writes after Confirm. Shows each write step, the blocking
// reason and the error sentence, and lets the user continue a stopped Apply.
// It shows no raw logs.
import { useState, type ReactNode } from "react";
import { ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import type { ApplyStep, PaperDetail } from "../api/types";
import { PaperSideList } from "../components/PaperSideList";
import { href, useResource } from "../lib/hooks";

const stateText: Record<ApplyStep["state"], string> = { done: "Done", stopped: "Stopped", waiting: "Waiting" };

export function FinalizeTab({ paper }: { paper: PaperDetail }) {
  const res = useResource(() => ep.result(paper.digest), [paper.digest], ["result", "changeset"]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const state = res.data;
  // Left list of the stage's papers (version B, chosen 2026-12-22).
  const wrap = (body: ReactNode) => (
    <div className="stage-layout">
      <PaperSideList heading="Papers" current={paper.digest} tab="finalize" include={(p) => p.stage === "finalize"} />
      {body}
    </div>
  );
  const link = (tab: "review" | "done" | "finalize", text: string) => <a href={href({ screen: "paper", id: paper.digest, tab })}>{text}</a>;

  if (res.error && !state)
    return wrap(
      <section className="panel">
        <p className="notice error">{res.error.message}</p>
        <button type="button" disabled={res.loading} onClick={res.reload}>
          Retry
        </button>
      </section>,
    );
  if (!state) return wrap(<p className="muted">Loading…</p>);

  const pending = state.pending;
  const proceed = async () => {
    if (!pending) return;
    setError("");
    setBusy(true);
    try {
      await ep.continueApply(paper.digest, pending.previewId, pending.remaining);
    } catch (e) {
      setError(
        e instanceof ApiError && e.conflict
          ? (e.body as { error?: string })?.error === "version_conflict"
            ? "The result changed. The page shows the latest state."
            : e.message
          : e instanceof Error
            ? e.message
            : "Continue Apply failed.",
      );
    } finally {
      setBusy(false);
      res.reload();
    }
  };

  const stopped = !!pending && (!!pending.blocked || !!pending.error || pending.steps?.some((s) => s.state === "stopped"));
  return wrap(
    <section className="panel">
      {res.error && <p className="notice error">The state below is from the last successful load and can be out of date.</p>}
      {state.error && <p className="notice error">{state.error}</p>}
      {!pending ? (
        paper.stage === "done" ? (
          <p>The result is written. Go to {link("done", "Done")}.</p>
        ) : !paper.confirmed ? (
          <p>Nothing is confirmed yet. Confirm the result in {link("review", "Review")}.</p>
        ) : (
          <p>No writes are pending.</p>
        )
      ) : (
        <>
          {stopped && (
            <div className="warn-solid" role="alert">
              <p>
                <strong>Apply stopped.</strong> {pending.remaining} {pending.remaining === 1 ? "write remains" : "writes remain"}.
              </p>
              {pending.blocked && <p>Blocked: {pending.blocked}</p>}
              {pending.error && <p>Error: {pending.error}</p>}
              {pending.blocked ? (
                <p>Continue is not possible. Confirm the result again in {link("review", "Review")}.</p>
              ) : (
                <div className="actions">
                  <button type="button" disabled={busy} onClick={() => void proceed()}>
                    Continue Apply
                  </button>
                </div>
              )}
            </div>
          )}
          {!stopped && (
            <p>
              {pending.remaining} {pending.remaining === 1 ? "write remains" : "writes remain"}.
            </p>
          )}
          {!stopped && !pending.blocked && (
            <div className="actions">
              <button type="button" disabled={busy} onClick={() => void proceed()}>
                Continue Apply
              </button>
            </div>
          )}
          {error && (
            <p className="notice error" role="alert">
              {error}
            </p>
          )}
          <table className="apply-steps">
            <thead>
              <tr>
                <th scope="col">Write</th>
                <th scope="col">State</th>
                <th scope="col">File</th>
              </tr>
            </thead>
            <tbody>
              {(pending.steps ?? []).map((s) => (
                <tr key={s.step} className={"step-" + s.state}>
                  <td>{s.step}</td>
                  <td className="apply-state">{stateText[s.state]}</td>
                  <td className="mono">
                    {s.file ?? "—"}
                    {s.count !== undefined && s.step === "images" ? ` (${s.count} ${s.count === 1 ? "image" : "images"})` : ""}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )}
    </section>,
  );
}
