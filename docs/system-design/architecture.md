# System design draft 0.1

Updated: 2026-11-16.

Status: **Proposed architecture**, constrained by **Confirmed product decisions** and explicit **Unresolved evidence**. This document authorizes neither implementation nor model evaluations. A complete historical six-stage workflow is not approved by this draft.

The [decision record](../design-status.md) owns accepted product behavior. [Requirements](requirements.md) provide traceability. [Local runtime specification](local-runtime-spec.md) owns the language, dependency, file, database, and installation inventory. The [system connection diagram](diagrams/system-connections.html) and [SVG](diagrams/system-connections.svg) visualize this proposal.

The [V2.3 application flow and wireframe](../diagrams/app-data-flow-v2.3.html) remains the frontend planning baseline. The [review workflow](../diagrams/review-workflow.html) records accepted interactions and open mechanisms. Detailed controls and screen layouts remain deferred until actual screen design.

## Confirmed constraints

These constraints summarize existing decisions. They are not new architecture approvals.

| Area | Confirmed boundary |
|---|---|
| Local application | A local macOS application presents an English browser interface. One application instance can coordinate concurrent papers and independent calls; this does not require one OS process. |
| Execution | The user approves the execution plan before calls begin. Plans use 1, 3, or 5 independent calls with selected CLI/model settings. Codex CLI and Claude Code are routes to verify, not already validated integrations. |
| Source and results | Retain source evidence and candidates. Reuse existing PDF text when suitable; OCR is conditional. Preserve source structure and provenance. Keep outputs until manual deletion. |
| Review | The program generates items. The user reviews items individually. Responses accumulate without Apply. Candidate rejection leaves the item unresolved. An unchanged result can be approved. |
| Confirmation | Content and naming changes receive joint approval. Yes permits the approved Apply path. No returns to review with prior selections retained. Application-controlled current-document writes remain protected during active review. |
| Evidence and override | Majority requires more than half of the planned calls. Missing outputs remain in the denominator. Disclose an overall failed result such as A / A / missing / missing / missing; the user can still inspect the source and select A. Explicit override can proceed after warning. |
| History | Distinguish human review, override, approval, and actual Apply outcomes. Retain decision time and settings. The document contains a summary and references; separate workspace files retain full history. |

