// PaperSideList: the left single-level paper list of a stage screen (Plan U2, 2026-12-22).
// Sections are the status words Running, Waiting, Error, Done. Empty sections are hidden.
// The list holds only the active profile's papers: /api/papers is profile-scoped.
import type { ReactNode } from "react";
import type { PaperRecord, StageStatus } from "../api/types";
import { go, href, type PaperTab } from "../lib/hooks";
import { usePapers } from "../lib/papers";

const SECTIONS: { status: StageStatus; label: string }[] = [
  { status: "running", label: "Running" },
  { status: "waiting", label: "Waiting" },
  { status: "error", label: "Error" },
  { status: "done", label: "Done" },
];

export const paperLabel = (p: Pick<PaperRecord, "title" | "filename">) => p.title || p.filename;

type Props = {
  /** List heading, for example "Processed papers". */
  heading: string;
  /** Digest of the paper on the right side. It is always listed. */
  current: string;
  /** The tab an entry opens. */
  tab: PaperTab;
  /** Which papers of the profile the list holds. */
  include: (p: PaperRecord) => boolean;
  /** Below 960 px the list is one select (styles/stage.css). */
  narrowSelect?: boolean;
  /** Optional content under the list. */
  children?: ReactNode;
};

export function PaperSideList({ heading, current, tab, include, narrowSelect, children }: Props) {
  const list = usePapers();
  const papers = (list.data ?? []).filter((p) => p.digest === current || include(p));
  const sections = SECTIONS.map((s) => ({ ...s, rows: papers.filter((p) => p.status === s.status) })).filter((s) => s.rows.length);
  // LLM-Proposed: a paper without a status (imported, no run) is listed last without a section header.
  const unstated = papers.filter((p) => !p.status);
  const route = (id: string) => ({ screen: "paper" as const, id, tab });
  const items = (rows: PaperRecord[]) => (
    <ul>
      {rows.map((p) => (
        <li key={p.digest}>
          <a href={href(route(p.digest))} aria-current={p.digest === current ? "page" : undefined} title={paperLabel(p)}>
            {paperLabel(p)}
          </a>
        </li>
      ))}
    </ul>
  );
  const options = (rows: PaperRecord[]) =>
    rows.map((p) => (
      <option key={p.digest} value={p.digest}>
        {paperLabel(p)}
      </option>
    ));
  return (
    <nav className={"side-list" + (narrowSelect ? " narrow-select" : "")} aria-label={heading}>
      {list.error && !list.data && <p className="notice error">{list.error.message}</p>}
      {/* The select waits until the list holds the current paper, so it never shows another paper as chosen. */}
      {narrowSelect && papers.some((p) => p.digest === current) && (
        <label className="side-select">
          Paper
          <select value={current} onChange={(e) => e.target.value && go(route(e.target.value))}>
            {sections.map((s) => (
              <optgroup key={s.status} label={s.label}>
                {options(s.rows)}
              </optgroup>
            ))}
            {options(unstated)}
          </select>
        </label>
      )}
      <div className="side-items">
        <h2>{heading}</h2>
        {sections.map((s) => (
          <section key={s.status}>
            <h3>{s.label}</h3>
            {items(s.rows)}
          </section>
        ))}
        {unstated.length > 0 && items(unstated)}
      </div>
      {children}
    </nav>
  );
}
