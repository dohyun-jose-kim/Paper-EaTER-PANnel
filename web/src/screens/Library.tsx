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
  const shown = (list.data ?? []).filter((p) => ((p.title ?? "") + " " + p.filename).toLowerCase().includes(query.toLowerCase()));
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
        <input aria-label="Search papers" placeholder="Search papers" value={query} onChange={(e) => setQuery(e.target.value)} />
      </div>
      {list.error && <p className="notice error">{list.error.message}</p>}
      {list.data && list.data.length === 0 && <p>No papers yet. Import a PDF to start.</p>}
      {list.data && list.data.length > 0 && shown.length === 0 && <p>No matching papers.</p>}
      {shown.length > 0 && (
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
            {shown.map((p) => {
              const st = paperState(p);
              return (
              <tr key={p.digest}>
                <td>
                  <span className="mono meta">
                    PDF {shortId(p.sourceDigest || p.digest)} · {p.filename}
                  </span>
                  <a className="title-link" href={href({ screen: "paper", id: p.digest, tab: st.key === "review" || st.key === "reviewed" ? "review" : "plan" })}>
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
    <>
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
    </>
  );
}
