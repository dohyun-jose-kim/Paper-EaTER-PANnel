// Deletion, trash and consistency notice (H-02). Deleting moves a paper or a
// run to the app trash after the user confirms the list of dependent records.
import { useEffect, useRef, useState } from "react";
import { ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import type { Dependent, PaperDetail, TrashPlan } from "../api/types";
import { shortId, shortRun, useResource } from "../lib/hooks";

const size = (n?: number) => (!n ? "" : n < 1048576 ? `${Math.max(1, Math.round(n / 1024))} KB` : `${(n / 1048576).toFixed(1)} MB`);

function List({ items }: { items: Dependent[] }) {
  return (
    <ul>
      {items.map((i, n) => (
        <li key={i.kind + i.label + n}>
          {i.label}
          {!!i.count && <span className="mono"> · {i.count}</span>}
          {!!i.bytes && <span className="mono"> · {size(i.bytes)}</span>}
          {i.detail && <small className="meta block">{i.detail}</small>}
        </li>
      ))}
    </ul>
  );
}

/** Modal with no preselected choice: focus goes to the title. */
function Modal({ open, title, children }: { open: boolean; title: string; children: React.ReactNode }) {
  const dialog = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const d = dialog.current;
    if (!d) return;
    if (open && !d.open) {
      d.showModal();
      d.querySelector<HTMLElement>("h2")?.focus();
    }
    if (!open && d.open) d.close();
  }, [open]);
  return (
    <dialog ref={dialog} aria-label={title} onCancel={(e) => e.preventDefault()}>
      <h2 tabIndex={-1}>{title}</h2>
      {open && children}
    </dialog>
  );
}

function DeleteButton({ kind, entry, run, label, done }: { kind: "paper" | "run"; entry: string; run?: string; label: string; done: () => void }) {
  const [open, setOpen] = useState(false);
  const [plan, setPlan] = useState<TrashPlan>();
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);
  const load = async (message = "") => {
    setBusy(true);
    try {
      setPlan(await ep.trashPlan(kind, entry, run));
      setNote(message);
    } catch (e) {
      setNote(e instanceof Error ? e.message : "Could not list the dependent records.");
    } finally {
      setBusy(false);
    }
  };
  const close = () => {
    setOpen(false);
    setPlan(undefined);
    setNote("");
  };
  const confirm = async () => {
    if (!plan) return;
    setBusy(true);
    try {
      await ep.trashMove(plan);
      close();
      done();
    } catch (e) {
      if (e instanceof ApiError && e.conflict && (e.body as { error?: string })?.error === "list_changed") await load("The list changed. Check it again before you confirm.");
      else setNote(e instanceof Error ? e.message : "Could not move to the trash.");
    } finally {
      setBusy(false);
    }
  };
  return (
    <>
      <button
        type="button"
        onClick={() => {
          setOpen(true);
          void load();
        }}
      >
        {label}
      </button>
      <Modal open={open} title={kind === "paper" ? "Move this paper to the trash?" : "Move this run to the trash?"}>
        {!plan && !note && <p className="muted">Listing dependent records…</p>}
        {plan && (
          <>
            <p>{plan.title}</p>
            <p>These records move to the trash with it:</p>
            <List items={plan.items} />
            <p>These stay:</p>
            <ul>
              {plan.kept.map((k) => (
                <li key={k}>{k}</li>
              ))}
            </ul>
            <p className="meta">Items stay in the trash until you empty it or the retention period ends. You can put them back before then.</p>
            {plan.blocked && <p className="notice error">{plan.blocked}</p>}
          </>
        )}
        {note && <p className={"notice " + (plan ? "attention" : "error")}>{note}</p>}
        <div className="actions">
          <button type="button" onClick={close}>
            Cancel
          </button>
          {plan && !plan.blocked && (
            <button type="button" className="danger" disabled={busy} onClick={() => void confirm()}>
              Move to trash
            </button>
          )}
        </div>
      </Modal>
    </>
  );
}

