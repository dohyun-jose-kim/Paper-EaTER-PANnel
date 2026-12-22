import { useCallback, useEffect, useReducer, useState, useSyncExternalStore } from "react";
import { useEvents } from "../api/events";

/**
 * After a failed load, error is set and data keeps the last successful
 * snapshot: error with data means stale data, error without data means that
 * nothing was loaded. The error stays until a load succeeds.
 */
export type Resource<T> = { data?: T; error?: Error; loading: boolean; reload: () => void };

/**
 * useResource loads a snapshot and loads it again when one of the named
 * events arrives, or after a stream "resync".
 */
export function useResource<T>(load: (() => Promise<T>) | null, deps: readonly unknown[], events: readonly string[]): Resource<T> {
  const [tick, reload] = useReducer((n: number) => n + 1, 0);
  const [state, setState] = useState<{ data?: T; error?: Error; loading: boolean; deps: readonly unknown[] }>({ loading: true, deps });
  useEffect(() => {
    if (!load) return;
    let live = true;
    // A reload keeps the data. New deps (another paper, another scope) drop it.
    setState((s) => (sameDeps(s.deps, deps) ? { ...s, loading: true } : { loading: true, deps }));
    load().then(
      (data) => live && setState({ data, loading: false, deps }),
      (error: Error) => live && setState((s) => (sameDeps(s.deps, deps) ? { ...s, error, loading: false } : { error, loading: false, deps })),
    );
    return () => {
      live = false;
    };
  }, [tick, ...deps]);
  useEvents([...events, "resync"], () => reload());
  // Never show the previous key's data in the render that follows a deps change.
  const view: { data?: T; error?: Error; loading: boolean } = sameDeps(state.deps, deps) ? state : { loading: true };
  return { data: view.data, error: view.error, loading: view.loading, reload: useCallback(() => reload(), []) };
}

function sameDeps(a: readonly unknown[], b: readonly unknown[]) {
  return a.length === b.length && a.every((v, i) => Object.is(v, b[i]));
}

// Seven stages (Confirmed 2026-12-21).
export type PipelineStage = "profile" | "import" | "plan" | "run" | "review" | "finalize" | "done";
export const PIPELINE_STAGES: PipelineStage[] = ["profile", "import", "plan", "run", "review", "finalize", "done"];

export type Route =
  | { screen: "home" }
  | { screen: "library" }
  | { screen: "dashboard"; stage?: PipelineStage; paper?: string }
  | { screen: "import" }
  | { screen: "settings" }
  | { screen: "trash" }
  | { screen: "attention"; kind: string }
  | { screen: "paper"; id: string; tab: PaperTab; legacy?: LegacyTab };
export type PaperTab = "plan" | "run" | "review" | "finalize" | "done";
const tabs: PaperTab[] = ["plan", "run", "review", "finalize", "done"];
/**
 * Old paper tabs (before 2026-12-21). "confirm" opens Review, or Finalize
 * when the result is already confirmed; "result" opens Done. The Paper screen
 * resolves "confirm" because only it knows whether the result is confirmed.
 */
export type LegacyTab = "confirm" | "result";

// One state machine for an open Batch Review. While it is open, the router
// shows Import whatever the hash says. Every way out (brand, menu, profile
// change, browser Back, Quit) asks leaveBatchReview first.
let batchDiscard: (() => Promise<void>) | null = null;
const batchWatchers = new Set<() => void>();
/** Batch Review calls this with its discard function when it opens, and with null when it closes. */
export function setBatchReview(discard: (() => Promise<void>) | null) {
  batchDiscard = discard;
  batchWatchers.forEach((w) => w());
}
export const batchReviewOpen = () => batchDiscard !== null;
/** Resolves true when no Batch Review is open or the user discarded it. */
export async function leaveBatchReview(): Promise<boolean> {
  const discard = batchDiscard;
  if (!discard) return true;
  if (!confirm("Discard all selections in this batch? You will need to select the PDFs again.")) return false;
  try {
    await discard();
    return true;
  } catch {
    return false;
  }
}
let leaving = false;
addEventListener("hashchange", () => {
  if (!batchDiscard || leaving || location.hash === "#/import") return;
  // The router still shows Import. Keep it if the user declines.
  leaving = true;
  void leaveBatchReview().then((ok) => {
    leaving = false;
    if (!ok) location.replace("#/import");
  });
});

