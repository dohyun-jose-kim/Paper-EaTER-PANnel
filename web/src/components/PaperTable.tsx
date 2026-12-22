// The per-paper rows of the Dashboard, also used beside the Import drop box.
import type { PaperRecord } from "../api/types";
import { useDrafts } from "../lib/drafts";
import { href, shortId, type PipelineStage } from "../lib/hooks";
import { usePapers } from "../lib/papers";
import { STAGE_LABEL, tabForStage } from "../lib/stages";

const NONE = "—";

/** persistence adds the column that tells saved from unsaved work. */
export function PaperTable({ papers, persistence }: { papers: PaperRecord[]; persistence?: boolean }) {
  const drafts = useDrafts();
  return (
    <div className="table-scroll">
      <table>
        <thead>
          <tr>
            <th scope="col">Paper</th>
            <th scope="col">Stage</th>
            <th scope="col">Status</th>
            {persistence && <th scope="col">Persistence</th>}
            <th scope="col">Action</th>
          </tr>
        </thead>
        <tbody>
          {papers.map((p) => {
            const st = (p.stage || "import") as PipelineStage;
            const tab = tabForStage(p.stage);
            const unsavedStages = Object.keys(drafts[p.digest]?.unsaved ?? {});
            const cls = { error: "failed", running: "", waiting: "review", done: "reviewed" }[p.status || "running"];
            return (
              <tr key={p.digest}>
                <td>
                  <span className="mono meta">
                    PDF {shortId(p.sourceDigest || p.digest)} · {p.filename}
                  </span>
                  <a className="title-link" href={href({ screen: "paper", id: p.digest, tab })}>
                    {p.title || p.filename}
                  </a>
                </td>
                <td>{STAGE_LABEL[st]}</td>
                <td>
                  <span className={"status " + cls}>{p.status || NONE}</span>
                </td>
                {persistence && (
                  <td className={unsavedStages.length > 0 ? "status review" : ""}>
                    {unsavedStages.length > 0 ? `Unsaved changes (${unsavedStages.join(", ")})` : p.current ? "Result written" : "Source saved"}
                  </td>
                )}
                <td>
                  <a className="button" href={href({ screen: "paper", id: p.digest, tab })}>
                    Open {STAGE_LABEL[tab]}
                  </a>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

/** The papers already imported in this profile or workspace. */
export function ImportedPapers() {
  const papers = usePapers();
  return (
    <section className="imported-papers" aria-label="Imported papers">
      <h2>Imported papers</h2>
      {papers.error && <p className="notice error">{papers.error.message}</p>}
      {papers.data?.length === 0 && <p className="muted">No papers imported yet.</p>}
      {!!papers.data?.length && <PaperTable papers={papers.data} />}
    </section>
  );
}
