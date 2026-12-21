// Review. The newest run decides the view: a Markdown result opens beside the
// PDF (DocumentReview); earlier JSON runs keep the 3-pane vote review
// (Confirmed layout A): item queue | source page | candidates. The program
// generates the items; the user supplies responses.
import { useEffect, useState, type ReactNode } from "react";
import { ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import { kindLabel, responseLabel, type CandidateView, type ItemView, type ReviewModel } from "../api/review";
import type { Judgment, PaperDetail, ResponseKind } from "../api/types";
import { PdfPage } from "../components/PdfPage";
import { shortCall, shortRun, type Resource } from "../lib/hooks";
import { setUnsaved } from "../lib/drafts";
import { DocumentReview } from "./DocumentReview";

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
  return (
    <>
      {both && (
        <p>
          <button type="button" onClick={() => setOtherFor(other ? undefined : newest)}>
            {showDocument ? "Open the review items of earlier runs" : "Open the Markdown result"}
          </button>
        </p>
      )}
      {showDocument ? <DocumentReview paper={paper} review={review} documents={documents} /> : <VoteReview paper={paper} review={review} />}
    </>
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
        <a href={`#/paper/${paper.digest}/confirm`}>Go to confirmation</a>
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
