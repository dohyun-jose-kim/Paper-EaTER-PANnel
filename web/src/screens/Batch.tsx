import { useEffect, useRef, useState } from "react";
import { ApiError, api, getJSON, newRequestId, parse, postJSON } from "../api/client";
import { useEvents } from "../api/events";
import { go, setBatchReview, shortId, useResource } from "../lib/hooks";

import type { Bibliography, Similar } from "../api/types";

type Candidate = Bibliography & { id: string; source: string };
type Row = { id: string; name: string; digest: string; title: string; journal: string; similar?: Similar[] };
type Batch = { id: string; rows: Row[] };
type Decision = { row: string; action: string; target: string; role: string; rejected?: string[] };
const blank = (row: string): Decision => ({ row, action: "", target: "", role: "" });
const catalog = () => getJSON<Candidate[]>("/api/catalog");
const label = (p: Candidate) => [p.title.value, p.journal.value || "Unknown journal", "PDF " + shortId(p.source)].join(" · ");
export function Catalog() {
  const options = useResource(catalog, [], ["paper"]);
  const [query, search] = useState("");
  const [pending, select] = useState<Candidate>();
  const [error, setError] = useState("");
  const [busy, working] = useState(false);
  const key = useRef("");
  async function link() {
    if (!pending || busy) return;
    working(true);
    try {
      const r = await postJSON<{ entries: string[] }>("/api/catalog/link", { paper: pending.id, role: "main", request: key.current });
      go({ screen: "paper", id: r.entries[0], tab: "plan" });
    } catch (e) {
      setError((e as Error).message);
    } finally {
      working(false);
    }
  }
  return (
    <details>
      <summary>Find an existing paper</summary>
      <label>
        Search the shared catalog <input value={query} onChange={(e) => search(e.target.value)} />
      </label>
      <ul>
        {options.data
          ?.filter((p) => label(p).toLowerCase().includes(query.toLowerCase()))
          .map((p) => (
            <li key={p.id}>
              <button
                disabled={busy}
                onClick={() => {
                  select(p);
                  key.current = newRequestId();
                }}
              >
                {label(p)}
              </button>
            </li>
          ))}
      </ul>
      {pending && (
        <p>
          {label(pending)}{" "}
          <button disabled={busy} onClick={() => void link()}>
            Link to this profile
          </button>
        </p>
      )}
      {(error || options.error) && <p role="alert">{error || options.error?.message}</p>}
    </details>
  );
}

/** SimilarPapers names papers that can be the same paper. It only informs. */
export function SimilarPapers({ papers }: { papers?: Similar[] }) {
  if (!papers?.length) return null;
  return (
    <div className="notice attention">
      <p>This can be a paper that is already in the catalog. A preprint and its published version stay separate papers.</p>
      <ul>
        {papers.map((p) => (
          <li key={p.id}>
            Same {p.reason === "doi" ? "DOI" : "title"} · {label(p)}
          </li>
        ))}
      </ul>
    </div>
  );
}

type Stopped = "unsupported";
/** stopSelection checks one whole picker or drop selection before any upload.
 *  Several PDFs are allowed; a non-PDF file stops the whole selection. */
export function stopSelection(files: File[]): Stopped | undefined {
  const pdfs = files.filter((f) => f.type === "application/pdf" || /\.pdf$/i.test(f.name)).length;
  if (pdfs < files.length) return "unsupported";
}
export function SelectionStopped({ reason }: { reason: Stopped }) {
  void reason;
  return (
    <p className="notice error" role="alert">
      Only PDF files can be imported. No file from this selection was imported.
    </p>
  );
}

// LLM-Proposed: identity of a selected file, to drop exact duplicates when files are added.
const fileKey = (f: File) => `${f.name}|${f.size}|${f.lastModified}`;