/** PaperDelete deletes the whole paper entry of the current profile. */
export function PaperDelete({ paper, done }: { paper: PaperDetail; done: () => void }) {
  return <DeleteButton kind="paper" entry={paper.digest} label="Delete paper…" done={done} />;
}

/** PaperRuns lists the runs of a paper, each with a Delete action. */
export function PaperRuns({ paper, reload }: { paper: PaperDetail; reload: () => void }) {
  if (!paper.runs.length) return null;
  return (
    <section className="panel">
      <h2>Runs</h2>
      <table>
        <tbody>
          {paper.runs.map((r) => (
            <tr key={r.runId}>
              <td className="mono">{shortRun(r.runId)}</td>
              <td>{r.state}</td>
              <td>
                <DeleteButton kind="run" entry={paper.digest} run={r.runId} label="Delete…" done={reload} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

/** TrashPanel lists the trash of the current profile. */
export function TrashPanel() {
  const list = useResource(ep.trashList, [], ["trash"]);
  const [open, setOpen] = useState(false);
  const [error, setError] = useState("");
  const data = list.data;
  if (!data) {
    const missing = list.error instanceof ApiError && list.error.status === 404; // no trash in this build
    return list.error && !missing ? <p className="notice error">{list.error.message}</p> : null;
  }
  const act = async (f: () => Promise<unknown>) => {
    setError("");
    try {
      await f();
      setOpen(false);
      list.reload();
    } catch (e) {
      setError(e instanceof Error ? e.message : "The action failed.");
      if (e instanceof ApiError && e.conflict) list.reload();
    }
  };
  return (
    <section className="panel measure">
      <h2>
        Trash <small className="mono">{data.items.length}</small>
      </h2>
      <p className="meta">Items older than {data.retentionDays} days are deleted permanently.</p>
      {error && <p className="notice error">{error}</p>}
      {data.items.length === 0 ? (
        <p>The trash is empty.</p>
      ) : (
        <>
          <table>
            <tbody>
              {data.items.map((i) => (
                <tr key={i.id}>
                  <td>
                    {i.kind === "paper" ? "Paper" : "Run"} · {i.title || shortId(i.entry)}
                    {i.run && <span className="mono meta block">Run {shortRun(i.run)}</span>}
                    <small className="meta block">Deleted permanently after {new Date(i.expires).toLocaleDateString()}</small>
                  </td>
                  <td>
                    <button type="button" onClick={() => void act(() => ep.trashPutBack(i.id))}>
                      Put back
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          <div className="actions">
            <button type="button" onClick={() => setOpen(true)}>
              Empty trash…
            </button>
          </div>
        </>
      )}
      <Modal open={open} title="Delete permanently?">
        <p>This deletes {data.items.length} items in the trash permanently. It cannot be undone.</p>
        <div className="actions">
          <button type="button" onClick={() => setOpen(false)}>
            Cancel
          </button>
          <button type="button" className="danger" onClick={() => void act(() => ep.trashEmpty(data.digest))}>
            Delete permanently
          </button>
        </div>
      </Modal>
    </section>
  );
}

/** ConsistencyNotice shows a plain list when records and files disagree. It repairs nothing. */
export function ConsistencyNotice() {
  const r = useResource(ep.consistency, [], []);
  const state = r.data?.state;
  useEffect(() => {
    if (state !== "pending" && state !== "running") return;
    const t = setTimeout(r.reload, 3000);
    return () => clearTimeout(t);
  }, [state, r.data]);
  if (!r.data) return null;
  if (r.data.state === "failed") return <p className="notice error">The consistency check failed: {r.data.error}</p>;
  if (r.data.state !== "done" || r.data.mismatches.length === 0) return null;
  return (
    <div className="notice attention">
      <p>Records and files disagree in {r.data.mismatches.length} places. The app changed nothing. If you restored a backup, check these items.</p>
      <ul>
        {r.data.mismatches.map((m, i) => (
          <li key={i}>
            {m.kind} <span className="mono">{m.kind === "run" ? shortRun(m.subject) : shortId(m.subject)}</span>: {m.detail}
          </li>
        ))}
      </ul>
    </div>
  );
}
