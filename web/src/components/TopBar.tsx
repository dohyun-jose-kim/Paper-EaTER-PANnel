// Top bar S-A (Confirmed 2026-12-21): bar 1 is the dark app bar (brand, menu,
// profile, Quit), bar 2 is the light workflow panel (status row, then the
// pipeline bar as children). It is mounted on every screen, Home included, so
// the event stream, Quit handling and beforeunload run everywhere.
// Never displays vote/call counts ("3 of 5") (2026-12-20 Screen consequences).
import { useEffect, useRef, useState, type ReactNode } from "react";
import { ApiError } from "../api/client";
import * as ep from "../api/endpoints";
import { stopStream, useConnection, useEvents } from "../api/events";
import type { Lifecycle, Notice, Question } from "../api/types";
import { clock, leaveBatchReview, shortCall, type Route } from "../lib/hooks";
import type { ProfileUI, Selection } from "../screens/Profiles";
import { PauseStrip } from "./PauseStrip";

const phaseLabel: Record<string, string> = {
  idle: "Idle",
  processing: "Processing",
  waiting: "Waiting for your review",
  stopping: "Stopping…",
  stopped: "Stopped — you can close this tab",
};

type MenuItem = { label: string; href: string; current: boolean };

export function TopBar({ route, s, ui, children }: { route: Route; s: Selection; ui: ProfileUI; children?: ReactNode }) {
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
    // A Batch Review in progress is discarded first, after the user agrees.
    if (!(await leaveBatchReview())) return;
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

  const showLauncher = async (view: "window" | "panel") => {
    try {
      await ep.showLauncher(view);
    } catch (e) {
      setNotice(e instanceof Error ? e.message : "Could not reach the backend.");
    }
  };

  const active = state?.phase === "processing" && state.current;
  const pipelines = state ? `${state.pipelines} active ${state.pipelines === 1 ? "pipeline" : "pipelines"}` : "";
  const phaseSummary = state ? (phaseLabel[state.phase] ?? state.phase) : "";
  const reviews = state ? `${state.reviewsWaiting} review ${state.reviewsWaiting === 1 ? "item" : "items"} waiting` : "";

  const home = route.screen === "home" || ui.forceHome;
  const menu: MenuItem[] = [
    { label: "Dashboard", href: "#/dashboard", current: route.screen === "dashboard" },
    { label: "Library", href: "#/library", current: route.screen === "library" || route.screen === "paper" },
    ...(s.enabled
      ? [
          { label: "Settings", href: "#/settings", current: route.screen === "settings" },
          { label: "Trash", href: "#/trash", current: route.screen === "trash" },
        ]
      : []),
  ];
  // The Attention screen exists only with profiles.
  const links = (s.enabled ? [
    !!state?.callsPaused && (
      <a key="p" href="#/attention/pauses">
        {state.callsPaused} {state.callsPaused === 1 ? "call" : "calls"} paused after a CLI change
      </a>
    ),
    !!state?.reviewsWaiting && (
      <a key="r" href="#/attention/reviews">
        {state.reviewsWaiting} {state.reviewsWaiting === 1 ? "item" : "items"} waiting for your review
      </a>
    ),
  ] : []).filter(Boolean);
  const link = connection !== "connected" ? (connection === "stopped" ? "Backend stopped" : connection === "reconnecting" ? "Reconnecting…" : "Connecting…") : "";

  return (
    <header className="topbar">
      <div className="bar1">
        <a className="brand" href="#/home">
          Paper-EaTER-PANnel
        </a>
        {!ui.forceHome && (
          <nav className="menu" aria-label="Main">
            {menu.map((m) => (
              <a key={m.label} className="menu-item" href={m.href} aria-current={m.current ? "page" : undefined}>
                {m.label}
              </a>
            ))}
          </nav>
        )}
        <span className="spacer" />
        {s.enabled && !home && <div className="profile-control">{ui.control}</div>}
        {!!state?.spines && state.phase !== "stopped" && (
          <>
            <button type="button" onClick={() => void showLauncher("window")}>
              Open native window
            </button>
            <button type="button" onClick={() => void showLauncher("panel")}>
              Show panel
            </button>
          </>
        )}
        <button type="button" data-testid="quit" onClick={onQuit} disabled={!state || state.phase === "stopped"}>
          Quit…
        </button>
      </div>
      {!home && (
        <div className="bar2">
          <div className="status-row">
            <span className="slot slot-pipelines mono" data-testid="pipelines" title={phaseSummary}>
              {pipelines}
            </span>
            <span className="slot slot-elapsed mono">{state?.phase === "processing" ? `elapsed ${clock(state.elapsedS)}` : ""}</span>
            <span className="slot slot-links">
              {links.length > 0 ? links : s.enabled ? "" : reviews}
              {link && <span>{link}</span>}
            </span>
            <button type="button" className="slot-cancel" onClick={onCancelCall} data-idle={!active || undefined} aria-hidden={!active}>
              Cancel current call…
            </button>
          </div>
          {children}
        </div>
      )}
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
