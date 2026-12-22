// Standalone Dashboard (#35): stage cards and the per-paper list. Stage and
// status come from the backend (GET /api/papers); the UI computes no stage.
import * as ep from "../api/endpoints";
import { useDrafts } from "../lib/drafts";
import { href, PIPELINE_STAGES, shortId, useResource, type PipelineStage } from "../lib/hooks";
import { STAGE_LABEL, tabForStage } from "../lib/stages";
import type { Selection } from "./Profiles";

const NONE = "—";

export function Dashboard({ selection, stage, paper }: { selection: Selection; stage?: PipelineStage; paper?: string }) {
  const papersRes = useResource(ep.papers, [selection.scope], ["paper", "run", "review", "changeset", "result"]);
  const lifeRes = useResource(ep.lifecycle, [selection.scope], ["lifecycle"]);
  const drafts = useDrafts();

  const papers = papersRes.data ?? [];
  const activeProfile = selection.enabled
    ? selection.profiles.find((p) => p.id === selection.active)?.name ?? "Active profile"
    : "Single workspace";

  const stageOf = (p: { stage: string }) => p.stage || "import";
  const counts = Object.fromEntries(PIPELINE_STAGES.map((st) => [st, papers.filter((p) => stageOf(p) === st).length])) as Record<PipelineStage, number>;
  counts.profile = selection.enabled ? selection.profiles.length : 1;

  // Done lists only finished papers; every other stage lists the papers at that stage.
  const filtered = papers.filter((p) => {
    if (paper && p.digest !== paper) return false;
    if (!stage || stage === "profile") return true;
    return stageOf(p) === stage;
  });

  const life = lifeRes.data;

  return (
    <>
      <div className="heading">
        <div>
          <h1>Dashboard</h1>
          <div className="metadata">
            <span>
              Profile: <strong className="mono">{activeProfile}</strong>
            </span>
            <span>
              <span className="mono">{papers.length}</span> {papers.length === 1 ? "paper" : "papers"}
            </span>
            {stage && (
              <span>
                Focused stage: <strong>{STAGE_LABEL[stage]}</strong>
              </span>
            )}
          </div>
        </div>
        <div className="actions">
          {(stage || paper) && (
            <a className="button" href="#/dashboard">
              Show all stages
            </a>
          )}
          <a className="button primary" href="#/import">
            Import paper
          </a>
        </div>
      </div>

      {life && (life.callsPaused > 0 || life.reviewsWaiting > 0) && (
        <div className="notice attention" role="status">
          <strong>Action needed:</strong>{" "}
          {life.callsPaused > 0 && (
            <>
              <a href="#/attention/pauses">
                {life.callsPaused} {life.callsPaused === 1 ? "call" : "calls"} paused after a CLI change
              </a>
              {life.reviewsWaiting > 0 ? " · " : ""}
            </>
          )}
          {life.reviewsWaiting > 0 && (
            <a href="#/attention/reviews">
              {life.reviewsWaiting} {life.reviewsWaiting === 1 ? "item" : "items"} waiting for your review
            </a>
          )}
        </div>
      )}

      <div className="stage-cards" role="group" aria-label="Pipeline stages">
        {PIPELINE_STAGES.map((st) => {
          const unit = st === "profile" ? (counts[st] === 1 ? "profile" : "profiles") : counts[st] === 1 ? "paper" : "papers";
          return (
            <a key={st} className="stage-card" href={st === "profile" ? "#/home" : href({ screen: "dashboard", stage: st })} aria-pressed={stage === st}>
              <strong>{STAGE_LABEL[st]}</strong>
              <span className="stage-count mono">{counts[st]}</span>
              <span className="meta">{unit}</span>
            </a>
          );
        })}
      </div>

      {papersRes.error && <p className="notice error">{papersRes.error.message}</p>}
      {papers.length === 0 ? (
        <div className="notice">
          <p>No papers in this profile yet. Import a PDF to start the pipeline.</p>
        </div>
      ) : filtered.length === 0 ? (
        <p className="muted">
          No papers are currently in {stage ? STAGE_LABEL[stage] : "this filter"}. <a href="#/dashboard">Show all papers</a>
        </p>
      ) : (
        <div className="table-scroll">
          <table>
            <thead>
              <tr>
                <th scope="col">Paper</th>
                <th scope="col">Stage</th>
                <th scope="col">Status</th>
                <th scope="col">Persistence</th>
                <th scope="col">Action</th>
              </tr>
            </thead>
            <tbody>
              {filtered.map((p) => {
                const st = stageOf(p) as PipelineStage;
                const tab = tabForStage(p.stage);
                const unsavedStages = Object.keys(drafts[p.digest]?.unsaved ?? {});
                const persistence =
                  unsavedStages.length > 0 ? `Unsaved changes (${unsavedStages.join(", ")})` : p.current ? "Result written" : "Source saved";
                const cls = { error: "failed", running: "", waiting: "review", done: "reviewed" }[p.status || "running"];
                return (
                  <tr key={p.digest}>
                    <td>
                      <span className="mono meta">
                        PDF {shortId(p.sourceDigest || p.digest)} · {p.filename}
                      </span>
                      <a className="title-link" href={href({ screen: "paper", id: p.digest, tab })}>
                        {p.title || p.filename}
                      </a>
                    </td>
                    <td>
                      {STAGE_LABEL[st]}
                    </td>
                    <td>
                      <span className={"status " + cls}>{p.status || NONE}</span>
                    </td>
                    <td className={unsavedStages.length > 0 ? "status review" : ""}>{persistence}</td>
                    <td>
                      <a className="button" href={href({ screen: "paper", id: p.digest, tab })}>
                        Open {STAGE_LABEL[tab]}
                      </a>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </>
  );
}
