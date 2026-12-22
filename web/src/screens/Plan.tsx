// Plan: the user selects a paper, chooses one route and builds the draft. Run shows the
// draft and approves it. Nothing runs before approval. A run is one
// whole-paper call (Confirmed 2026-12-20): no page calls, page selection or votes.
import { useEffect, useRef, useState } from "react";
import { profileScope, getJSON, postJSON } from "../api/client";
import * as ep from "../api/endpoints";
import type { NamedPrompt, PaperDetail, Profile, RouteOption } from "../api/types";
import { paperLabel } from "../components/PaperSideList";
import { getPaperDraft, setPaperDraft } from "../lib/drafts";
import { go, shortRun, useResource } from "../lib/hooks";
import { usePapers } from "../lib/papers";
import { holdDraft } from "../lib/planDraft";

type Preset = { route: Profile };

export function PlanTab({ paper }: { paper: PaperDetail }) {
  const routes = useResource(ep.routes, [], []);
  const papers = usePapers();
  const savedDraft = getPaperDraft(paper.digest);
  const [route, setRoute] = useState(savedDraft?.planRoute ?? "");
  const [preset, setPreset] = useState(savedDraft?.planPreset ?? "");
  // "" is the standard prompt; otherwise the ID of a saved prompt.
  const [promptId, setPromptId] = useState(savedDraft?.planPrompt ?? "");
  // Saved prompts exist only with a profile.
  const prompts = useResource(profileScope ? () => ep.prompts() : null, [profileScope], []);
  const config = useResource(profileScope ? () => getJSON<import("../api/types").ProfileSettings>("/api/settings") : null, [profileScope], []);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  // Papers the user ticked. The current paper starts ticked.
  const [checked, setChecked] = useState<string[]>([paper.digest]);

  // LLM-Proposed: papers still before Run (stage import, plan or none) can be selected.
  const selectable = (papers.data ?? []).filter((p) => p.digest === paper.digest || ["import", "plan", ""].includes(p.stage));
  // A ticked paper that left the list (another stage, unlinked) no longer counts.
  const ticked = papers.data ? checked.filter((d) => selectable.some((p) => p.digest === d)) : checked;
  const batch = ticked.length >= 2;
  const target = ticked.length === 1 ? ticked[0] : "";
  // A paper with an active run gets no new plan until that run ends.
  const targetRun = target === paper.digest ? paper.latestRun : papers.data?.find((p) => p.digest === target)?.latestRun;
  const targetBusy = !!targetRun && !["draft", "finished", "interrupted"].includes(targetRun.state);
  // Every input change starts a new revision; a plan built for an earlier one is not shown.
  const revision = useRef(0);
  const mounted = useRef(true);
  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
    };
  }, []);

  const chosen = routes.data?.find((r) => r.cli === route && r.available);
  const running = paper.runs.find((r) => !["draft", "finished", "interrupted"].includes(r.state));
  const choose = (cli: string) => {
    revision.current++;
    setRoute(cli);
    setPaperDraft(paper.digest, { planRoute: cli });
    setError("");
  };
  const toggle = (digest: string) => {
    revision.current++;
    setChecked((c) => (c.includes(digest) ? c.filter((d) => d !== digest) : [...c, digest]));
  };

  const saved = prompts.data?.prompts.find((p) => p.id === promptId);
  // While a saved prompt is chosen, the list must be loaded. Never fall back silently.
  const promptWaiting = !!promptId && !!profileScope && !saved && !!prompts.loading && !prompts.error;
  const promptUnknown = !!promptId && !!profileScope && !saved && !prompts.loading;
  const usedPrompt = saved ? promptId : "";
  const choosePrompt = (id: string) => {
    revision.current++;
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
    if (!chosen || promptWaiting || !target || targetBusy) return;
    if (promptUnknown) {
      setError(prompts.error ? "The saved prompts could not be loaded. Retry, or choose the standard prompt." : "The chosen prompt is not available. Choose another prompt.");
      return;
    }
    const started = ++revision.current;
    setError("");
    setBusy(true);
    try {
      const built = await ep.buildPlan({
        paper: target,
        routes: [{ cli: chosen.cli, model: chosen.model, effort: chosen.effort }],
        prompt: usedPrompt ? { saved: usedPrompt } : undefined,
      });
      // Left the screen or changed an input meanwhile: drop this plan and stay.
      if (!mounted.current || started !== revision.current) {
        if (mounted.current) setBusy(false);
        return;
      }
      holdDraft(target, { draft: built, prompt: saved, papers: [target] });
      go({ screen: "paper", id: target, tab: "run" });
    } catch (e) {
      if (!mounted.current) return;
      setError(e instanceof Error ? e.message : "Could not build the plan.");
      setBusy(false);
    }
  };

  return (
    <div className="stage-layout">
      <section className="side-list" aria-labelledby="select-papers">
        <h2 id="select-papers">Select papers</h2>
        <ul>
          {selectable.map((p) => (
            <li key={p.digest}>
              <label title={paperLabel(p)}>
                <input type="checkbox" checked={checked.includes(p.digest)} onChange={() => toggle(p.digest)} /> {paperLabel(p)}
              </label>
            </li>
          ))}
        </ul>
        {papers.error && !papers.data && <p className="notice error">{papers.error.message}</p>}
      </section>
      <section className="plan-main">
        {running && (
          <p className="notice">
            Run <span className="mono">{shortRun(running.runId)}</span> is {running.state}. Progress is shown in the pipeline bar.
          </p>
        )}
        <h2>LLM execution plan</h2>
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
        {/* The slot keeps its height, so a second tick does not move the button. */}
        <div className="batch-slot">
          {batch && (
            <p className="notice attention" role="alert">
              we are currently working on batch input stability issue.
              <br />
              we only offer single paper pipeline now, no batch process.
              <br />
              thank you for your patience.
            </p>
          )}
        </div>
        <div className="actions">
          <button type="button" disabled={!chosen || busy || promptWaiting || !target || targetBusy} onClick={build}>
            Build plan
          </button>
        </div>
        {error && <p className="notice error">{error}</p>}
      </section>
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

export const modeLabel = { add: "Add", replace: "Replace" } as const;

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
