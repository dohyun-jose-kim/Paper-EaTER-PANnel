# System design requirements — draft 0.1

Status: design proposal for review. No architecture proposal in this document is approved or implemented.

Updated: 2026-11-16.

## Authority and scope

This draft distinguishes **Confirmed** product requirements, **Proposed** engineering requirements and validation targets, and **Unresolved** choices or evidence. **Provisionally accepted** retains its original limitations. The user has requested a system design; that request does not approve the proposed technologies, mechanisms, or guarantees.

[Design status](../design-status.md) remains the product decision record. [Open design](../open-design.md) remains the outstanding-work tracker. Record approvals there before promoting a proposal to Confirmed. Shared P-01–P-08 and U-01–U-07 identifiers connect this document with the [local runtime specification](local-runtime-spec.md) and [architecture](architecture.md). Those documents define component, storage, interface, and flow detail.

The [V2.3 frontend baseline](../diagrams/app-data-flow-v2.3.html) remains fixed for this stage. Detailed screen layout and controls are deferred until actual screen design. The historical six-stage workflow has not been approved as a complete state machine. No implementation, CLI feasibility execution, model evaluation, or application acceptance test has been performed for this draft.

## Confirmed product requirements

SR identifiers are local traceability labels for existing decisions. The linked record remains authoritative. References to an open mechanism inside a row do not make that mechanism Confirmed.

