// In-memory store for unsaved stage drafts and preserved inputs when navigating
// between a paper screen and the Dashboard (#35). Cleared on profile switch.
import { useSyncExternalStore } from "react";
import { profileScope } from "../api/client";
import type { NameInput } from "../api/types";

// Only Plan and Review hold unsaved input after 2026-12-21 (Review owns the name editor).
export type UnsavedStage = "plan" | "review";

export type PaperDraftState = {
  unsaved: Partial<Record<UnsavedStage, boolean>>;
  planRoute?: string;
  planPreset?: string;
  /** The saved prompt that Plan preselects, e.g. after "Re-run with custom prompt". */
  planPrompt?: string;
  reviewName?: NameInput;
};

type Snapshot = Record<string, PaperDraftState>;

let scopeSeen = "";
let store: Snapshot = {};
const watchers = new Set<() => void>();

function ensureScope() {
  if (scopeSeen !== profileScope) {
    scopeSeen = profileScope;
    store = {};
  }
}

function emit() {
  watchers.forEach((w) => w());
}

export function setUnsaved(paperId: string, stage: UnsavedStage, dirty: boolean): void {
  ensureScope();
  const prev = store[paperId];
  const prevVal = !!prev?.unsaved[stage];
  if (prevVal === dirty) return;
  const nextUnsaved = { ...(prev?.unsaved ?? {}) };
  if (dirty) nextUnsaved[stage] = true;
  else delete nextUnsaved[stage];
  store = { ...store, [paperId]: { ...(prev ?? { unsaved: {} }), unsaved: nextUnsaved } };
  emit();
}

export function setPaperDraft(paperId: string, patch: Partial<Omit<PaperDraftState, "unsaved">>): void {
  ensureScope();
  const prev = store[paperId] ?? { unsaved: {} };
  store = { ...store, [paperId]: { ...prev, ...patch } };
  emit();
}

export function getPaperDraft(paperId: string): PaperDraftState | undefined {
  ensureScope();
  return store[paperId];
}

export function clearPaperDrafts(paperId: string): void {
  ensureScope();
  if (!store[paperId]) return;
  const next = { ...store };
  delete next[paperId];
  store = next;
  emit();
}

export function useDrafts(): Snapshot {
  ensureScope();
  return useSyncExternalStore(
    (w) => {
      watchers.add(w);
      return () => watchers.delete(w);
    },
    () => {
      ensureScope();
      return store;
    },
  );
}
