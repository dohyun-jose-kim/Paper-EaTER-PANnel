// Persistent compact pipeline diagram (#35):
// Profile -> Import -> Plan -> Run -> Review -> Confirm -> Result (Confirmed 2026-12-21).
// Shows per-paper counts, viewed stage, active work, confirmation, and persistence state.
// Selecting a stage opens the standalone Dashboard focused on that stage without running work.
import * as ep from "../api/endpoints";
import { useDrafts } from "../lib/drafts";
import { href, PIPELINE_STAGES, useResource, type PipelineStage, type Route } from "../lib/hooks";
import type { Selection } from "../screens/Profiles";

const STAGE_LABELS: Record<PipelineStage, string> = {
  profile: "Profile",
  import: "Import",
  plan: "Plan",
  run: "Run",
  review: "Review",
  confirm: "Confirm",
  result: "Result",
};

function currentStageForRoute(route: Route): PipelineStage | undefined {
  if (route.screen === "import") return "import";
  if (route.screen === "dashboard") return route.stage;
  if (route.screen === "paper") return route.tab;
  return undefined;
}

export function PipelineBar({ selection, route }: { selection: Selection; route: Route }) {
  const papersRes = useResource(ep.papers, [selection.scope], ["paper", "run", "review", "changeset", "result"]);
  const paperId = route.screen === "paper" ? route.id : undefined;
  const activePaperRes = useResource(paperId ? () => ep.paper(paperId) : null, [paperId, selection.scope], ["paper", "run", "review", "changeset", "result"]);
  const activeResultRes = useResource(paperId ? () => ep.result(paperId) : null, [paperId, selection.scope], ["result", "changeset"]);
  const drafts = useDrafts();

  const papers = papersRes.data ?? [];
  const activeProfile = selection.enabled
    ? selection.profiles.find((p) => p.id === selection.active)?.name ?? "Active"
    : "Workspace";
  const viewedStage = currentStageForRoute(route);

  const runningCount = papers.filter((p) => p.latestRun && ["queued", "running"].includes(p.latestRun.state)).length;
  const pausedCount = papers.filter((p) => p.latestRun?.state === "change_paused").length;
  const draftCount = papers.filter((p) => p.latestRun?.state === "draft").length;
  const waitingReviewCount = papers.filter(
    (p) => p.latestRun?.state === "finished" && (!p.documentStatus || p.documentStatus === "usable") && (p.reviewCounts?.unresolved ?? 0) > 0,
  ).length;
  const reviewedCount = papers.filter(
    (p) => p.latestRun?.state === "finished" && (!p.documentStatus || p.documentStatus === "usable") && (p.reviewCounts?.unresolved ?? 0) === 0,
  ).length;
  const failedCount = papers.filter(
    (p) => p.latestRun?.state === "interrupted" || (p.latestRun?.state === "finished" && p.documentStatus && p.documentStatus !== "usable"),
  ).length;

  const anyUnsaved = (stage: "plan" | "review" | "confirm" | "result") =>
    paperId ? !!drafts[paperId]?.unsaved[stage] : Object.values(drafts).some((d) => d.unsaved[stage]);

  function describe(stage: PipelineStage): { text: string; state: "idle" | "active" | "attention" | "error" } {
    if (stage === "profile") {
      return { text: activeProfile, state: "idle" };
    }
    if (paperId && activePaperRes.data) {
      const p = activePaperRes.data;
      const run = p.latestRun;
      const res = activeResultRes.data;
      switch (stage) {
        case "import":
          return { text: `Saved · ${p.pages} ${p.pages === 1 ? "page" : "pages"}`, state: "idle" };
        case "plan":
          if (anyUnsaved("plan")) return { text: "Unsaved draft", state: "attention" };
          if (!run) return { text: "No plan yet", state: "idle" };
          if (run.state === "draft") return { text: "Draft not approved", state: "attention" };
          return { text: "Approved · 1 call", state: "idle" };
        case "run":
          if (!run || run.state === "draft") return { text: "Not started", state: "idle" };
          if (run.state === "change_paused") return { text: "Paused: CLI changed", state: "attention" };
          if (run.state === "queued" || run.state === "running") return { text: "Running", state: "active" };
          if (run.state === "interrupted") return { text: "Interrupted", state: "error" };
          if (p.documentStatus && p.documentStatus !== "usable") return { text: "No usable result", state: "error" };
          return { text: "Finished", state: "idle" };
        case "review":
          if (anyUnsaved("review")) return { text: "Unsaved edit", state: "attention" };
          if (!run || run.state !== "finished") return { text: "Awaiting run", state: "idle" };
          if (p.documentStatus && p.documentStatus !== "usable") return { text: "No usable result", state: "error" };
          return (p.reviewCounts?.unresolved ?? 0) > 0
            ? { text: "Open for review", state: "attention" }
            : { text: "Reviewed", state: "idle" };
        case "confirm":
          if (anyUnsaved("confirm")) return { text: "Unsaved name edit", state: "attention" };
          if (res?.current) return { text: "Approved", state: "idle" };
          if (run?.state === "finished" && (!p.documentStatus || p.documentStatus === "usable")) {
            return { text: "Awaiting Yes", state: "attention" };
          }
          return { text: "Not ready", state: "idle" };
        case "result":
          if (res?.pending) return { text: `Apply incomplete (${res.pending.remaining})`, state: "attention" };
          if (anyUnsaved("result")) return { text: "Unsaved name edit", state: "attention" };
          if (res?.current) return { text: `Written · rev ${res.current.revision}`, state: "idle" };
          return { text: "None written", state: "idle" };
      }
    }

    // Aggregate workspace view (empty state before file selection, per-paper counts after)
    if (papers.length === 0) {
      return { text: stage === "import" ? "0 papers · Select PDF" : "Empty", state: "idle" };
    }
    switch (stage) {
      case "import":
        return { text: `${papers.length} ${papers.length === 1 ? "paper" : "papers"} saved`, state: "idle" };
      case "plan":
        if (anyUnsaved("plan")) return { text: "Unsaved draft", state: "attention" };
        return draftCount > 0 ? { text: `${draftCount} unapproved`, state: "attention" } : { text: "Ready", state: "idle" };
      case "run":
        if (pausedCount > 0) return { text: `${pausedCount} paused`, state: "attention" };
        if (runningCount > 0) return { text: `${runningCount} running`, state: "active" };
        if (failedCount > 0) return { text: `${failedCount} failed`, state: "error" };
        return { text: "Idle", state: "idle" };
      case "review":
        if (anyUnsaved("review")) return { text: "Unsaved edit", state: "attention" };
        return waitingReviewCount > 0
          ? { text: `${waitingReviewCount} waiting`, state: "attention" }
          : { text: "0 waiting", state: "idle" };
      case "confirm":
        if (anyUnsaved("confirm")) return { text: "Unsaved edit", state: "attention" };
        return waitingReviewCount > 0 ? { text: `${waitingReviewCount} open`, state: "attention" } : { text: `${reviewedCount} approved`, state: "idle" };
      case "result":
        if (anyUnsaved("result")) return { text: "Unsaved edit", state: "attention" };
        return { text: `${reviewedCount} complete`, state: "idle" };
    }
  }

  return (
    <nav className="pipeline-band" aria-label="Compact pipeline diagram">
      <div className="pipeline-row">
        {PIPELINE_STAGES.map((stage, i) => {
          const info = describe(stage);
          const isCurrent = viewedStage === stage;
          return (
            <span key={stage} style={{ display: "contents" }}>
              {i > 0 && (
                <span className="pipeline-arrow" aria-hidden="true">
                  →
                </span>
              )}
              <a
                className="pipeline-node"
                href={href({ screen: "dashboard", stage, paper: paperId })}
                data-state={info.state}
                aria-current={isCurrent ? "step" : undefined}
              >
                <strong>
                  {STAGE_LABELS[stage]}
                  {isCurrent ? " · Viewing" : ""}
                </strong>
                <span>{info.text}</span>
              </a>
            </span>
          );
        })}
      </div>
    </nav>
  );
}
