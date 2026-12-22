// Review. The newest run decides the view: a Markdown result opens beside the
// PDF (DocumentReview); earlier JSON runs keep the 3-pane vote review
// (Confirmed layout A): item queue | source page | candidates. The program
// generates the items; the user supplies responses.
import { useEffect, useRef, useState, type ReactNode } from "react";
import { ApiError, profileScope } from "../api/client";
import * as ep from "../api/endpoints";
import { kindLabel, responseLabel, type CandidateView, type DocumentView, type ItemView, type ReviewModel } from "../api/review";
import type { Judgment, NameInput, PaperDetail, Preview, ResponseKind } from "../api/types";
import { NameEditor, nameHasBlocker } from "../components/NameEditor";
import { PdfPage } from "../components/PdfPage";
import { PromptEditor } from "../components/PromptEditor";
import { go, href, shortCall, shortId, shortRun, type Resource } from "../lib/hooks";
import { getPaperDraft, setPaperDraft, setUnsaved } from "../lib/drafts";
import { PaperSideList } from "../components/PaperSideList";
import { DocumentReview } from "./DocumentReview";

/** latestDocument is the Markdown result of the latest approved run. Review shows and confirms only this one. */
export function latestDocument(review?: ReviewModel): DocumentView | undefined {
  return review?.documents.find((d) => d.runId === review.runs[review.runs.length - 1]);
}

/** ReviewLoadError reports a failed review load and lets the user retry it. */
export function ReviewLoadError({ review, children }: { review: Resource<ReviewModel>; children: ReactNode }) {
  if (!review.error) return null;
  return (
    <div className="notice error" role="alert">
      <p>
        {review.data ? "Could not refresh the review" : "Could not load the review"}: {review.error.message}
      </p>
      <p>{children}</p>
      <div className="actions">
        <button type="button" disabled={review.loading} onClick={review.reload}>
          Retry
        </button>
      </div>
    </div>
  );
}

type Props = { paper: PaperDetail; review: Resource<ReviewModel> };

export function ReviewTab({ paper, review }: Props) {
  // The newest run when the user opened the other kind of result. A newer run resets the choice.
  const [otherFor, setOtherFor] = useState<string>();
  const { runs = [], documents = [] } = review.data ?? {};
  const newest = runs[runs.length - 1];
  const withDocument = new Set(documents.map((d) => d.runId));
  const other = otherFor !== undefined && otherFor === newest;
  const both = documents.length > 0 && runs.some((r) => !withDocument.has(r));
  const showDocument = withDocument.has(newest) !== (both && other);
  const doc = latestDocument(review.data);
  // The result the user views in DocumentReview. Confirm applies only to the latest one.
  const [viewCall, setViewCall] = useState<string>();
  const viewingLatest = !doc || !viewCall || viewCall === doc.callId;
  return (
    <div className="stage-layout review-layout">
      {/* LLM-Proposed: "processed" means stage Run or later. */}
      <PaperSideList heading="Processed papers" current={paper.digest} tab="review" include={(p) => ["run", "review", "finalize", "done"].includes(p.stage)} narrowSelect />
      <div className="review-main">
        <Rerun paper={paper} />
        {doc && showDocument && viewingLatest && <ConfirmPanel paper={paper} review={review} doc={doc} />}
        {doc && showDocument && !viewingLatest && (
          <p className="notice">An earlier result is shown. Select the newest result to confirm it.</p>
        )}
        {both && (
          <p>
            <button type="button" onClick={() => setOtherFor(other ? undefined : newest)}>
              {showDocument ? "Open the review items of earlier runs" : "Open the Markdown result"}
            </button>
          </p>
        )}
        {showDocument ? <DocumentReview paper={paper} review={review} documents={documents} callId={viewCall} onCallId={setViewCall} /> : <VoteReview paper={paper} review={review} />}
      </div>
    </div>
  );
}

