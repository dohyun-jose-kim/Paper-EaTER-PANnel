// Held plan drafts. Build plan returns the draft and the browser holds it until approval.
// The server keeps the frozen plan: after a reload Run restores the draft with GET /api/plans/{runId}.
import { useSyncExternalStore } from "react";
import { profileScope } from "../api/client";
import type { DraftResponse, NamedPrompt } from "../api/types";
import { setUnsaved } from "./drafts";

export type HeldDraft = { draft: DraftResponse; prompt?: NamedPrompt; papers: string[] };

let scopeSeen = "";
let held = new Map<string, HeldDraft>();
const watchers = new Set<() => void>();

function ensureScope() {
  if (scopeSeen !== profileScope) {
    scopeSeen = profileScope;
    held = new Map();
  }
}
const emit = () => watchers.forEach((w) => w());

// A draft restored from the server is already saved there: it sets no unsaved flag.
export function holdDraft(paper: string, value: HeldDraft, opts?: { restored?: boolean }): void {
  ensureScope();
  held = new Map(held).set(paper, value);
  if (!opts?.restored) setUnsaved(paper, "plan", true);
  emit();
}

export function heldDraft(paper: string): HeldDraft | undefined {
  ensureScope();
  return held.get(paper);
}

export function dropDraft(paper: string): void {
  ensureScope();
  if (!held.has(paper)) return;
  const next = new Map(held);
  next.delete(paper);
  held = next;
  setUnsaved(paper, "plan", false);
  emit();
}

export function useHeldDraft(paper: string): HeldDraft | undefined {
  return useSyncExternalStore(
    (w) => {
      watchers.add(w);
      return () => watchers.delete(w);
    },
    () => {
      ensureScope();
      return held.get(paper);
    },
  );
}
