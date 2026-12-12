// Paper view: header, tabs (Plan · Review · Confirm · Result), and the
// Confirm and Result tabs.
import { useState } from "react";
import { ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import { toReviewModel, type ReviewModel } from "../api/review";
import type { ConfirmResult, PaperDetail, Preview } from "../api/types";
import { go, href, shortId, useResource, type PaperTab } from "../lib/hooks";
import { stateText } from "./Library";
import { PlanTab } from "./Plan";
import { ReviewTab } from "./Review";

const TABS: { tab: PaperTab; label: string }[] = [
  { tab: "plan", label: "Plan" },
  { tab: "review", label: "Review" },
  { tab: "confirm", label: "Confirm" },
  { tab: "result", label: "Result" },
];

export function Paper({ id, tab }: { id: string; tab: PaperTab }) {
  const paper = useResource(() => ep.paper(id), [id], ["paper", "run", "review", "changeset"]);
  const review = useResource(() => ep.review(id).then(toReviewModel), [id], ["run", "review"]);
  const p = paper.data;

  if (paper.error)
    return (
      <>
        <a className="back" href="#/">
          Library
        </a>
        <p className="notice error">{paper.error.message}</p>
      </>
    );
  if (!p) return <p className="muted">Loading…</p>;
  const open = review.data?.items.filter((i) => !i.response).length ?? 0;
  return (
    <>
      <a className="back" href="#/">
        Library
      </a>
      <h1>{p.title || p.filename}</h1>
      <div className="metadata">
        <span className={"status " + p.state}>{stateText(p)}</span>
        <span className="mono">{p.filename}</span>
        <span>
          <span className="mono">{p.pages}</span> pages
        </span>
        <span className="mono" title={p.id}>
          {shortId(p.id)}
        </span>
      </div>
      <nav className="tabs">
        {TABS.map((t) => (
          <a key={t.tab} href={href({ screen: "paper", id, tab: t.tab })} aria-current={t.tab === tab ? "page" : undefined}>
            {t.label}
            {t.tab === "review" && open > 0 && <span className="mono"> {open}</span>}
          </a>
        ))}
      </nav>
      {tab === "plan" && <PlanTab paper={p} onApproved={paper.reload} />}
      {tab === "review" && <ReviewTab paper={p} snapshot={review.data} reload={review.reload} />}
      {tab === "confirm" && <ConfirmTab paper={p} snapshot={review.data} />}
      {tab === "result" && <ResultTab />}
    </>
  );
}

function ConfirmTab({ paper, snapshot }: { paper: PaperDetail; snapshot: ReviewModel | undefined }) {
  const [preview, setPreview] = useState<Preview>();
  const [result, setResult] = useState<ConfirmResult>();
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const prepare = async () => {
    setError("");
    setResult(undefined);
    setBusy(true);
    try {
      setPreview(await ep.preview(paper.id));
    } catch (e) {
      setError(e instanceof Error ? e.message : "Could not prepare the change set.");
    } finally {
      setBusy(false);
    }
  };

  const decide = async (decision: "yes" | "no") => {
    if (!preview) return;
    setError("");
    setBusy(true);
    try {
      const r = await ep.confirm(preview.previewId, preview.digest, decision);
      if (decision === "no") go({ screen: "paper", id: paper.id, tab: "review" });
      else setResult(r);
    } catch (e) {
      if (e instanceof ApiError && e.conflict) {
        setPreview(undefined);
        setError("The review changed after this change set was prepared. Prepare it again and check the changes.");
      } else setError(e instanceof Error ? e.message : "Could not record the decision.");
    } finally {
      setBusy(false);
    }
  };

  const open = snapshot?.items.filter((i) => !i.response).length ?? 0;
  return (
    <section className="panel">
      <h2>Confirm change set</h2>
      {!preview && !result && (
        <>
          <p>The app prepares the change set from your responses. You then answer Yes or No.</p>
          {open > 0 && (
            <p className="notice attention">
              <span className="mono">{open}</span> review items have no response yet.
            </p>
          )}
          <button type="button" disabled={busy} onClick={prepare}>
            Prepare change set
          </button>
        </>
      )}
      {preview && !result && (
        <>
          {preview.changes.length ? (
            <table>
              <thead>
                <tr>
                  <th scope="col">Item</th>
                  <th scope="col" className="num">
                    Page
                  </th>
                  <th scope="col">Current</th>
                  <th scope="col">Proposed</th>
                </tr>
              </thead>
              <tbody>
                {preview.changes.map((c) => (
                  <tr key={c.item}>
                    <td>{c.label}</td>
                    <td className="num mono">{c.page}</td>
                    <td>{c.current ?? <span className="muted">—</span>}</td>
                    <td>{c.proposed}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          ) : (
            <p>No content changes.</p>
          )}
          {preview.unresolved.length > 0 && (
            <p className="notice attention">
              <span className="mono">{preview.unresolved.length}</span> items stay unresolved and are recorded as such.
            </p>
          )}
          <p className="meta">
            Change set <span className="mono">{preview.digest.slice(0, 16)}</span>
          </p>
          <p>Approve this change set?</p>
          <div className="actions">
            <button type="button" disabled={busy} onClick={() => decide("yes")}>
              Yes, approve
            </button>
            <button type="button" disabled={busy} onClick={() => decide("no")}>
              No, return to review
            </button>
          </div>
          <p className="meta">No keeps your selections. Yes records the approval; this version does not write result files yet.</p>
        </>
      )}
      {result && (
        <p className="notice">
          Approved. Record <span className="mono">{result.approvalId?.slice(0, 16)}</span> is stored. Apply is not available in this version.
        </p>
      )}
      {error && <p className="notice error">{error}</p>}
    </section>
  );
}

function ResultTab() {
  return (
    <section className="panel">
      <h2>Result</h2>
      <p>Apply is not available in this version. Approved change sets are recorded and wait for Apply.</p>
    </section>
  );
}
