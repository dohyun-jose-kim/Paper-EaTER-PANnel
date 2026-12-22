import { useId, useState } from "react";
import { getJSON, postJSON } from "../api/client";
import { shortCall, useResource } from "../lib/hooks";
import type { Selection } from "./Profiles";
import { AppSettings } from "./AppSettings";
import type { Limit, ProfileSettings } from "../api/types";

type Usage = { cli: string; counted: number; possible: number; dayStarts: number; warning: boolean; hold: string; pending: string[] };

function SettingsBody({ selection }: { selection: Selection }) {
  const uid = useId();
  const stored = useResource(() => getJSON<ProfileSettings>("/api/settings"), [selection.scope], []);
  const usage = useResource(() => getJSON<Usage[]>("/api/usage"), [selection.scope], ["run"]);
  const [draft, edit] = useState<ProfileSettings>();
  const [source, choose] = useState("");
  const [apply, mode] = useState<Record<string, string>>({});
  const [error, fail] = useState("");
  const [busy, working] = useState(false);
  const config = draft ?? stored.data;
  async function copy(id: string) {
    choose(id);
    working(true);
    try {
      edit(id ? await getJSON<ProfileSettings>("/api/settings?from=" + encodeURIComponent(id)) : undefined);
      mode({});
    } catch (e) {
      fail((e as Error).message);
    } finally {
      working(false);
    }
  }
  async function save() {
    working(true);
    try {
      await postJSON("/api/settings", { settings: config, base: stored.data, apply });
      edit(undefined);
      choose("");
      mode({});
      stored.reload();
      usage.reload();
      fail("");
    } catch (e) {
      fail((e as Error).message);
    } finally {
      working(false);
    }
  }
  async function attempt(u: Usage, id: string) {
    working(true);
    try {
      await postJSON("/api/quota/attempt", { cli: u.cli, generation: u.hold, call: id });
      usage.reload();
      fail("");
    } catch (e) {
      fail((e as Error).message);
    } finally {
      working(false);
    }
  }
  if (!config) return <p>{stored.error?.message || "Opening settings…"}</p>;
  function change(cli: string, lim: Limit) {
    if (!config) return;
    const limits = { ...config.limits };
    if (!lim.mode) delete limits[cli];
    else limits[cli] = lim;
    edit({ ...config, limits });
  }
  return (
    <div className="measure settings">
      <AppSettings />
      <h2>Profile settings and daily limits</h2>
      <div className="settings-row">
        <label htmlFor={uid + "-source"}>Settings and presets</label>
        <div className="settings-value">
          <select id={uid + "-source"} disabled={busy} value={source} onChange={(e) => void copy(e.target.value)}>
            <option value="">Current profile</option>
            {selection.profiles
              .filter((p) => p.id !== selection.active)
              .map((p) => (
                <option key={p.id} value={p.id}>
                  Copy from {p.name}
                </option>
              ))}
          </select>
        </div>
      </div>
      {source && (
        <p className="notice">
          Saving replaces this profile’s settings and all {Object.keys(config.presets || {}).length} incoming presets. Paper corrections and
          history stay with their owners.
        </p>
      )}
      {["codex", "claude", "agy"].map((cli) => {
        const lim = config.limits?.[cli] ?? { mode: "", value: 0 };
        const prev = stored.data?.limits?.[cli];
        const u = usage.data?.find((u) => u.cli === cli);
        const lower = lim.mode === "hard" && (prev?.mode !== "hard" || prev.value > lim.value);
        return (
          <fieldset key={cli}>
            <div className="settings-row">
              <strong className="mono">{cli}</strong>
              <div className="settings-value">
                <label>
                  Daily limit{" "}
                  <select value={lim.mode} onChange={(e) => change(cli, { ...lim, mode: e.target.value })}>
                    <option value="">Unset</option>
                    <option value="warning">Warning</option>
                    <option value="hard">Hard limit</option>
                  </select>
                </label>
                {lim.mode ? (
                  <input
                    aria-label={cli + " call limit"}
                    type="number"
                    min="1"
                    value={lim.value || ""}
                    onChange={(e) => change(cli, { ...lim, value: Number(e.target.value) })}
                  />
                ) : (
                  <span className="meta">No limit</span>
                )}
              </div>
              {u && (
                <p className="meta mono">
                  {u.dayStarts} starts today · {u.counted} counted in this allowance · {u.possible} possible starts
                </p>
              )}
              {lower && (
                <div className="settings-extra">
                  <label>
                    Apply limit{" "}
                    <select value={apply[cli] || ""} onChange={(e) => mode({ ...apply, [cli]: e.target.value })}>
                      <option value="">Choose</option>
                      <option value="retroactive">Include today's earlier starts</option>
                      <option value="reset">Count N new starts from now</option>
                    </select>
                  </label>
                </div>
              )}
              {u && (u.warning || !!u.pending.length || u.hold) && (
                <div className="settings-extra">
                  {u.warning && (
                    <p className="notice attention" role="status">
                      Daily warning threshold reached.
                    </p>
                  )}
                  {!!u.pending.length && <p className="meta">{u.pending.length} approved calls waiting for dispatch permission.</p>}
                  {u.hold && (
                    <div className="notice attention">
                      <p>Provider quota hold on this machine CLI.</p>
                      <div className="actions">
                        {u.pending.map((id) => (
                          <button key={id} type="button" disabled={busy} onClick={() => void attempt(u, id)}>
                            Authorize one recovery attempt · call {shortCall(id)}
                          </button>
                        ))}
                      </div>
                    </div>
                  )}
                </div>
              )}
            </div>
          </fieldset>
        );
      })}
      <div className="actions settings-actions">
        <button type="button" className="primary" disabled={busy || !draft} onClick={() => void save()}>
          Save settings and presets
        </button>
      </div>
      {(error || usage.error) && (
        <p className="notice error" role="alert">
          {error || usage.error?.message}
        </p>
      )}
    </div>
  );
}

export function SettingsScreen({ selection }: { selection: Selection }) {
  return (
    <>
      <a className="back" href="#/library">
        Library
      </a>
      <div className="heading">
        <h1>Settings and usage</h1>
      </div>
      <SettingsBody selection={selection} />
    </>
  );
}

export function Settings({ selection }: { selection: Selection }) {
  return (
    <details>
      <summary>Settings and usage</summary>
      <SettingsBody selection={selection} />
    </details>
  );
}
