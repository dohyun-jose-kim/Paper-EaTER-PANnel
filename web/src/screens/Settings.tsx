import { useState } from "react";
import { getJSON, postJSON } from "../api/client";
import { shortCall, useResource } from "../lib/hooks";
import type { Selection } from "./Profiles";
import { AppSettings } from "./AppSettings";

import type { Limit, ProfileSettings } from "../api/types";
type Usage = { cli: string; counted: number; possible: number; dayStarts: number; warning: boolean; hold: string; pending: string[] };
export function Settings({ selection }: { selection: Selection }) {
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
    <details>
      <summary>Settings and usage</summary>
      <AppSettings />
      <label>
        Settings and presets{" "}
        <select disabled={busy} value={source} onChange={(e) => void copy(e.target.value)}>
          <option value="">Current profile</option>
          {selection.profiles
            .filter((p) => p.id !== selection.active)
            .map((p) => (
              <option key={p.id} value={p.id}>
                Copy from {p.name}
              </option>
            ))}
        </select>
      </label>
      {source && (
        <p>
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
            <legend>{cli}</legend>
            <label>
              Daily limit{" "}
              <select value={lim.mode} onChange={(e) => change(cli, { ...lim, mode: e.target.value })}>
                <option value="">Unset</option>
                <option value="warning">Warning</option>
                <option value="hard">Hard limit</option>
              </select>
            </label>
            {lim.mode && (
              <input
                aria-label={cli + " call limit"}
                type="number"
                min="1"
                value={lim.value || ""}
                onChange={(e) => change(cli, { ...lim, value: Number(e.target.value) })}
              />
            )}
            {lower && (
              <label>
                Apply limit{" "}
                <select value={apply[cli] || ""} onChange={(e) => mode({ ...apply, [cli]: e.target.value })}>
                  <option value="">Choose</option>
                  <option value="retroactive">Include today's earlier starts</option>
                  <option value="reset">Count N new starts from now</option>
                </select>
              </label>
            )}
            {u && (
              <>
                <p>
                  {u.dayStarts} starts today · {u.counted} counted in this allowance · {u.possible} possible starts
                </p>
                {u.warning && <p role="status">Daily warning threshold reached.</p>}
                {!!u.pending.length && <p>{u.pending.length} approved calls waiting for dispatch permission.</p>}
                {u.hold && (
                  <>
                    <p>Provider quota hold on this machine CLI.</p>
                    {u.pending.map((id) => (
                      <button key={id} disabled={busy} onClick={() => void attempt(u, id)}>
                        Authorize one recovery attempt · call {shortCall(id)}
                      </button>
                    ))}
                  </>
                )}
              </>
            )}
          </fieldset>
        );
      })}
      <button disabled={busy || !draft} onClick={() => void save()}>
        Save settings and presets
      </button>
      {(error || usage.error) && <p role="alert">{error || usage.error?.message}</p>}
    </details>
  );
}