function VoteReview({ paper, review }: Props) {
  const { data: snapshot, reload } = review;
  const stale = !!review.error;
  const [selected, setSelected] = useState({ index: 0, id: "" });
  const [notice, setNotice] = useState<{ text: string; error?: boolean }>();
  // The snapshot that the last response was based on. Until a newer one
  // arrives, the displayed responses and versions are out of date.
  const [sent, setSent] = useState<ReviewModel>();
  const items = snapshot?.items ?? [];
  // A refresh can insert items before the current one: follow it by ID.
  const found = items.findIndex((i) => i.id === selected.id);
  const index = found >= 0 ? found : Math.max(0, Math.min(selected.index, items.length - 1));
  const item = items[index];

  useEffect(() => {
    setNotice(undefined);
    if (item) setSelected({ index, id: item.id });
  }, [item?.id]);

  if (!snapshot)
    return stale ? (
      <ReviewLoadError review={review}>The review items are unknown until a load succeeds.</ReviewLoadError>
    ) : (
      <p className="muted">Loading review…</p>
    );
  const staleNotice = (
    <ReviewLoadError review={review}>
      The review below is from the last successful load and can be out of date. Responses are disabled until a refresh succeeds.
    </ReviewLoadError>
  );
  if (!items.length)
    return (
      <section className="panel">
        {staleNotice}
        <h2>{stale ? "Review items unknown" : "No review items"}</h2>
        {stale ? (
          <p>The last successful load had no review items.</p>
        ) : (
          <p>{snapshot.runs.length ? "The completed calls produced no item that needs your response." : "No approved run has results yet."}</p>
        )}
        {snapshot.unscored.map((u) => (
          <p key={u.runId + u.page + u.callKind} className="notice attention">
            Page <span className="mono">{u.page}</span> ({u.callKind}) was not scored: {u.reason}
          </p>
        ))}
      </section>
    );

  const open = items.filter((i) => !i.resolved).length;
  const saving = sent === snapshot;

  /** send reports whether the backend saved the response. */
  const send: Respond = async (kind, extra = {}) => {
    setSent(snapshot);
    try {
      await ep.respond({
        paper: paper.digest,
        run: item.runId,
        item: item.id,
        kind,
        ...extra,
        baseResponseVersion: snapshot.responseVersion,
        baseEligibilityVersion: snapshot.eligibilityVersion,
      });
      setNotice({ text: "Response saved." });
      reload();
      return true;
    } catch (e) {
      setSent(undefined);
      if (e instanceof ApiError && e.conflict) {
        setNotice({ text: "This item changed after it was loaded (for example a late result arrived). The latest state is shown; check it and respond again.", error: true });
        reload();
      } else setNotice({ text: e instanceof Error ? e.message : "Could not save the response.", error: true });
      return false;
    }
  };

  const boxes = [...item.candidates, ...item.minority].flatMap((c) => (c.bbox ? [c.bbox] : []));
  return (
    <>
      {staleNotice}
      <div className="review-controls">
        <p className="mono">
          {items.length - open} of {items.length} items answered
        </p>
      </div>
      <div className="review-grid">
        <nav className="queue" aria-label="Review items">
          <h2>
            Items <small className="mono">{items.length}</small>
          </h2>
          {items.map((it, n) => (
            <button
              key={it.id}
              type="button"
              className={"queue-item" + (it === item ? " active" : "")}
              aria-current={it === item ? "true" : undefined}
              data-resolved={it.resolved || undefined}
              onClick={() => setSelected({ index: n, id: it.id })}
            >
              <span className="mono">{String(n + 1).padStart(2, "0")}</span>
              <span className="queue-label">
                {kindLabel[it.kind] ?? it.kind} · p. <span className="mono">{it.page}</span>
                <small>{responseLabel(it.response, it)}</small>
              </span>
            </button>
          ))}
        </nav>
        <section className="panel">
          <div className="section-head">
            <h2>Source page</h2>
            <small>
              Page <span className="mono">{item.page}</span> · {item.callKind} cohort · run <span className="mono">{shortRun(item.runId)}</span>
            </small>
          </div>
          <PdfPage path={`${paper.digest}/source.pdf`} page={item.page} boxes={boxes} />
          {!boxes.length && <p className="meta">No region coordinates for this item. The whole page is shown.</p>}
        </section>
        <section className="panel">
          <ItemPanel key={item.id} paperId={paper.digest} item={item} blocked={stale || saving} saving={saving} onRespond={send} />
          {notice && <p className={"notice" + (notice.error ? " error" : "")}>{notice.text}</p>}
          <div className="review-foot">
            <button type="button" disabled={index === 0} onClick={() => setSelected({ index: index - 1, id: items[index - 1].id })}>
              Previous
            </button>
            <button type="button" disabled={index >= items.length - 1} onClick={() => setSelected({ index: index + 1, id: items[index + 1].id })}>
              Next
            </button>
          </div>
        </section>
      </div>
    </>
  );
}

