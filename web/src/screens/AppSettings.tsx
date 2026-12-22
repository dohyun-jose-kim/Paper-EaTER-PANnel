import { useEffect, useState } from "react";
import { getJSON, postJSON } from "../api/client";
import type { AppSettings as Wire } from "../api/types";

// Settings that apply to the whole app, not to one profile.
export function AppSettings() {
  const [stored, setStored] = useState<Wire>();
  const [draft, setDraft] = useState("");
  const [daysDraft, setDaysDraft] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    getJSON<Wire>("/api/app-settings").then(
      (s) => {
        setStored(s);
        setDraft(String(s.concurrency));
        setDaysDraft(String(s.trashRetentionDays));
      },
      (e: Error) => setError(e.message),
    );
  }, []);
  if (!stored) return error ? <p role="alert">{error}</p> : null;
  const n = Number(draft);
  const days = Number(daysDraft);
  // Save sends only the changed fields, so an unchanged field keeps its value.
  const changes: Partial<Pick<Wire, "concurrency" | "trashRetentionDays">> = {};
  if (n !== stored.concurrency) changes.concurrency = n;
  if (days !== stored.trashRetentionDays) changes.trashRetentionDays = days;
  const inRange = (v: number, max: number) => Number.isInteger(v) && v >= 1 && v <= max;
  const valid =
    (changes.concurrency === undefined || inRange(n, stored.maxConcurrency)) &&
    (changes.trashRetentionDays === undefined || inRange(days, stored.maxTrashRetentionDays));
  const changed = Object.keys(changes).length > 0;
  async function save() {
    setBusy(true);
    try {
      const s = await postJSON<Wire>("/api/app-settings", changes);
      setStored(s);
      setDraft(String(s.concurrency));
      setDaysDraft(String(s.trashRetentionDays));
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
      <label>
        Days in the trash{" "}
        <input
          type="number"
          min="1"
          max={stored.maxTrashRetentionDays}
          value={daysDraft}
          aria-label="Days in the trash"
          onChange={(e) => setDaysDraft(e.target.value)}
        />
      </label>
      <p>
        When the app starts, it permanently deletes items that have been in the trash for this many days, from 1 to{" "}
        {stored.maxTrashRetentionDays} (default 30).
      </p>
      <button disabled={busy || !valid || !changed || !!stored.problem} onClick={() => void save()}>
        Save
      </button>
      {error && <p role="alert">{error}</p>}
    </fieldset>
  );
}
