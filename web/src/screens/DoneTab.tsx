// Done: the written result (read-only), the revision history (view only), the
// stored name (read-only), the export and the run history.
import { useCallback, useEffect, useState, type ReactNode } from "react";
import { api, ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import type { PaperDetail, ResultImage } from "../api/types";
import { Markdown } from "../components/Markdown";
import { PaperSideList } from "../components/PaperSideList";
import { go, href, shortRun, useResource } from "../lib/hooks";
import { PaperRuns } from "./Trash";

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

export function DoneTab({ paper, reload }: { paper: PaperDetail; reload: () => void }) {
  const res = useResource(() => ep.result(paper.digest), [paper.digest], ["result", "changeset", "run"]);
  const state = res.data;
  const current = state?.current ?? undefined;
  const nameRes = useResource(paper.catalogId && current ? () => ep.paperName(paper.digest) : null, [paper.digest, current?.revision], ["result"]);
  const exportRes = useResource(paper.catalogId ? () => ep.exportState(paper.digest) : null, [paper.digest, current?.revision], ["result"]);
  const [exportError, setExportError] = useState("");
  const [exportBusy, setExportBusy] = useState(false);
  const [exportedPath, setExportedPath] = useState("");
  const images = useResultImages(paper.digest, current?.revision, current?.images);
  const show = useCallback(() => go({ screen: "paper", id: paper.digest, tab: "review" }), [paper.digest]);

  // Left list of the stage's papers (version B, chosen 2026-12-22).
  const wrap = (body: ReactNode) => (
    <div className="stage-layout">
      <PaperSideList heading="Papers" current={paper.digest} tab="done" include={(p) => p.stage === "done"} />
      {body}
    </div>
  );

  useEffect(() => {
    setExportedPath("");
  }, [current?.revision, nameRes.data?.current?.revision]);

  if (res.error && !state)
    return wrap(
      <section className="panel">
        <p className="notice error">{res.error.message}</p>
        <button type="button" disabled={res.loading} onClick={res.reload}>
          Retry
        </button>
      </section>,
    );
  if (!state) return wrap(<p className="muted">Loading…</p>);
  const failures = current?.images.filter((i) => !i.file) ?? [];
  const exp = exportRes.data;

  const doExport = async () => {
    if (!exp?.name || !exp.revision || !exp.nameRevision) return;
    setExportError("");
    setExportBusy(true);
    try {
      const done = await ep.exportPaper(paper.digest, exp.name, exp.revision, exp.nameRevision);
      setExportedPath(done.folder ?? exp.folder ?? "");
      exportRes.reload();
    } catch (e) {
      if (e instanceof ApiError && e.conflict) {
        setExportError(
          (e.body as { error?: string })?.error === "version_conflict"
            ? "The result or name changed before export. Check the updated folder and try again."
            : e.message,
        );
        exportRes.reload();
      } else setExportError(e instanceof Error ? e.message : "Could not export this revision.");
    } finally {
      setExportBusy(false);
    }
  };

  return wrap(
    <section className="panel">
      {res.error && <p className="notice error">The result below is from the last successful load and can be out of date.</p>}
      {state.error && <p className="notice error">{state.error}</p>}
      {paper.stage !== "done" && (
        <p className="notice attention">
          {paper.stage === "finalize" ? (
            <>
              The paper is not finished. Go to <a href={href({ screen: "paper", id: paper.digest, tab: "finalize" })}>Finalize</a>.
            </>
          ) : (
            <>
              The newest result is not finished. Go to <a href={href({ screen: "paper", id: paper.digest, tab: "review" })}>Review</a>.
            </>
          )}
        </p>
      )}
      {!current ? (
        <p>No result is written yet.</p>
      ) : (
        <>
          {paper.catalogId && (
            <>
              <h3>Paper name</h3>
              {nameRes.error && <p className="notice error">{nameRes.error.message}</p>}
              {nameRes.data && (
                <p>
                  {nameRes.data.current ? (
                    <>
                      Stored name: <span className="mono">{nameRes.data.current.displayName}</span>
                    </>
                  ) : (
                    "No name is stored."
                  )}
                </p>
              )}
              <h3>Export</h3>
              {exportRes.error && <p className="notice error">{exportRes.error.message}</p>}
              {exp &&
                (exp.blocked ? (
                  <p className="notice attention">{exp.blocked}</p>
                ) : exp.exported ? (
                  <p className="notice">
                    {exportedPath === exp.folder ? "Exported to " : "This revision is already exported at "}
                    <span className="mono">{exp.folder}</span>.
                  </p>
                ) : (
                  <div className="actions">
                    <button type="button" disabled={exportBusy} onClick={() => void doExport()}>
                      Export
                    </button>
                    {exp.folder && (
                      <span className="meta">
                        Folder: <span className="mono">{exp.folder}</span>
                      </span>
                    )}
                  </div>
                ))}
              {exportError && <p className="notice error">{exportError}</p>}
            </>
          )}
          <h3>Result</h3>
          <p className="meta">
            Revision <span className="mono">{current.revision}</span> · Folder <span className="mono">{current.folder}</span>
            {" · Written from run "}
            <span className="mono">{shortRun(state.revisions.find((r) => r.current)?.run ?? "")}</span>
          </p>
          {failures.length > 0 && (
            <div className="notice attention">
              <p>
                <span className="mono">{failures.length}</span> {failures.length === 1 ? "image was" : "images were"} not written. The result is
                complete without {failures.length === 1 ? "it" : "them"}.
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
          <div className="doc-scroll" tabIndex={0} role="group" aria-label="Written Markdown">
            <Markdown text={current.markdown} pages={paper.pages} onShow={show} images={images} />
          </div>
        </>
      )}
      {state.revisions.length > 0 && (
        <>
          <h3>Revision history</h3>
          <table>
            <thead>
              <tr>
                <th scope="col">Revision</th>
                <th scope="col">Run</th>
                <th scope="col">Created</th>
                <th scope="col" className="num">
                  Images
                </th>
                <th scope="col" className="num">
                  Not written
                </th>
                <th scope="col">State</th>
              </tr>
            </thead>
            <tbody>
              {state.revisions.map((r) => (
                <tr key={r.revision}>
                  <td className="mono">{r.revision}</td>
                  <td className="mono">{shortRun(r.run)}</td>
                  <td>{r.error ? <span className="status review">{r.error}</span> : new Date(r.created).toLocaleString()}</td>
                  <td className="num mono">{r.images}</td>
                  <td className="num mono">{r.failed}</td>
                  <td>{r.current ? "Current" : "Earlier"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )}
      <h3>Run history</h3>
      <PaperRuns paper={paper} reload={reload} />
    </section>,
  );
}
