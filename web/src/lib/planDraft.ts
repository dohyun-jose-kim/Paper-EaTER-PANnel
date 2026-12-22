// Held plan drafts. Backend facts: the draft exists only in the browser after Build plan.
// LLM-Proposed: a page reload loses the draft. Run then says so and links to Plan.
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

export function holdDraft(paper: string, value: HeldDraft): void {
  ensureScope();
  held = new Map(held).set(paper, value);
  setUnsaved(paper, "plan", true);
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
