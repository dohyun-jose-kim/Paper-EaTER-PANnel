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
  const [state, setState] = useState<{ data?: T; error?: Error; loading: boolean }>({ loading: true });
  useEffect(() => {
    if (!load) return;
    let live = true;
    setState((s) => ({ ...s, loading: true }));
    load().then(
      (data) => live && setState({ data, loading: false }),
      (error: Error) => live && setState((s) => ({ ...s, error, loading: false })),
    );
    return () => {
      live = false;
    };
  }, [tick, ...deps]);
  useEvents([...events, "resync"], () => reload());
  return { ...state, reload: useCallback(() => reload(), []) };
}

export type PipelineStage = "profile" | "import" | "plan" | "run" | "review" | "confirm" | "result";
export const PIPELINE_STAGES: PipelineStage[] = ["profile", "import", "plan", "run", "review", "confirm", "result"];

export type Route =
  | { screen: "library" }
  | { screen: "dashboard"; stage?: PipelineStage; paper?: string }
  | { screen: "import" }
  | { screen: "settings" }
  | { screen: "trash" }
  | { screen: "cover" }
  | { screen: "attention"; kind: string }
  | { screen: "paper"; id: string; tab: PaperTab };
export type PaperTab = "plan" | "review" | "confirm" | "result";
const tabs: PaperTab[] = ["plan", "review", "confirm", "result"];

let reviewingBatch = false;
export function setBatchReviewOpen(open: boolean) {
  reviewingBatch = open;
}

function parse(hash: string): Route {
  if (reviewingBatch) return { screen: "import" };
  const [section, second, third] = hash.replace(/^#\/?/, "").split("/");
  if (section === "attention") return { screen: "attention", kind: second === "reviews" ? "reviews" : "pauses" };
  if (section === "dashboard") {
    const stage = PIPELINE_STAGES.includes(second as PipelineStage) ? (second as PipelineStage) : undefined;
    return { screen: "dashboard", stage, paper: stage && third ? third : undefined };
  }
  if (section === "import") return { screen: "import" };
  if (section === "settings") return { screen: "settings" };
  if (section === "trash") return { screen: "trash" };
  if (section === "cover") return { screen: "cover" };
  if (section === "paper" && second) return { screen: "paper", id: second, tab: tabs.includes(third as PaperTab) ? (third as PaperTab) : "plan" };
  return { screen: "library" };
}

export function useRoute(): Route {
  const hash = useSyncExternalStore(
    (cb) => {
      addEventListener("hashchange", cb);
      return () => removeEventListener("hashchange", cb);
    },
    () => location.hash,
  );
  return parse(hash);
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
    case "cover":
      return "#/cover";
    case "attention":
      return `#/attention/${r.kind}`;
    default:
      return "#/";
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
  const s = Math.floor(totalS);
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
}
