// Custom prompt editor for "Re-run with custom prompt". The user adds text to
// the standard prompt (default) or replaces the whole prompt (Advanced). A
// prompt needs a name before it is saved. A saved prompt cannot be edited.
import { useId, useState } from "react";
import * as ep from "../api/endpoints";
import { useResource } from "../lib/hooks";
import type { NamedPrompt } from "../api/types";

// LLM-Proposed: same limits as the backend (internal/api/prompts.go).
const MAX_NAME = 80;
const MAX_BYTES = 64 * 1024;

export function PromptEditor({ onSaved, onCancel }: { onSaved: (p: NamedPrompt) => void; onCancel: () => void }) {
  const id = useId();
  const base = useResource(() => ep.prompts(), [], []);
  const [advanced, setAdvanced] = useState(false);
  const [added, setAdded] = useState("");
  const [replaced, setReplaced] = useState<string>();
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const baseText = base.data?.base.text;
  // The replacement box starts with the standard prompt text.
  const text = advanced ? (replaced ?? baseText ?? "") : added;
  const trimmed = name.trim();
  const bytes = new TextEncoder().encode(text).length;
  const problem =
    !trimmed
      ? "A name is required."
      : [...trimmed].length > MAX_NAME
        ? `The name has at most ${MAX_NAME} characters.`
        : !text.trim()
          ? "The prompt text is empty."
          : bytes > MAX_BYTES
            ? "The prompt text is longer than 64 KiB."
            : advanced && baseText === undefined
              ? "The standard prompt is not loaded."
              : "";

  const save = async () => {
    setError("");
    setBusy(true);
    try {
      onSaved(await ep.savePrompt(trimmed, advanced ? "replace" : "add", text));
    } catch (e) {
      setError(e instanceof Error ? e.message : "Could not save the prompt.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <section className="prompt-editor" aria-label="Custom prompt">
      <h3>Custom prompt</h3>
      <div className="prompt-mode" role="radiogroup" aria-label="Prompt mode">
        <label>
          <input type="radio" name={id + "-mode"} checked={!advanced} onChange={() => setAdvanced(false)} /> Add to the standard prompt
        </label>
        <label>
          <input type="radio" name={id + "-mode"} checked={advanced} onChange={() => setAdvanced(true)} /> Advanced: replace the whole prompt
        </label>
      </div>
      {/* Reserved line: the mode switch causes no layout shift. */}
      <p className={advanced ? "notice attention" : "meta"}>
        {advanced
          ? "A replacement can break the output format. Plan approval shows a warning. It does not block the run."
          : "Your text is added after the standard prompt."}
      </p>
      {base.error && <p className="notice error">{base.error.message}</p>}
      <label htmlFor={id + "-text"}>{advanced ? "Prompt text" : "Instructions to add"}</label>
      <textarea
        id={id + "-text"}
        className="prompt-text mono"
        rows={advanced ? 16 : 6}
        value={text}
        disabled={busy || (advanced && baseText === undefined)}
        onChange={(e) => (advanced ? setReplaced(e.target.value) : setAdded(e.target.value))}
      />
      <div className="field">
        <label htmlFor={id + "-name"}>Name</label>
        <input id={id + "-name"} type="text" value={name} disabled={busy} onChange={(e) => setName(e.target.value)} />
      </div>
      <p className="meta">The name must be unique in this profile. A saved prompt cannot be edited. To change it, save a new one.</p>
      {error && (
        <p className="notice error" role="alert">
          {error}
        </p>
      )}
      <div className="actions">
        <button type="button" className="primary" disabled={busy || !!problem} title={problem || undefined} onClick={() => void save()}>
          Save and open Plan
        </button>
        <button type="button" disabled={busy} onClick={onCancel}>
          Cancel
        </button>
        <span className="meta prompt-problem">{problem}</span>
      </div>
    </section>
  );
}
