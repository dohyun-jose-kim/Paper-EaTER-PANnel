// Paper view: the stage name as title and one stage screen: Plan, Run, Review, Finalize or Done.
// The pipeline bar moves between stages (Plan U2, 2026-12-22): no tab row, no paper title line, no Library link.
import { useEffect } from "react";
import { postJSON } from "../api/client";
import * as ep from "../api/endpoints";
import { toReviewModel } from "../api/review";
import { go, href, useResource, useRoute, type PaperTab } from "../lib/hooks";
import { STAGE_LABEL } from "../lib/stages";
import { MetadataEditor } from "./Batch";
import { DoneTab } from "./DoneTab";
import { FinalizeTab } from "./FinalizeTab";
import { PlanTab } from "./Plan";
import { ReviewTab } from "./Review";
import { RunTab } from "./RunTab";
import { PaperDelete, PaperRuns } from "./Trash";

export function Paper({ id, tab }: { id: string; tab: PaperTab }) {
  const route = useRoute();
  const legacy = route.screen === "paper" ? route.legacy : undefined;
  const paper = useResource(() => ep.paper(id), [id], ["paper", "run", "review", "changeset", "result"]);
  const review = useResource(() => ep.review(id).then(toReviewModel), [id], ["run", "review", "changeset"]);
  const p = paper.data;
  const confirmed = p?.confirmed;

  // The old confirm route ends on Finalize when the result is confirmed, else on Review.
  useEffect(() => {
    if (legacy === "confirm" && p && p.digest === id) location.replace(href({ screen: "paper", id, tab: confirmed ? "finalize" : "review" }));
  }, [legacy, p?.digest, confirmed, id]);

  if (paper.error)
    return (
      <>
        <h1 className="stage-title">{STAGE_LABEL[tab]}</h1>
        <p className="notice error">{paper.error.message}</p>
        <button type="button" disabled={paper.loading} onClick={paper.reload}>
          Retry
        </button>
      </>
    );
  if (!p || legacy)
    return (
      <>
        <div className="paper-head stage-head">
          <h1 className="stage-title">{STAGE_LABEL[tab]}</h1>
        </div>
        <p className="muted">Loading…</p>
      </>
    );
  return (
    <>
      <div className="paper-head stage-head">
        <h1 className="stage-title">{STAGE_LABEL[tab]}</h1>
        {p.catalogId && (
          <details className="paper-manage">
            <summary>
              Paper management{p.runs.length > 0 ? ` · ${p.runs.length} ${p.runs.length === 1 ? "run" : "runs"}` : ""}
            </summary>
            <div className="paper-manage-body">
              <div className="actions">
                <button
                  type="button"
                  onClick={async () => {
                    if (confirm("Remove this paper from the current profile’s library? The shared original is retained.")) {
                      await postJSON("/api/library/unlink", { entry: p.digest });
                      go({ screen: "library" });
                    }
                  }}
                >
                  Unlink from this profile
                </button>
                <PaperDelete paper={p} done={() => go({ screen: "library" })} />
              </div>
              {/* The Done tab lists the runs itself. */}
              {tab !== "done" && <PaperRuns paper={p} reload={paper.reload} />}
              {p.metadata && <MetadataEditor paper={p.catalogId} metadata={p.metadata} reload={paper.reload} />}
            </div>
          </details>
        )}
      </div>
      {tab === "plan" && <PlanTab key={p.digest} paper={p} />}
      {tab === "run" && <RunTab key={p.digest} paper={p} />}
      {tab === "review" && <ReviewTab key={p.digest} paper={p} review={review} />}
      {tab === "finalize" && <FinalizeTab key={p.digest} paper={p} />}
      {tab === "done" && <DoneTab key={p.digest} paper={p} reload={paper.reload} />}
    </>
  );
}
