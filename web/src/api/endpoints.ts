// Every backend call the UI makes (contract: internal/api/contract.go).
import { getJSON, newRequestId, postJSON, upload } from "./client";
import type {
  ChangePause,
  ConfirmResult,
  Consistency,
  DraftResponse,
  ExportState,
  Lifecycle,
  NameState,
  Notice,
  PaperDetail,
  PaperPage,
  PaperRecord,
  NamedPrompt,
  PlanRequest,
  PromptList,
  Preview,
  PreviewRequest,
  ResponseRequest,
  ResultState,
  RouteOption,
  RunState,
  SavedResponse,
  TrashList,
  TrashPlan,
  WireSnapshot,
} from "./types";

const q = encodeURIComponent;

export const lifecycle = () => getJSON<Lifecycle>("/api/lifecycle");
export const quit = (choice: string) => postJSON<unknown>("/api/quit", { choice, source: "tab" });
export const answer = (id: string, choice: string) => postJSON<unknown>("/api/answer", { id, choice });
export const closing = () => postJSON<unknown>("/api/closing", {}, true);
/** Asks the launcher to show its native window or its menu bar panel. */
export const showLauncher = (view: "window" | "panel") => postJSON<unknown>("/api/launcher/show", { view });
export const cancelCall = (current: string) => postJSON<unknown>("/api/cancel-call", { current });

export const notices = () => getJSON<Notice[]>("/api/notices");
export const ackNotice = (id: string) => postJSON<unknown>("/api/notices/ack", { id });

export const papers = () => getJSON<PaperRecord[]>("/api/papers");
export const papersPage = (o: { q: string; offset: number; limit: number }) =>
  getJSON<PaperPage>("/api/papers?" + new URLSearchParams({ q: o.q, offset: String(o.offset), limit: String(o.limit) }));
export const paper = (id: string) => getJSON<PaperDetail>("/api/papers/" + q(id));
export const importPaper = (file: File) => upload<PaperRecord>("/api/papers", file);

export const routes = () => getJSON<RouteOption[]>("/api/routes");
export const buildPlan = (req: PlanRequest) => postJSON<DraftResponse>("/api/plans", req);
export const getPlan = (runId: string) => getJSON<DraftResponse>("/api/plans/" + q(runId));
export const approvePlan = (runId: string, displayedDigest: string) =>
  postJSON<RunState>("/api/plans/" + q(runId) + "/approve", { displayedDigest });

export const review = (paperId: string) => getJSON<WireSnapshot>("/api/review?paper=" + q(paperId));
export const respond = (req: Omit<ResponseRequest, "requestId">) =>
  postJSON<SavedResponse>("/api/review/responses", { requestId: newRequestId(), ...req });

export const preview = (req: PreviewRequest) => postJSON<Preview>("/api/changeset/preview", req);
export const confirm = (previewId: string, digest: string, decision: "yes" | "no") =>
  postJSON<ConfirmResult>("/api/changeset/confirm", { previewId, digest, decision });

export const pauses = () => getJSON<ChangePause[]>("/api/pauses");
export const resolvePause = (id: number, decision: "continue" | "cancel") =>
  postJSON<ChangePause[]>("/api/pauses/resolve", { id, decision });

export const fileURL = (path: string) => "/api/file?path=" + q(path);

export const result = (paperId: string) => getJSON<ResultState>("/api/result?paper=" + q(paperId));
export const continueApply = (paper: string, previewId: string, remaining: number) =>
  postJSON<ResultState>("/api/result/continue", { paper, previewId, remaining });
export const resultImageURL = (paper: string, revision: string, id: string) =>
  "/api/result/image?paper=" + q(paper) + "&revision=" + q(revision) + "&id=" + q(id);

export const paperName = (paperId: string) => getJSON<NameState>("/api/name?paper=" + q(paperId));

// Named prompts of the active profile. Text and mode never change.
export const prompts = (hidden = false) => getJSON<PromptList>("/api/prompts" + (hidden ? "?hidden=1" : ""));
export const savePrompt = (name: string, mode: "add" | "replace", text: string) => postJSON<NamedPrompt>("/api/prompts", { name, mode, text });
export const renamePrompt = (id: string, name: string) => postJSON<NamedPrompt>("/api/prompts/rename", { id, name });
export const hidePrompt = (id: string, hidden: boolean) => postJSON<NamedPrompt>("/api/prompts/hide", { id, hidden });

export const exportState = (paperId: string) => getJSON<ExportState>("/api/export?paper=" + q(paperId));
export const exportPaper = (paper: string, name: string, revision: string, nameRevision: string) =>
  postJSON<ExportState>("/api/export", { paper, name, revision, nameRevision });

export const trashPlan = (kind: string, entry: string, run = "") =>
  getJSON<TrashPlan>("/api/trash/plan?kind=" + q(kind) + "&entry=" + q(entry) + "&run=" + q(run));
export const trashMove = (p: TrashPlan) => postJSON<unknown>("/api/trash/move", { kind: p.kind, entry: p.entry, run: p.run, digest: p.digest });
export const trashList = () => getJSON<TrashList>("/api/trash");
export const trashPutBack = (id: string) => postJSON<unknown>("/api/trash/put", { id });
export const trashEmpty = (digest: string) => postJSON<unknown>("/api/trash/empty", { digest, permanent: true });
export const consistency = () => getJSON<Consistency>("/api/consistency");
