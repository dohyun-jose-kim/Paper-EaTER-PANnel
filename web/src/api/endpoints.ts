// Every backend call the UI makes (contract: internal/api/contract.go).
import { getJSON, newRequestId, postJSON, upload } from "./client";
import type {
  ChangePause,
  ConfirmResult,
  DraftResponse,
  Lifecycle,
  Notice,
  PaperDetail,
  PaperRecord,
  PlanRequest,
  Preview,
  PreviewRequest,
  RerunRequest,
  ResponseRequest,
  RouteOption,
  RunState,
  SavedResponse,
  WireSnapshot,
} from "./types";

const q = encodeURIComponent;

export const lifecycle = () => getJSON<Lifecycle>("/api/lifecycle");
export const quit = (choice: string) => postJSON<unknown>("/api/quit", { choice, source: "tab" });
export const answer = (id: string, choice: string) => postJSON<unknown>("/api/answer", { id, choice });
export const closing = () => postJSON<unknown>("/api/closing", {}, true);
export const cancelCall = (current: string) => postJSON<unknown>("/api/cancel-call", { current });

export const notices = () => getJSON<Notice[]>("/api/notices");
export const ackNotice = (id: string) => postJSON<unknown>("/api/notices/ack", { id });

export const papers = () => getJSON<PaperRecord[]>("/api/papers");
export const paper = (id: string) => getJSON<PaperDetail>("/api/papers/" + q(id));
export const importPaper = (file: File) => upload<PaperRecord>("/api/papers", file);

export const routes = () => getJSON<RouteOption[]>("/api/routes");
export const buildPlan = (req: PlanRequest) => postJSON<DraftResponse>("/api/plans", req);
export const approvePlan = (runId: string, displayedDigest: string) =>
  postJSON<RunState>("/api/plans/" + q(runId) + "/approve", { displayedDigest });

export const review = (paperId: string) => getJSON<WireSnapshot>("/api/review?paper=" + q(paperId));
export const respond = (req: Omit<ResponseRequest, "requestId">) =>
  postJSON<SavedResponse>("/api/review/responses", { requestId: newRequestId(), ...req });
export const rerun = (req: RerunRequest) => postJSON<DraftResponse>("/api/review/rerun", req);

export const preview = (req: PreviewRequest) => postJSON<Preview>("/api/changeset/preview", req);
export const confirm = (previewId: string, digest: string, decision: "yes" | "no") =>
  postJSON<ConfirmResult>("/api/changeset/confirm", { previewId, digest, decision });

export const pauses = () => getJSON<ChangePause[]>("/api/pauses");
export const resolvePause = (id: number, decision: "continue" | "cancel") =>
  postJSON<ChangePause[]>("/api/pauses/resolve", { id, decision });

export const fileURL = (path: string) => "/api/file?path=" + q(path);
