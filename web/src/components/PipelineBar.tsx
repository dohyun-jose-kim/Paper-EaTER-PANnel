// Pipeline bar: seven boxes Profile → Import → Plan → Run → Review → Finalize → Done.
// Colours (Confirmed 2026-12-21): ink on Gold marks the current stage of the open
// paper; with no paper open the frontier rule marks the furthest stage any paper
// of the profile has reached. An outer ink ring marks the viewed stage. A stopped
// stage (status error) gets a solid warning fill. A click opens the context of
// the stage. Status text comes from PaperRecord.stage/status.
import * as ep from "../api/endpoints";
import type { PaperRecord, StageStatus } from "../api/types";
import { useDrafts } from "../lib/drafts";
import { href, PIPELINE_STAGES, useResource, type PipelineStage, type Route } from "../lib/hooks";
import { usePapers } from "../lib/papers";
import { STAGE_LABEL, stageRank, worstStatus } from "../lib/stages";
import type { Selection } from "../screens/Profiles";

const EVENTS = ["paper", "run", "review", "changeset", "result"];
const NONE = "—";

function viewedStage(route: Route): PipelineStage | undefined {
  if (route.screen === "paper") return route.tab;
  if (route.screen === "import") return "import";
  if (route.screen === "dashboard") return route.stage;
  return undefined;
}

type Box = { text: string; mark: boolean; status?: StageStatus };

export function PipelineBar({ selection, route }: { selection: Selection; route: Route }) {
  const papersRes = usePapers();
  const paperId = route.screen === "paper" ? route.id : undefined;
  const detailRes = useResource(paperId ? () => ep.paper(paperId) : null, [paperId, selection.scope], EVENTS);
  const drafts = useDrafts();

  const papers = papersRes.data ?? [];
  const open: PaperRecord | undefined = paperId ? (detailRes.data ?? papers.find((p) => p.digest === paperId)) : undefined;
  const profileName = selection.enabled ? (selection.profiles.find((p) => p.id === selection.active)?.name ?? "") : "Workspace";
  const viewed = viewedStage(route);

  function box(stage: PipelineStage): Box {
    if (stage === "profile") {
      // The frontier is Profile while the workspace has no paper.
      return { text: profileName, mark: !open && papers.length === 0 };
    }
    const unsaved = (stage === "plan" || stage === "review") && (paperId ? !!drafts[paperId]?.unsaved[stage] : Object.values(drafts).some((d) => d.unsaved[stage]));
    if (open) {
      const cur = open.stage || "import";
      const r = stageRank(stage);
      const c = stageRank(cur);
      const status = open.status || undefined;
      if (r === c) return { text: unsaved ? "unsaved" : (status ?? NONE), mark: true, status };
      return { text: unsaved ? "unsaved" : r < c ? "done" : NONE, mark: false };
    }
    // Workspace view: the papers that sit at this stage, and the frontier.
    const front = Math.max(...papers.map((p) => stageRank(p.stage || "import")), 0);
    const here = papers.filter((p) => (p.stage || "import") === stage);
    const worst = worstStatus(here.map((p) => p.status));
    const text = unsaved ? "unsaved" : worst ? `${here.length} ${worst}` : NONE;
    return { text, mark: papers.length > 0 && stageRank(stage) === front, status: worst || undefined };
  }

  function target(stage: PipelineStage): string {
    if (stage === "profile") return href({ screen: "home" });
    if (stage === "import") return href({ screen: "import" });
    if (paperId) return href({ screen: "paper", id: paperId, tab: stage });
    return href({ screen: "dashboard", stage });
  }

  return (
    <nav className="stage-bar" aria-label="Pipeline">
      <ol className="stage-row">
        {PIPELINE_STAGES.map((stage) => {
          const b = box(stage);
          const error = b.status === "error";
          return (
            <li key={stage}>
              <a
                className="stage-box"
                href={target(stage)}
                data-mark={b.mark || undefined}
                data-error={error || undefined}
                aria-current={viewed === stage ? "page" : undefined}
                title={`${STAGE_LABEL[stage]}: ${b.text}`}
              >
                <strong>{STAGE_LABEL[stage]}</strong>
                <span>{b.text}</span>
              </a>
            </li>
          );
        })}
      </ol>
    </nav>
  );
}
