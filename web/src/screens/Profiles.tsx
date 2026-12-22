// Profile selection and setup (#25). The state lives here; the Home cover
// (Home.tsx) and the top bar get their controls through `ui`. Every screen,
// Home included, renders inside this component, so the lifecycle parts in
// TopBar run on all screens.
import { useEffect, useRef, useState, type ReactNode } from "react";
import { getJSON, postJSON, setProfileScope } from "../api/client";
import { useEvents } from "../api/events";
import type { ProfileSettings } from "../api/types";
import { leaveBatchReview } from "../lib/hooks";
import { Home } from "./Home";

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

export type ProfileUI = {
  /** No profile is active: only Home can show. */
  forceHome: boolean;
  /** Profile picker and New profile button for bar 1. */
  control: ReactNode;
  /** Error strip and setup drawer, under the bars. */
  drawer: ReactNode;
  /** The Home cover. */
  home: ReactNode;
};

export function Profiles({ children }: { children: (selection: Selection, ui: ProfileUI) => ReactNode }) {
  const [s, set] = useState<Selection>();
  const [error, setError] = useState("");
  const [lastAttempt, setLastAttempt] = useState<string | null>(null);
  const [editing, edit] = useState(false);
  const [coverCreating, setCoverCreating] = useState(false);
  const [name, setName] = useState("");
  const [copy, setCopy] = useState("");
  const [setupSource, loaded] = useState<string>();
  const [setup, setSetup] = useState<ProfileSettings>({ presets: {}, limits: {} });
  const [busy, setBusy] = useState(false);
  const picker = useRef<HTMLSelectElement>(null);
  const created = useRef(false);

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
    // Re-selecting the active profile changes nothing and sends no request.
    if (id && id === s.active) {
      edit(false);
      setCoverCreating(false);
      return;
    }
    if (!(await leaveBatchReview())) return;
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
      location.hash = "#/home";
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
  const panel = (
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
  );
  const home = (
    <Home
      s={s}
      busy={busy}
      error={error}
      onRetry={() => (lastAttempt !== null ? void select(lastAttempt) : void refresh())}
      onSelect={(id) => void select(id)}
      creating={coverCreating}
      onToggleCreate={() => setCoverCreating((v) => !v)}
      setup={panel}
    />
  );
  if (!s.enabled) return <div className="app-shell">{children(s, { forceHome: false, control: null, drawer: null, home })}</div>;

  const forceHome = !s.profiles.length || !s.active;
  const control = (
    <>
      <label className="profile-pick">
        <span>Profile</span>
        <select ref={picker} value={s.active} disabled={busy} onChange={(e) => void select(e.target.value)}>
          {!s.active && <option value="">Choose a profile</option>}
          {s.profiles.map((p) => (
            <option value={p.id} key={p.id}>
              {p.name}
            </option>
          ))}
        </select>
      </label>
      <button type="button" onClick={() => edit(!editing)} aria-expanded={editing}>
        {editing ? "Close setup" : "New profile"}
      </button>
    </>
  );
  const drawer = (
    <>
      {error && (
        <p className="strip error" role="alert">
          {error}
        </p>
      )}
      {editing && <div className="setup-drawer">{panel}</div>}
    </>
  );

  return (
    <div className="app-shell" key={s.scope}>
      {children(s, { forceHome, control, drawer, home })}
    </div>
  );
}
