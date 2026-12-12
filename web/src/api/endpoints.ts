// Every backend call the UI makes. Route shapes for new routes are provisional
// (see types.ts).
import { getJSON, newRequestId, postJSON, upload } from "./client";
import type {
  ApproveResult,
  BenchmarkRecord,
  ConfirmResult,
  Lifecycle,
  PaperDetail,
  PaperSummary,
  PlanDraft,
  PlanRequest,
  Preview,
  RerunRequest,
  ResponseRequest,
  RouteOption,
  WireSnapshot,
} from "./types";

const q = encodeURIComponent;

export const lifecycle = () => getJSON<Lifecycle>("/api/lifecycle");
export const quit = (choice: string) => postJSON<unknown>("/api/quit", { choice, source: "tab" });
export const answer = (id: string, choice: string) => postJSON<unknown>("/api/answer", { id, choice });
export const closing = () => postJSON<unknown>("/api/closing", {}, true);
export const cancelCall = (current: string) => postJSON<unknown>("/api/cancel-call", { current });

export const papers = () => getJSON<PaperSummary[]>("/api/papers");
export const paper = (id: string) => getJSON<PaperDetail>("/api/papers/" + q(id));
export const importPaper = (file: File) => upload<PaperSummary>("/api/papers", file);

export const routes = () => getJSON<RouteOption[]>("/api/routes");
export const benchmark = () => getJSON<BenchmarkRecord[]>("/api/benchmark");
export const buildPlan = (req: PlanRequest) => postJSON<PlanDraft>("/api/plans", req);
export const approvePlan = (runId: string, displayedDigest: string) =>
  postJSON<ApproveResult>("/api/plans/" + q(runId) + "/approve", { displayedDigest });

export const review = (paperId: string) => getJSON<WireSnapshot>("/api/review?paper=" + q(paperId));
export const respond = (req: Omit<ResponseRequest, "requestId">) =>
  postJSON<WireSnapshot>("/api/review/responses", { requestId: newRequestId(), ...req });
export const rerun = (req: RerunRequest) => postJSON<PlanDraft>("/api/review/rerun", req);

export const preview = (paperId: string) => postJSON<Preview>("/api/changeset/preview", { paper: paperId });
export const confirm = (previewId: string, digest: string, decision: "yes" | "no") =>
  postJSON<ConfirmResult>("/api/changeset/confirm", { previewId, digest, decision });

export const fileURL = (path: string) => "/api/file?path=" + q(path);
