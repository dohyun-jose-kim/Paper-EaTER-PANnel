// Paper view: header and the tabs Plan · Run · Review · Finalize · Done.
import { useEffect } from "react";
import { postJSON } from "../api/client";
import * as ep from "../api/endpoints";
import { toReviewModel } from "../api/review";
import { go, href, shortId, useResource, useRoute, type PaperTab } from "../lib/hooks";
import { paperState } from "./Library";
import { MetadataEditor } from "./Batch";
import { DoneTab } from "./DoneTab";
import { FinalizeTab } from "./FinalizeTab";
import { PlanTab } from "./Plan";
import { ReviewTab, latestDocument } from "./Review";
import { RunTab } from "./RunTab";
import { PaperDelete, PaperRuns } from "./Trash";

const TABS: { tab: PaperTab; label: string }[] = [
  { tab: "plan", label: "Plan" },
  { tab: "run", label: "Run" },
  { tab: "review", label: "Review" },
  { tab: "finalize", label: "Finalize" },
  { tab: "done", label: "Done" },
];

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
        <a className="back" href="#/library">
          Library
        </a>
        <p className="notice error">{paper.error.message}</p>
        <button type="button" disabled={paper.loading} onClick={paper.reload}>
          Retry
        </button>
      </>
    );
  if (!p || legacy) return <p className="muted">Loading…</p>;
  const doc = latestDocument(review.data);
  const open = (review.data?.items.filter((i) => !i.resolved).length ?? 0) + (doc?.status === "usable" && !doc.approved && !p.confirmed ? 1 : 0);
  const st = paperState(p);
  return (
    <>
      <div className="paper-head">
        <div className="paper-head-main">
          <a className="back" href="#/library">
            Library
          </a>
          <h1>{p.title || p.filename}</h1>
          <div className="metadata">
            <span className={"status " + st.key}>{st.text}</span>
            <span className="mono">{p.filename}</span>
            <span>
              <span className="mono">{p.pages}</span> {p.pages === 1 ? "page" : "pages"}
            </span>
            {p.role && <span>{p.role === "supplement" ? "Supplement" : "Main paper"}</span>}
            <span className="mono" title={p.sourceDigest || p.digest}>
              PDF {shortId(p.sourceDigest || p.digest)}
            </span>
          </div>
        </div>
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
      <nav className="tabs">
        {TABS.map((t) => (
          <a key={t.tab} href={href({ screen: "paper", id, tab: t.tab })} aria-current={t.tab === tab ? "page" : undefined}>
            {t.label}
            {t.tab === "review" &&
              (review.error ? <span title="Unresolved count unknown"> (unknown)</span> : open > 0 && <span className="mono"> {open}</span>)}
          </a>
        ))}
      </nav>
      {tab === "plan" && <PlanTab key={p.digest} paper={p} onApproved={paper.reload} />}
      {tab === "run" && <RunTab key={p.digest} paper={p} />}
      {tab === "review" && <ReviewTab key={p.digest} paper={p} review={review} />}
      {tab === "finalize" && <FinalizeTab key={p.digest} paper={p} />}
      {tab === "done" && <DoneTab key={p.digest} paper={p} reload={paper.reload} />}
    </>
  );
}
