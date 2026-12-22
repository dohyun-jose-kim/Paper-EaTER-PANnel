// Plan: the user chooses one route, sees the frozen draft with its call and
// benchmark records, and approves it. Nothing runs before approval. A run is one
// whole-paper call (Confirmed 2026-12-20): no page calls, page selection or votes.
import { useEffect, useRef, useState } from "react";
import { profileScope, getJSON, postJSON, ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import type { DraftResponse, NamedPrompt, PaperDetail, PlanBenchmark, Profile, RouteOption } from "../api/types";
import { getPaperDraft, setPaperDraft, setUnsaved } from "../lib/drafts";
import { percent, seconds, shortId, shortRun, useResource } from "../lib/hooks";

type Preset = { route: Profile };

export function PlanTab({ paper, onApproved }: { paper: PaperDetail; onApproved: () => void }) {
  const routes = useResource(ep.routes, [], []);
  const savedDraft = getPaperDraft(paper.digest);
  const [route, setRoute] = useState(savedDraft?.planRoute ?? "");
  const [draft, setDraft] = useState<DraftResponse>();
  const [preset, setPreset] = useState(savedDraft?.planPreset ?? "");
  // "" is the standard prompt; otherwise the ID of a saved prompt.
  const [promptId, setPromptId] = useState(savedDraft?.planPrompt ?? "");
  // Saved prompts exist only with a profile.
  const prompts = useResource(profileScope ? () => ep.prompts() : null, [profileScope], []);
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

  const saved = prompts.data?.prompts.find((p) => p.id === promptId);
  // While a saved prompt is chosen, the list must be loaded. Never fall back silently.
  const promptWaiting = !!promptId && !!profileScope && !saved && !!prompts.loading && !prompts.error;
  const promptUnknown = !!promptId && !!profileScope && !saved && !prompts.loading;
  const usedPrompt = saved ? promptId : "";
  const choosePrompt = (id: string) => {
    revision.current++;
    setDraft(undefined);
    setPromptId(id);
    setPaperDraft(paper.digest, { planPrompt: id || undefined });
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
    if (!chosen || promptWaiting) return;
    if (promptUnknown) {
      setError(prompts.error ? "The saved prompts could not be loaded. Retry, or choose the standard prompt." : "The chosen prompt is not available. Choose another prompt.");
      return;
    }
    const started = ++revision.current;
    setDraft(undefined);
    setError("");
    setBusy(true);
    try {
      const built = await ep.buildPlan({
        paper: paper.digest,
        routes: [{ cli: chosen.cli, model: chosen.model, effort: chosen.effort }],
        prompt: usedPrompt ? { saved: usedPrompt } : undefined,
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
          {profileScope && (
            <PromptChoice
              list={prompts.data?.prompts ?? []}
              error={prompts.error?.message}
              value={promptId}
              onChoose={choosePrompt}
              onChanged={prompts.reload}
            />
          )}
          <div className="actions">
            <button type="button" disabled={!chosen || busy || promptWaiting} onClick={build}>
              Build plan
            </button>
          </div>
          {error && <p className="notice error">{error}</p>}
        </section>
        <section className="panel">
          <h2>Plan preview</h2>
          {!draft && <p className="muted">Build the plan to see its call and benchmark records. Nothing runs before you approve.</p>}
          {draft && <Draft draft={draft} pages={paper.pages} prompt={saved} />}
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

const modeLabel = { add: "Add", replace: "Replace" } as const;

/** PromptChoice selects the standard prompt or a saved prompt of the profile. Controls keep their place when the choice changes. */
function PromptChoice({
  list,
  value,
  error,
  onChoose,
  onChanged,
}: {
  list: NamedPrompt[];
  value: string;
  error?: string;
  onChoose: (id: string) => void;
  onChanged: () => void;
}) {
  const current = list.find((p) => p.id === value);
  const [name, setName] = useState<string>();
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const act = async (f: () => Promise<unknown>) => {
    setMessage("");
    setBusy(true);
    try {
      await f();
      onChanged();
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "The action failed.");
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="prompt-choice">
      <label>
        Prompt{" "}
        <select
          value={value}
          onChange={(e) => {
            setName(undefined);
            setMessage("");
            onChoose(e.target.value);
          }}
        >
          <option value="">Standard prompt</option>
          {list.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name} ({modeLabel[p.mode]})
            </option>
          ))}
        </select>
      </label>
      {error && <p className="notice error">{error}</p>}
      <div className="actions prompt-actions">
        {!current ? null : name === undefined ? (
          <>
            <button type="button" disabled={!current || busy} onClick={() => setName(current?.name ?? "")}>
              Rename
            </button>
            <button
              type="button"
              disabled={!current || busy}
              onClick={() => {
                if (!current || !confirm(`Hide the prompt “${current.name}”? It disappears from this list.`)) return;
                void act(async () => {
                  await ep.hidePrompt(current.id, true);
                  onChoose("");
                });
              }}
            >
              Hide
            </button>
          </>
        ) : (
          <>
            <input aria-label="New prompt name" value={name} disabled={busy} onChange={(e) => setName(e.target.value)} />
            <button
              type="button"
              disabled={!current || busy || !name.trim()}
              onClick={() =>
                void act(async () => {
                  await ep.renamePrompt(current!.id, name.trim());
                  setName(undefined);
                })
              }
            >
              Save name
            </button>
            <button type="button" disabled={busy} onClick={() => setName(undefined)}>
              Cancel
            </button>
          </>
        )}
        <span className="meta">{current ? `Base prompt ${current.baseVersion}` : "The standard prompt has no custom text."}</span>
      </div>
      {message && <p className="notice error">{message}</p>}
    </div>
  );
}

function Draft({ draft, pages, prompt }: { draft: DraftResponse; pages: number; prompt?: NamedPrompt }) {
  const used = draft.prompt;
  return (
    <>
      <p>
        Scope: whole paper, <span className="mono">{pages}</span> {pages === 1 ? "page" : "pages"}.
      </p>
      <p>
        Prompt:{" "}
        {used ? (
          <>
            <strong>{used.name ?? prompt?.name ?? "Custom prompt"}</strong> ({modeLabel[used.mode]}) · base version{" "}
            <span className="mono">{used.baseVersion}</span>
          </>
        ) : (
          "Standard prompt"
        )}
      </p>
      {used?.warning && <p className="notice attention">{used.warning}</p>}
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
