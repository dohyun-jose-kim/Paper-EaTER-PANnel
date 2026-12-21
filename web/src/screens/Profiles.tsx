// User profile cover (#37) and aligned profile setup (#25).
// Initial entry renders the scoped dark-minimal Profile cover (sand-build
// reference direction, Confirmed 2026-12-21) with prefers-reduced-motion and
// ?vt= deterministic settle support. Once a profile is active, the workspace
// uses docs/design-language.md flat/light rules exclusively.
import { useEffect, useRef, useState, type ReactNode } from "react";
import { getJSON, postJSON, setProfileScope } from "../api/client";
import { useEvents } from "../api/events";
import type { ProfileSettings } from "../api/types";
import mascotUrl from "../assets/mascot.svg";
import { useRoute } from "../lib/hooks";

export type Selection = { enabled: boolean; profiles: { id: string; name: string }[]; active: string; scope: string };

type SetupPanelProps = {
  profiles: { id: string; name: string }[];
  name: string;
  setName: (v: string) => void;
  copy: string;
  setCopy: (v: string) => void;
  setup: ProfileSettings;
  setSetup: (v: ProfileSettings) => void;
  setupReady: boolean;
  busy: boolean;
  onCreate: () => void;
};

function ProfileSetupPanel({
  profiles,
  name,
  setName,
  copy,
  setCopy,
  setup,
  setSetup,
  setupReady,
  busy,
  onCreate,
}: SetupPanelProps) {
  const presetCount = Object.keys(setup.presets || {}).length;
  const invalidLimit = Object.values(setup.limits || {}).some((v) => v.value < 1);
  return (
    <section className="panel profile-setup-panel">
      <h2>Create profile</h2>
      <div className="setup-grid">
        <div className="setup-row">
          <label>
            Profile name
            <input value={name} disabled={busy} placeholder="e.g. default-research" onChange={(e) => setName(e.target.value)} />
          </label>
          <label>
            Settings and presets
            <select value={copy} disabled={busy} onChange={(e) => setCopy(e.target.value)}>
              <option value="">Global defaults</option>
              {profiles.map((p) => (
                <option value={p.id} key={p.id}>
                  {p.name}
                </option>
              ))}
            </select>
          </label>
          <span className="meta mono">
            {presetCount} run {presetCount === 1 ? "preset" : "presets"}
          </span>
        </div>
        <div className="cli-limit-list" role="group" aria-label="Per-CLI daily limits">
          {["codex", "claude", "agy"].map((cli) => {
            const l = setup.limits?.[cli] || { mode: "", value: 0 };
            const change = (mode: string, value: number) => {
              const limits = { ...setup.limits };
              if (mode) limits[cli] = { mode, value };
              else delete limits[cli];
              setSetup({ ...setup, limits });
            };
            return (
              <div className="cli-limit-row" key={cli}>
                <strong className="mono">{cli}</strong>
                <label>
                  <span>{cli} daily limit</span>
                  <select value={l.mode} disabled={busy} onChange={(e) => change(e.target.value, l.value)}>
                    <option value="">Unset</option>
                    <option value="warning">Warning</option>
                    <option value="hard">Hard limit</option>
                  </select>
                </label>
                <div>
                  {l.mode ? (
                    <input
                      aria-label={cli + " threshold"}
                      type="number"
                      min={1}
                      placeholder="Calls / day"
                      disabled={busy}
                      value={l.value || ""}
                      onChange={(e) => change(l.mode, Number(e.target.value))}
                    />
                  ) : (
                    <span className="meta">No daily limit</span>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      </div>
      <button type="button" disabled={!name.trim() || busy || !setupReady || invalidLimit} onClick={onCreate}>
        Create profile
      </button>
    </section>
  );
}

export function Profiles({ children }: { children: (selection: Selection, profileBar: ReactNode) => ReactNode }) {
  const route = useRoute();
  const [s, set] = useState<Selection>();
  const [error, setError] = useState("");
  const [lastAttempt, setLastAttempt] = useState<string | null>(null);
  const [editing, edit] = useState(false);
  const [coverCreating, setCoverCreating] = useState(false);
  const [showMascot, setShowMascot] = useState(true);
  const [name, setName] = useState("");
  const [copy, setCopy] = useState("");
  const [setupSource, loaded] = useState<string>();
  const [setup, setSetup] = useState<ProfileSettings>({ presets: {}, limits: {} });
  const [busy, setBusy] = useState(false);
  const picker = useRef<HTMLSelectElement>(null);
  const created = useRef(false);

  const settle = new URLSearchParams(location.search).has("vt");
  const needSetup = !!s?.enabled && (editing || coverCreating || !s.profiles?.length);

  useEffect(() => {
    let live = true;
    if (needSetup) {
      getJSON<ProfileSettings>("/api/profiles/settings?from=" + encodeURIComponent(copy)).then(
        (c) => {
          if (live) {
            setSetup(c);
            loaded(copy);
          }
        },
        () => {},
      );
    }
    return () => {
      live = false;
    };
  }, [copy, needSetup, s?.profiles?.length]);

  // Creating a profile removes the focused button. Move the focus to the
  // picker, which names the new active profile, once it is enabled again.
  useEffect(() => {
    if (busy || !created.current) return;
    created.current = false;
    picker.current?.focus();
  }, [busy, s?.active]);

  const refresh = () =>
    getJSON<Selection>("/api/profiles").then(
      (next) => {
        setProfileScope(next.scope);
        set(next);
        setError("");
      },
      (e) => setError((e as Error).message),
    );
  useEffect(() => {
    void refresh();
  }, []);
  useEvents(["profile", "resync"], () => void refresh());

  const select = async (id: string) => {
    if (!s) return;
    setBusy(true);
    setError("");
    setLastAttempt(id);
    try {
      const next = await postJSON<Selection>("/api/profiles", {
        id,
        name: id ? "" : name,
        copyFrom: copy,
        settings: id ? undefined : setup, // Freeze: store the setup shown, not the source's later state
        scope: s.scope,
      });
      setProfileScope(next.scope);
      set(next);
      edit(false);
      setCoverCreating(false);
      created.current = !id;
      setName("");
      setCopy("");
      setLastAttempt(null);
      location.hash = "#/";
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  if (!s) {
    return (
      <main>
        <p>{error || "Opening workspace…"}</p>
        {error && (
          <button type="button" onClick={() => void refresh()}>
            Retry
          </button>
        )}
      </main>
    );
  }
  if (!s.enabled) return <>{children(s, null)}</>;

  const showCover = !s.profiles.length || !s.active || route.screen === "cover";

  if (showCover) {
    const showCreateForm = !s.profiles.length || coverCreating;
    return (
      <div className={"profile-cover" + (settle ? " cover-settle" : "")}>
        <header className="cover-header">
          <span className="cover-brand">
            Paper-EaTER-PANnel <span>·</span> Profile cover
          </span>
          <div className="actions">
            {s.active && (
              <a href="#/" className="button">
                Return to workspace
              </a>
            )}
            <button type="button" onClick={() => setShowMascot((v) => !v)}>
              {showMascot ? "Hide mascot" : "Show mascot"}
            </button>
          </div>
        </header>
        <div className="cover-body">
          <div className="cover-hero">
            <div className="cover-hero-copy">
              <span className="cover-tag">Local research workspace · Whole-paper PDF to Markdown</span>
              <h1>{s.profiles.length > 0 ? "Choose a profile to open your workspace" : "Create your first profile"}</h1>
              <p>
                Each profile keeps its own library links, daily CLI limits, run presets, and review history. Shared CLI logins stay on this machine.
              </p>
            </div>
            {showMascot && (
              <div className="cover-mascot-frame" aria-hidden="true">
                <img className="cover-mascot" src={mascotUrl} alt="" />
              </div>
            )}
          </div>

          {error && (
            <div className="notice error" role="alert">
              <p>{error}</p>
              <div className="actions">
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => (lastAttempt !== null ? void select(lastAttempt) : void refresh())}
                >
                  Retry
                </button>
              </div>
            </div>
          )}

          {s.profiles.length > 0 && (
            <section className="cover-section" aria-label="Existing profiles">
              <h2>Existing profiles ({s.profiles.length})</h2>
              <div className="cover-profile-grid">
                {s.profiles.map((p) => (
                  <button
                    key={p.id}
                    type="button"
                    className="cover-profile-card"
                    data-active={p.id === s.active || undefined}
                    disabled={busy}
                    onClick={() => void select(p.id)}
                  >
                    <strong>{p.name}</strong>
                    <span>{p.id === s.active ? "Active profile · Open workspace" : "Open workspace"}</span>
                  </button>
                ))}
              </div>
              <div className="actions">
                <button type="button" className="cover-toggle-btn" onClick={() => setCoverCreating((v) => !v)}>
                  {coverCreating ? "Hide create form" : "Create a new profile"}
                </button>
              </div>
            </section>
          )}

          {showCreateForm && (
            <ProfileSetupPanel
              profiles={s.profiles}
              name={name}
              setName={setName}
              copy={copy}
              setCopy={setCopy}
              setup={setup}
              setSetup={setSetup}
              setupReady={setupSource === copy}
              busy={busy}
              onCreate={() => void select("")}
            />
          )}
        </div>
      </div>
    );
  }

  const profileBar = (
    <>
      <nav className="profile-nav" aria-label="User profile">
        <label>
          Profile{" "}
          <select ref={picker} value={s.active} disabled={busy} onChange={(e) => void select(e.target.value)}>
            {!s.active && <option value="">Choose a profile</option>}
            {s.profiles.map((p) => (
              <option value={p.id} key={p.id}>
                {p.name}
              </option>
            ))}
          </select>
        </label>
        <button type="button" onClick={() => edit(!editing)}>
          {editing ? "Close setup" : "New profile"}
        </button>
        <a href="#/cover" className="profile-cover-link">
          Profile cover
        </a>
      </nav>
      {error && (
        <p className="strip error" role="alert">
          {error}
        </p>
      )}
      {editing && (
        <div className="setup-drawer">
          <ProfileSetupPanel
            profiles={s.profiles}
            name={name}
            setName={setName}
            copy={copy}
            setCopy={setCopy}
            setup={setup}
            setSetup={setSetup}
            setupReady={setupSource === copy}
            busy={busy}
            onCreate={() => void select("")}
          />
        </div>
      )}
    </>
  );

  return (
    <div className="app-shell" key={s.scope}>
      {children(s, profileBar)}
    </div>
  );
}