| ID | Existing confirmed constraint and source |
|---|---|
| SR-01 | Preserve the source paper's language, wording, scientific notation, content, figures, captions, and relationships. Reuse existing PDF text; OCR need and implementation remain open. See [confirmed scope](../design-status.md#decisions-confirmed-on-2026-11-14) and [follow-up clarifications](../design-status.md#follow-up-clarifications-on-the-eleven-design-topics). |
| SR-02 | The first version uses a local macOS browser UI with English interface text and local workspace/CLI execution. Codex CLI and Claude Code are selected routes. Necessary input may reach the selected model service; each processing call receives only one paper or its selected scope. See [environment and scope decisions](../design-status.md#decisions-confirmed-on-2026-11-14) and [storage/network clarification](../design-status.md#follow-up-clarifications-on-the-eleven-design-topics). |
| SR-03 | Users choose 1/3/5 total independent calls, scope, and per-call CLI/model settings. Approved partial or whole-paper reruns are available. Call count is distinct from concurrency; automatic extra calls are not authorized. See [pending rerun options](../design-status.md#pending-rerun-options-clarified-on-2026-11-14). |
| SR-04 | Compare structure before content. Content-affecting disagreement remains pending despite majority agreement. Normal review requires each figure's identity, completeness, and caption association to be inspected. Explicit override after warning may proceed while retaining unreviewed status. See [comparison and figure review](../design-status.md#comparison-layers-and-figure-review) and [override clarification](../design-status.md#follow-up-figure-override-decision-time-metadata-and-provenance--2026-11-16). |
| SR-05 | Users inspect items individually and accumulate responses. They may approve an unchanged result. Rejection leaves the affected item unresolved. Final-confirmation No returns with selections retained; Yes approves the displayed content/rename set for Apply. See [Yes/No confirmation](../design-status.md#item-by-item-review-and-yesno-confirmation) and [review-policy clarification](../design-status.md#review-policy-clarifications--2026-11-16). |
| SR-06 | Missing outputs stay in the planned-call denominator. A / A / missing / missing / missing is a disclosed overall failure with 2/5 agreement. The user may inspect the original screenshot and select A explicitly. No candidate leaves the handling decision to the user. See [review-policy clarification](../design-status.md#review-policy-clarifications--2026-11-16). |
| SR-07 | One application instance may manage parallel papers/calls. During active review, application-controlled writes to the reviewed current document are blocked; proposals and other processing may continue. Only the approved change set may be applied. See [single-instance execution and review lock](../design-status.md#confirmed-single-instance-execution-and-review-lock) and [change-set approval](../design-status.md#confirmed-element-selection-and-change-set-approval). |
| SR-08 | Preserve prior outputs until manual deletion. The per-paper workspace and local file-format baseline are accepted. See [result retention](../design-status.md#result-retention-clarified-on-2026-11-14) and [workspace structure](../design-status.md#naming-convention-and-proposed-workspace-structure). |
| SR-09 | Processing, review, and actual Apply have separate outcomes. Record decision time and contemporaneous settings. The result document contains a provenance summary and references; comprehensive relevant full history remains in separate workspace files. See [completion levels](../design-status.md#follow-up-decision-joint-approval-and-completion-levels) and [provenance placement](../design-status.md#initial-provenance-placement-and-next-scenario). |
| SR-10 | Termination offers background processing, force termination, or preparation for orderly exit. These choices do not establish recovery guarantees. See [one-stop termination](../design-status.md#one-stop-termination). |

## Provisionally accepted product constraint

**PR-01 — Necessary linked changes:** grouping is provisionally accepted when separate application would break content or relationship consistency. Show the reason and included items for user confirmation. This is not a universal bundling rule or authority to modify related content automatically. See [the provisional linked-change policy](../design-status.md#provisional-linked-change-policy).

## Proposed engineering requirements

These requirements describe the draft design, not approved product decisions. The last column contains design validation targets. No listed target has been demonstrated by an implementation or test.

| ID | Proposed requirement and product trace | Proposed validation target |
|---|---|---|
| P-01 | Use TypeScript, React, and Vite for a static browser UI. The UI displays backend state and submits user commands. Preserve V2.3's planning scope. Supports SR-02, SR-05, SR-09. | Show that selection, confirmation, and summary views distinguish recorded response, approval, and actual Apply outcome. Keep direct canonical file/DB writes outside the UI. |
| P-02 | Use one Go backend with internal CLI adapters to own scheduling, domain validation, and canonical state publication. Supports SR-02, SR-03, SR-07. | Map each application-controlled write path to its owner. Separate parallel call execution from serialized state mutation. Adapter feasibility remains U-01. |
| P-03 | Use HTTP JSON commands and SSE state notifications. Commands carry stable identities for idempotent retry. A review-save acknowledgement follows durable authoritative storage; it does not mean Apply succeeded. Supports SR-05, SR-07, SR-09. | Inspect lost response, duplicate command, disconnected UI, and reconnect scenarios. An acknowledged response must remain visible even if its derived SQLite index update is pending. Transport delivery alone must not establish saved or applied state. |
| P-04 | Run each approved call in a separate process with a distinct staging/output scope. The backend validates candidate output before publication. Supports SR-02, SR-03, SR-07. | Trace plan scope and per-call settings to separate inputs and outputs. Establish actual CLI isolation, progress, cancellation, and permission behavior through U-01. Separate processes alone do not prove isolation. |
| P-05 | Keep source/results/review history authoritative in accepted per-paper files. Use SQLite as authority for queue/session operational records and as a rebuildable index for paper content/review state. Use a serialized DB writer. Supports SR-08, SR-09, SR-10. | Identify one authority per fact. Persist referenced payloads and the review event before review acknowledgement; update the derived projection and replay cursor idempotently. Rebuilding indexes must not imply that the entire DB, including operational state, is disposable. Driver and recovery evidence remain U-03/U-04. |
| P-06 | Freeze an immutable approval snapshot and stage a revision. Record an Apply intent before canonical mutations, then record observed outcomes. Preserve previous outputs and approval scope. Supports SR-05, SR-07, SR-08, SR-09 and PR-01. | Inspect stale approval, partial content/rename success, and crash between mutation and outcome recording. Require explicit partial/unknown recovery states where evidence is incomplete. Do not claim a global filesystem/SQLite transaction or infer success from approval alone. |
| P-07 | Restrict the server to loopback, authenticate browser commands with a local session token, validate origin and paths, and respect CLI-owned authentication. Supports SR-02, SR-07, SR-09. | Review browser access, path traversal/symlinks, CLI invocation, credential handling, selected-service transmission, and diagnostic redaction. These controls are proposals, not a demonstrated security guarantee. |
| P-08 | Embed the built static UI in the Go application. Require no additional application Node.js or Python runtime on the user's machine. Keep externally installed CLI dependencies explicit. Supports SR-02. | Trace a clean local installation through launch and update. Distinguish build-time tools, app runtime, and selected CLI prerequisites. Packaging and supported macOS versions remain U-06. |

## Proposed product-behavior validation targets

These scenarios test whether the proposed engineering design preserves existing decisions. They add no new product approval, numeric threshold, or model evaluation authorization.

| Product trace | Scenario to inspect during design validation |
|---|---|
| SR-01, SR-04 | Trace a paragraph, equation, table, and figure/caption from original evidence to output. Inspect structure before content. Show that agreement does not establish source fidelity and that an override does not become completed human review. |
| SR-03, SR-06 | Trace an approved 1/3/5-call plan and an approved rerun. Show A / A / missing / missing / missing as disclosed overall failure with 2/5 agreement. Preserve a subsequent explicit human selection without converting it into majority agreement or erasing failure. Leave no-candidate handling to the user. |
| SR-05, SR-07 | Trace selection → final confirmation → No → retained selections → revision → Yes → Apply. Inspect unchanged-result approval and rejection separately. Keep rejected items unresolved. Protect the current document during active review while proposals and other processing continue. |
| SR-08, SR-09 | Trace an outcome to source/result references, response, approval, decision-time settings, and actual Apply record. Inspect mixed human-reviewed, overridden, and unresolved items. Retain full history separately from the document summary/references, and preserve outputs until manual deletion. |
| SR-10 | Inspect background processing, force termination, and orderly-exit preparation. Distinguish retained evidence from uncertain in-flight work. Do not infer external-call completion or safe automatic rerun from a stale queue lease. |
| PR-01 | Use a figure/caption or citation/reference example to show why linked changes require grouping, what the group contains, and how the user confirms it. Preserve the provisional status of exact dependency and partial-application rules. |

## Unresolved choices and evidence

Each entry limits the confidence of the proposed design. Evidence collection, a chosen option, and user approval remain distinct. Feasibility execution or model evaluation requires its own authorized scope.

| ID | Unresolved question and required evidence | Related proposals |
|---|---|---|
| U-01 | Verify selected CLI contracts for inputs, structured outputs, settings, permissions, isolated context, progress, cancellation, process termination, and external-call uncertainty. Identify what can be supported without undocumented behavior. | P-02, P-03, P-04, P-07 |
| U-02 | Specify PDF text/asset extraction, OCR triggers, source mappings, and fidelity/completeness criteria. Use representative scientific content to define evidence before selecting a pipeline or making fidelity guarantees. | P-02, P-04, P-05 |
| U-03 | Select and verify the Go SQLite driver, actual SQLite runtime version, build/linking model, platform support, cancellation and backup capabilities. Confirm connection and durability settings against that combination. | P-02, P-05, P-08 |
| U-04 | Specify revision publication, JSONL replay and damaged-tail handling, directory durability, crash recovery, partial rename, external edits, disk exhaustion, backup/restore, schema migration, and manual-deletion dependencies. Define consistency across files and DB without claiming a shared atomic commit. | P-03, P-05, P-06 |
| U-05 | Define cross-run candidate/voting rules and fallback when query 1 has no usable result. Preserve the accepted planned-call denominator, strict majority, failure disclosure, and explicit human-choice policy. | P-02, P-04, P-05 |
| U-06 | Select distribution, supported macOS/architectures, install/update/uninstall and support procedures. Verify CLI prerequisites and the no-extra-app-runtime proposal on the supported installation. | P-07, P-08 |
| U-07 | Establish concurrency, resource/usage limits, timeouts, and backpressure from authorized measurement. Preserve approved call count and avoid inferring automatic retry, paid fallback, or cleanup authority. | P-02, P-03, P-04, P-05 |

The [accepted internal representation](../design-status.md#accepted-internal-representation) remains the conceptual baseline. Existing [revision/approval proposals](../design-status.md#revision-and-approval-contract) and [adapter/security backlog](../design-status.md#adapter-security-and-evaluation-design-backlog) remain inputs to this draft, not finalized specifications.

## Next evidence and decision work

1. Review P-01–P-08 against the confirmed requirements and the scenarios above. Record accepted, revised, or rejected proposals in the decision record.
2. Resolve U-01–U-07 with official evidence and concrete failure/installation scenarios. Record unsupported capabilities and missing evidence explicitly.
3. Define authorized feasibility checks and acceptance criteria only after their inputs, expected outcomes, and limits are reviewable. Keep measured results separate from proposed targets.
4. Refine exact schemas, recovery guarantees, and packaging choices in the linked design documents after the relevant decisions. Detailed frontend work remains deferred beyond V2.3 until actual screen design.
