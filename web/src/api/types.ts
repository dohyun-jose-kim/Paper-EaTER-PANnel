// Wire types. Existing routes keep their Go field names (PascalCase for the
// review snapshot, snake_case for benchmark records). New routes use
// lowerCamelCase. The new-route shapes are provisional until they are checked
// against the backend contract fixtures (internal/api/testdata/contract).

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
  reviewsWaiting: number;
  longCall: boolean;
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

// ---- review snapshot (existing, extended) ----
export type Box = { XMin: number; YMin: number; XMax: number; YMax: number };
export type WireCandidate = { ID: string; CallID: string; Kind: string; Text: string; bbox?: Box };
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
export type WireRun = { RunID: string; Pages: WirePage[]; Unscored?: { Number: number; CallKind: string; Reason: string }[] };
export type WireResponse = {
  item: string;
  run: string;
  kind: ResponseKind;
  candidate?: string;
  text?: string;
  judgment?: Judgment;
  at?: string;
};
export type WireSnapshot = {
  Paper: string;
  Runs: WireRun[];
  responses?: WireResponse[];
  responseVersion?: number;
  eligibilityVersion?: number;
};

// ---- new routes ----
export type PaperState = "imported" | "planned" | "running" | "review" | "confirmed" | "stopped" | "failed";
export type RunSummary = {
  runId: string;
  state: string;
  done: number;
  planned: number;
  origin?: { run: string; items: string[] };
};
export type PaperSummary = {
  id: string;
  filename: string;
  title?: string;
  pages: number;
  importedAt?: string;
  state: PaperState;
  reviewsWaiting: number;
  latestRun?: RunSummary;
};
export type PaperDetail = PaperSummary & { runs: RunSummary[] };

export type RouteOption = { id: string; cli: string; model: string; available: boolean; reason?: string };
export type KindPlan = { routes: string[]; repeats: number };
export type CallKind = "page" | "whole-paper";
export type PlanRequest = { paper: string; kinds: Partial<Record<CallKind, KindPlan>>; pages?: number[] };
export type PlanDraft = {
  runId: string;
  digest: string;
  callCount: number;
  calls: { kind: CallKind; route: string; count: number }[];
  benchmark: BenchmarkRecord[];
};
export type ApproveResult = { runId: string; state: string };

export type ResponseKind = "select" | "edit" | "judge" | "acknowledge-absence" | "unresolved";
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
export type RerunRequest = { paper: string; run: string; items: string[]; kinds: Partial<Record<CallKind, KindPlan>> };

export type Change = { item: string; page: number; label: string; current?: string; proposed: string };
export type Preview = { previewId: string; digest: string; changes: Change[]; unresolved: string[] };
export type ConfirmResult = { decision: "yes" | "no"; approvalId?: string };
