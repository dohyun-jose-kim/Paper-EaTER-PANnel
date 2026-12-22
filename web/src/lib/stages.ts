// Stage helpers shared by the pipeline bar, Home, Dashboard and Library.
import type { PaperStage, StageStatus } from "../api/types";
import type { PaperTab, PipelineStage } from "./hooks";

export const STAGE_LABEL: Record<PipelineStage, string> = {
  profile: "Profile",
  import: "Import",
  plan: "Plan",
  run: "Run",
  review: "Review",
  finalize: "Finalize",
  done: "Done",
};

/** Position in the pipeline: Profile is 0. */
export const stageRank = (s: PipelineStage): number => ["profile", "import", "plan", "run", "review", "finalize", "done"].indexOf(s);

/** The paper tab that belongs to a stage. A paper at Import opens Plan. */
export const tabForStage = (s: PaperStage | ""): PaperTab => (s === "" || s === "import" ? "plan" : s);

// LLM-Proposed: priority error > running > waiting > done when one word stands for several papers.
const PRIORITY: StageStatus[] = ["error", "running", "waiting", "done"];
export function worstStatus(list: (StageStatus | "")[]): StageStatus | "" {
  for (const s of PRIORITY) if (list.includes(s)) return s;
  return "";
}
