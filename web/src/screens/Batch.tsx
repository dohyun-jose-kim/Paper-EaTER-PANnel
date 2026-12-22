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

type Stopped = "batch" | "unsupported";
/** stopSelection checks one whole picker or drop selection before any upload.
 *  The "batch" case is temporary: remove it once batch input is verified as stable (#34). */
export function stopSelection(files: File[]): Stopped | undefined {
  const pdfs = files.filter((f) => f.type === "application/pdf" || /\.pdf$/i.test(f.name)).length;
  if (pdfs > 1) return "batch";
  if (pdfs < files.length) return "unsupported";
}
export function SelectionStopped({ reason }: { reason: Stopped }) {
  if (reason === "unsupported")
    return (
      <p className="notice error" role="alert">
        Only a single PDF file can be imported. No file from this selection was imported.
      </p>
    );
  return (
    <p className="notice attention" role="alert">
      we are currently working on batch input stability issue.
      <br />
      thank you for your patience.
    </p>
  );
}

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
  useEvents(["batch-discarded"], () => {
    void getJSON<{ id: string }>("/api/batch/status")
      .then((s) => {
        if (!s.id) {
          active.current = "";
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
  async function open(files: File[]) {
    if (!files.length) return;
    const stop = stopSelection(files);
    setStopped(stop);
    setError("");
    if (stop) return;
    const form = new FormData();
    files.forEach((f) => form.append("file", f, f.name));
    working(true);
    try {
      const b = await parse<Batch>(await api("/api/batch/open", { method: "POST", body: form }));
      active.current = b.id;
      setBatchReview(() => discardBatch(b.id));
      setSubmitted(false);
      setBatch(b);
      decide(b.rows.map((r) => blank(r.id)));
      key.current = newRequestId();
    } catch (e) {
      setError((e as Error).message);
    } finally {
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
  return (
    <>
      {!batch && <a href="#/library">Library</a>}
      <h1>{batch ? "Batch Review" : "Import PDFs"}</h1>
      {!batch &&
        (abandoned ? (
          <button onClick={() => void discard(abandoned)}>Discard open batch and select PDFs again</button>
        ) : (
          <label>
            Select one or more PDFs{" "}
            <input
              type="file"
              accept=".pdf,application/pdf"
              multiple
              disabled={busy}
              onChange={(e) => {
                const files = Array.from(e.target.files ?? []);
                e.target.value = ""; // the same selection can be chosen again
                void open(files);
              }}
            />
          </label>
        ))}
      {stopped && <SelectionStopped reason={stopped} />}
      {batch && (
        <>
          <p>Review every file before registration. Closing this review discards its selections.</p>
          {batch.rows.map((r, i) => {
            const d = decisions[i];
            const same = batch.rows.filter((o) => o.digest === r.digest && o.id !== r.id);
            return (
              <fieldset key={r.id} disabled={busy || submitted}>
                <legend>{r.name}</legend>
                <p>
                  {r.title || r.name.replace(/\.pdf$/i, "")} <small>({r.title ? "PDF metadata" : "Filename fallback"})</small> ·{" "}
                  {r.journal || "Unknown journal"}
                </p>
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
                <label>
                  Action{" "}
                  <select value={d.action} onChange={(e) => change(r.id, { ...blank(r.id), rejected: d.rejected, action: e.target.value })}>
                    <option value="">Choose</option>
                    <option value="register">Register as a new paper</option>
                    <option value="link">Link to a paper</option>
                    <option value="exclude">Exclude this file</option>
                  </select>
                </label>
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
