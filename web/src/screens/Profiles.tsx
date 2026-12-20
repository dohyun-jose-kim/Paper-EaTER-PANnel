import { useEffect, useRef, useState, type ReactNode } from "react";
import { getJSON, postJSON, setProfileScope } from "../api/client";
import { useEvents } from "../api/events";

export type Selection = { enabled: boolean; profiles: { id: string; name: string }[]; active: string; scope: string };
export function Profiles({ children }: { children: (selection: Selection) => ReactNode }) {
  const [s, set] = useState<Selection>();
  const [error, setError] = useState("");
  const [editing, edit] = useState(false);
  const [name, setName] = useState("");
  const [copy, setCopy] = useState("");
  const [setupSource, loaded] = useState<string>();
  const [setup, setSetup] = useState<import("../api/types").ProfileSettings>({ presets: {}, limits: {} });
  useEffect(() => {
    let live = true;
    if (s?.enabled && (editing || !s.profiles?.length)) {
      getJSON<import("../api/types").ProfileSettings>("/api/profiles/settings?from=" + encodeURIComponent(copy)).then(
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
  }, [copy, editing, s?.profiles?.length]);
  const [busy, setBusy] = useState(false);
  const picker = useRef<HTMLSelectElement>(null);
  const created = useRef(false);
  // Creating a profile removes the focused button. Move the focus to the
  // picker, which names the new active profile, once it is enabled again.
  useEffect(() => {
    if (busy || !created.current) return;
    created.current = false;
    picker.current?.focus();
  }, [busy]);
  const refresh = () =>
    getJSON<Selection>("/api/profiles").then(
      (next) => {
        setProfileScope(next.scope);
        set(next);
      },
      (e) => setError(e.message),
    );
  useEffect(() => {
    void refresh();
  }, []);
  useEvents(["profile", "resync"], () => void refresh());
  const select = async (id: string) => {
    if (!s) return;
    setBusy(true);
    setError("");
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
      created.current = !id;
      setName("");
      setCopy("");
      location.hash = "#/";
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  if (!s) return <main>{error || "Opening workspace…"}</main>;
  if (!s.enabled) return <>{children(s)}</>;
  return (
    <>
      {/* Without a profile, the form below is mandatory: there is nothing to choose or close. */}
      {s.profiles.length > 0 && (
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
        </nav>
      )}
      {error && (
        <p className="notice error" role="alert">
          {error}
        </p>
      )}
      {(editing || !s.profiles.length) && (
        <section className="panel">
          <h2>Create profile</h2>
          <label>
            Profile name <input value={name} onChange={(e) => setName(e.target.value)} />
          </label>
          <label>
            Settings and presets{" "}
            <select value={copy} onChange={(e) => setCopy(e.target.value)}>
              <option value="">Global defaults</option>
              {s.profiles.map((p) => (
                <option value={p.id} key={p.id}>
                  {p.name}
                </option>
              ))}
            </select>
          </label>
          <p>{Object.keys(setup.presets || {}).length} run presets</p>
          {["codex", "claude", "agy"].map((cli) => {
            const l = setup.limits?.[cli] || { mode: "", value: 0 };
            const change = (mode: string, value: number) => {
              const limits = { ...setup.limits };
              if (mode) limits[cli] = { mode, value };
              else delete limits[cli];
              setSetup({ ...setup, limits });
            };
            return (
              <label key={cli}>
                {cli} daily limit{" "}
                <select value={l.mode} onChange={(e) => change(e.target.value, l.value)}>
                  <option value="">Unset</option>
                  <option value="warning">Warning</option>
                  <option value="hard">Hard limit</option>
                </select>
                {l.mode && (
                  <input
                    aria-label={cli + " threshold"}
                    type="number"
                    min={1}
                    value={l.value || ""}
                    onChange={(e) => change(l.mode, Number(e.target.value))}
                  />
                )}
              </label>
            );
          })}
          <button
            disabled={!name.trim() || busy || setupSource !== copy || Object.values(setup.limits || {}).some((v) => v.value < 1)}
            onClick={() => void select("")}
          >
            Create profile
          </button>
        </section>
      )}
      {s.active && <div key={s.scope}>{children(s)}</div>}
    </>
  );
}
