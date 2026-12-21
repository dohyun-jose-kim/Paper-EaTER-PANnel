import { useState } from "react";
import * as ep from "../api/endpoints";
import type { PaperRecord } from "../api/types";
import { go, href, shortId, useResource } from "../lib/hooks";
import { SelectionStopped, stopSelection } from "./Batch";

/** paperState derives one display state from the latest run and review counts. */
export function paperState(p: Pick<PaperRecord, "latestRun" | "documentStatus" | "reviewCounts">): { key: string; text: string } {
  const run = p.latestRun;
  const open = p.reviewCounts?.unresolved ?? 0;
  if (!run) return { key: "imported", text: "Imported" };
  if (run.state === "draft") return { key: "planned", text: "Plan not approved" };
  if (run.state === "finished" && p.documentStatus && p.documentStatus !== "usable") return { key: "failed", text: "No usable result" };
  if (run.state === "finished")
    return open ? { key: "review", text: `Review waiting ${open}` } : { key: "reviewed", text: "Review complete" };
  if (run.state === "interrupted") return { key: "failed", text: "Run interrupted" };
  if (run.state === "change_paused") return { key: "review", text: "Paused: CLI changed" };
  return { key: "running", text: "Running" };
}

export function Library() {
  const list = useResource(ep.papers, [], ["paper", "run", "review", "changeset"]);
  const [query, setQuery] = useState("");
  const [pageSize, setPageSize] = useState(50);
  const [page, setPage] = useState(1);

  const all = list.data ?? [];
  const shown = all.filter((p) => ((p.title ?? "") + " " + p.filename).toLowerCase().includes(query.toLowerCase()));
  const totalPages = pageSize > 0 ? Math.max(1, Math.ceil(shown.length / pageSize)) : 1;
  const safePage = Math.min(page, totalPages);
  const visible = pageSize > 0 ? shown.slice((safePage - 1) * pageSize, safePage * pageSize) : shown;

  const counts = all.reduce(
    (acc, p) => {
      const k = paperState(p).key;
      acc[k] = (acc[k] ?? 0) + 1;
      return acc;
    },
    {} as Record<string, number>,
  );

  return (
    <>
      <div className="heading">
        <h1>Paper library</h1>
        <a className="button primary" href="#/import">
          Import paper
        </a>
      </div>
      <div className="collection-bar">
        <h2>
          Papers <small className="mono">{list.data?.length ?? "—"}</small>
        </h2>
        <input
          aria-label="Search papers"
          placeholder="Search papers"
          value={query}
          onChange={(e) => {
            setQuery(e.target.value);
            setPage(1);
          }}
        />
      </div>
      {all.length > 0 && (
        <div className="summary-strip" aria-label="Library status summary">
          <span>
            Running: <strong className="mono">{counts.running ?? 0}</strong>
          </span>
          <span>
            Review waiting: <strong className="mono">{counts.review ?? 0}</strong>
          </span>
          <span>
            Review complete: <strong className="mono">{counts.reviewed ?? 0}</strong>
          </span>
          {(counts.failed ?? 0) > 0 && (
            <span>
              No usable result / interrupted: <strong className="mono">{counts.failed}</strong>
            </span>
          )}
        </div>
      )}
      {list.error && <p className="notice error">{list.error.message}</p>}
      {list.data && list.data.length === 0 && <p>No papers yet. Import a PDF to start.</p>}
      {list.data && list.data.length > 0 && shown.length === 0 && <p>No matching papers.</p>}
      {visible.length > 0 && (
        <>
          <div className="table-scroll">
            <table>
              <thead>
                <tr>
                  <th scope="col">Paper</th>
                  <th scope="col">Status</th>
                  <th scope="col" className="num">
                    Pages
                  </th>
                </tr>
              </thead>
              <tbody>
                {visible.map((p) => {
                  const st = paperState(p);
                  return (
                    <tr key={p.digest}>
                      <td>
                        <span className="mono meta">
                          PDF {shortId(p.sourceDigest || p.digest)} · {p.filename}
                        </span>
                        <a
                          className="title-link"
                          href={href({ screen: "paper", id: p.digest, tab: st.key === "review" || st.key === "reviewed" ? "review" : "plan" })}
                        >
                          {p.title || p.filename}
                        </a>
                      </td>
                      <td>
                        <span className={"status " + st.key}>{st.text}</span>
                      </td>
                      <td className="num mono">{p.pages}</td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
          {shown.length > 50 && (
            <div className="pagination-bar">
              <span className="meta mono">
                Showing {pageSize > 0 ? `${(safePage - 1) * pageSize + 1}–${Math.min(safePage * pageSize, shown.length)}` : `1–${shown.length}`} of{" "}
                {shown.length}
              </span>
              <div className="actions">
                <label className="meta">
                  Per page{" "}
                  <select
                    value={String(pageSize)}
                    onChange={(e) => {
                      setPageSize(Number(e.target.value));
                      setPage(1);
                    }}
                  >
                    <option value="50">50</option>
                    <option value="100">100</option>
                    <option value="0">All</option>
                  </select>
                </label>
                {pageSize > 0 && totalPages > 1 && (
                  <>
                    <button type="button" disabled={safePage <= 1} onClick={() => setPage((p) => Math.max(1, p - 1))}>
                      Previous
                    </button>
                    <span className="mono meta">
                      Page {safePage} of {totalPages}
                    </span>
                    <button type="button" disabled={safePage >= totalPages} onClick={() => setPage((p) => Math.min(totalPages, p + 1))}>
                      Next
                    </button>
                  </>
                )}
              </div>
            </div>
          )}
        </>
      )}
    </>
  );
}

export function Import() {
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [stopped, setStopped] = useState<ReturnType<typeof stopSelection>>();
  const send = async (files: File[]) => {
    if (!files.length) return;
    const stop = stopSelection(files);
    setStopped(stop);
    setError("");
    if (stop) return;
    const file = files[0];
    setBusy(`Importing ${file.name} (${(file.size / 1048576).toFixed(1)} MB)…`);
    try {
      const p = await ep.importPaper(file);
      go({ screen: "paper", id: p.digest, tab: "plan" });
    } catch (e) {
      setError(e instanceof Error ? e.message : "Import failed.");
    } finally {
      setBusy("");
    }
  };
  return (
    <div className="measure">
      <a className="back" href="#/">
        Library
      </a>
      <h1>Import paper</h1>
      <div
        className="drop"
        onDragOver={(e) => e.preventDefault()}
        onDrop={(e) => {
          e.preventDefault();
          void send(Array.from(e.dataTransfer.files));
        }}
      >
        <h2>Drop a PDF here</h2>
        <p>The app copies the file into its workspace. The original file is not changed.</p>
        <input
          type="file"
          accept="application/pdf,.pdf"
          disabled={!!busy}
          onChange={(e) => {
            const files = Array.from(e.target.files ?? []);
            e.target.value = ""; // the same selection can be chosen again
            void send(files);
          }}
        />
      </div>
      {stopped && <SelectionStopped reason={stopped} />}
      {busy && <p className="notice">{busy}</p>}
      {error && <p className="notice error">{error}</p>}
    </div>
  );
}