export function BatchImport() {
  const options = useResource(catalog, [], ["paper"]);
  const [batch, setBatch] = useState<Batch>();
  const [decisions, decide] = useState<Decision[]>([]);
  const [busy, working] = useState(false);
  const [error, setError] = useState("");
  const [stopped, setStopped] = useState<Stopped>();
  const [abandoned, setAbandoned] = useState("");
  const [submitted, setSubmitted] = useState(false);
  const key = useRef("");
  const active = useRef("");
  const files = useRef<File[]>([]); // the files of the open batch
  // True while open() discards and reopens a batch: its own discard event must not close the new batch.
  const reopening = useRef(false);
  useEvents(["batch-discarded"], () => {
    if (reopening.current) return;
    void getJSON<{ id: string }>("/api/batch/status")
      .then((s) => {
        if (!s.id && !reopening.current) {
          active.current = "";
          files.current = [];
          setBatchReview(null);
          setBatch(undefined);
          setAbandoned("");
        }
      })
      .catch(() => {});
  });
  useEffect(() => {
    let live = true;
    getJSON<{ id: string }>("/api/batch/status")
      .then((s) => {
        if (live && s.id) setAbandoned(s.id);
      })
      .catch((e) => {
        if (live) setError(e.message);
      });
    return () => {
      live = false;
    };
  }, []);
  useEffect(() => {
    if (!batch) return;
    setBatchReview(() => discardBatch(batch.id)); // set here: the previous batch's cleanup runs first
    const warn = (e: BeforeUnloadEvent) => {
      e.preventDefault();
      e.returnValue = "";
    };
    const discardOnExit = () => {
      if (active.current) void postJSON("/api/batch/discard", { batch: active.current }, true).catch(() => {});
    };
    addEventListener("beforeunload", warn);
    addEventListener("pagehide", discardOnExit);
    return () => {
      setBatchReview(null);
      removeEventListener("beforeunload", warn);
      removeEventListener("pagehide", discardOnExit);
    };
  }, [batch]);
  async function open(picked: File[]) {
    if (!picked.length) return;
    const stop = stopSelection(picked);
    setStopped(stop);
    setError("");
    if (stop) return;
    // LLM-Proposed: the backend has no append call. Keep the files, discard the open batch
    // without asking and open a new batch with the old and the new files.
    const seen = new Set<string>();
    const all = [...files.current, ...picked].filter((f) => !seen.has(fileKey(f)) && !!seen.add(fileKey(f)));
    const old = batch;
    const oldDecisions = decisions;
    const form = new FormData();
    all.forEach((f) => form.append("file", f, f.name));
    working(true);
    reopening.current = true;
    try {
      if (active.current) {
        await postJSON("/api/batch/discard", { batch: active.current });
        active.current = "";
      }
      const b = await parse<Batch>(await api("/api/batch/open", { method: "POST", body: form }));
      active.current = b.id;
      files.current = all;
      // Carry decisions over to rows with the same file name and digest; other rows start blank.
      // Each old row matches at most one new row, so two files with the same name and digest keep their own decisions.
      const used = new Set<number>();
      const match = b.rows.map((r) => {
        const i = old?.rows.findIndex((o, k) => !used.has(k) && o.name === r.name && o.digest === r.digest) ?? -1;
        if (i >= 0) used.add(i);
        return i;
      });
      const idMap = new Map<string, string>();
      b.rows.forEach((r, n) => {
        if (match[n] >= 0) idMap.set(old!.rows[match[n]].id, r.id);
      });
      decide(
        b.rows.map((r, n) => {
          const i = match[n];
          const d = i >= 0 ? oldDecisions[i] : undefined;
          if (!d) return blank(r.id);
          if (d.target.startsWith("row:")) {
            const t = idMap.get(d.target.slice(4));
            return t ? { ...d, row: r.id, target: "row:" + t } : { ...blank(r.id), rejected: d.rejected };
          }
          return { ...d, row: r.id };
        }),
      );
      setSubmitted(false);
      setBatch(b);
      key.current = newRequestId();
    } catch (e) {
      setError((e as Error).message);
      if (old && !active.current) {
        // The old batch is gone after a failed re-open.
        files.current = [];
        setBatchReview(null);
        setBatch(undefined);
      }
    } finally {
      reopening.current = false;
      working(false);
    }
  }
  function change(id: string, next: Decision) {
    key.current = newRequestId();
    setError("");
    const removesParent = next.action !== "register" && decisions.some((d) => d.target === "row:" + id);
    if (removesParent) setError("The main paper changed. Choose the affected files again.");
    decide((ds) => ds.map((d) => (d.row === id ? next : removesParent && d.target === "row:" + id ? blank(d.row) : d)));
  }
  // Discard without asking. Brand, menu, profile change, Back and Quit ask first (leaveBatchReview).
  async function discardBatch(id: string) {
    try {
      await postJSON("/api/batch/discard", { batch: id });
    } catch (e) {
      // Show why, and rethrow so that leaving the review is cancelled.
      setError(e instanceof Error ? e.message : "Could not discard the batch.");
      throw e;
    }
    active.current = "";
    files.current = [];
    setBatchReview(null);
    setBatch(undefined);
    setAbandoned("");
    setError("");
  }
  async function discard(id: string) {
    if (!window.confirm("Discard all selections in this batch? You will need to select the PDFs again.")) return;
    working(true);
    try {
      await discardBatch(id);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      working(false);
    }
  }
  async function register() {
    if (!batch) return;
    working(true);
    setSubmitted(true);
    setError("");
    try {
      const result = await postJSON<{ entries: string[] }>("/api/batch/register", { request: key.current, batch: batch.id, decisions });
      active.current = "";
      files.current = [];
      setBatchReview(null);
      setBatch(undefined);
      if (result.entries.length === 1) go({ screen: "paper", id: result.entries[0], tab: "plan" });
      else go({ screen: "library" });
    } catch (e) {
      if (e instanceof ApiError && e.status >= 400 && e.status < 500) setSubmitted(false);
      setError((e as Error).message);
    } finally {
      working(false);
    }
  }
  const pickDisabled = busy || submitted || (!batch && !!abandoned);
  return (
    <>
      <h1>Import</h1>
      {!batch && abandoned && <button onClick={() => void discard(abandoned)}>Discard open batch</button>}
      <div className="import-layout">
        {/* Drop box first; the file rows sit on the right (U2b, 2026-12-22). */}
        <div
          className="drop import-drop"
          onDragOver={(e) => e.preventDefault()}
          onDrop={(e) => {
            e.preventDefault();
            if (!pickDisabled) void open(Array.from(e.dataTransfer.files));
          }}
        >
          <h2>Drop PDFs here</h2>
          <label>
            Import PDFs{" "}
            <input
              type="file"
              accept=".pdf,application/pdf"
              multiple
              disabled={pickDisabled}
              onChange={(e) => {
                const picked = Array.from(e.target.files ?? []);
                e.target.value = ""; // the same selection can be chosen again
                void open(picked);
              }}
            />
          </label>
        </div>
        <div className="import-files">
      {stopped && <SelectionStopped reason={stopped} />}
      {batch && (
        <>
          <div className="import-row import-head" aria-hidden="true">
            <span>File</span>
            <span>Title</span>
            <span>Journal</span>
            <span>Action</span>
          </div>
          {batch.rows.map((r, i) => {
            const d = decisions[i];
            const same = batch.rows.filter((o) => o.digest === r.digest && o.id !== r.id);
            return (
              <fieldset key={r.id} className="import-file" disabled={busy || submitted}>
                <legend className="visually-hidden">{r.name}</legend>
                <div className="import-row">
                  <span className="mono import-name" title={r.name}>
                    {r.name}
                  </span>
                  <span>
                    {r.title || r.name.replace(/\.pdf$/i, "")} <small>({r.title ? "PDF metadata" : "Filename fallback"})</small>
                  </span>
                  <span>{r.journal || "Unknown journal"}</span>
                  <select
                    aria-label={"Action for " + r.name}
                    value={d.action}
                    onChange={(e) => change(r.id, { ...blank(r.id), rejected: d.rejected, action: e.target.value })}
                  >
                    <option value="">Choose</option>
                    <option value="register">Register as a new paper</option>
                    <option value="link">Link to a paper</option>
                    <option value="exclude">Exclude this file</option>
                  </select>
                </div>
                <div className="import-more">
                {same.length > 0 && <p>Same bytes as {same.map((s) => s.name).join(", ")}</p>}
                {options.data
                  ?.filter((p) => p.source === r.digest)
                  .map((p) => (
                    <p key={p.id}>Matching original · {label(p)}</p>
                  ))}
                <SimilarPapers papers={r.similar} />
                {!!options.data?.length && (
                  <details>
                    <summary>Compare catalog candidates</summary>
                    {options.data.map((p) => (
                      <label key={p.id}>
                        <input
                          type="checkbox"
                          disabled={d.target === p.id}
                          checked={d.rejected?.includes(p.id) ?? false}
                          onChange={(e) =>
                            change(r.id, {
                              ...d,
                              rejected: e.target.checked ? [...(d.rejected || []), p.id] : (d.rejected || []).filter((id) => id !== p.id),
                            })
                          }
                        />
                        Reject {label(p)} · {p.title.source} / {p.journal.source}
                      </label>
                    ))}
                  </details>
                )}
                {d.action === "link" && (
                  <>
                    <p className="meta">
                      Linked files share one title and journal. Use a link for a supplement or another copy of the same version. Register a
                      preprint and its published version as separate papers.
                    </p>
                    <label>
                      Paper{" "}
                      <select
                        value={d.target}
                        onChange={(e) =>
                          change(r.id, { ...d, target: e.target.value, rejected: (d.rejected || []).filter((id) => id !== e.target.value) })
                        }
                      >
                        <option value="">Choose a paper</option>
                        <optgroup label="Shared catalog">
                          {options.data?.map((p) => (
                            <option key={p.id} value={p.id}>
                              {label(p)}
                            </option>
                          ))}
                        </optgroup>
                        <optgroup label="Main papers in this batch">
                          {batch.rows
                            .filter((p, j) => p.id !== r.id && decisions[j].action === "register")
                            .map((p) => (
                              <option key={p.id} value={"row:" + p.id}>
                                {p.title || p.name} · {p.journal || "Unknown journal"}
                              </option>
                            ))}
                        </optgroup>
                      </select>
                    </label>
                    <label>
                      Role{" "}
                      <select value={d.role} onChange={(e) => change(r.id, { ...d, role: e.target.value })}>
                        <option value="">Choose a role</option>
                        <option value="main">Main paper</option>
                        <option value="supplement">Supplement</option>
                      </select>
                    </label>
                  </>
                )}
                </div>
              </fieldset>
            );
          })}
          <div className="actions">
            <button
              disabled={busy || !options.data || decisions.some((d) => !d.action || (d.action === "link" && (!d.target || !d.role)))}
              onClick={() => void register()}
            >
              {submitted ? "Retry submitted request" : "Register batch"}
            </button>
            <button disabled={busy || submitted} onClick={() => void discard(batch.id)}>
              Discard batch
            </button>
          </div>
        </>
      )}
      {(error || options.error) && <p role="alert">{error || options.error?.message}</p>}
      {busy && <p role="status">Processing…</p>}
        </div>
      </div>
    </>
  );
}

