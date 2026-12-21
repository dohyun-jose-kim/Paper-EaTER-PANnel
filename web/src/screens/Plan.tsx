// Plan: the user chooses one route, sees the frozen draft with its call and
// benchmark records, and approves it. Nothing runs before approval. A run is one
// whole-paper call (Confirmed 2026-12-20): no page calls, page selection or votes.
import { useEffect, useRef, useState } from "react";
import { profileScope, getJSON, postJSON, ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import type { DraftResponse, PaperDetail, PlanBenchmark, Profile, RouteOption } from "../api/types";
import { getPaperDraft, setPaperDraft, setUnsaved } from "../lib/drafts";
import { percent, seconds, shortId, shortRun, useResource } from "../lib/hooks";

type Preset = { route: Profile };

export function PlanTab({ paper, onApproved }: { paper: PaperDetail; onApproved: () => void }) {
  const routes = useResource(ep.routes, [], []);
  const savedDraft = getPaperDraft(paper.digest);
  const [route, setRoute] = useState(savedDraft?.planRoute ?? "");
  const [draft, setDraft] = useState<DraftResponse>();
  const [preset, setPreset] = useState(savedDraft?.planPreset ?? "");
  const config = useResource(profileScope ? () => getJSON<import("../api/types").ProfileSettings>("/api/settings") : null, [profileScope], []);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  // Every input change starts a new revision. A draft from an earlier one is dropped.
  const revision = useRef(0);

  useEffect(() => {
    setUnsaved(paper.digest, "plan", !!draft);
  }, [paper.digest, draft]);

  const chosen = routes.data?.find((r) => r.cli === route && r.available);
  const running = paper.runs.find((r) => !["draft", "finished", "interrupted"].includes(r.state));
  const choose = (cli: string) => {
    revision.current++;
    setDraft(undefined);
    setRoute(cli);
    setPaperDraft(paper.digest, { planRoute: cli });
    setError("");
  };

  async function savePreset() {
    if (!config.data || !preset.trim() || !chosen) return;
    const saved: Preset = { route: { cli: chosen.cli, model: chosen.model, effort: chosen.effort } };
    try {
      await postJSON("/api/settings", {
        base: config.data,
        settings: { ...config.data, presets: { ...config.data.presets, [preset.trim()]: saved } },
        apply: {},
      });
      config.reload();
      setError("");
    } catch (e) {
      setError((e as Error).message);
    }
  }
  function usePreset(name: string) {
    const saved = (config.data?.presets[name] as Partial<Preset> | undefined)?.route;
    const match = saved && routes.data?.find((r) => r.cli === saved.cli && r.model === saved.model && r.effort === saved.effort);
    choose(match ? match.cli : "");
    if (match) {
      setPreset(name);
      setPaperDraft(paper.digest, { planPreset: name });
    } else setError("This preset does not match an available route. Choose a route and save the preset again.");
  }

  const build = async () => {
    if (!chosen) return;
    const started = ++revision.current;
    setDraft(undefined);
    setError("");
    setBusy(true);
    try {
      const built = await ep.buildPlan({
        paper: paper.digest,
        routes: [{ cli: chosen.cli, model: chosen.model, effort: chosen.effort }],
      });
      if (started === revision.current) setDraft(built);
    } catch (e) {
      if (started === revision.current) setError(e instanceof Error ? e.message : "Could not build the plan.");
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
      setDraft(undefined);
      setUnsaved(paper.digest, "plan", false);
      onApproved();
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

  return (
    <div className="plan-container">
      <div className="plan-layout">
        <section className="panel">
          {running && (
            <>
              <h2>Run in progress</h2>
              <p>
                Run <span className="mono">{shortRun(running.runId)}</span> is {running.state}. Progress is shown in the pipeline bar and header.
              </p>
              <hr />
            </>
          )}
          <h2>Execution plan</h2>
          <p className="muted">One call reads the whole paper. Choose its route.</p>
          {profileScope && (
            <div className="preset-controls">
              <label>
                Run preset{" "}
                <select value="" onChange={(e) => usePreset(e.target.value)}>
                  <option value="">Choose a saved preset</option>
                  {Object.keys(config.data?.presets || {}).map((n) => (
                    <option key={n}>{n}</option>
                  ))}
                </select>
              </label>
              <label>
                Preset name{" "}
                <input
                  value={preset}
                  onChange={(e) => {
                    setPreset(e.target.value);
                    setPaperDraft(paper.digest, { planPreset: e.target.value });
                  }}
                />
              </label>
              <button type="button" disabled={!chosen || !preset.trim() || !config.data} onClick={() => void savePreset()}>
                Save current route as preset
              </button>
            </div>
          )}
          {routes.error && <p className="notice error">{routes.error.message}</p>}
          <RouteChoice options={routes.data ?? []} value={route} onChoose={choose} />
          <div className="actions">
            <button type="button" disabled={!chosen || busy} onClick={build}>
              Build plan
            </button>
          </div>
          {error && <p className="notice error">{error}</p>}
        </section>
        <section className="panel">
          <h2>Plan preview</h2>
          {!draft && <p className="muted">Build the plan to see its call and benchmark records. Nothing runs before you approve.</p>}
          {draft && <Draft draft={draft} pages={paper.pages} />}
          {draft && (
            <div className="actions">
              <button type="button" className="primary" disabled={busy} onClick={approve}>
                Approve and run {draft.callCount} {draft.callCount === 1 ? "call" : "calls"}
              </button>
            </div>
          )}
        </section>
      </div>
    </div>
  );
}

function RouteChoice({ options, value, onChoose }: { options: RouteOption[]; value: string; onChoose: (cli: string) => void }) {
  if (!options.length) return <p className="muted">No CLI routes are available.</p>;
  return (
    <div className="table-scroll">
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
                  <input type="radio" name="route" disabled={!o.available} checked={value === o.cli} onChange={() => onChoose(o.cli)} /> {o.cli}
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
    </div>
  );
}

function Draft({ draft, pages }: { draft: DraftResponse; pages: number }) {
  return (
    <>
      <p>
        Scope: whole paper, <span className="mono">{pages}</span> {pages === 1 ? "page" : "pages"}.
      </p>
      <div className="table-scroll">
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
      </div>
      <p className="meta">
        Plan digest <span className="mono">{shortId(draft.digest)}</span>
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
    <div className="table-scroll">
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
              <td className="num mono">{percent(b.accuracy)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
