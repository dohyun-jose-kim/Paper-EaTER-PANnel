// Paper view: header, tabs (Plan · Review · Confirm · Result), and the
// Confirm and Result tabs.
import { useEffect, useState } from "react";
import { getJSON, postJSON, ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import { toReviewModel, type DocumentView, type ReviewModel } from "../api/review";
import type { Bibliography, ChangeBasis, ConfirmResult, PaperDetail, Preview } from "../api/types";
import { go, href, shortId, useResource, type PaperTab, type Resource } from "../lib/hooks";
import { paperState } from "./Library";
import { MetadataEditor } from "./Batch";
import { PlanTab } from "./Plan";
import { ReviewLoadError, ReviewTab } from "./Review";

const TABS: { tab: PaperTab; label: string }[] = [
  { tab: "plan", label: "Plan" },
  { tab: "review", label: "Review" },
  { tab: "confirm", label: "Confirm" },
  { tab: "result", label: "Result" },
];

/** latestDocument is the Markdown result of the latest approved run. Only this result can be approved. */
function latestDocument(review?: ReviewModel): DocumentView | undefined {
  return review?.documents.find((d) => d.runId === review.runs[review.runs.length - 1]);
}

export function Paper({ id, tab }: { id: string; tab: PaperTab }) {
  const paper = useResource(() => ep.paper(id), [id], ["paper", "run", "review", "changeset"]);
  const review = useResource(() => ep.review(id).then(toReviewModel), [id], ["run", "review", "changeset"]);
  const p = paper.data;

  if (paper.error)
    return (
      <>
        <a className="back" href="#/">
          Library
        </a>
        <p className="notice error">{paper.error.message}</p>
        <button type="button" disabled={paper.loading} onClick={paper.reload}>
          Retry
        </button>
      </>
    );
  if (!p) return <p className="muted">Loading…</p>;
  const doc = latestDocument(review.data);
  const open = (review.data?.items.filter((i) => !i.resolved).length ?? 0) + (doc?.status === "usable" && !doc.approved ? 1 : 0);
  const st = paperState(p);
  return (
    <>
      <a className="back" href="#/">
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
          {shortId(p.sourceDigest || p.digest)}
        </span>
      </div>
      {p.catalogId && (
        <button
          onClick={async () => {
            if (confirm("Remove this paper from the current profile’s library? The shared original is retained.")) {
              await postJSON("/api/library/unlink", { entry: p.digest });
              go({ screen: "library" });
            }
          }}
        >
          Unlink from this profile
        </button>
      )}
      {p.catalogId && p.metadata && <MetadataEditor paper={p.catalogId} metadata={p.metadata} reload={paper.reload} />}
      <nav className="tabs">
        {TABS.map((t) => (
          <a key={t.tab} href={href({ screen: "paper", id, tab: t.tab })} aria-current={t.tab === tab ? "page" : undefined}>
            {t.label}
            {t.tab === "review" &&
              (review.error ? <span title="Unresolved count unknown"> (unknown)</span> : open > 0 && <span className="mono"> {open}</span>)}
          </a>
        ))}
      </nav>
      {tab === "plan" && <PlanTab paper={p} onApproved={paper.reload} />}
      {tab === "review" && <ReviewTab paper={p} review={review} />}
      {tab === "confirm" && <ConfirmTab paper={p} review={review} />}
      {tab === "result" && <ResultTab />}
    </>
  );
}

const basisLabel: Record<string, string> = {
  selected: "Your selection",
  edited: "Your edit",
  "majority-after-judgment": "Majority formed by your same judgment",
  "majority-fallback": "Override: majority agreement",
  "query1-fallback": "Override: query 1 (arbitrary fallback)",
  "first-usable-fallback": "Override: first usable output (arbitrary fallback)",
  "absence-acknowledged": "Missing output acknowledged",
};
const label = (b: ChangeBasis) => basisLabel[b] ?? b;

function ConfirmTab({ paper, review }: { paper: PaperDetail; review: Resource<ReviewModel> }) {
  const [preview, setPreview] = useState<Preview>();
  const [result, setResult] = useState<ConfirmResult>();
  const [override, setOverride] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const history = useResource(
    paper.catalogId ? () => getJSON<Preview[] | null>("/api/papers/" + paper.digest + "/approvals") : null,
    [paper.digest],
    ["changeset"],
  );
  const run = [...paper.runs].reverse().find((r) => r.state === "finished");
  // Undefined while the snapshot is missing or stale: the count is unknown, not zero.
  const open = review.error ? undefined : review.data?.items.filter((i) => !i.resolved && i.runId === run?.runId).length;

  const doc = latestDocument(review.data);
  // A newer run replaces the prepared change set and its result.
  useEffect(() => {
    setPreview(undefined);
    setResult(undefined);
  }, [doc?.callId]);

  const prepare = async (runId: string, override = false) => {
    setError("");
    setResult(undefined);
    setBusy(true);
    try {
      setPreview(await ep.preview({ paper: paper.digest, run: runId, override: override || undefined }));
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
      if (decision === "no") go({ screen: "paper", id: paper.digest, tab: "review" });
      else setResult(r);
    } catch (e) {
      if (e instanceof ApiError && e.conflict) {
        setPreview(undefined);
        setError(
          (e.body as { error?: string })?.error === "review incomplete"
            ? "Some items are still unresolved. Resolve them, or prepare the change set again with the pending override."
            : "The review changed after this change set was prepared. Prepare it again and check the changes.",
        );
      } else setError(e instanceof Error ? e.message : "Could not record the decision.");
    } finally {
      setBusy(false);
    }
  };

  const recorded = !!history.data?.length && (
    <details>
      <summary>Recorded approvals ({history.data.length})</summary>
      {history.data.map((d) => (
        <div key={d.previewId}>
          <p>
            Change set {shortId(d.digest)} ·{" "}
            {d.bibliography
              ? d.bibliography.title.value + " · " + (d.bibliography.journal.value || "Unknown journal")
              : "Bibliographic snapshot unavailable"}
          </p>
          <ul>
            {d.document && (
              <li>
                Whole Markdown result <span className="mono">{shortId(d.document.digest)}</span>
              </li>
            )}
            {d.changes?.map((c) => (
              <li key={c.item}>
                Page {c.page} · {label(c.basis)} · {c.proposed ?? "Missing output acknowledged"}
              </li>
            ))}
          </ul>
        </div>
      ))}
    </details>
  );

  if (doc)
    return (
      <section className="panel">
        <h2>Confirm Markdown result</h2>
        <ReviewLoadError review={review}>The result below is from the last successful load and can be out of date.</ReviewLoadError>
        {recorded}
        <p className="meta">
          Run <span className="mono">{doc.runId.slice(-8)}</span>
          {doc.digest && (
            <>
              {" "}
              · Markdown <span className="mono">{shortId(doc.digest)}</span>
            </>
          )}
        </p>
        {doc.status === "running" ? (
          <p>The run has not finished. You can approve its Markdown result after it finishes.</p>
        ) : doc.status !== "usable" ? (
          <p className="notice error">
            This run has no usable Markdown result{doc.reason ? ": " + doc.reason : "."} Run the paper again from the{" "}
            <a href={href({ screen: "paper", id: paper.digest, tab: "plan" })}>Plan</a> tab.
          </p>
        ) : doc.approved || result ? (
          <p className="notice">The whole Markdown result is approved and recorded. Apply is not available in this version.</p>
        ) : (
          <>
            <p>
              This approval covers the whole Markdown result of this run. Read it in{" "}
              <a href={href({ screen: "paper", id: paper.digest, tab: "review" })}>Review</a> first.
            </p>
            {!preview ? (
              <div className="actions">
                <button type="button" disabled={busy || !!review.error} onClick={() => prepare(doc.runId)}>
                  Prepare change set
                </button>
              </div>
            ) : (
              <>
                {preview.bibliography && <BibliographyLine value={preview.bibliography} />}
                <p className="meta">
                  Change set <span className="mono">{preview.digest.slice(0, 16)}</span>
                </p>
                <p>Approve the whole Markdown result?</p>
                <Decision busy={busy} decide={decide} />
                <p className="meta">
                  No leaves the result open. Yes records the approval; this version does not write result files yet.
                </p>
              </>
            )}
          </>
        )}
        {error && <p className="notice error">{error}</p>}
      </section>
    );
  if (!run)
    return (
      <section className="panel">
        <h2>Confirm change set</h2>
        <p>No finished run yet. The change set is prepared from a finished run and your responses.</p>
      </section>
    );
  return (
    <section className="panel">
      <h2>Confirm change set</h2>
      {!result && (
        <ReviewLoadError review={review}>
          The number of unresolved items is unknown. A change set can be prepared after a load succeeds.
        </ReviewLoadError>
      )}
      {recorded}
      {!preview && !result && (
        <>
          <p>
            The app prepares the change set for run <span className="mono">{run.runId.slice(-8)}</span> from your responses. You then answer Yes
            or No.
          </p>
          {open === undefined && !review.error && <p className="muted">Loading review…</p>}
          {!!open && (
            <>
              <p className="notice attention">
                <span className="mono">{open}</span> review items are unresolved. Resolving them first is recommended.
              </p>
              <label>
                <input type="checkbox" checked={override} onChange={(e) => setOverride(e.target.checked)} /> Proceed with unresolved items. For
                each one the app uses the strict-majority result; without a majority it uses query 1 (or the first usable call if query 1 has no
                output), which is an arbitrary fallback. Items where at most half of the planned calls produced usable output, or calls are still
                running, stay unresolved for your decision. Your own responses are never replaced.
              </label>
            </>
          )}
          <div className="actions">
            <button type="button" disabled={busy || open === undefined} onClick={() => prepare(run.runId, override)}>
              Prepare change set
            </button>
          </div>
        </>
      )}
      {preview && !result && (
        <>
          {preview.bibliography && <BibliographyLine value={preview.bibliography} />}
          {preview.changes?.length ? (
            <table>
              <thead>
                <tr>
                  <th scope="col" className="num">
                    Page
                  </th>
                  <th scope="col">Basis</th>
                  <th scope="col">Current</th>
                  <th scope="col">Proposed</th>
                </tr>
              </thead>
              <tbody>
                {preview.changes.map((c) => (
                  <tr key={c.item}>
                    <td className="num mono">{c.page}</td>
                    <td className={c.basis.endsWith("fallback") ? "status review" : ""}>
                      {label(c.basis)}
                      {c.warnings?.map((w) => (
                        <small key={w} className="meta block">
                          {w}
                        </small>
                      ))}
                    </td>
                    <td className="candidate-text">{c.current ?? <span className="muted">—</span>}</td>
                    <td className="candidate-text">{c.proposed ?? <span className="muted">(no text; missing output acknowledged)</span>}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          ) : (
            <p>No content changes.</p>
          )}
          {!!preview.warnings?.length && (
            <p className="notice attention">
              <span className="mono">{preview.warnings.length}</span> warnings. Each one is shown beside its change above.
            </p>
          )}
          {!!preview.unresolved?.length && (
            <div className="notice attention">
              <p>
                <span className="mono">{preview.unresolved.length}</span> items stay unresolved and are recorded as unresolved:
              </p>
              <ul>
                {preview.unresolved.map((u) => (
                  <li key={u.item}>
                    Page <span className="mono">{u.page}</span>: {u.reason}
                  </li>
                ))}
              </ul>
            </div>
          )}
          <p className="meta">
            Change set <span className="mono">{preview.digest.slice(0, 16)}</span>
          </p>
          <p>Approve this change set?</p>
          <Decision busy={busy} decide={decide} />
          <p className="meta">No keeps your selections. Yes records the approval; this version does not write result files yet.</p>
        </>
      )}
      {result && (
        <p className="notice">
          Approved and recorded (change set <span className="mono">{result.digest.slice(0, 16)}</span>). Apply is not available in this version.
        </p>
      )}
      {error && <p className="notice error">{error}</p>}
    </section>
  );
}

function BibliographyLine({ value }: { value: Bibliography }) {
  return (
    <p>
      {value.title.value} ({value.title.source}) · {value.journal.value || "Unknown journal"} ({value.journal.source})
    </p>
  );
}

function Decision({ busy, decide }: { busy: boolean; decide: (decision: "yes" | "no") => void }) {
  return (
    <div className="actions">
      <button type="button" disabled={busy} onClick={() => decide("yes")}>
        Yes, approve
      </button>
      <button type="button" disabled={busy} onClick={() => decide("no")}>
        No, return to review
      </button>
    </div>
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
