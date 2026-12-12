// Plan: the user chooses call kinds, routes and repeats, sees the frozen draft
// with call counts and benchmark records, and approves it. Nothing runs before
// approval. No call kind is preselected: the default waits for benchmark data.
import { useState } from "react";
import { ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import type { BenchmarkRecord, CallKind, KindPlan, PaperDetail, PlanDraft, RouteOption } from "../api/types";
import { percent, seconds, useResource } from "../lib/hooks";

const VOTERS = [1, 3, 5]; // Confirmed: per-kind voter count is 1, 3 or 5
const KINDS: { kind: CallKind; label: string; note: string }[] = [
  { kind: "page", label: "Page calls", note: "one call per page" },
  { kind: "whole-paper", label: "Whole-paper calls", note: "one call per paper" },
];

/** Drafts made elsewhere (for example a rerun from Review) wait here for approval. */
export const pendingDrafts = new Map<string, PlanDraft>();

type Form = Record<CallKind, { on: boolean; routes: string[]; repeats: number }>;
const empty = (): Form => ({ page: { on: false, routes: [], repeats: 1 }, "whole-paper": { on: false, routes: [], repeats: 1 } });

export function PlanTab({ paper, onApproved }: { paper: PaperDetail; onApproved: () => void }) {
  const routes = useResource(ep.routes, [], []);
  const [form, setForm] = useState<Form>(empty);
  const [draft, setDraft] = useState<PlanDraft | undefined>(() => pendingDrafts.get(paper.id));
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const running = paper.runs.find((r) => r.state === "running" || r.state === "queued");
  const set = (kind: CallKind, patch: Partial<Form[CallKind]>) => {
    setDraft(undefined);
    setForm((f) => ({ ...f, [kind]: { ...f[kind], ...patch } }));
  };
  const voters = (kind: CallKind) => form[kind].routes.length * form[kind].repeats;
  const chosen = KINDS.filter(({ kind }) => form[kind].on);
  const invalid = chosen.find(({ kind }) => !VOTERS.includes(voters(kind)));
  const ready = chosen.length > 0 && !invalid;

  const build = async () => {
    setError("");
    setBusy(true);
    try {
      const kinds: Partial<Record<CallKind, KindPlan>> = {};
      for (const { kind } of chosen) kinds[kind] = { routes: form[kind].routes, repeats: form[kind].repeats };
      setDraft(await ep.buildPlan({ paper: paper.id, kinds }));
    } catch (e) {
      setError(e instanceof Error ? e.message : "Could not build the plan.");
    } finally {
      setBusy(false);
    }
  };

  const approve = async () => {
    if (!draft) return;
    setError("");
    setBusy(true);
    try {
      await ep.approvePlan(draft.runId, draft.digest);
      pendingDrafts.delete(paper.id);
      setDraft(undefined);
      onApproved();
    } catch (e) {
      setError(
        e instanceof ApiError && e.conflict
          ? "The plan changed after it was shown. Build it again and check the new call counts."
          : e instanceof Error
            ? e.message
            : "Could not approve the plan.",
      );
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="split">
      <section className="panel">
        {running && (
          <>
            <h2>Run in progress</h2>
            <p className="mono">
              {running.done} of {running.planned} calls done
            </p>
            <progress max={Math.max(1, running.planned)} value={running.done} aria-label="Completed calls" />
            <hr />
          </>
        )}
        {draft && pendingDrafts.has(paper.id) ? (
          <h2>Rerun draft</h2>
        ) : (
          <>
            <h2>Execution plan</h2>
            <p className="muted">Choose one or both call kinds. Each kind votes separately. Voters per kind = routes × repeats and must be 1, 3 or 5.</p>
            {routes.error && <p className="notice error">{routes.error.message}</p>}
            {KINDS.map(({ kind, label, note }) => (
              <fieldset key={kind}>
                <label>
                  <input type="checkbox" checked={form[kind].on} onChange={(e) => set(kind, { on: e.target.checked })} /> <b>{label}</b>{" "}
                  <span className="muted">({note})</span>
                </label>
                {form[kind].on && (
                  <RouteChoice
                    options={routes.data ?? []}
                    value={form[kind]}
                    voters={voters(kind)}
                    onRoutes={(r) => set(kind, { routes: r })}
                    onRepeats={(n) => set(kind, { repeats: n })}
                  />
                )}
              </fieldset>
            ))}
            {invalid && (
              <p className="notice attention">
                {invalid.label}: {voters(invalid.kind)} voters. Choose routes and repeats that give 1, 3 or 5.
              </p>
            )}
            <button type="button" disabled={!ready || busy} onClick={build}>
              Build plan
            </button>
          </>
        )}
        {error && <p className="notice error">{error}</p>}
      </section>
      <section className="panel">
        <h2>Plan preview</h2>
        {!draft && <p className="muted">Build the plan to see call counts and benchmark records. Nothing runs before you approve.</p>}
        {draft && <Draft draft={draft} />}
        {draft && (
          <button type="button" className="primary" disabled={busy} onClick={approve}>
            Approve and run {draft.callCount} calls
          </button>
        )}
      </section>
    </div>
  );
}

function RouteChoice(props: {
  options: RouteOption[];
  value: { routes: string[]; repeats: number };
  voters: number;
  onRoutes: (r: string[]) => void;
  onRepeats: (n: number) => void;
}) {
  const { options, value } = props;
  if (!options.length) return <p className="muted">No CLI routes are available.</p>;
  return (
    <div className="indent">
      <table>
        <thead>
          <tr>
            <th scope="col">Route</th>
            <th scope="col">Model</th>
            <th scope="col">State</th>
          </tr>
        </thead>
        <tbody>
          {options.map((o) => (
            <tr key={o.id}>
              <td>
                <label>
                  <input
                    type="checkbox"
                    disabled={!o.available}
                    checked={value.routes.includes(o.id)}
                    onChange={(e) => props.onRoutes(e.target.checked ? [...value.routes, o.id] : value.routes.filter((r) => r !== o.id))}
                  />{" "}
                  {o.cli}
                </label>
              </td>
              <td className="mono">{o.model}</td>
              <td className={o.available ? "" : "muted"}>{o.available ? "Available" : o.reason || "Unavailable"}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <label className="field inline">
        Repeats per route
        <select value={value.repeats} onChange={(e) => props.onRepeats(Number(e.target.value))}>
          {[1, 3, 5].map((n) => (
            <option key={n}>{n}</option>
          ))}
        </select>
        <span className="mono">= {props.voters} voters</span>
      </label>
    </div>
  );
}

function Draft({ draft }: { draft: PlanDraft }) {
  return (
    <>
      <table>
        <thead>
          <tr>
            <th scope="col">Kind</th>
            <th scope="col">Route</th>
            <th scope="col" className="num">
              Calls
            </th>
          </tr>
        </thead>
        <tbody>
          {draft.calls.map((c) => (
            <tr key={c.kind + c.route}>
              <td>{c.kind}</td>
              <td className="mono">{c.route}</td>
              <td className="num mono">{c.count}</td>
            </tr>
          ))}
          <tr>
            <th scope="row" colSpan={2}>
              Total
            </th>
            <td className="num mono">{draft.callCount}</td>
          </tr>
        </tbody>
      </table>
      <p className="meta">
        Plan digest <span className="mono">{draft.digest.slice(0, 16)}</span>
      </p>
      <h3>Benchmark records</h3>
      <p className="muted">Records come from earlier runs in this workspace with the same call kind, CLI and model.</p>
      <Benchmarks records={draft.benchmark} />
    </>
  );
}

export function Benchmarks({ records }: { records: BenchmarkRecord[] }) {
  if (!records.length) return <p className="muted">No benchmark records yet for these routes.</p>;
  return (
    <table>
      <thead>
        <tr>
          <th scope="col">Kind</th>
          <th scope="col">CLI · model</th>
          <th scope="col" className="num">
            Calls
          </th>
          <th scope="col" className="num">
            Median
          </th>
          <th scope="col" className="num">
            90th pct.
          </th>
          <th scope="col" className="num">
            Agreement
          </th>
          <th scope="col" className="num">
            Accuracy
          </th>
        </tr>
      </thead>
      <tbody>
        {records.map((b) => (
          <tr key={b.call_kind + b.cli + b.model}>
            <td>{b.call_kind}</td>
            <td className="mono">
              {b.cli} · {b.model}
            </td>
            <td className="num mono">{b.call_count}</td>
            <td className="num mono">{seconds(b.wall_ms_p50)}</td>
            <td className="num mono">{seconds(b.wall_ms_p90)}</td>
            <td className="num mono">{percent(b.agreement)}</td>
            <td className="num mono">{percent(b.accuracy)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