See [responsibility separation](../design-status.md#responsibility-separation-user-frontend-backend-model-service--2026-11-15), [review policy](../design-status.md#review-policy-clarifications--2026-11-16), and [review protection](../design-status.md#confirmed-single-instance-execution-and-review-lock).

## Proposed architecture

All P-series rows are design proposals. Official documentation establishes available primitives; it does not establish tested application behavior.

| ID | Proposed choice | Rationale and boundary |
|---|---|---|
| P-01 | TypeScript + React browser UI, built with Vite. | A dedicated interface can express the V2.3 source/review/confirmation workflow. assistant-ui remains an optional chat-panel candidate. React does not supply the review policy or persistence contract. |
| P-02 | One Go local application with internal modules. | Keep scheduling, review persistence, and Apply ownership in one application. CLI subprocesses remain separate processes. No microservices, desktop shell, or separate Python runtime is assumed. |
| P-03 | Loopback HTTP JSON commands and snapshots; server-to-client SSE notifications. | Commands receive durable acknowledgements and idempotency handling. SSE signals changes; reconnect uses an authoritative snapshot when replay is unavailable. |
| P-04 | Go subprocess adapters for the selected CLIs, with call-specific staging. | Each adapter translates one approved request and collects observed outputs. Working-directory isolation is not a sandbox. Actual input, permission, cancellation, and access boundaries require U-01. |
| P-05 | SQLite with a serialized application writer; explicit DELETE rollback journal and synchronous EXTRA initially. | SQLite owns operational queue/session state. Per-paper review events and immutable payloads own human decisions. Review indexes in SQLite are derived. WAL requires demonstrated need; the whole database is not disposable. Driver and durability verification remain U-03/U-04. |
| P-06 | Immutable confirmation snapshots and staged result revisions, with an Apply intent journal. | Bind approval to the displayed content, names, dependencies, and base revision. Record actual operations separately. This is a recovery proposal, not cross-file/database atomicity. |
| P-07 | Local session credential, origin checks, and application path controls; CLI-managed account authentication. | Restrict browser access and app-mediated paths. Do not store provider secrets in app configuration, paper history, or logs. Subprocess enforcement remains unresolved. |
| P-08 | Bundle built frontend assets into the Go executable; use PDF.js for browser source display. | Runtime Node/Vite is not required by this proposed delivery path. PDF.js display is distinct from canonical extraction, OCR, and alignment, which remain U-02. |

Standalone React is the proposed frontend foundation. [assistant-ui custom runtimes](https://www.assistant-ui.com/docs/runtimes/custom/overview) can connect a chat panel to application-owned state; they do not replace the paper-review workflow. [LibreChat](https://www.librechat.ai/docs/local) remains a comparison candidate, but adopting the full application would introduce its own backend and storage assumptions. Neither candidate is silently substituted for the V2.3 requirements.

## Proposed modules and read/write ownership

These are internal Go responsibilities unless the actor explicitly names the browser or CLI. A row is not a separate service. Only the local application grants app-mediated writes to protected records.

| Actor or module | Reads | Writes and restrictions |
|---|---|---|
| Browser UI | Authorized source assets, current/candidate snapshots, review state, job status. | Sends user commands. Holds transient presentation state. Does not directly write workspace files or SQLite. |
| Source/evidence module | Imported source and extraction artifacts. | Retained source copies, source-region references, and derived display assets. Extraction implementation is unresolved; original evidence remains available. |
| Execution coordinator | Durable approved plan, CLI capabilities, queue state. | SQLite jobs/attempts/session state; dispatches independent approved calls within configured concurrency. It cannot silently add calls or paid fallbacks. |
| CLI adapter/subprocess | Explicit call inputs and selected route configuration. | Adapter collects staging output into the call result and provenance. Intended subprocess access is call-scoped; enforceability is U-01. No direct current-document Apply authority. |
| Result/comparison module | Source references and retained call outputs. | Validated candidate payloads, alignment/comparison records, generated review items. Missing output and substantive disagreement remain distinct. |
| Review/history module | Candidate identities, source links, review history, current base revision. | Immutable human-decision payloads and append-only review events; derived SQLite review indexes. Retains prior responses when confirmation returns No. |
| Approval/Apply module | Confirmation snapshot, approval record, dependency set, current base, naming targets. | Apply intent/outcomes, staged result revisions, approved renames, and active manifest reference. Rejects stale or unapproved writes. |
| Storage/status module | Authoritative files and operational SQLite records. | Single-writer database updates, snapshots, notifications, and redacted diagnostics. Index repair cannot rewrite human decisions. |

The instance guard and review protection cover app-mediated actions. External file edits remain possible. Detect changed bases before Apply; do not describe an application lock as filesystem-wide protection.

## Proposed persistence and acknowledgement contract

P-05 divides authority by purpose. It does not introduce two interchangeable copies of all application state.

| Record | Authority and recovery role |
|---|---|
| SQLite operational records | Authoritative job attempts, queue/dispatch/lease state, and application sessions. Observed call outcomes remain in per-call provenance; an operational record alone does not prove a process is alive or complete. Back up and migrate these records; a review-file scan cannot reconstruct every operational fact. |
| Per-paper `review/events.jsonl` and immutable referenced payloads | Authoritative human responses, execution/Apply approvals, overrides, and recorded review outcomes. A persisted event identifies its payload, request identity, time, and settings. |
| SQLite review indexes | Derived navigation/search/status acceleration. Rebuild from valid paper records when behind. Never treat a stale index as loss of an acknowledged response. |
| Sources, call results, and provenance | Retained evidence, with stable references. A rerun creates separate outputs; it does not replace earlier candidates or pool votes implicitly. |
| Apply intent and result artifacts | Evidence of approved operations and their observed outcomes. They support reconciliation, but do not alone prove all operations completed. |

For a response save, persist its immutable payload and authoritative event before acknowledging success. Commit the request's idempotency identity with that record. Update the derived index afterward. If indexing fails, return the saved response with index lag disclosed in application status; reads must consult authoritative history or a reconstructed snapshot.

For execution, durably materialize the approved plan and approval record before queueing dispatch. A queued job references those records. Launch only when both the durable operational job and its approved inputs are present and valid. A gap between file and database writes requires reconciliation; it must not trigger an unapproved or duplicate launch.

Retries with the same request identity and payload return the existing acknowledgement. Reuse of that identity with different content returns a conflict. The single application writer serializes dependent mutations; it does not make arbitrary file and database writes one transaction.

## Proposed browser and adapter contracts

P-03 uses one loopback origin for static assets, commands, snapshots, source access, and SSE. Require an app-issued session credential and validate origin/path access. Bind only to loopback. Session bootstrap and packaged browser behavior still require U-06 verification.

An illustrative response command is:

```json
{"requestId":"req-42","type":"review.response.set","paperId":"paper-1","itemId":"item-7","baseRevisionId":"rev-3","candidateId":"call-2:candidate-7","response":"select"}
```

The acknowledgement identifies authoritative persistence, rather than completion of every derived update:

```json
{"requestId":"req-42","status":"saved","reviewEventId":"event-28","reviewVersion":28,"indexStatus":"pending"}
```

An SSE notification identifies a state change; it is not an independent approval or the only saved copy:

```text
id: 305
event: review.changed
data: {"paperId":"paper-1","reviewVersion":28,"reviewEventId":"event-28"}

```

The client obtains a snapshot and notification cursor together. It reconnects with the last event ID. The server replays available notifications or requires a fresh snapshot when the cursor is unavailable. UI consumers tolerate duplicate delivery and ignore older versions. A lost HTTP acknowledgement is resolved by retrying the same request identity, not by assuming the save failed.

SSE also reports job progress, candidate availability, and Apply outcomes. Available candidates can enter review before every independent call completes. The SSE standard supplies reconnection/event IDs; durable application replay and snapshot consistency are our proposed responsibilities.

The CLI adapter accepts a plan ID, call ID, route/model settings, explicit inputs, and staging destination. It reports process start/exit, observed progress, available artifacts, validation findings, and cancellation observations. Do not equate exit code zero with a usable candidate, or malformed/missing output with scientific disagreement. Route-specific flags, structured output, permissions, and cancellation guarantees remain unverified under U-01.

## Proposed confirmation and Apply sequence

P-06 implements the accepted Yes/No interaction without inventing a separate user-facing completion control.

Linked-change grouping remains provisional. Recording dependencies here does not expand which changes are automatically grouped.

1. Accumulate durable item responses while current content remains protected. Rejection leaves the item unresolved; selection alone does not apply a candidate.
2. Generate an immutable preview snapshot of the proposed content, names, linked dependencies, base revision, review state, and settings. Display that exact snapshot for joint approval.
3. On No, return to review with responses retained. An edit invalidates the preview. A new candidate does not silently modify an existing snapshot; including it requires a new preview.
4. On Yes, persist an approval bound to the snapshot and base revision. Issue an Apply authorization tied to that approval. Recheck the base and approved scope before any current-document write.
5. Persist an Apply intent. Stage immutable result content and history references. Validate required artifacts and target paths, then perform the approved content/publication and naming operations while recording their actual outcomes.
6. Record final Apply success only after all approved operations succeed. If an operation fails, disclose partial failure and actual paths/revisions. Do not silently retry, claim rollback, or release protection as if success occurred.

The proposed result layout `current/revisions/<revision-id>/` plus an active revision reference in `manifest.json` extends the earlier `current/` baseline. It is not an already accepted format. Immutable revisions preserve inspectable content; the manifest identifies the active revision. Compatibility, publication order, partial rename recovery, and exact protection-release timing remain U-04.

Approval and observed Apply outcomes remain separate records. Cross-file, rename, and SQLite operations are not globally atomic. The intent journal supports detection and reconciliation; the exact recovery policy must be tested before it becomes a guarantee.

## Scenario coverage and concrete traces

These six scenarios retain the original preparation coverage. Proposed internal paths do not expand external-call authorization.

| ID | Scenario and proposed trace | Required evidence |
|---|---|---|
| SC-01 | First launch/account+CLI setup → source import → execution-plan approval → durable plan/job → independent adapter calls → incremental candidates and review. | Installation, permissions, actual route inputs, staged outputs, concurrency, and notification/snapshot behavior. |
| SC-02 | A / A / missing / missing / missing → failed overall result and 2/5 disclosure → original screenshot inspection → explicit selection of A. | Planned denominator, missing-output records, retained evidence, and human-selection provenance. |
| SC-03 | Accumulated responses → confirmation → No → retained responses → revision → Yes → approved content/rename Apply → actual outcome/history. | Durable response acknowledgement, immutable preview scope, stale-base checks, and operation outcomes. |
| SC-04 | Approved rerun during review → separate old/new candidates → source/provenance comparison. | Plan approval, protected current content, distinct run IDs, and no silent cross-run vote pooling. |
| SC-05 | Paper switch/browser close/orderly exit/force stop → saved-state and job reconciliation → resumption. | Interface versus process lifetime, acknowledged records, observed subprocess state, and restart policy. Browser closure alone does not prove a job stopped. |
| SC-06 | Interrupt content/rename or file/SQLite writes → reconcile actual state → truthful current/status → backup/restore/migration. | Intent/outcome evidence, operational database retention, history integrity, partial rename handling, and migration fixtures. |

**SC-02: 2/5 remains 2/5.** The coordinator records five planned calls. Comparison records two usable agreeing outputs and three missing outputs. It reports no majority and an overall failed result. After source inspection, the user selects A. The review event records a human choice; it does not rewrite agreement to 2/2, remove missing calls, or turn the failed automated result into a successful majority.

**SC-03: No retains selections.** Responses reach review version 28. Preview S1 captures version 28 and base revision R3. No returns to the workspace with those responses. An edit produces version 29 and invalidates S1. Preview S2 captures the revised set. Yes can authorize S2 only; a stale S1 authorization cannot apply the new set.

**Save plus index lag.** The review module durably writes event 28 and its payload. The SQLite index update fails. The response is still saved and acknowledged as event 28. Reopened views reconstruct the latest review state from authoritative records while repairing the index. If the authoritative write itself failed, no saved acknowledgement is issued.

## Proposed data and credential boundary

P-07 limits each request to the approved paper/context and selected route. The adapter records the input references and settings sent to that route. It does not implicitly include other papers or unrelated local files. Actual subprocess restrictions require U-01 evidence.

The application passes structured arguments rather than interpreting paper metadata as shell commands. It validates application-controlled paths and redacts diagnostics. CLI-managed account state stays outside paper provenance; the app does not copy credentials into its database or retained history.

The accepted termination choices remain background operation, force termination, and preparation for orderly exit. Browser closure, switching papers, and application termination are distinct events. Their exact subprocess and restart behavior remains U-01/U-04.

## Proposed failure handling

| Failure or interruption | Required behavior in this draft | Remaining limit |
|---|---|---|
| Command acknowledgement lost | Retry the same identity; return the persisted result if present. | Verify idempotency and interrupted-record detection. |
| SSE disconnected or cursor expired | Reconnect and replay available notifications, or fetch a fresh snapshot. | Verify snapshot/cursor race handling and replay bounds. |
| CLI unavailable, permission denied, or output missing | Record observed facts, retain available output, and expose user choices. Do not add a hidden retry or fallback call. | Route signals, termination, and permissions are U-01. |
| Review index write fails | Keep acknowledged human decisions available from history and mark/repair index lag. | Operational SQLite failures require separate reconciliation; the whole database is not a cache. |
| Source/current base changes | Reject stale Apply authorization and require a new preview. | External edit detection and source-reference repair need fixtures. |
| Disk full or authoritative save fails | Do not acknowledge a save that was not durable. Retain previous valid records and report the failed operation. | Interrupted files and intent recovery are U-04. |
| Content/rename partly completes | Record actual operations, show partial failure, preserve evidence, and prevent a false success summary. | Exact rollback/forward-repair and protection-release policy are U-04. |
| App exits or force stops | Preserve acknowledged state; reconcile known jobs and Apply intents on restart. | Do not promise resumed subprocesses or automatic re-execution before U-01/U-04. |

## Unresolved evidence and decisions

| ID | Missing evidence or decision | Impact on the proposed design |
|---|---|---|
| U-01 | Version-specific Codex CLI/Claude Code input, output, auth, permission, subprocess access, and cancellation fixtures. | Adapter invocation and effective isolation remain unverified. A staging directory alone cannot enforce protection. |
| U-02 | Representative PDF fixtures for reading order, paragraphs, equations, figures, captions, coordinates, scanned pages, and extraction/OCR alignment. | Choose extraction/OCR tools only after source-fidelity tests. Browser rendering does not establish canonical extraction correctness. |
| U-03 | Go SQLite driver selection, supported runtime/package versions, native dependency and migration/backup tests. | Final build reproducibility and local database compatibility remain open. |
| U-04 | Crash matrix, content/rename interruption fixtures, revision-layout compatibility, protection-release rules, and restart job policy. | Exact recovery guarantees and treatment of incomplete operations cannot yet be promised. |
| U-05 | Cross-run voting policy and automatic fallback when query 1 has no usable result. | Keep runs distinct and ask the user to choose among available actions; no unapproved automatic voting/fallback rule. |
| U-06 | macOS/browser support matrix, installation, code signing, session bootstrap, packaged assets, and first-launch tests. | Distribution format and first-use guarantees remain provisional. No desktop wrapper is selected. |
| U-07 | Representative paper sizes, concurrency/load measurements, storage growth, timeout/cancellation behavior, and model cost/limit evidence. | Performance, resource, concurrency, and cost defaults remain unset. Call count and concurrency remain separate. |

## Documented primitives and validation limits

- [React build-tool guidance](https://react.dev/learn/build-a-react-app-from-scratch) includes TypeScript/Vite setup; [Vite production builds](https://vite.dev/guide/build) produce static hosting assets. This supports P-01, not validation of the paper-review UI.
- [Go embed](https://pkg.go.dev/embed) provides embedded files; [Go HTTP](https://pkg.go.dev/net/http) supplies HTTP serving and response flushing. These support P-02/P-08 primitives, not a tested installer or SSE implementation.
- [The SSE standard](https://html.spec.whatwg.org/multipage/server-sent-events.html) defines event streams, event IDs, and reconnection. It does not provide our durable application acknowledgements or recovery contract.
- [PDF.js examples](https://mozilla.github.io/pdf.js/examples/) demonstrate browser page rendering. Its [page API](https://mozilla.github.io/pdf.js/api/draft/module-pdfjsLib-PDFPageProxy.html) normalizes extracted whitespace and may return no structure tree. Therefore PDF.js is proposed for display only; canonical extraction remains U-02.
- [MuPDF `mutool draw`](https://mupdf.readthedocs.io/en/latest/tools/mutool-draw.html) documents rendering and structured text outputs. [Tesseract input formats](https://github.com/tesseract-ocr/tessdoc/blob/main/InputFormats.md) require image input rather than direct PDF input. These are extraction/OCR candidates, with fidelity, licensing, and packaging still to evaluate.

These references are documentation evidence, not capability-test results. This architecture draft does not claim a validated CLI integration, source extractor, packaged application, or recovery implementation. The next review must evaluate the P-series choices and collect U-series evidence before implementing or claiming the proposed guarantees.