type Respond = (kind: ResponseKind, extra?: { candidate?: string; text?: string; judgment?: Judgment }) => Promise<boolean>;

/** The text an edit starts from: the saved edit, the selected candidate or the first candidate. */
const editBase = (item: ItemView): string =>
  item.response?.text ?? (item.candidates.find((c) => c.id === item.response?.candidate) ?? item.candidates[0])?.text ?? "";

/** ItemPanel is mounted per item (key), so a draft never reaches another item. */
function ItemPanel(props: { paperId: string; item: ItemView; blocked: boolean; saving: boolean; onRespond: Respond }) {
  const { paperId, item, blocked, onRespond } = props;
  // The unsaved text while the editor is open. A failed save keeps it.
  const [draft, setDraft] = useState<string>();
  useEffect(() => {
    setUnsaved(paperId, "review", draft !== undefined);
    return () => setUnsaved(paperId, "review", false);
  }, [paperId, draft]);
  const save = async (text: string) => {
    if (await onRespond("edit", { text })) setDraft(undefined);
  };

  const failed = item.planned > 0 && item.usable * 2 <= item.planned;
  return (
    <>
      <div className="section-head">
        <h2>{kindLabel[item.kind] ?? item.kind}</h2>
        <small className="mono">
          {item.usable}/{item.planned} usable
        </small>
      </div>
      {failed && (
        <p className="notice error">
          Comparison failed: only <span className="mono">{item.usable}</span> of <span className="mono">{item.planned}</span> planned outputs are usable. A
          selection here keeps the failure on record.
        </p>
      )}
      {item.response && <p className="notice">Current response: {responseLabel(item.response, item)}</p>}

      {item.kind === "near-match" && item.pair && (
        <>
          <p>Two candidates are close but not identical ({item.pair.metric}). Are they the same content?</p>
          <Candidates rows={[item.pair.a, item.pair.b].filter((c): c is CandidateView => !!c)} planned={item.planned} />
          <div className="actions">
            {(["same", "different", "unsure"] as Judgment[]).map((j) => (
              <button key={j} type="button" disabled={blocked} aria-pressed={item.response?.judgment === j} onClick={() => onRespond("judgment", { judgment: j })}>
                {j[0].toUpperCase() + j.slice(1)}
              </button>
            ))}
          </div>
        </>
      )}

      {item.kind === "coverage" && (
        <>
          <p>
            Call <span className="mono">{item.callId && shortCall(item.callId)}</span> returned no usable output for this page.
          </p>
          <div className="actions">
            <button type="button" disabled={blocked} onClick={() => onRespond("acknowledge-absence")}>
              Acknowledge missing output
            </button>
          </div>
        </>
      )}

      {item.kind !== "near-match" && item.candidates.length > 0 && (
        <>
          <h3>Candidates</h3>
          <Candidates
            rows={item.candidates}
            planned={item.planned}
            selected={item.response?.kind === "select" ? item.response.candidate : undefined}
            disabled={blocked}
            onSelect={item.kind === "no-majority" ? (id) => onRespond("select", { candidate: id }) : undefined}
          />
        </>
      )}
      {item.kind === "no-majority" && item.usable < item.planned && (
        <div className="actions">
          <button
            type="button"
            disabled={blocked}
            aria-pressed={item.response?.kind === "acknowledge-absence"}
            onClick={() => onRespond("acknowledge-absence")}
          >
            Acknowledge missing outputs
          </button>
        </div>
      )}

      {item.minority.length > 0 && (
        <details>
          <summary>Minority candidates ({item.minority.length}, disclosure only)</summary>
          <Candidates rows={item.minority} planned={item.planned} />
        </details>
      )}
      {item.comparison && (
        <details>
          <summary>Other method: {item.comparison.callKind} result</summary>
          <Candidates rows={item.comparison.candidates} planned={item.planned} />
        </details>
      )}

      {draft !== undefined ? (
        <div className="field">
          <label htmlFor="edit-text">Text to use</label>
          <textarea id="edit-text" rows={5} value={draft} readOnly={props.saving} onChange={(e) => setDraft(e.target.value)} />
          <div className="actions">
            <button type="button" disabled={blocked || !draft.trim()} onClick={() => save(draft.trim())}>
              Save edited text
            </button>
            <button type="button" disabled={props.saving} onClick={() => setDraft(undefined)}>
              Cancel
            </button>
          </div>
        </div>
      ) : (
        <div className="actions">
          {item.kind !== "near-match" && (
            <button type="button" disabled={blocked} onClick={() => setDraft(editBase(item))}>
              Edit text…
            </button>
          )}
          {item.kind === "no-majority" && (
            <button
              type="button"
              disabled={blocked}
              aria-pressed={item.response?.kind === "approve-current"}
              onClick={() => onRespond("approve-current")}
            >
              Keep current text
            </button>
          )}
          <button type="button" disabled={blocked} aria-pressed={item.response?.kind === "reject"} onClick={() => onRespond("reject")}>
            Reject all candidates
          </button>
          <button type="button" disabled={blocked} onClick={() => onRespond("unresolved")}>
            Leave unresolved
          </button>
        </div>
      )}
    </>
  );
}

