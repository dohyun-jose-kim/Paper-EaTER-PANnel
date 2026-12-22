// Review of a Markdown result: the source PDF on the left, the Markdown on the
// right as a preview or as raw text. The Markdown is read-only.
import { useCallback, useRef, useState, type ReactNode } from "react";
import type { DocumentView, ReviewModel } from "../api/review";
import type { Box, PaperDetail } from "../api/types";
import { Markdown } from "../components/Markdown";
import { PdfPage } from "../components/PdfPage";
import { href, shortRun, type Resource } from "../lib/hooks";
import { ReviewLoadError } from "./Review";

// The view chosen for the open paper. It outlives a visit to another tab.
let chosen = { paper: "", raw: false };

const statusText: Record<string, string> = {
  usable: "Usable",
  invalid: "Invalid",
  absent: "No output",
  running: "No result yet",
  execution_unknown: "Outcome unknown",
};

type Props = {
  paper: PaperDetail;
  review: Resource<ReviewModel>;
  documents: DocumentView[];
  /** The result the user opened. Held by the Review tab. */
  callId?: string;
  onCallId: (id: string) => void;
};

/** documents is not empty and is in run order, oldest first. */
export function DocumentReview({ paper, review, documents, callId, onCallId }: Props) {
  const newest = documents[documents.length - 1];
  const doc = documents.find((d) => d.callId === callId) ?? newest;
  const [target, setTarget] = useState<{ page: number; boxes: Box[] }>({ page: 1, boxes: [] });
  const pdf = useRef<HTMLDivElement>(null);
  const show = useCallback((page: number, box?: Box) => {
    if (pdf.current) pdf.current.scrollTop = 0;
    setTarget({ page, boxes: box ? [box] : [] });
  }, []);

  return (
    <>
      <ReviewLoadError review={review}>The result below is from the last successful load and can be out of date.</ReviewLoadError>
      <div className="review-controls">
        {documents.length > 1 ? (
          <label>
            Result{" "}
            <select value={doc.callId} onChange={(e) => onCallId(e.target.value)}>
              {[...documents].reverse().map((d) => (
                <option key={d.callId} value={d.callId}>
                  Run {shortRun(d.runId)} · {statusText[d.status] ?? d.status}
                  {d === newest ? " · newest" : ""}
                </option>
              ))}
            </select>
          </label>
        ) : (
          <p className="meta">
            Run <span className="mono">{shortRun(doc.runId)}</span>
          </p>
        )}
        {doc.status === "usable" && <Approval paper={paper} approved={doc.approved} newest={doc === newest} />}
      </div>
      {doc.warnings.length > 0 && (
        <div className="notice attention">
          <p>Check this result against the PDF. These warnings do not block the approval.</p>
          <ul>
            {doc.warnings.map((w) => (
              <li key={w}>{w}</li>
            ))}
          </ul>
        </div>
      )}
      <div className="doc-grid">
        <section className="doc-pdf" aria-label="Source PDF">
          <PageBar page={target.page} pages={paper.pages} onPage={show} />
          <div ref={pdf} className="doc-scroll" tabIndex={0} role="group" aria-label="PDF page">
            <PdfPage path={`${paper.digest}/source.pdf`} page={target.page} boxes={target.boxes} reveal />
          </div>
        </section>
        <section className="doc-markdown" aria-label="Markdown result">
          {doc.status === "usable" ? (
            <Result key={doc.callId} paper={paper} text={doc.text ?? ""} onShow={show} />
          ) : (
            <NoResult doc={doc} plan={href({ screen: "paper", id: paper.digest, tab: "plan" })} />
          )}
        </section>
      </div>
    </>
  );
}

function Approval({ paper, approved, newest }: { paper: PaperDetail; approved: boolean; newest: boolean }) {
  if (approved)
    return (
      <p>
        This result is confirmed. <a href={href({ screen: "paper", id: paper.digest, tab: "finalize" })}>Go to Finalize</a>
      </p>
    );
  if (!newest) return <p>This earlier result is not confirmed. Only the newest result can be confirmed.</p>;
  return <p>This result is not confirmed yet. Confirm it with the name above the document.</p>;
}

function PageBar({ page, pages, onPage }: { page: number; pages: number; onPage: (page: number) => void }) {
  const [draft, setDraft] = useState<string>(); // set while the field is edited
  const commit = () => {
    const n = Number(draft);
    if (draft && Number.isInteger(n) && n >= 1 && n <= pages && n !== page) onPage(n);
    setDraft(undefined);
  };
  return (
    <div className="doc-bar">
      <button type="button" disabled={page <= 1} onClick={() => onPage(page - 1)}>
        Previous page
      </button>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          commit();
        }}
      >
        <label htmlFor="doc-page">Page</label>
        <input
          id="doc-page"
          className="mono"
          type="text"
          inputMode="numeric"
          autoComplete="off"
          value={draft ?? page}
          onChange={(e) => setDraft(e.target.value)}
          onBlur={commit}
        />
        <span>
          of <span className="mono">{pages}</span>
        </span>
      </form>
      <button type="button" disabled={page >= pages} onClick={() => onPage(page + 1)}>
        Next page
      </button>
    </div>
  );
}

function Result({ paper, text, onShow }: { paper: PaperDetail; text: string; onShow: (page: number, box?: Box) => void }) {
  const [raw, setRaw] = useState(chosen.paper === paper.digest && chosen.raw);
  const [copied, setCopied] = useState("");
  const choose = (value: boolean) => {
    chosen = { paper: paper.digest, raw: value };
    setRaw(value);
  };
  const copy = () =>
    navigator.clipboard.writeText(text).then(
      () => setCopied("Copied."),
      () => setCopied("Could not copy. Select the raw Markdown instead."),
    );
  return (
    <>
      <div className="doc-bar">
        <button type="button" aria-pressed={!raw} onClick={() => choose(false)}>
          Preview
        </button>
        <button type="button" aria-pressed={raw} onClick={() => choose(true)}>
          Raw Markdown
        </button>
        <span className="spacer" />
        <small role="status">{copied}</small>
        <button type="button" onClick={copy}>
          Copy Markdown
        </button>
      </div>
      <div className="doc-scroll" tabIndex={0} role="group" aria-label={raw ? "Raw Markdown" : "Markdown preview"}>
        {raw ? <pre className="doc-raw">{text}</pre> : <Markdown text={text} pages={paper.pages} onShow={onShow} />}
      </div>
    </>
  );
}

function NoResult({ doc, plan }: { doc: DocumentView; plan: string }) {
  const again = <a href={plan}>Run the paper again in the Plan tab</a>;
  const reason = doc.reason && <p>Reason: {doc.reason}</p>;
  const state = (title: string, body: ReactNode) => (
    <>
      <h2>{title}</h2>
      {body}
    </>
  );
  switch (doc.status) {
    case "running":
      return state("No result yet", <p>The result appears here when the run finishes.</p>);
    case "invalid":
      return state(
        "Invalid result",
        <>
          <div className="notice error">
            <p>The result does not follow the required ten sections.</p>
            {reason}
          </div>
          <p>{again}</p>
        </>,
      );
    case "absent":
      return state(
        "No output",
        <>
          <p>The run ended without a result for this paper.</p>
          {reason}
          <p>{again}</p>
        </>,
      );
    case "execution_unknown":
      return state(
        "Outcome unknown",
        <>
          <p>The run was interrupted. The app does not know whether the call finished, and it has no result.</p>
          {reason}
          <p>{again}</p>
        </>,
      );
    default:
      return state("No result", <>{reason || <p>The app does not know the status “{doc.status}”.</p>}</>);
  }
}
