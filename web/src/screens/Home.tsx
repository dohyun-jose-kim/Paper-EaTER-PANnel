// Home (#/home): the Peter Pan cover. Mascot, title and the profiles.
// Profiles in creation order, oldest first: the active one is the large card
// that continues it, the others are small rows. Profile setup arrives as a node.
import type { ReactNode } from "react";
import mascotUrl from "../assets/mascot.svg";
import { usePapers } from "../lib/papers";
import { worstStatus } from "../lib/stages";
import type { Selection } from "./Profiles";

const TITLE = "Paper-EaTER-PANnel";

type Props = {
  s: Selection;
  busy: boolean;
  error: string;
  onRetry: () => void;
  onSelect: (id: string) => void;
  creating: boolean;
  onToggleCreate: () => void;
  setup: ReactNode;
};

export function Home({ s, busy, error, onRetry, onSelect, creating, onToggleCreate, setup }: Props) {
  const hasActive = !s.enabled || !!s.active;
  const papers = usePapers(hasActive);
  // LLM-Proposed: one word for all papers of the profile, priority error > running > waiting > done. No numbers.
  const word = papers.data ? worstStatus(papers.data.map((p) => p.status)) : "";
  const active = s.profiles.find((p) => p.id === s.active);
  const showCreate = s.enabled && (!s.profiles.length || creating);
  return (
    <div className="profile-cover home-cover" data-testid="home">
      <div className="home-body">
        <img className="home-mascot" src={mascotUrl} alt="" />
        <div className="home-title-wrap">
          <h1 className="home-title" aria-label={TITLE}>
            {TITLE.match(/[A-Z]+|[^A-Z]+/g)!.map((run, i) => (
              <span key={i} aria-hidden="true" className={/^[A-Z]/.test(run) ? "home-title-cap" : "home-title-small"}>
                {run}
              </span>
            ))}
          </h1>
          <a
            className="home-info"
            href="https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/tree/main"
            target="_blank"
            rel="noopener noreferrer"
            aria-label="About (README)"
            title="About (README)"
          >
            <svg viewBox="0 0 20 20" width="19" height="19" fill="none" stroke="currentColor" strokeWidth="1" aria-hidden="true">
              <circle cx="10" cy="10" r="9" />
              <circle cx="10" cy="5.6" r="0.9" fill="currentColor" stroke="none" />
              <path d="M10 8.6v6" strokeWidth="1.3" strokeLinecap="round" />
            </svg>
          </a>
        </div>
        {error && (
          <div className="notice error" role="alert">
            <p>{error}</p>
            <button type="button" disabled={busy} onClick={onRetry}>
              Retry
            </button>
          </div>
        )}
        {!s.enabled && <ContinueCard name="workspace" word={word} />}
        {s.enabled && s.profiles.length > 0 && (
          <div className="home-profiles" role="group" aria-label="Profiles">
            {s.profiles.map((p) =>
              p === active ? (
                <ContinueCard key={p.id} name={p.name} word={word} />
              ) : (
                <button key={p.id} type="button" className="home-profile" disabled={busy} onClick={() => onSelect(p.id)}>
                  {p.name}
                </button>
              ),
            )}
          </div>
        )}
        {s.enabled && s.profiles.length > 0 && (
          <button type="button" className="home-profile home-new" aria-expanded={showCreate} onClick={onToggleCreate}>
            {creating ? "Hide create form" : "New profile"}
          </button>
        )}
        {showCreate && <div className="home-setup">{setup}</div>}
      </div>
    </div>
  );
}

function ContinueCard({ name, word }: { name: string; word: string }) {
  return (
    <a className="home-continue" href="#/dashboard">
      <span className="home-continue-text">Continue {name} →</span>
      {/* The slot keeps its width when the word is empty or changes. */}
      <span className="home-status" data-status={word || undefined}>
        {word}
      </span>
    </a>
  );
}