function parse(hash: string): Route {
  if (batchDiscard) return { screen: "import" };
  const [section, second, third] = hash.replace(/^#\/?/, "").split("/");
  if (section === "attention") return { screen: "attention", kind: second === "reviews" ? "reviews" : "pauses" };
  if (section === "home" || section === "cover") return { screen: "home" };
  if (section === "library") return { screen: "library" };
  if (section === "dashboard") {
    const legacy: Record<string, PipelineStage> = { confirm: "review", result: "done" };
    const name = legacy[second] ?? second;
    const stage = PIPELINE_STAGES.includes(name as PipelineStage) ? (name as PipelineStage) : undefined;
    return { screen: "dashboard", stage, paper: stage && third ? third : undefined };
  }
  if (section === "import") return { screen: "import" };
  if (section === "settings") return { screen: "settings" };
  if (section === "trash") return { screen: "trash" };
  if (section === "paper" && second) {
    if (third === "result") return { screen: "paper", id: second, tab: "done" };
    if (third === "confirm") return { screen: "paper", id: second, tab: "review", legacy: "confirm" };
    return { screen: "paper", id: second, tab: tabs.includes(third as PaperTab) ? (third as PaperTab) : "plan" };
  }
  return { screen: "home" };
}

export function useRoute(): Route {
  const hash = useSyncExternalStore(
    (cb) => {
      addEventListener("hashchange", cb);
      batchWatchers.add(cb);
      return () => {
        removeEventListener("hashchange", cb);
        batchWatchers.delete(cb);
      };
    },
    () => location.hash + (batchDiscard ? "\u0000batch" : ""),
  );
  return parse(hash.replace("\u0000batch", ""));
}

export const href = (r: Route): string => {
  switch (r.screen) {
    case "paper":
      return `#/paper/${r.id}/${r.tab}`;
    case "dashboard":
      if (r.stage && r.paper) return `#/dashboard/${r.stage}/${r.paper}`;
      return r.stage ? `#/dashboard/${r.stage}` : "#/dashboard";
    case "import":
      return "#/import";
    case "settings":
      return "#/settings";
    case "trash":
      return "#/trash";
    case "home":
      return "#/home";
    case "library":
      return "#/library";
    case "attention":
      return `#/attention/${r.kind}`;
    default:
      return "#/home";
  }
};
export const go = (r: Route) => {
  location.hash = href(r);
};

// Short forms of identifiers. Use these on every screen, so that one thing
// always shows the same short form.
/** A paper, PDF, Markdown or change set: the first 12 characters. */
export const shortId = (digest: string) => digest.slice(0, 12);
/** A run: the last 8 characters. A run ID starts with the ID of its paper. */
export const shortRun = (runId: string) => runId.slice(-8);
/** A call: its short run and its number in that run. */
export const shortCall = (callId: string) => {
  const cut = callId.lastIndexOf("-");
  return cut < 0 ? shortId(callId) : `${shortRun(callId.slice(0, cut))}-${Number(callId.slice(cut + 1)) || callId.slice(cut + 1)}`;
};
export const seconds = (ms: number) => (ms / 1000).toFixed(ms < 10000 ? 1 : 0) + " s";
export const percent = (v: number | null | undefined) => (v == null ? "—" : Math.round(v * 100) + "%");
export function clock(totalS: number) {
  const s = Math.max(0, Math.floor(totalS));
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
}
