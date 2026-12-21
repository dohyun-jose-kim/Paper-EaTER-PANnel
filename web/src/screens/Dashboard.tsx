// Standalone Dashboard (#35): detailed pipeline stage overview and per-paper
// status matrix separating processing, confirmation, and persistence.
import * as ep from "../api/endpoints";
import type { PaperRecord } from "../api/types";
import { useDrafts } from "../lib/drafts";
import { href, PIPELINE_STAGES, shortId, useResource, type PaperTab, type PipelineStage } from "../lib/hooks";
import type { Selection } from "./Profiles";

const STAGE_LABEL: Record<PipelineStage, string> = {
  profile: "Profile",
  import: "Import",
  plan: "Plan",
  run: "Run",
  review: "Review",
  confirm: "Confirm",
  result: "Result",
};

function paperStage(p: PaperRecord): PipelineStage {
  const run = p.latestRun;
  if (!run) return "import";
  if (run.state === "draft") return "plan";
  if (["queued", "running", "change_paused", "interrupted"].includes(run.state)) return "run";
  if (run.state === "finished" && p.documentStatus && p.documentStatus !== "usable") return "review";
  if (run.state === "finished" && (p.reviewCounts?.unresolved ?? 0) > 0) return "review";
  return "result";
}

function nextTabFor(p: PaperRecord): { tab: PaperTab; label: string } {
  const st = paperStage(p);
  if (st === "review") return { tab: "review", label: "Open Review" };
  if (st === "result") return { tab: "result", label: "Open Result" };
  return { tab: "plan", label: "Open Plan" };
}

function processingText(p: PaperRecord): string {
  const run = p.latestRun;
  if (!run) return "No run yet";
  if (run.state === "draft") return "Draft only (not started)";
  if (run.state === "queued") return "Queued (1 whole-paper call)";
  if (run.state === "running") return "Running (1 whole-paper call)";
  if (run.state === "change_paused") return "Paused after CLI change";
  if (run.state === "interrupted") return "Interrupted";
  if (p.documentStatus && p.documentStatus !== "usable") return `Finished (${p.documentStatus})`;
  return "Finished (usable Markdown)";
}

function confirmationText(p: PaperRecord): string {
  const run = p.latestRun;
  if (!run) return "Plan not created";
  if (run.state === "draft") return "Plan not approved";
  if (run.state !== "finished") return "Plan approved";
  if (p.documentStatus && p.documentStatus !== "usable") return "Cannot approve";
  return (p.reviewCounts?.unresolved ?? 0) > 0 ? "Awaiting Yes at Confirm" : "Approved";
}

export function Dashboard({ selection, stage, paper }: { selection: Selection; stage?: PipelineStage; paper?: string }) {
  const papersRes = useResource(ep.papers, [selection.scope], ["paper", "run", "review", "changeset", "result"]);
  const lifeRes = useResource(ep.lifecycle, [selection.scope], ["lifecycle"]);
  const drafts = useDrafts();

  const papers = papersRes.data ?? [];
  const activeProfile = selection.enabled
    ? selection.profiles.find((p) => p.id === selection.active)?.name ?? "Active profile"
    : "Single workspace";

  const counts: Record<PipelineStage, number> = {
    profile: selection.enabled ? selection.profiles.length : 1,
    import: papers.length,
    plan: papers.filter((p) => !p.latestRun || p.latestRun.state === "draft").length,
    run: papers.filter((p) => p.latestRun && ["queued", "running", "change_paused", "interrupted"].includes(p.latestRun.state)).length,
    review: papers.filter((p) => paperStage(p) === "review").length,
    confirm: papers.filter(
      (p) => p.latestRun?.state === "finished" && (!p.documentStatus || p.documentStatus === "usable") && (p.reviewCounts?.unresolved ?? 0) > 0,
    ).length,
    result: papers.filter((p) => paperStage(p) === "result").length,
  };

  const filtered = papers.filter((p) => {
    if (paper && p.digest !== paper) return false;
    if (!stage || stage === "profile" || stage === "import") return true;
    if (stage === "confirm") {
      return p.latestRun?.state === "finished" && (!p.documentStatus || p.documentStatus === "usable") && (p.reviewCounts?.unresolved ?? 0) > 0;
    }
    return paperStage(p) === stage;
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
            <a key={st} className="stage-card" href={href({ screen: "dashboard", stage: st })} aria-pressed={stage === st}>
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
                <th scope="col">Processing</th>
                <th scope="col">Confirmation</th>
                <th scope="col">Persistence</th>
                <th scope="col">Action</th>
              </tr>
            </thead>
            <tbody>
              {filtered.map((p) => {
                const st = paperStage(p);
                const next = nextTabFor(p);
                const unsavedStages = Object.keys(drafts[p.digest]?.unsaved ?? {});
                const persistence =
                  unsavedStages.length > 0
                    ? `Unsaved changes (${unsavedStages.join(", ")})`
                    : st === "result"
                      ? "Result recorded"
                      : "Source saved";
                return (
                  <tr key={p.digest}>
                    <td>
                      <span className="mono meta">
                        PDF {shortId(p.sourceDigest || p.digest)} · {p.filename}
                      </span>
                      <a className="title-link" href={href({ screen: "paper", id: p.digest, tab: next.tab })}>
                        {p.title || p.filename}
                      </a>
                    </td>
                    <td>
                      <span className={"status " + (st === "review" ? "review" : st === "result" ? "reviewed" : "")}>{STAGE_LABEL[st]}</span>
                    </td>
                    <td>{processingText(p)}</td>
                    <td>{confirmationText(p)}</td>
                    <td className={unsavedStages.length > 0 ? "status review" : ""}>{persistence}</td>
                    <td>
                      <a className="button" href={href({ screen: "paper", id: p.digest, tab: next.tab })}>
                        {next.label}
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
