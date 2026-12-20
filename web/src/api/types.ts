// Wire types, checked against the backend contract fixtures in
// internal/api/testdata/contract. Existing routes keep their Go field names
// (PascalCase review snapshot, snake_case GET /api/benchmark). New routes use
// lowerCamelCase.

// ---- lifecycle (existing) ----
export type Phase = "idle" | "processing" | "waiting" | "stopping" | "stopped";
export type Question = { id: string; source: string };
export type Lifecycle = {
  phase: Phase;
  done: number;
  planned: number;
  current: string;
  elapsedS: number;
  callElapsedS: number;
  reviewsWaiting: number; // open review items across papers
  callsWaiting: number;
  callsPaused: number; // calls paused by a detected CLI change
  longCall: boolean;
  needsQuitChoice?: boolean;
  background: boolean;
  forceAvailable: boolean;
  ask?: Question;
};

// ---- benchmark (existing) ----
export type BenchmarkRecord = {
  call_kind: string;
  cli: string;
  model: string;
  call_count: number;
  outcome_rates: Record<string, number>;
  wall_ms_p50: number;
  wall_ms_p90: number;
  wall_ms_max: number;
  token_usage?: Record<string, number>;
  usage_source?: string;
  calls_with_token_usage?: number;
  completed_page_cohorts: number;
  agreement: number | null;
  referenced_call_pages: number;
  accuracy: number | null;
};

// ---- review snapshot (existing, extended by the loop routes) ----
export type Box = { XMin: number; YMin: number; XMax: number; YMax: number };
export type WireCandidate = { ID: string; CallID: string; Kind: string; Text: string; Page: number; Order: number; bbox?: Box };
export type WireObservation = { CallID: string; CallKind: string; Outcome: string; Status: string; Candidates?: WireCandidate[] };
export type WireVoteGroup = { candidateIds: string[]; callIds: string[]; orders: number[]; votes: number };
export type WireTally = { runId: string; planned: number; usable: number; absent: number; invalid: number; nonTerminal: number; groups: WireVoteGroup[] };
export type WireGroup = { Order: number; Tally: WireTally; Minority?: WireVoteGroup[] };
export type WirePair = { A: string; B: string; Metric: string; Threshold: number };
export type WireItem = { ID: string; Kind: string; Order: number; CallID?: string; Pair?: WirePair };
export type WirePage = {
  Number: number;
  CallKind: string;
  Observations: WireObservation[];
  Groups: WireGroup[];
  Items: WireItem[];
  Comparison?: { CallKind: string; Status: string; Groups: WireGroup[] };
};
/** One whole Markdown result. Text is present only when Status is "usable". */
export type WireDocument = { CallID: string; Status: string; Text?: string; Digest?: string; Reason?: string; Warnings?: string[] };
export type WireRun = { RunID: string; Pages: WirePage[] | null; Documents?: WireDocument[]; Unscored?: { Number: number; CallKind: string; Reason: string }[] };
export type ResponseKind = "select" | "edit" | "judgment" | "acknowledge-absence" | "approve-current" | "unresolved" | "reject";
export type Judgment = "same" | "different" | "unsure";
export type ResponseRequest = {
  requestId: string;
  paper: string;
  run: string;
  item: string;
  kind: ResponseKind;
  candidate?: string;
  text?: string;
  judgment?: Judgment;
  baseResponseVersion: number;
  baseEligibilityVersion: number;
};
export type Versions = { responseVersion: number; eligibilityVersion: number };
export type WireSnapshot = Versions & {
  Paper: string;
  Runs: WireRun[];
  responses?: Record<string, ResponseRequest>;
  itemStates?: Record<string, "resolved" | "unresolved" | string>;
};
export type SavedResponse = Versions & { requestId: string };

// ---- papers and runs ----
export type RunState = { runId: string; state: string; digest: string }; // draft | queued | running | change_paused | finished | interrupted | …
export type Field = { value: string; source: string; revision: string };
export type Bibliography = { title: Field; journal: Field };
export type Limit = { mode: string; value: number };
export type ProfileSettings = { presets: Record<string, unknown>; limits: Record<string, Limit> };

export type PaperRecord = {
  catalogId?: string;
  role?: "main" | "supplement";
  sourceDigest?: string;
  metadata?: Bibliography;
  digest: string;
  filename: string;
  title: string;
  pages: number;
  latestRun: RunState | null;
  documentStatus?: string; // latest run's Markdown result: usable | invalid | absent | running | execution_unknown
  reviewCounts: { resolved: number; unresolved: number };
};
export type PaperDetail = PaperRecord & { runs: RunState[]; review: string };

// ---- plans ----
export type CallKind = "page" | "whole-paper";
export type Profile = { cli: string; model: string; effort?: string };
export type RouteOption = Profile & { available: boolean; reason?: string };
export type RouteChoice = Profile;

// An open pause after a detected CLI change (decision A, 2026-12-13).
export type ChangePause = {
  id: number;
  paper: string;
  run: string;
  cli: string;
  reasons: string[];
  detectedAt: string;
  calls: number;
};
// A plan covers the whole paper with one call (Confirmed 2026-12-20).
export type PlanRequest = { paper: string; routes: [RouteChoice] };
export type PlanBenchmark = {
  kind: string;
  cli: string;
  model: string;
  callCount: number;
  outcomeRates: Record<string, number>;
  wallMsP50: number;
  wallMsP90: number;
  wallMsMax: number;
  agreement: number | null;
  accuracy: number | null;
  completedPageCohorts: number;
  referencedCallPages: number;
};
export type DraftResponse = {
  runId: string;
  digest: string;
  callCount: number;
  calls: (Profile & { kind: CallKind; count: number; accountVersion: string })[];
  benchmark: PlanBenchmark[];
};

// ---- change set ----
export type ChangeBasis =
  | "selected"
  | "edited"
  | "majority-after-judgment"
  | "majority-fallback"
  | "query1-fallback"
  | "first-usable-fallback"
  | "absence-acknowledged"
  | string;
export type Change = {
  item: string;
  items?: string[];
  run: string;
  page: number;
  callKind: string;
  kind: string;
  basis: ChangeBasis;
  current?: string;
  proposed: string | null; // null: missing output acknowledged, no text
  warnings?: string[];
};
export type PreviewRequest = { paper: string; run: string; override?: boolean };
export type Preview = {
  bibliography?: Bibliography;
  previewId: string;
  digest: string;
  changes?: Change[];
  unresolved?: { item: string; page: number; reason: string }[];
  document?: { callId: string; digest: string };
  warnings?: string[];
};
export type ConfirmResult = { previewId: string; digest: string; decision: "yes" | "no" };

// ---- notices and events ----
export type Notice = { id: string; off?: boolean; warning?: string };
export type Notification = { paper?: string; run?: string; snapshotVersion: number };
export type Conflict = { error: string; latest?: string; digest?: string };
