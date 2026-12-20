import { useEffect, useState } from "react";
import { getJSON, postJSON } from "../api/client";
import type { AppSettings as Wire } from "../api/types";

// Settings that apply to the whole app, not to one profile.
export function AppSettings() {
  const [stored, setStored] = useState<Wire>();
  const [draft, setDraft] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    getJSON<Wire>("/api/app-settings").then(
      (s) => {
        setStored(s);
        setDraft(String(s.concurrency));
      },
      (e: Error) => setError(e.message),
    );
  }, []);
  if (!stored) return error ? <p role="alert">{error}</p> : null;
  const n = Number(draft);
  const valid = Number.isInteger(n) && n >= 1 && n <= stored.maxConcurrency;
  async function save() {
    setBusy(true);
    try {
      const s = await postJSON<Wire>("/api/app-settings", { concurrency: n });
      setStored(s);
      setDraft(String(s.concurrency));
      setError("");
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  }
  return (
    <fieldset>
      <legend>All profiles</legend>
      {stored.problem && <p role="alert">The app settings file is broken and was not changed. The default is in use. {stored.problem}</p>}
      <label>
        Model calls at the same time{" "}
        <input
          type="number"
          min="1"
          max={stored.maxConcurrency}
          value={draft}
          aria-label="Model calls at the same time"
          onChange={(e) => setDraft(e.target.value)}
        />
      </label>
      <p>
        This applies to all profiles. It counts model calls that run at the same time. The default is 1. The maximum is{" "}
        {stored.maxConcurrency}. A lower value does not stop running calls. It only limits new ones.
      </p>
      <button disabled={busy || !valid || n === stored.concurrency || !!stored.problem} onClick={() => void save()}>
        Save
      </button>
      {error && <p role="alert">{error}</p>}
    </fieldset>
  );
}
