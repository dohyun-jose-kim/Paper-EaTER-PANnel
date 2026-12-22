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
  pipelines: number; // runs not finished, for the selected profile
  spines: number; // connected launchers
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

/** A catalog paper that can be the same paper: same DOI or same title. */
export type Similar = Bibliography & { id: string; source: string; reason: "doi" | "title" };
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
  // Lifecycle summary (backend 2026-12-22). One list request gives every paper's stage.
  stage: PaperStage | "";
  status: StageStatus | "";
  confirmed: boolean;
  finalize?: { previewId: string; remaining: number; blocked?: string; error?: string };
  current?: { revision: string; run: string };
};
/** The paper's stage. "profile" exists only in the pipeline bar. */
/** One page of GET /api/papers?limit=; total counts the papers that match q. */
export type PaperPage = { items: PaperRecord[]; total: number };
export type PaperStage = "import" | "plan" | "run" | "review" | "finalize" | "done";
export type StageStatus = "running" | "waiting" | "error" | "done";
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
export type PlanRequest = { paper: string; routes: [RouteChoice]; prompt?: PromptChoice };
/** Added text, a replacement, or a saved prompt (by id); not both kinds at once. */
export type PromptChoice = { mode?: "add" | "replace"; text?: string; saved?: string };
export type NamedPrompt = {
  id: string;
  name: string;
  mode: "add" | "replace";
  text: string;
  baseVersion: string;
  digest: string;
  hidden: boolean;
  created: string;
};
export type PromptList = { base: { version: string; text: string }; prompts: NamedPrompt[] };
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
  prompt?: { mode: "add" | "replace"; name?: string; baseVersion: string; warning?: string };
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
export type PreviewRequest = { paper: string; run: string; override?: boolean; nameFields?: NameInput };
export type Preview = {
  bibliography?: Bibliography;
  previewId: string;
  digest: string;
  changes?: Change[];
  unresolved?: { item: string; page: number; reason: string }[];
  document?: { callId: string; digest: string };
  name?: NameProposal;
  warnings?: string[];
  similar?: Similar[]; // hint only, not part of the approved content
};
export type ConfirmResult = { previewId: string; digest: string; decision: "yes" | "no"; applyError?: string };

// ---- approved result ----
export type ResultImage = { id: string; page?: number; bbox?: number[]; file?: string; width?: number; height?: number; failure?: string };
export type ResultRevision = {
  revision: string;
  created: string;
  run: string;
  markdown: string;
  images: number;
  failed: number;
  current: boolean;
  error?: string;
};
/** One write step of a pending Apply, for Finalize. */
export type ApplyStep = {
  step: "images" | "document" | "published" | "pointer" | "name" | "record";
  state: "done" | "stopped" | "waiting";
  file?: string;
  count?: number;
};
export type ResultState = {
  paper: string;
  current: { revision: string; folder: string; markdown: string; images: ResultImage[]; warnings: string[] } | null;
  revisions: ResultRevision[];
  pending: { previewId: string; remaining: number; blocked?: string; steps: ApplyStep[]; error?: string } | null;
  error?: string;
};

// ---- paper names and export ----
export type NameField = { value: string; origin: string; original?: string };
export type NameFields = {
  year: NameField;
  journal: NameField;
  short_name: NameField;
  title: NameField;
  other_details: NameField;
};
export type NameInput = {
  year: string;
  journal: string;
  short_name: string;
  title: string;
  other_details: string;
};
export type NameChange = {
  field: string;
  offset: number;
  original: string;
  replacement: string;
  reason: string;
};
export type NameProposal = {
  fields: NameFields;
  displayName: string;
  changes: NameChange[];
  missing: string[];
  problem?: string;
  originalTitle?: string;
  expected: string;
};
export type PaperName = {
  seq: number;
  entry: string;
  revision: string;
  fields: NameFields;
  displayName: string;
  approvedAt: string;
};
export type NameState = {
  current: PaperName | null;
  proposal: NameProposal;
};
export type ExportState = {
  folder?: string;
  name?: string;
  revision?: string;
  nameRevision?: string;
  images: number;
  exported: boolean;
  blocked?: string;
};

// ---- notices and events ----
export type Notice = { id: string; off?: boolean; warning?: string };
export type Notification = { paper?: string; run?: string; snapshotVersion: number };
export type Conflict = { error: string; latest?: string; digest?: string };

// ---- deletion, trash and consistency check ----
export type Dependent = { kind: string; label: string; detail?: string; count?: number; bytes?: number };
export type TrashPlan = {
  kind: "paper" | "run";
  entry: string;
  run?: string;
  title: string;
  items: Dependent[];
  kept: string[];
  blocked?: string;
  digest: string;
};
export type TrashItem = {
  id: string;
  kind: "paper" | "run";
  entry: string;
  run?: string;
  title: string;
  created: string;
  expires: string;
  items: Dependent[];
};
export type TrashList = { items: TrashItem[]; digest: string; retentionDays: number };
export type Mismatch = { kind: string; subject: string; detail: string };
export type Consistency = { state: "pending" | "running" | "done" | "failed"; checked: string[]; mismatches: Mismatch[]; error?: string };

// ---- app-wide settings ----
export type AppSettings = {
  concurrency: number;
  maxConcurrency: number;
  trashRetentionDays: number;
  maxTrashRetentionDays: number;
  problem?: string; // settings.json is broken; the values are defaults
};
