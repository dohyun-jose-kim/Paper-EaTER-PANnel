// Projects the backend review snapshot into the review queue. The backend owns
// every vote calculation; this file only joins records for display.
import type { Box, ResponseRequest, WireCandidate, WireGroup, WireSnapshot } from "./types";

export type CandidateView = { id: string; text: string; kind: string; votes: number; callIds: string[]; bbox?: Box };
export type ItemView = {
  id: string;
  kind: string; // no-majority | near-match | coverage
  runId: string;
  page: number;
  callKind: string;
  order: number;
  planned: number;
  usable: number;
  candidates: CandidateView[];
  minority: CandidateView[];
  pair?: { a: CandidateView | undefined; b: CandidateView | undefined; metric: string };
  callId?: string;
  response?: ResponseRequest;
  resolved: boolean;
  comparison?: { callKind: string; candidates: CandidateView[] };
};
export type ReviewModel = {
  paper: string;
  responseVersion: number;
  eligibilityVersion: number;
  runs: string[];
  items: ItemView[];
  unscored: { runId: string; page: number; callKind: string; reason: string }[];
  documents: DocumentView[]; // in run order, oldest first
};
/** One Markdown result. approved: the user answered Yes for it at the Confirm step. */
export type DocumentView = { runId: string; callId: string; status: string; text?: string; digest?: string; reason?: string; warnings: string[]; approved: boolean };

function candidatesOf(group: WireGroup | undefined, byId: Map<string, WireCandidate>): CandidateView[] {
  if (!group) return [];
  return group.Tally.groups.map((g) => view(g.candidateIds[0], g.votes, g.callIds, byId));
}

function view(id: string, votes: number, callIds: string[], byId: Map<string, WireCandidate>): CandidateView {
  const c = byId.get(id);
  return { id, text: c?.Text ?? "", kind: c?.Kind ?? "", votes, callIds, bbox: c?.bbox };
}

export function toReviewModel(s: WireSnapshot): ReviewModel {
  const responses = s.responses ?? {};
  const states = s.itemStates ?? {};
  const model: ReviewModel = {
    paper: s.Paper,
    responseVersion: s.responseVersion ?? 0,
    eligibilityVersion: s.eligibilityVersion ?? 0,
    runs: [],
    items: [],
    unscored: [],
    documents: [],
  };
  for (const run of s.Runs ?? []) {
    model.runs.push(run.RunID);
    for (const u of run.Unscored ?? []) model.unscored.push({ runId: run.RunID, page: u.Number, callKind: u.CallKind, reason: u.Reason });
    for (const d of run.Documents ?? [])
      model.documents.push({
        runId: run.RunID,
        callId: d.CallID,
        status: d.Status,
        text: d.Text,
        digest: d.Digest,
        reason: d.Reason,
        warnings: d.Warnings ?? [],
        approved: states[d.CallID] === "resolved",
      });
    for (const page of run.Pages ?? []) {
      const byId = new Map<string, WireCandidate>();
      for (const o of page.Observations) for (const c of o.Candidates ?? []) byId.set(c.ID, c);
      for (const item of page.Items ?? []) {
        const group = page.Groups.find((g) => g.Order === item.Order);
        const other = page.Comparison?.Groups.find((g) => g.Order === item.Order);
        const byText = (id: string) => {
          const c = byId.get(id);
          return c ? view(id, 0, [c.CallID], byId) : undefined;
        };
        model.items.push({
          id: item.ID,
          kind: item.Kind,
          runId: run.RunID,
          page: page.Number,
          callKind: page.CallKind,
          order: item.Order,
          planned: group?.Tally.planned ?? 0,
          usable: group?.Tally.usable ?? 0,
          candidates: candidatesOf(group, byId),
          minority: (group?.Minority ?? []).map((g) => view(g.candidateIds[0], g.votes, g.callIds, byId)),
          pair: item.Pair ? { a: byText(item.Pair.A), b: byText(item.Pair.B), metric: item.Pair.Metric } : undefined,
          callId: item.CallID,
          response: responses[item.ID],
          resolved: states[item.ID] === "resolved",
          comparison: page.Comparison && other ? { callKind: page.Comparison.CallKind, candidates: candidatesOf(other, byId) } : undefined,
        });
      }
    }
  }
  return model;
}

export const kindLabel: Record<string, string> = {
  "no-majority": "No majority",
  "near-match": "Near match",
  coverage: "Missing output",
};

export function responseLabel(r: ResponseRequest | undefined, item: ItemView): string {
  if (!r) return "Open";
  switch (r.kind) {
    case "select":
      return "Selected: " + (item.candidates.find((c) => c.id === r.candidate)?.text.slice(0, 40) ?? "candidate");
    case "edit":
      return "Edited";
    case "judgment":
      return "Judged " + r.judgment;
    case "acknowledge-absence":
      return "Absence acknowledged";
    case "approve-current":
      return "Current text approved";
    case "unresolved":
      return "Left unresolved";
    case "reject":
      return "Rejected";
  }
}
