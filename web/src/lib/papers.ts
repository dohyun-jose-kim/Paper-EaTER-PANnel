// One shared store of the active profile's paper list. Screens that mount later
// reuse the cached list, so a navigation shows no empty list while a fetch runs.
// A "paper-summary" event replaces one row; membership events refetch the list.
import { useCallback, useEffect, useSyncExternalStore } from "react";
import { profileScope } from "../api/client";
import * as ep from "../api/endpoints";
import { subscribeEvents, type StreamEvent } from "../api/events";
import type { PaperRecord } from "../api/types";

export type Papers = { data?: PaperRecord[]; error?: Error; loading: boolean; reload: () => void };
type Snapshot = { scope: string; data?: PaperRecord[]; error?: Error; loading: boolean };

let state: Snapshot = { scope: "", loading: true };
let fetchId = 0;
let inflight = 0;
let stale = false; // a refetch event arrived while nobody watched
let sinceFetch = new Map<string, PaperRecord>(); // summaries that arrived during a fetch
let listening = false;
const watchers = new Set<() => void>();

const emit = () => watchers.forEach((w) => w());
function set(next: Snapshot) {
  state = next;
  emit();
}
function ensureScope() {
  if (state.scope !== profileScope) {
    fetchId++; // drop any fetch of the old scope
    inflight = 0;
    stale = false;
    sinceFetch = new Map();
    state = { scope: profileScope, loading: true };
  }
}

function load() {
  ensureScope();
  const id = ++fetchId;
  const scope = state.scope;
  inflight++;
  sinceFetch = new Map();
  stale = false;
  set({ ...state, loading: true });
  ep.papers().then(
    (list) => {
      if (id !== fetchId || scope !== state.scope) return;
      inflight = 0;
      const rows = list.map((p) => sinceFetch.get(p.digest) ?? p);
      set({ scope, data: rows, loading: false });
    },
    (error: Error) => {
      if (id !== fetchId || scope !== state.scope) return;
      inflight = 0;
      set({ scope, data: state.data, error, loading: false });
    },
  );
}

function onEvent(ev: StreamEvent) {
  if (ev.event === "paper-summary") {
    const rec = ev.data as PaperRecord;
    if (!rec?.digest) return;
    if (inflight > 0) sinceFetch.set(rec.digest, rec);
    if (!state.data) return;
    const i = state.data.findIndex((p) => p.digest === rec.digest);
    const data = i < 0 ? [...state.data, rec] : state.data.map((p, j) => (j === i ? rec : p));
    set({ ...state, data });
    return;
  }
  if (["paper", "trash", "resync", "profile"].includes(ev.event)) {
    if (watchers.size > 0) load();
    else stale = true;
  }
}

function subscribe(w: () => void) {
  if (!listening) {
    listening = true;
    subscribeEvents(onEvent); // lives for the tab: the cache stays current between screens
  }
  watchers.add(w);
  return () => watchers.delete(w);
}
function snapshot(): Snapshot {
  ensureScope();
  return state;
}

/** usePapers returns the shared paper list. With enabled=false it fetches nothing. */
export function usePapers(enabled = true): Papers {
  const snap = useSyncExternalStore(subscribe, snapshot);
  const scope = profileScope;
  useEffect(() => {
    if (!enabled) return;
    ensureScope();
    // First use of this scope, or events were missed while no screen watched.
    if ((state.data === undefined && inflight === 0) || stale) load();
  }, [enabled, scope]);
  const reload = useCallback(() => {
    if (enabled) load();
  }, [enabled]);
  if (!enabled) return { loading: false, reload };
  return { data: snap.data, error: snap.error, loading: snap.loading, reload };
}
