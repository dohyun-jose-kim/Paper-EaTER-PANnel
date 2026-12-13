// Paper view: header, tabs (Plan · Review · Confirm · Result), and the
// Confirm and Result tabs.
import { useState } from "react";
import { getJSON, postJSON, ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import { toReviewModel, type ReviewModel } from "../api/review";
import type { ChangeBasis, ConfirmResult, PaperDetail, Preview } from "../api/types";
import { go, href, shortId, useResource, type PaperTab } from "../lib/hooks";
import { paperState } from "./Library";
import { MetadataEditor } from "./Batch";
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
  const open = review.data?.items.filter((i) => !i.resolved).length ?? 0;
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

function ConfirmTab({ paper, snapshot }: { paper: PaperDetail; snapshot: ReviewModel | undefined }) {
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
  const open = snapshot?.items.filter((i) => i.resolved === false && i.runId === run?.runId).length ?? 0;

  const prepare = async () => {
    if (!run) return;
    setError("");
    setResult(undefined);
    setBusy(true);
    try {
      setPreview(await ep.preview({ paper: paper.digest, run: run.runId, override: override || undefined }));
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
      {!!history.data?.length && (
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
                {d.changes?.map((c) => (
                  <li key={c.item}>
                    Page {c.page} · {label(c.basis)} · {c.proposed ?? "Missing output acknowledged"}
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </details>
      )}
      {!preview && !result && (
        <>
          <p>
            The app prepares the change set for run <span className="mono">{run.runId.slice(-8)}</span> from your responses. You then answer Yes
            or No.
          </p>
          {open > 0 && (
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
            <button type="button" disabled={busy} onClick={prepare}>
              Prepare change set
            </button>
          </div>
        </>
      )}
      {preview && !result && (
        <>
          {preview.bibliography && (
            <p>
              {preview.bibliography.title.value} ({preview.bibliography.title.source}) ·{" "}
              {preview.bibliography.journal.value || "Unknown journal"} ({preview.bibliography.journal.source})
            </p>
          )}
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
          Approved and recorded (change set <span className="mono">{result.digest.slice(0, 16)}</span>). Apply is not available in this version.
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
