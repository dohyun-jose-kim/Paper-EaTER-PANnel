// Paper view: header, tabs (Plan · Review · Confirm · Result), and the
// Confirm and Result tabs.
import { useCallback, useEffect, useState } from "react";
import { api, getJSON, postJSON, ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import { toReviewModel, type DocumentView, type ReviewModel } from "../api/review";
import type {
  Bibliography,
  ChangeBasis,
  ConfirmResult,
  NameInput,
  NameProposal,
  PaperDetail,
  Preview,
  ResultImage,
  ResultState,
} from "../api/types";
import { go, href, shortId, shortRun, useResource, type PaperTab, type Resource } from "../lib/hooks";
import { setUnsaved } from "../lib/drafts";
import { Markdown } from "../components/Markdown";
import { NameEditor, fieldsFromProposal, nameHasBlocker } from "../components/NameEditor";
import { paperState } from "./Library";
import { MetadataEditor, SimilarPapers } from "./Batch";
import { PlanTab } from "./Plan";
import { ReviewLoadError, ReviewTab } from "./Review";
import { PaperDelete, PaperRuns } from "./Trash";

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
      <div className="paper-head">
        <div className="paper-head-main">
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
              <PaperRuns paper={p} reload={paper.reload} />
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
      {tab === "plan" && <PlanTab paper={p} onApproved={paper.reload} />}
      {tab === "review" && <ReviewTab paper={p} review={review} />}
      {tab === "confirm" && <ConfirmTab paper={p} review={review} />}
      {tab === "result" && <ResultTab paper={p} />}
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
  const [nameDirty, setNameDirty] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const history = useResource(
    paper.catalogId ? () => getJSON<Preview[] | null>("/api/papers/" + paper.digest + "/approvals") : null,
    [paper.digest],
    ["changeset", "result"],
  );
  const run = [...paper.runs].reverse().find((r) => r.state === "finished");
  // Undefined while the snapshot is missing or stale: the count is unknown, not zero.
  const open = review.error ? undefined : review.data?.items.filter((i) => !i.resolved && i.runId === run?.runId).length;

  const doc = latestDocument(review.data);
  // A newer run replaces the prepared change set and its result.
  useEffect(() => {
    setPreview(undefined);
    setResult(undefined);
    setNameDirty(false);
    setUnsaved(paper.digest, "confirm", false);
  }, [doc?.callId, paper.digest]);

  useEffect(() => {
    setUnsaved(paper.digest, "confirm", nameDirty);
  }, [paper.digest, nameDirty]);

  const prepare = async (runId: string, override = false, name?: NameInput) => {
    setError("");
    setResult(undefined);
    setBusy(true);
    try {
      setPreview(await ep.preview({ paper: paper.digest, run: runId, override: override || undefined, nameFields: name }));
      setNameDirty(false);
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
        setNameDirty(false);
        setError(
          (e.body as { error?: string })?.error === "review incomplete"
            ? "Some items are still unresolved. Resolve them, or prepare the change set again with the pending override."
            : (preview.name ? "The review or name" : "The review") + " changed after this change set was prepared. Prepare it again and check the changes.",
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
            {d.name && (
              <li>
                Approved name <span className="mono">{d.name.displayName}</span>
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
          Run <span className="mono">{shortRun(doc.runId)}</span>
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
          <>
            <p className="notice">
              The whole Markdown result is approved and recorded.{" "}
              {result?.applyError ? "" : "The result is written. "}
              <a href={href({ screen: "paper", id: paper.digest, tab: "result" })}>Go to the result</a>
            </p>
            {result?.applyError && (
              <p className="notice error">
                The result is not completely written. {result.applyError} Open the result to continue.
              </p>
            )}
          </>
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
                {preview.bibliography && !preview.name && <BibliographyLine value={preview.bibliography} />}
                <SimilarPapers papers={preview.similar} />
                {preview.name && (
                  <>
                    <h3>Paper name</h3>
                    <NameEditor
                      proposal={preview.name}
                      busy={busy}
                      onDirtyChange={setNameDirty}
                      onCheck={(fields) => prepare(doc.runId, false, fields)}
                    />
                  </>
                )}
                <p className="meta">
                  Change set <span className="mono">{shortId(preview.digest)}</span>
                </p>
                <p>{preview.name ? "Approve the Markdown result and this name?" : "Approve the whole Markdown result?"}</p>
                <Decision busy={busy} yesDisabled={nameDirty || nameHasBlocker(preview.name)} decide={decide} />
                <p className="meta">
                  {preview.name
                    ? "No leaves the result open. One Yes approves the Markdown and the name, and writes the result."
                    : "No leaves the result open. Yes records the approval and writes the result."}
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
            The app prepares the change set for run <span className="mono">{shortRun(run.runId)}</span> from your responses. You then answer Yes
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
            Change set <span className="mono">{shortId(preview.digest)}</span>
          </p>
          <p>Approve this change set?</p>
          <Decision busy={busy} decide={decide} />
          <p className="meta">No keeps your selections. Yes records the approval; this version does not write result files yet.</p>
        </>
      )}
      {result && (
        <p className="notice">
          Approved and recorded (change set <span className="mono">{shortId(result.digest)}</span>). Apply is not available in this version.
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

function Decision({ busy, yesDisabled, decide }: { busy: boolean; yesDisabled?: boolean; decide: (decision: "yes" | "no") => void }) {
  return (
    <div className="actions">
      <button type="button" disabled={busy || yesDisabled} onClick={() => decide("yes")}>
        Yes, approve
      </button>
      <button type="button" disabled={busy} onClick={() => decide("no")}>
        No, return to review
      </button>
    </div>
  );
}

/** Blob URLs of the images of one revision, by the file name in the Markdown. */
function useResultImages(paper: string, revision: string | undefined, images: ResultImage[] | undefined) {
  const [urls, setUrls] = useState<Record<string, string | undefined>>({});
  const key = revision ? revision + ":" + (images ?? []).map((i) => i.file ?? "").join(",") : "";
  useEffect(() => {
    setUrls({});
    if (!revision) return;
    let live = true;
    const made: string[] = [];
    for (const img of images ?? []) {
      if (!img.file) continue;
      api(ep.resultImageURL(paper, revision, img.id))
        .then((r) => (r.ok ? r.blob() : Promise.reject(new Error("no image"))))
        .then((blob) => {
          const url = URL.createObjectURL(blob);
          if (!live) return URL.revokeObjectURL(url);
          made.push(url);
          setUrls((u) => ({ ...u, [img.file!]: url }));
        })
        .catch(() => undefined);
    }
    return () => {
      live = false;
      made.forEach((u) => URL.revokeObjectURL(u));
    };
  }, [paper, key]);
  return urls;
}

function ResultTab({ paper }: { paper: PaperDetail }) {
  const res = useResource(() => ep.result(paper.digest), [paper.digest], ["result", "changeset", "run"]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const state = res.data;
  const current = state?.current ?? undefined;
  const nameRes = useResource(
    paper.catalogId && current ? () => ep.paperName(paper.digest) : null,
    [paper.digest, current?.revision],
    ["result"],
  );
  const exportRes = useResource(
    paper.catalogId ? () => ep.exportState(paper.digest) : null,
    [paper.digest, current?.revision],
    ["result"],
  );
  const [editingName, setEditingName] = useState(false);
  const [checkedProposal, setCheckedProposal] = useState<NameProposal>();
  const [nameDirty, setNameDirty] = useState(false);
  const [nameError, setNameError] = useState("");
  const [nameBusy, setNameBusy] = useState(false);
  const [exportError, setExportError] = useState("");
  const [exportBusy, setExportBusy] = useState(false);
  const [exportedPath, setExportedPath] = useState("");
  const images = useResultImages(paper.digest, current?.revision, current?.images);
  const show = useCallback(() => go({ screen: "paper", id: paper.digest, tab: "review" }), [paper.digest]);

  useEffect(() => {
    setExportedPath("");
  }, [current?.revision, nameRes.data?.current?.revision]);

  useEffect(() => {
    setUnsaved(paper.digest, "result", nameDirty);
  }, [paper.digest, nameDirty]);

  const run = async (command: () => Promise<ResultState>) => {
    setError("");
    setBusy(true);
    try {
      await command();
    } catch (e) {
      setError(
        e instanceof ApiError && e.conflict
          ? ((e.body as { error?: string })?.error === "version_conflict" ? "The result changed. The page shows the latest state." : e.message)
          : e instanceof Error
            ? e.message
            : "The command failed.",
      );
    } finally {
      setBusy(false);
      res.reload();
    }
  };

  if (res.error && !state)
    return (
      <section className="panel">
        <h2>Result</h2>
        <p className="notice error">{res.error.message}</p>
        <button type="button" disabled={res.loading} onClick={res.reload}>
          Retry
        </button>
      </section>
    );
  if (!state) return <p className="muted">Loading…</p>;
  const pending = state.pending;
  const failures = current?.images.filter((i) => !i.file) ?? [];
  const activeProposal = checkedProposal ?? nameRes.data?.proposal;
  return (
    <section className="panel">
      <h2>Result</h2>
      {res.error && <p className="notice error">The result below is from the last successful load and can be out of date.</p>}
      {state.error && <p className="notice error">{state.error}</p>}
      {pending && (
        <div className="notice attention">
          {pending.blocked ? (
            <p>
              An approved result was not written completely. {pending.blocked} Go to{" "}
              <a href={href({ screen: "paper", id: paper.digest, tab: "confirm" })}>Confirm</a>.
            </p>
          ) : (
            <>
              <p>An approved result was not written completely. Nothing continues by itself.</p>
              <button type="button" disabled={busy} onClick={() => run(() => ep.continueApply(paper.digest, pending.previewId, pending.remaining))}>
                Continue the remaining {pending.remaining} {pending.remaining === 1 ? "change" : "changes"}
              </button>
            </>
          )}
        </div>
      )}
      {error && <p className="notice error">{error}</p>}
      {paper.catalogId && current && (
        <>
          <h3>Paper name</h3>
          {nameRes.error && <p className="notice error">{nameRes.error.message}</p>}
          {nameRes.data && (
            <>
              <p>
                {nameRes.data.current ? (
                  <>
                    Approved name: <span className="mono">{nameRes.data.current.displayName}</span>
                  </>
                ) : (
                  "No name is approved yet."
                )}
              </p>
              {!editingName ? (
                <div className="actions">
                  <button
                    type="button"
                    disabled={busy || nameBusy}
                    onClick={() => {
                      setNameError("");
                      setCheckedProposal(nameRes.data!.proposal);
                      setNameDirty(false);
                      setEditingName(true);
                    }}
                  >
                    Change name
                  </button>
                </div>
              ) : (
                activeProposal && (
                  <>
                    <NameEditor
                      proposal={activeProposal}
                      busy={nameBusy}
                      onDirtyChange={setNameDirty}
                      onCheck={async (fields) => {
                        setNameError("");
                        setNameBusy(true);
                        try {
                          const prop = await ep.checkName(paper.digest, fields);
                          setCheckedProposal(prop);
                          setNameDirty(false);
                        } catch (e) {
                          setNameError(e instanceof Error ? e.message : "Could not check the name.");
                        } finally {
                          setNameBusy(false);
                        }
                      }}
                    />
                    <div className="actions">
                      <button
                        type="button"
                        disabled={nameBusy || nameDirty || nameHasBlocker(activeProposal)}
                        onClick={async () => {
                          setNameError("");
                          setNameBusy(true);
                          try {
                            await ep.saveName(
                              paper.digest,
                              fieldsFromProposal(activeProposal),
                              activeProposal.displayName,
                              activeProposal.expected,
                            );
                            setEditingName(false);
                            setCheckedProposal(undefined);
                            setNameDirty(false);
                            nameRes.reload();
                            exportRes.reload();
                          } catch (e) {
                            if (e instanceof ApiError && e.conflict) {
                              setNameError("The name changed before saving. Check the updated proposal and try again.");
                              setCheckedProposal(undefined);
                              nameRes.reload();
                            } else {
                              setNameError(e instanceof Error ? e.message : "Could not save the name.");
                            }
                          } finally {
                            setNameBusy(false);
                          }
                        }}
                      >
                        Save name
                      </button>
                      <button
                        type="button"
                        disabled={nameBusy}
                        onClick={() => {
                          setEditingName(false);
                          setCheckedProposal(undefined);
                          setNameDirty(false);
                          setNameError("");
                        }}
                      >
                        Cancel
                      </button>
                    </div>
                  </>
                )
              )}
              {nameError && <p className="notice error">{nameError}</p>}
            </>
          )}
        </>
      )}
      {paper.catalogId && (
        <>
          <h3>Export</h3>
          {exportRes.error && <p className="notice error">{exportRes.error.message}</p>}
          {exportRes.data && (
            <>
              {exportRes.data.blocked ? (
                <p className="notice attention">{exportRes.data.blocked}</p>
              ) : exportRes.data.exported ? (
                <p className="notice">
                  {exportedPath === exportRes.data.folder ? "Exported to " : "This revision is already exported at "}
                  <span className="mono">{exportRes.data.folder}</span>.
                </p>
              ) : (
                <div className="actions">
                  <button
                    type="button"
                    disabled={busy || exportBusy}
                    onClick={async () => {
                      const target = exportRes.data!;
                      if (!target.name || !target.revision || !target.nameRevision) return;
                      setExportError("");
                      setExportBusy(true);
                      try {
                        const done = await ep.exportPaper(paper.digest, target.name, target.revision, target.nameRevision);
                        setExportedPath(done.folder ?? target.folder ?? "");
                        exportRes.reload();
                      } catch (e) {
                        if (e instanceof ApiError && e.conflict) {
                          const msg = (e.body as { error?: string })?.error;
                          setExportError(
                            msg === "version_conflict"
                              ? "The result or name changed before export. Check the updated folder and try again."
                              : e.message,
                          );
                          exportRes.reload();
                        } else {
                          setExportError(e instanceof Error ? e.message : "Could not export this revision.");
                        }
                      } finally {
                        setExportBusy(false);
                      }
                    }}
                  >
                    Export
                  </button>
                  {exportRes.data.folder && (
                    <span className="meta">
                      Folder: <span className="mono">{exportRes.data.folder}</span>
                    </span>
                  )}
                </div>
              )}
              {exportError && <p className="notice error">{exportError}</p>}
            </>
          )}
        </>
      )}
      {current ? (
        <>
          <p className="meta">
            Revision <span className="mono">{current.revision}</span> · Folder <span className="mono">{current.folder}</span>
          </p>
          {failures.length > 0 && (
            <div className="notice attention">
              <p>
                <span className="mono">{failures.length}</span> {failures.length === 1 ? "image was" : "images were"} not written. The result is complete without{" "}
                {failures.length === 1 ? "it" : "them"}.
              </p>
              <ul>
                {failures.map((f, n) => (
                  <li key={n}>
                    <span className="mono">{f.id}</span>: {f.failure}
                  </li>
                ))}
              </ul>
            </div>
          )}
          <div className="doc-scroll" tabIndex={0} role="group" aria-label="Approved Markdown">
            <Markdown text={current.markdown} pages={paper.pages} onShow={show} images={images} />
          </div>
        </>
      ) : (
        !pending && <p>No result is written yet. Approve a Markdown result in the Confirm tab to write it.</p>
      )}
      {state.revisions.length > 0 && (
        <>
          <h3>Revisions</h3>
          <table>
            <thead>
              <tr>
                <th scope="col">Revision</th>
                <th scope="col">Created</th>
                <th scope="col" className="num">
                  Images
                </th>
                <th scope="col" className="num">
                  Not written
                </th>
                <th scope="col">
                  Action
                </th>
              </tr>
            </thead>
            <tbody>
              {state.revisions.map((r) => (
                <tr key={r.revision}>
                  <td className="mono">{r.revision}</td>
                  <td>{r.error ? <span className="status review">{r.error}</span> : new Date(r.created).toLocaleString()}</td>
                  <td className="num mono">{r.images}</td>
                  <td className="num mono">{r.failed}</td>
                  <td>
                    {r.current ? (
                      "Current"
                    ) : (
                      <button type="button" disabled={busy || !!r.error} onClick={() => run(() => ep.useRevision(paper.digest, r.revision, current?.revision ?? ""))}>
                        Use this revision
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )}
    </section>
  );
}