function Candidates(props: { rows: CandidateView[]; planned: number; selected?: string; disabled?: boolean; onSelect?: (id: string) => void }) {
  return (
    <table>
      <thead>
        <tr>
          <th scope="col">Candidate</th>
          <th scope="col" className="num">
            Votes
          </th>
          {props.onSelect && <th scope="col" />}
        </tr>
      </thead>
      <tbody>
        {props.rows.map((c) => (
          <tr key={c.id}>
            <td>
              <span className="candidate-text">{c.text || <span className="muted">(empty)</span>}</span>
              <small className="meta"> {c.kind}</small>
            </td>
            <td className="num mono">{c.votes ? `${c.votes}/${props.planned}` : "—"}</td>
            {props.onSelect && (
              <td className="num">
                <button type="button" disabled={props.disabled} aria-pressed={props.selected === c.id} onClick={() => props.onSelect!(c.id)}>
                  {props.selected === c.id ? "Selected" : "Select"}
                </button>
              </td>
            )}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

/** Rerun offers the two rerun buttons once the latest run has finished or failed. Only Review has them. */
function Rerun({ paper }: { paper: PaperDetail }) {
  const [custom, setCustom] = useState(false);
  const latest = [...paper.runs].reverse().find((r) => r.state !== "draft");
  if (!latest || !["finished", "interrupted"].includes(latest.state)) return null;
  const toPlan = () => go({ screen: "paper", id: paper.digest, tab: "plan" });
  return (
    <section className="panel rerun">
      <div className="actions">
        <button
          type="button"
          onClick={() => {
            setPaperDraft(paper.digest, { planPrompt: undefined });
            toPlan();
          }}
        >
          Re-run
        </button>
        {profileScope && (
          <button type="button" aria-expanded={custom} onClick={() => setCustom(!custom)}>
            Re-run with custom prompt
          </button>
        )}
      </div>
      {custom && profileScope && (
        <PromptEditor
          onCancel={() => setCustom(false)}
          onSaved={(saved) => {
            setPaperDraft(paper.digest, { planPrompt: saved.id });
            toPlan();
          }}
        />
      )}
    </section>
  );
}

/**
 * ConfirmPanel approves the Markdown result of the latest run and its name
 * with one button. Nothing is approved or written before that button.
 */
function ConfirmPanel({ paper, review, doc }: { paper: PaperDetail; review: Resource<ReviewModel>; doc: DocumentView }) {
  const [preview, setPreview] = useState<Preview>();
  const [nameDirty, setNameDirty] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [tick, again] = useState(0);
  const seen = useRef(doc.callId);
  // paper.confirmed describes the latest run, the run of doc.
  const confirmed = doc.approved || paper.confirmed;
  const open = doc.status === "usable" && !confirmed;

  // A newer result replaces the prepared proposal and the kept name edits.
  useEffect(() => {
    if (seen.current !== doc.callId) {
      seen.current = doc.callId;
      setPaperDraft(paper.digest, { reviewName: undefined });
    }
    setPreview(undefined);
    setNameDirty(false);
  }, [doc.callId, paper.digest, tick]);

  // The 409 message must survive the reload that it triggers, so the tick does not clear it.
  useEffect(() => {
    setError("");
  }, [doc.callId, paper.digest]);

  // The proposal comes from a preview. A preview only freezes a proposal; it approves and writes nothing.
  // LLM-Proposed: it is requested when the panel opens, because the name editor needs a proposal.
  useEffect(() => {
    if (!open) return;
    let live = true;
    ep.preview({ paper: paper.digest, run: doc.runId }).then(
      (p) => live && setPreview(p),
      (e) => live && setError(e instanceof Error ? e.message : "Could not prepare the name."),
    );
    return () => {
      live = false;
    };
  }, [open, doc.callId, paper.digest, doc.runId, tick]);

  useEffect(() => {
    setUnsaved(paper.digest, "review", open && nameDirty);
    return () => setUnsaved(paper.digest, "review", false);
  }, [paper.digest, open, nameDirty]);

  if (confirmed)
    return (
      <p className="notice">
        This result is confirmed.{" "}
        {paper.stage === "done" ? (
          <a href={href({ screen: "paper", id: paper.digest, tab: "done" })}>Go to Done</a>
        ) : (
          <a href={href({ screen: "paper", id: paper.digest, tab: "finalize" })}>Go to Finalize</a>
        )}
      </p>
    );
  if (!open) return null;

  const check = async (fields: NameInput) => {
    setError("");
    setBusy(true);
    setPaperDraft(paper.digest, { reviewName: fields });
    try {
      setPreview(await ep.preview({ paper: paper.digest, run: doc.runId, nameFields: fields }));
      setNameDirty(false);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Could not check the name.");
    } finally {
      setBusy(false);
    }
  };

  const confirm = async () => {
    if (!preview) return;
    setError("");
    setBusy(true);
    try {
      // Approve exactly the change set on screen; a stale one gives 409.
      await ep.confirm(preview.previewId, preview.digest, "yes");
      setPaperDraft(paper.digest, { reviewName: undefined });
      setUnsaved(paper.digest, "review", false);
      go({ screen: "paper", id: paper.digest, tab: "finalize" });
    } catch (e) {
      if (e instanceof ApiError && e.conflict) {
        setError("The result or the name changed after it was shown. The latest proposal is shown; check it and confirm again.");
        again((n) => n + 1);
      } else setError(e instanceof Error ? e.message : "Could not confirm the result.");
    } finally {
      setBusy(false);
    }
  };

  const draft = getPaperDraft(paper.digest)?.reviewName;
  return (
    <section className="panel review-confirm">
      <h2>Confirm</h2>
      <p className="meta">
        Run <span className="mono">{shortRun(doc.runId)}</span>
        {doc.digest && (
          <>
            {" "}
            · Markdown <span className="mono">{shortId(doc.digest)}</span>
          </>
        )}
        {preview && (
          <>
            {" "}
            · Change set <span className="mono">{shortId(preview.digest)}</span>
          </>
        )}
      </p>
      {!preview ? (
        !error && <p className="muted">Preparing the name…</p>
      ) : preview.name ? (
        <NameEditor
          proposal={preview.name}
          busy={busy}
          initial={draft}
          onValuesChange={(v) => setPaperDraft(paper.digest, { reviewName: v })}
          onDirtyChange={setNameDirty}
          onCheck={check}
        />
      ) : null}
      <p>Approve the Markdown result and this name?</p>
      <div className="actions">
        <button
          type="button"
          className="primary"
          disabled={busy || !!review.error || !preview || nameDirty || (!!preview.name && nameHasBlocker(preview.name))}
          onClick={() => void confirm()}
        >
          Confirm
        </button>
      </div>
      {error && (
        <p className="notice error" role="alert">
          {error}
        </p>
      )}
    </section>
  );
}
