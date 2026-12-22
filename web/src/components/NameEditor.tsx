// Paper export name editor: five labelled inputs on an adaptive container grid,
// the proposed stem in mono, a collapsed list of character conversions, missing
// fields, and problems.
import { useEffect, useId, useRef, useState } from "react";
import type { NameInput, NameProposal } from "../api/types";

const FIELD_ORDER: { key: keyof NameInput; label: string; wide?: boolean }[] = [
  { key: "year", label: "Year" },
  { key: "journal", label: "Journal" },
  { key: "short_name", label: "Short name" },
  { key: "title", label: "Title", wide: true },
  { key: "other_details", label: "Other details", wide: true },
];

const FIELD_LABELS: Record<string, string> = {
  year: "Year",
  journal: "Journal",
  short_name: "Short name",
  title: "Title",
  other_details: "Other details",
};

export function fieldsFromProposal(proposal: NameProposal): NameInput {
  return {
    year: proposal.fields.year.value,
    journal: proposal.fields.journal.value,
    short_name: proposal.fields.short_name.value,
    title: proposal.fields.title.value,
    other_details: proposal.fields.other_details.value,
  };
}

export function nameHasBlocker(proposal?: NameProposal): boolean {
  if (!proposal) return false;
  return (
    !!proposal.problem ||
    !proposal.fields.year.value.trim() ||
    !proposal.fields.journal.value.trim() ||
    !proposal.fields.title.value.trim()
  );
}

function isDirty(values: NameInput, proposal: NameProposal): boolean {
  return (
    values.year !== proposal.fields.year.value ||
    values.journal !== proposal.fields.journal.value ||
    values.short_name !== proposal.fields.short_name.value ||
    values.title !== proposal.fields.title.value ||
    values.other_details !== proposal.fields.other_details.value
  );
}

export function NameEditor({
  proposal,
  busy,
  onCheck,
  onDirtyChange,
  initial,
  onValuesChange,
}: {
  proposal: NameProposal;
  busy: boolean;
  onCheck: (fields: NameInput) => Promise<void> | void;
  onDirtyChange?: (dirty: boolean) => void;
  /** Edits kept from an earlier visit. Used once, for the first proposal. */
  initial?: NameInput;
  onValuesChange?: (values: NameInput) => void;
}) {
  const baseId = useId();
  const [values, setValues] = useState<NameInput>(() => initial ?? fieldsFromProposal(proposal));
  const latest = useRef(values);
  latest.current = values;
  const synced = useRef(proposal);

  // Reset the fields only when the proposal changes. The first run keeps the restored edits, also under StrictMode.
  useEffect(() => {
    if (synced.current === proposal) {
      onDirtyChange?.(isDirty(latest.current, proposal));
      return;
    }
    synced.current = proposal;
    const next = fieldsFromProposal(proposal);
    setValues(next);
    onDirtyChange?.(isDirty(next, proposal));
  }, [proposal, onDirtyChange]);

  const dirty = isDirty(values, proposal);
  const missingRequired = [
    !proposal.fields.year.value.trim() && "Year",
    !proposal.fields.journal.value.trim() && "Journal",
    !proposal.fields.title.value.trim() && "Title",
  ].filter(Boolean) as string[];

  const update = (key: keyof NameInput, val: string) => {
    const next = { ...values, [key]: val };
    setValues(next);
    onValuesChange?.(next);
    onDirtyChange?.(isDirty(next, proposal));
  };

  return (
    <div className="name-editor">
      <div className="name-editor-grid">
        {FIELD_ORDER.map(({ key, label, wide }) => {
          const inputId = `${baseId}-${key}`;
          return (
            <div className={wide ? "field field-wide" : "field"} key={key}>
              <label htmlFor={inputId}>{label}</label>
              <input
                id={inputId}
                type="text"
                value={values[key]}
                disabled={busy}
                onChange={(e) => update(key, e.target.value)}
              />
            </div>
          );
        })}
      </div>
      {dirty && (
        <div className="actions">
          <button type="button" disabled={busy} onClick={() => void onCheck(values)}>
            Check name
          </button>
          <span className="meta">Check the edited name before continuing.</span>
        </div>
      )}
      <p className="name-stem-box">
        Proposed name: <span className="mono">{proposal.displayName}</span>
      </p>
      {proposal.originalTitle && (
        <p className="meta">Title shortened to fit the folder limit. Full title: {proposal.originalTitle}</p>
      )}
      {!!proposal.missing?.length && (
        <p className="notice attention">
          Missing fields: {proposal.missing.map((f) => FIELD_LABELS[f] ?? f).join(", ")}.
        </p>
      )}
      {missingRequired.length > 0 && (
        <p className="notice error" role="alert">
          Required before approval: {missingRequired.join(", ")} cannot be empty.
        </p>
      )}
      {proposal.problem && (
        <p className="notice error" role="alert">
          Name problem: {proposal.problem}
        </p>
      )}
      {!!proposal.changes?.length && (
        <details>
          <summary>
            Name conversions (<span className="mono">{proposal.changes.length}</span>)
          </summary>
          <div className="table-scroll">
            <table>
              <thead>
                <tr>
                  <th scope="col">Field</th>
                  <th scope="col">Original</th>
                  <th scope="col">Replacement</th>
                  <th scope="col">Reason</th>
                </tr>
              </thead>
              <tbody>
                {proposal.changes.map((c, i) => (
                  <tr key={i}>
                    <td>{FIELD_LABELS[c.field] ?? c.field}</td>
                    <td className="mono">{c.original === " " ? "(space)" : c.original}</td>
                    <td className="mono">{c.replacement}</td>
                    <td>{c.reason}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </details>
      )}
    </div>
  );
}
