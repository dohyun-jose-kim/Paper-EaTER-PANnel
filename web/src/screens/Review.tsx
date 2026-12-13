// Review: 3-pane workspace (Confirmed layout A): item queue | source page |
// candidates. The program generates the items; the user supplies responses.
import { useEffect, useState } from "react";
import { ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import { kindLabel, responseLabel, type CandidateView, type ItemView, type ReviewModel } from "../api/review";
import type { Judgment, PaperDetail, ResponseKind } from "../api/types";
import { PdfPage } from "../components/PdfPage";
import { go } from "../lib/hooks";
import { pendingReruns } from "./Plan";

export function ReviewTab({ paper, snapshot, reload }: { paper: PaperDetail; snapshot: ReviewModel | undefined; reload: () => void }) {
  const [index, setIndex] = useState(0);
  const [notice, setNotice] = useState<{ text: string; error?: boolean }>();
  const items = snapshot?.items ?? [];
  const item = items[Math.min(index, items.length - 1)];

  useEffect(() => setNotice(undefined), [item?.id]);

  if (!snapshot) return <p className="muted">Loading review…</p>;
  if (!items.length)
    return (
      <section className="panel">
        <h2>No review items</h2>
        <p>{snapshot.runs.length ? "The completed calls produced no item that needs your response." : "No approved run has results yet."}</p>
        {snapshot.unscored.map((u) => (
          <p key={u.runId + u.page + u.callKind} className="notice attention">
            Page <span className="mono">{u.page}</span> ({u.callKind}) was not scored: {u.reason}
          </p>
        ))}
      </section>
    );

  const open = items.filter((i) => !i.resolved).length;

  const send = async (kind: ResponseKind, extra: { candidate?: string; text?: string; judgment?: Judgment } = {}) => {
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
    } catch (e) {
      if (e instanceof ApiError && e.conflict) {
        setNotice({ text: "This item changed after it was loaded (for example a late result arrived). The latest state is shown; check it and respond again.", error: true });
        reload();
      } else setNotice({ text: e instanceof Error ? e.message : "Could not save the response.", error: true });
    }
  };

  const requestRerun = () => {
    pendingReruns.set(paper.digest, { run: item.runId, items: [item.id], pages: [item.page] });
    go({ screen: "paper", id: paper.digest, tab: "plan" });
  };

  const boxes = [...item.candidates, ...item.minority].flatMap((c) => (c.bbox ? [c.bbox] : []));
  return (
    <>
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
              onClick={() => setIndex(n)}
            >
              <span className="mono">{String(n + 1).padStart(2, "0")}</span>
              <span>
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
              Page <span className="mono">{item.page}</span> · {item.callKind} cohort · run <span className="mono">{item.runId.slice(0, 8)}</span>
            </small>
          </div>
          <PdfPage path={`${paper.digest}/source.pdf`} page={item.page} boxes={boxes} />
          {!boxes.length && <p className="meta">No region coordinates for this item. The whole page is shown.</p>}
        </section>
        <section className="panel">
          <ItemPanel item={item} onRespond={send} onRerun={requestRerun} />
          {notice && <p className={"notice" + (notice.error ? " error" : "")}>{notice.text}</p>}
          <div className="review-foot">
            <button type="button" disabled={index === 0} onClick={() => setIndex(index - 1)}>
              Previous
            </button>
            <button type="button" disabled={index >= items.length - 1} onClick={() => setIndex(index + 1)}>
              Next
            </button>
          </div>
        </section>
      </div>
    </>
  );
}

function ItemPanel(props: {
  item: ItemView;
  onRespond: (kind: ResponseKind, extra?: { candidate?: string; text?: string; judgment?: Judgment }) => void;
  onRerun: () => void;
}) {
  const { item, onRespond } = props;
  const [editing, setEditing] = useState(false);
  const [text, setText] = useState("");
  useEffect(() => {
    setEditing(false);
    setText(item.response?.text ?? item.candidates[0]?.text ?? "");
  }, [item.id]);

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
              <button key={j} type="button" aria-pressed={item.response?.judgment === j} onClick={() => onRespond("judgment", { judgment: j })}>
                {j[0].toUpperCase() + j.slice(1)}
              </button>
            ))}
          </div>
        </>
      )}

      {item.kind === "coverage" && (
        <>
          <p>
            Call <span className="mono">{item.callId?.slice(0, 12)}</span> returned no usable output for this page.
          </p>
          <div className="actions">
            <button type="button" onClick={() => onRespond("acknowledge-absence")}>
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
            onSelect={item.kind === "no-majority" ? (id) => onRespond("select", { candidate: id }) : undefined}
          />
        </>
      )}
      {item.kind === "no-majority" && item.usable < item.planned && (
        <div className="actions">
          <button type="button" aria-pressed={item.response?.kind === "acknowledge-absence"} onClick={() => onRespond("acknowledge-absence")}>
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

      {editing ? (
        <div className="field">
          <label htmlFor="edit-text">Text to use</label>
          <textarea id="edit-text" rows={5} value={text} onChange={(e) => setText(e.target.value)} />
          <div className="actions">
            <button type="button" disabled={!text.trim()} onClick={() => onRespond("edit", { text: text.trim() })}>
              Save edited text
            </button>
            <button type="button" onClick={() => setEditing(false)}>
              Cancel
            </button>
          </div>
        </div>
      ) : (
        <div className="actions">
          {item.kind !== "near-match" && (
            <button type="button" onClick={() => setEditing(true)}>
              Edit text…
            </button>
          )}
          {item.kind === "no-majority" && (
            <button type="button" aria-pressed={item.response?.kind === "approve-current"} onClick={() => onRespond("approve-current")}>
              Keep current text
            </button>
          )}
          <button type="button" aria-pressed={item.response?.kind === "reject"} onClick={() => onRespond("reject")}>
            Reject all candidates
          </button>
          <button type="button" onClick={() => onRespond("unresolved")}>
            Leave unresolved
          </button>
          <button type="button" onClick={props.onRerun}>
            Rerun this page…
          </button>
        </div>
      )}
    </>
  );
}

function Candidates(props: { rows: CandidateView[]; planned: number; selected?: string; onSelect?: (id: string) => void }) {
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
                <button type="button" aria-pressed={props.selected === c.id} onClick={() => props.onSelect!(c.id)}>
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
