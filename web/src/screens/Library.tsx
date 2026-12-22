import { useEffect, useRef, useState } from "react";
import * as ep from "../api/endpoints";
import { ImportedPapers } from "../components/PaperTable";
import type { PaperRecord } from "../api/types";
import { go, href, shortId, useResource } from "../lib/hooks";
import { usePapers } from "../lib/papers";
import { STAGE_LABEL, tabForStage } from "../lib/stages";
import { SelectionStopped, stopSelection } from "./Batch";

/**
 * paperState derives one display state from the backend stage and status.
 * key is a CSS class (see .status in app.css); text names the stage and status.
 */
export function paperState(p: Pick<PaperRecord, "stage" | "status">): { key: string; text: string } {
  if (!p.stage || !p.status) return { key: "imported", text: "Imported" };
  const label = STAGE_LABEL[p.stage];
  if (p.stage === "done") return { key: "reviewed", text: "Done" };
  const key = { error: "failed", running: "running", waiting: "review", done: "reviewed" }[p.status];
  return { key, text: `${label}: ${p.status}` };
}

export function Library() {
  // The shared list gives the counts and the "All" view; a size above 0 pages on the server.
  const full = usePapers();
  const [query, setQuery] = useState("");
  const [pageSize, setPageSize] = useState(50);
  const [page, setPage] = useState(1);
  const paged = pageSize > 0;
  const pageRes = useResource(
    paged ? () => ep.papersPage({ q: query, offset: (page - 1) * pageSize, limit: pageSize }) : null,
    [query, page, pageSize],
    ["paper-summary", "paper", "trash"],
  );
  const list = paged ? pageRes : full;

  const all = full.data ?? [];
  const filtered = all.filter((p) => ((p.title ?? "") + " " + p.filename).toLowerCase().includes(query.toLowerCase()));
  const pageItems = pageRes.data?.items;
  const shownCount = paged ? (pageRes.data?.total ?? 0) : filtered.length;
  const totalPages = paged ? Math.max(1, Math.ceil(shownCount / pageSize)) : 1;
  const safePage = Math.min(page, totalPages);
  const visible = (paged ? pageItems : filtered) ?? [];
  // A page past the end (papers left the list) steps back to the last page.
  useEffect(() => {
    if (paged && pageRes.data && page > totalPages) setPage(totalPages);
  }, [paged, pageRes.data, page, totalPages]);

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
          Papers <small className="mono">{full.data?.length ?? "—"}</small>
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
            Waiting: <strong className="mono">{counts.review ?? 0}</strong>
          </span>
          <span>
            Done: <strong className="mono">{counts.reviewed ?? 0}</strong>
          </span>
          {(counts.failed ?? 0) > 0 && (
            <span>
              Error: <strong className="mono">{counts.failed}</strong>
            </span>
          )}
        </div>
      )}
      {list.error && <p className="notice error">{list.error.message}</p>}
      {full.data && full.data.length === 0 && <p>No papers yet. Import a PDF to start.</p>}
      {full.data && full.data.length > 0 && list.data && shownCount === 0 && <p>No matching papers.</p>}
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
                          href={href({ screen: "paper", id: p.digest, tab: tabForStage(p.stage) })}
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
          {shownCount > 50 && (
            <div className="pagination-bar">
              <span className="meta mono">
                Showing {pageSize > 0 ? `${(safePage - 1) * pageSize + 1}–${Math.min(safePage * pageSize, shownCount)}` : `1–${shownCount}`} of{" "}
                {shownCount}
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
  const sending = useRef(false);
  const send = async (files: File[]) => {
    if (!files.length || sending.current) return;
    const stop = stopSelection(files);
    setStopped(stop);
    setError("");
    if (stop) return;
    // LLM-Proposed: import the files one after another; one file opens its Plan tab, several open the Library.
    let last = "";
    sending.current = true;
    try {
      for (const [i, file] of files.entries()) {
        setBusy(`Importing ${i + 1} of ${files.length}: ${file.name}…`);
        last = (await ep.importPaper(file)).digest;
      }
      if (files.length === 1) go({ screen: "paper", id: last, tab: "plan" });
      else go({ screen: "library" });
    } catch (e) {
      setError(e instanceof Error ? e.message : "Import failed.");
    } finally {
      sending.current = false;
      setBusy("");
    }
  };
  return (
    <>
      <h1>Import</h1>
      <div className="import-layout">
        <div
          className="drop import-drop"
          onDragOver={(e) => e.preventDefault()}
          onDrop={(e) => {
            e.preventDefault();
            void send(Array.from(e.dataTransfer.files));
          }}
        >
          <h2>Drop PDFs here</h2>
          <input
            type="file"
            accept="application/pdf,.pdf"
            aria-label="Import PDFs"
            multiple
            disabled={!!busy}
            onChange={(e) => {
              const files = Array.from(e.target.files ?? []);
              e.target.value = ""; // the same selection can be chosen again
              void send(files);
            }}
          />
        </div>
        <div className="import-files">
          {stopped && <SelectionStopped reason={stopped} />}
          {busy && <p className="notice">{busy}</p>}
          {error && <p className="notice error">{error}</p>}
          <ImportedPapers />
        </div>
      </div>
    </>
  );
}