export function MetadataEditor({ paper, metadata, reload }: { paper: string; metadata: Bibliography; reload: () => void }) {
  const [field, setField] = useState<keyof Bibliography>("title");
  const [value, setValue] = useState("");
  const [scope, setScope] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  // The draft is based on the revision shown when editing started. A newer
  // correction that arrives meanwhile must conflict, not be replaced silently.
  const [base, setBase] = useState<string>();
  async function save() {
    setBusy(true);
    setError("");
    try {
      await postJSON("/api/bibliography", { paper, field, scope, value, revision: base ?? metadata[field].revision });
      reload();
      setValue("");
      setScope("");
      setBase(undefined);
    } catch (e) {
      setError((e as Error).message);
      setBase(undefined); // the next save is a decision made against the refreshed value
      reload();
    } finally {
      setBusy(false);
    }
  }
  return (
    <details>
      <summary>Bibliographic information</summary>
      <p>
        Title · {metadata.title.value} ({metadata.title.source})
      </p>
      <p>
        Journal · {metadata.journal.value || "Unknown"} ({metadata.journal.source})
      </p>
      <label>
        Field{" "}
        <select
          value={field}
          onChange={(e) => {
            setField(e.target.value as keyof Bibliography);
            setValue("");
            setScope("");
            setBase(undefined);
          }}
        >
          <option value="title">Title</option>
          <option value="journal">Journal</option>
        </select>
      </label>
      <label>
        Correction{" "}
        <input
          value={value}
          onChange={(e) => {
            if (base === undefined) setBase(metadata[field].revision);
            setValue(e.target.value);
          }}
        />
      </label>
      <label>
        Apply to{" "}
        <select value={scope} onChange={(e) => setScope(e.target.value)}>
          <option value="">Choose scope</option>
          <option value="profile">This profile only</option>
          <option value="global">Global</option>
        </select>
      </label>
      <button disabled={busy || !scope || !value.trim()} onClick={() => void save()}>
        Save correction
      </button>
      {error && <p role="alert">{error}</p>}
    </details>
  );
}
