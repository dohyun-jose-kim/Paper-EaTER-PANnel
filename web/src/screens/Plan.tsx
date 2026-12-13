// Plan: the user chooses call kinds, routes and repeats, sees the frozen draft
// with call counts and benchmark records, and approves it. Nothing runs before
// approval. No call kind is preselected: the default waits for benchmark data.
import { useState } from "react";
import { profileScope, getJSON, postJSON, ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import type { CallKind, DraftResponse, MethodChoice, PaperDetail, PlanBenchmark, RouteOption } from "../api/types";
import { percent, seconds, useResource } from "../lib/hooks";

const VOTERS = [1, 3, 5]; // Confirmed: per-kind voter count is 1, 3 or 5
const KINDS: { kind: CallKind; label: string; note: string }[] = [
  { kind: "page", label: "Page calls", note: "one call per page" },
  { kind: "whole-paper", label: "Whole-paper calls", note: "one call per paper" },
];

/** A rerun requested in Review waits here until the user configures and builds it. */
export const pendingReruns = new Map<string, { run: string; items: string[]; pages: number[] }>();

type KindForm = { on: boolean; routes: string[]; repeats: number };
type Form = Record<CallKind, KindForm>;
const empty = (): Form => ({ page: { on: false, routes: [], repeats: 1 }, "whole-paper": { on: false, routes: [], repeats: 1 } });

export function PlanTab({ paper, onApproved }: { paper: PaperDetail; onApproved: () => void }) {
  const routes = useResource(ep.routes, [], []);
  const [form, setForm] = useState<Form>(empty);
  const [draft, setDraft] = useState<DraftResponse>();
  const [pages, setPages] = useState("");
  const [preset, setPreset] = useState("");
  const config = useResource(profileScope ? () => getJSON<import("../api/types").ProfileSettings>("/api/settings") : null, [profileScope], []);
  const selectedPages = pages.trim() ? pages.split(",").map((p) => Number(p.trim())) : undefined;
  const pagesValid = !selectedPages || selectedPages.every((n) => Number.isInteger(n) && n >= 1 && n <= paper.pages);
  async function savePreset() {
    if (!config.data || !preset.trim()) return;
    const profiles = (routes.data ?? [])
      .filter((r) => Object.values(form).some((v) => v.routes.includes(r.cli)))
      .map(({ cli, model, effort }) => ({ cli, model, effort }));
    try {
      await postJSON("/api/settings", {
        base: config.data,
        settings: { ...config.data, presets: { ...config.data.presets, [preset.trim()]: { form, profiles } } },
        apply: {},
      });
      config.reload();
      setError("");
    } catch (e) {
      setError((e as Error).message);
    }
  }
  function usePreset(name: string) {
    const saved = config.data?.presets[name] as { form: Form; profiles: { cli: string; model: string; effort?: string }[] } | undefined;
    if (
      !saved?.form ||
      !saved.profiles.every((p) => routes.data?.some((r) => r.cli === p.cli && r.model === p.model && r.effort === p.effort))
    ) {
      setError("Check the preset against the available CLI routes.");
      return;
    }
    setForm(saved.form);
    setPreset(name);
    setDraft(undefined);
    setError("");
  }
  const [rerunOf, setRerunOf] = useState(() => pendingReruns.get(paper.digest));
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const running = paper.runs.find((r) => !["draft", "finished", "interrupted"].includes(r.state));
  const set = (kind: CallKind, patch: Partial<Form[CallKind]>) => {
    setDraft(undefined);
    setForm((f) => ({ ...f, [kind]: { ...f[kind], ...patch } }));
  };
  const voters = (kind: CallKind) => form[kind].routes.length * form[kind].repeats;
  const chosen = KINDS.filter(({ kind }) => form[kind].on);
  const invalid = chosen.find(({ kind }) => !VOTERS.includes(voters(kind)));
  const ready = pagesValid && chosen.length > 0 && !invalid;

  const build = async () => {
    setError("");
    setBusy(true);
    try {
      const byCli = new Map((routes.data ?? []).map((r) => [r.cli, r]));
      const kinds: Partial<Record<CallKind, MethodChoice>> = {};
      for (const { kind } of chosen)
        kinds[kind] = {
          repeats: form[kind].repeats,
          routes: form[kind].routes.map((cli) => {
            const r = byCli.get(cli)!;
            return { cli: r.cli, model: r.model, effort: r.effort };
          }),
        };
      setDraft(
        rerunOf
          ? await ep.rerun({ paper: paper.digest, run: rerunOf.run, items: rerunOf.items, kinds })
          : await ep.buildPlan({ paper: paper.digest, kinds, pages: selectedPages }),
      );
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
      pendingReruns.delete(paper.digest);
      setRerunOf(undefined);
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
            <p>
              Run <span className="mono">{running.runId.slice(-8)}</span> is {running.state}. Progress is shown in the header.
            </p>
            <hr />
          </>
        )}
        {
          <>
            <h2>{rerunOf ? "Rerun plan" : "Execution plan"}</h2>
            {rerunOf && (
              <p className="notice">
                Rerun of page{rerunOf.pages.length > 1 ? "s" : ""} <span className="mono">{rerunOf.pages.join(", ")}</span> from run{" "}
                <span className="mono">{rerunOf.run.slice(-8)}</span>. The result is a separate cohort; it does not vote with the earlier run.{" "}
                <button
                  type="button"
                  onClick={() => {
                    pendingReruns.delete(paper.digest);
                    setRerunOf(undefined);
                    setDraft(undefined);
                  }}
                >
                  Cancel rerun
                </button>
              </p>
            )}
            <p className="muted">
              Choose one or both call kinds. Each kind votes separately. Voters per kind = routes × repeats and must be 1, 3 or 5.
            </p>
            {profileScope && (
              <>
                <label>
                  Run preset{" "}
                  <select defaultValue="" onChange={(e) => usePreset(e.target.value)}>
                    <option value="">Choose a saved preset</option>
                    {Object.keys(config.data?.presets || {}).map((n) => (
                      <option key={n}>{n}</option>
                    ))}
                  </select>
                </label>
                <label>
                  Preset name <input value={preset} onChange={(e) => setPreset(e.target.value)} />
                </label>
                <button disabled={!ready || !preset.trim() || !config.data} onClick={() => void savePreset()}>
                  Save current method as preset
                </button>
              </>
            )}
            {!rerunOf && (
              <label>
                Pages{" "}
                <input
                  aria-label="Pages to process"
                  placeholder="All pages, or 1, 3"
                  value={pages}
                  onChange={(e) => {
                    setPages(e.target.value);
                    setDraft(undefined);
                  }}
                />
              </label>
            )}
            {!pagesValid && <p role="alert">Enter page numbers from 1 to {paper.pages}, separated by commas.</p>}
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
        }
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
            <tr key={o.cli}>
              <td>
                <label>
                  <input
                    type="checkbox"
                    disabled={!o.available}
                    checked={value.routes.includes(o.cli)}
                    onChange={(e) => props.onRoutes(e.target.checked ? [...value.routes, o.cli] : value.routes.filter((r) => r !== o.cli))}
                  />{" "}
                  {o.cli}
                </label>
              </td>
              <td className="mono">
                {o.model}
                {o.effort ? " · " + o.effort : ""}
              </td>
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

function Draft({ draft }: { draft: DraftResponse }) {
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
            <tr key={c.kind + c.cli + c.model}>
              <td>{c.kind}</td>
              <td className="mono">
                {c.cli} · {c.model}
                {c.effort ? " · " + c.effort : ""}
                <small className="meta"> {c.accountVersion}</small>
              </td>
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

export function Benchmarks({ records }: { records: PlanBenchmark[] }) {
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
          <tr key={b.kind + b.cli + b.model}>
            <td>{b.kind}</td>
            <td className="mono">
              {b.cli} · {b.model}
            </td>
            <td className="num mono">{b.callCount}</td>
            <td className="num mono">{seconds(b.wallMsP50)}</td>
            <td className="num mono">{seconds(b.wallMsP90)}</td>
            <td className="num mono">{percent(b.agreement)}</td>
            <td className="num mono">{percent(b.accuracy)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
