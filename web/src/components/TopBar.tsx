// Header strip: product name, workspace navigation, per-paper run status and Quit.
// Follows 2026-12-20 Screen consequences: never displays vote/call counts ("3 of 5").
import { useEffect, useRef, useState } from "react";
import { ApiError, profileScope, getJSON, postJSON } from "../api/client";
import * as ep from "../api/endpoints";
import { stopStream, useConnection, useEvents } from "../api/events";
import type { Lifecycle, Notice, Question } from "../api/types";
import { clock, setBatchReviewOpen, shortCall, type Route } from "../lib/hooks";
import { PauseStrip } from "./PauseStrip";

const phaseLabel: Record<string, string> = {
  idle: "Idle",
  processing: "Processing",
  waiting: "Waiting for your review",
  stopping: "Stopping…",
  stopped: "Stopped — you can close this tab",
};

export function TopBar({ route }: { route: Route }) {
  const [state, setState] = useState<Lifecycle>();
  const [question, setQuestion] = useState<Question | null>(null);
  const [open, setOpen] = useState(false);
  const [notice, setNotice] = useState("");
  const [pending, setPending] = useState<Notice[]>([]);
  const loadNotices = () => void ep.notices().then(setPending, () => {});
  const connection = useConnection();
  const dialog = useRef<HTMLDialogElement>(null);
  const prevForce = useRef(false);
  const stateRef = useRef<Lifecycle>(undefined);
  stateRef.current = state;

  const apply = (s: Lifecycle) => {
    setState(s);
    if (s.ask) {
      setQuestion(s.ask);
      setOpen(true);
    } else if (s.phase === "stopped") {
      setQuestion(null);
      setOpen(false);
    }
    if (s.forceAvailable && !prevForce.current) setOpen(true);
    prevForce.current = s.forceAvailable;
    if (s.phase === "stopped") stopStream();
  };

  useEffect(() => {
    ep.lifecycle().then(apply, () => {});
    loadNotices();
  }, []);
  useEvents(["warning", "resync"], loadNotices);
  useEvents(["lifecycle", "ask", "asked"], (ev) => {
    if (ev.event === "lifecycle") apply(ev.data as Lifecycle);
    if (ev.event === "ask") {
      setQuestion(ev.data as Question);
      setOpen(true);
    }
    if (ev.event === "asked") {
      const id = (ev.data as Question).id;
      setQuestion((q) => {
        if (q?.id === id) setOpen(false);
        return q?.id === id ? null : q;
      });
    }
  });

  useEffect(() => {
    const d = dialog.current;
    if (!d) return;
    if (open && !d.open) {
      d.showModal();
      // No choice is preselected: focus the title, not the first button.
      d.querySelector<HTMLElement>("#quit-title")?.focus();
    }
    if (!open && d.open) d.close();
  }, [open]);

  useEffect(() => {
    const before = (e: BeforeUnloadEvent) => {
      const s = stateRef.current;
      if (s && !s.background && ["processing", "waiting", "stopping"].includes(s.phase)) e.preventDefault();
    };
    const hide = () => void ep.closing().catch(() => {});
    addEventListener("beforeunload", before);
    addEventListener("pagehide", hide);
    return () => {
      removeEventListener("beforeunload", before);
      removeEventListener("pagehide", hide);
    };
  }, []);

  const choose = async (choice: string) => {
    const answering = question;
    try {
      if (answering) await ep.answer(answering.id, choice);
      else await ep.quit(choice);
      setQuestion(null);
      setOpen(false);
    } catch (e) {
      setNotice(e instanceof Error ? e.message : "Could not reach the backend.");
    }
  };

  const onQuit = async () => {
    if (profileScope) {
      const b = await getJSON<{ id: string }>("/api/batch/status");
      if (b.id) {
        if (!confirm("Discard all batch selections before quitting?")) return;
        await postJSON("/api/batch/discard", { batch: b.id });
        setBatchReviewOpen(false);
        location.hash = "#/";
      }
    }
    if (state?.phase === "idle" && !state.needsQuitChoice) void choose("stop");
    else setOpen(true);
  };

  const onCancelCall = async () => {
    const current = state?.current;
    if (!current || !confirm(`Cancel the current call ${shortCall(current)}?`)) return;
    try {
      await ep.cancelCall(current);
    } catch (e) {
      setNotice(e instanceof ApiError && e.conflict ? "This call is no longer cancellable." : "Could not cancel the current call.");
    }
  };

  const active = state?.phase === "processing" && state.current;
  const pipelines = state ? `${state.pipelines} active ${state.pipelines === 1 ? "pipeline" : "pipelines"}` : "";
  const phaseSummary = state ? (phaseLabel[state.phase] ?? state.phase) : "";
  const reviews = state ? `${state.reviewsWaiting} review ${state.reviewsWaiting === 1 ? "item" : "items"} waiting` : "";

  return (
    <header className="topbar">
      <div className="bar-inner">
        <a className="brand" href="#/">
          Paper-EaTER-PANnel
        </a>
        <a href="#/dashboard" aria-current={route.screen === "dashboard" ? "page" : undefined}>
          Dashboard
        </a>
        <a href="#/" aria-current={route.screen === "library" || route.screen === "paper" ? "page" : undefined}>
          Library
        </a>
        <a href="#/import" aria-current={route.screen === "import" ? "page" : undefined}>
          Import
        </a>
        {profileScope && (
          <>
            <a href="#/settings" aria-current={route.screen === "settings" ? "page" : undefined}>
              Settings
            </a>
            <a href="#/trash" aria-current={route.screen === "trash" ? "page" : undefined}>
              Trash
            </a>
          </>
        )}
        <span className="spacer" />
        {state && (
          <span className="mono" data-testid="pipelines" title={phaseSummary}>
            {pipelines}
          </span>
        )}
        {state && state.phase === "processing" && <span className="mono">{clock(state.elapsedS)}</span>}
        {profileScope ? (
          <>
            {!!state?.callsPaused && (
              <a href="#/attention/pauses">
                {state.callsPaused} {state.callsPaused === 1 ? "call" : "calls"} paused after a CLI change
              </a>
            )}
            {!!state?.reviewsWaiting && (
              <a href="#/attention/reviews">
                {state.reviewsWaiting} {state.reviewsWaiting === 1 ? "item" : "items"} waiting for your review
              </a>
            )}
          </>
        ) : (
          reviews && <span className="mono">{reviews}</span>
        )}
        {active && (
          <button type="button" onClick={onCancelCall}>
            Cancel current call…
          </button>
        )}
        {connection !== "connected" && (
          <span>{connection === "stopped" ? "Backend stopped" : connection === "reconnecting" ? "Reconnecting…" : "Connecting…"}</span>
        )}
        <button type="button" data-testid="quit" onClick={onQuit} disabled={!state || state.phase === "stopped"}>
          Quit…
        </button>
      </div>
      <PauseStrip paused={state?.callsPaused ?? 0} />
      {state?.longCall && (
        <p className="strip attention">This call has run for {Math.floor(state.callElapsedS)} s. You decide whether to cancel it.</p>
      )}
      {state?.background && state.phase !== "stopped" && (
        <p className="strip">Processing continues in the background. You can close this tab.</p>
      )}
      {pending.map((n) => (
        <p key={n.id} className="strip attention" role="status">
          {n.warning}{" "}
          <button type="button" onClick={() => void ep.ackNotice(n.id).then(loadNotices, () => {})}>
            I understand
          </button>
        </p>
      ))}
      {notice && (
        <p className="strip error" role="alert">
          {notice}{" "}
          <button type="button" onClick={() => setNotice("")}>
            Dismiss
          </button>
        </p>
      )}
      <dialog ref={dialog} aria-labelledby="quit-title" onCancel={(e) => e.preventDefault()}>
        <h2 id="quit-title" tabIndex={-1}>
          {question ? "Quit requested from " + question.source : "Quit?"}
        </h2>
        <p>
          {pipelines || phaseSummary}, {reviews}. Choose what happens to processing.
        </p>
        <div className="actions">
          <button type="button" data-choice="stop" onClick={() => choose("stop")}>
            Stop and quit
          </button>
          <button type="button" data-choice="background" onClick={() => choose("background")}>
            Keep running in background
          </button>
          <button type="button" data-choice="cancel" onClick={() => choose("cancel")}>
            Don’t quit
          </button>
          {state?.forceAvailable && (
            <button type="button" className="danger" data-choice="force" onClick={() => choose("force")}>
              Force quit now
            </button>
          )}
        </div>
      </dialog>
    </header>
  );
}
