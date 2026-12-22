// PaperSideList: the left single-level paper list of a stage screen (Plan U2, 2026-12-22).
// Sections are the status words Running, Waiting, Error, Done. Empty sections are hidden.
// The list holds only the active profile's papers: /api/papers is profile-scoped.
import type { ReactNode } from "react";
import * as ep from "../api/endpoints";
import type { PaperRecord, StageStatus } from "../api/types";
import { href, useResource, type PaperTab } from "../lib/hooks";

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
  /** Optional content under the list. */
  children?: ReactNode;
};

export function PaperSideList({ heading, current, tab, include, children }: Props) {
  const list = useResource(ep.papers, [], ["paper", "run", "review", "changeset", "result"]);
  const papers = (list.data ?? []).filter((p) => p.digest === current || include(p));
  return (
    <nav className="side-list" aria-label={heading}>
      <h2>{heading}</h2>
      {list.error && !list.data && <p className="notice error">{list.error.message}</p>}
      {SECTIONS.map(({ status, label }) => {
        const rows = papers.filter((p) => p.status === status);
        if (!rows.length) return null;
        return (
          <section key={status}>
            <h3>{label}</h3>
            <ul>
              {rows.map((p) => (
                <li key={p.digest}>
                  <a
                    href={href({ screen: "paper", id: p.digest, tab })}
                    aria-current={p.digest === current ? "page" : undefined}
                    title={paperLabel(p)}
                  >
                    {paperLabel(p)}
                  </a>
                </li>
              ))}
            </ul>
          </section>
        );
      })}
      {/* LLM-Proposed: a paper without a status (imported, no run) is listed last without a section header. */}
      {papers.some((p) => !p.status) && (
        <ul>
          {papers
            .filter((p) => !p.status)
            .map((p) => (
              <li key={p.digest}>
                <a href={href({ screen: "paper", id: p.digest, tab })} aria-current={p.digest === current ? "page" : undefined} title={paperLabel(p)}>
                  {paperLabel(p)}
                </a>
              </li>
            ))}
        </ul>
      )}
      {children}
    </nav>
  );
}
