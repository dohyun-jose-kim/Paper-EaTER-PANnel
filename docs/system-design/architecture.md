# System design draft 0.2

Updated: 2026-12-17.

Status: **LLM-Confirmed engineering core**, with **Confirmed product constraints**, **Proposed human policies**, **LLM-Proposed candidates**, and **Unresolved evidence**. [README](README.md) defines these five statuses and the authoritative human-decision/evidence lists. LLM-Confirmed means delegated design acceptance. It does not mean user approval of the stack, implementation, or successful tests.

The user tentatively prefers Go. This draft adopts Go as the LLM-Confirmed backend baseline within that delegation. The [decision record](../design-status.md) owns product decisions; [requirements](requirements.md) provide traceability; [contracts](contracts.md) define shared identities, schemas, and freshness fields; [runtime specification](local-runtime-spec.md) owns dependencies, installation, storage, and candidate profiles. [Review inventory](review-improvements.md) records R-01–R-22 before remediation.

The [V2.3 frontend baseline](../diagrams/app-data-flow-v2.3.html) and [review workflow](../diagrams/review-workflow.html) retain their scope. This engineering protocol does not approve the historical six-stage workflow as a whole or authorize product implementation/model evaluation. The [system diagram](diagrams/system-connections.html) and [SVG](diagrams/system-connections.svg) describe the current architecture.

## Confirmed product boundaries

| Area | Existing user decision retained |
|---|---|
| Environment | Local macOS app with a native Dashboard, menu bar panel and Chrome Dashboard. Use English UI text and one application instance. Concurrent papers and CLI processes are allowed. |
| Execution and scope | **Changed by the [2026-12-20 decision](../design-status.md#standard-parser-pipeline--2026-12-20): one whole-paper call, no page or element scope, no 3 or 5 votes.** Earlier text: Approve 1/3/5 voters per selected method and covered page with per-call CLI/model settings. Users select page/element scope or review an app proposal. Requested and effective scope must be visible. Edited portions are included by default for comparison, with per-run exclusion available; preserve the edited current result. |
| Evidence | Preserve source language, structure, scientific content, figures, captions, relationships, and prior outputs until manual deletion. Reuse PDF text where suitable; conditional OCR remains a technical choice. |
| Review | Generate items programmatically; accumulate individual human responses. Rejection leaves an item unresolved. An unchanged result can be approved. Selection or conversation alone does not Apply. |
| Inspection | Disclose minority candidates under a strict majority. Minority status alone creates no review item. Every near-match still requires user judgment. The additional safeguard in [#17](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/17) remains unselected. Normal review requires each figure's identity, completeness, and caption association to be inspected; explicit override preserves the unreviewed status. |
| Confirmation | Jointly approve displayed content and naming changes. Yes enters the approved Apply route. No returns with selections retained. Protect current content during active review. |
| Missing and override | Majority exceeds half of planned calls; missing outputs remain in the denominator. A / A / missing / missing / missing is a disclosed failed outcome with 2/5 agreement; generally, usable candidates at most half of the planned calls is a [failed outcome](../design-status.md#failure-boundary-for-the-override-route--2026-12-12) without automatic override selection. Human selection remains possible. Explicit override can proceed after warning without becoming human inspection. |
| Review conversation | Optional CLI-based conversation supports source inspection and responses. It is separate from independent processing calls and manual downstream handoff. |
| Naming and handoff | Bibliography supports reviewed generated-file/folder names. Preserve the accepted naming rules. In-app reading and manual result transfer are both supported; reading in the app is not a prerequisite for handoff. |
| Provenance and lifetime | Separate processing, review, approval, and Apply outcomes, with time and contemporaneous settings. Document summary/references point to full history files. Preserve background, orderly-exit, and force-stop choices. |

The [responsibility record](../design-status.md#responsibility-separation-user-frontend-backend-model-service--2026-11-15), [review policy](../design-status.md#review-policy-clarifications--2026-11-16), and [naming baseline](../design-status.md#naming-convention-and-proposed-workspace-structure) retain authority. Necessary linked-change grouping retains its original provisional limitations; it is not universal automatic bundling.

## LLM-Confirmed architecture core

Each P row adopts only the stated engineering scope. Related candidates and capability evidence retain separate statuses.

| ID | Adopted engineering choice | Boundary |
|---|---|---|
| P-01 | TypeScript + React static UI, built with Vite. | Preserve V2.3. assistant-ui is an LLM-Proposed optional chat component, not the review workflow. Detailed screen design remains deferred. |
| P-02 | One Go application with internal domain modules and CLI adapters. | External CLIs are subprocesses. No microservices, desktop shell, or separate Python application runtime is required by the core. |
| P-03 | Loopback HTTP JSON commands/snapshots and authenticated fetch-based SSE. | Durable command acknowledgement, version conflicts, bounded notifications, and snapshot resync are application contracts. |
| P-04 | Separate approved call attempts, frozen input manifests, and call-specific staging. | Validate outputs before domain publication. Effective CLI permissions and cancellation need versioned profiles and EV-01 evidence. A working directory is not a sandbox. |
| P-05 | SQLite operational authority with a dedicated serialized writer; per-paper domain history and immutable payloads. | Explicit DELETE journal and synchronous EXTRA are the initial design settings. Driver/runtime verification remains EV-03/EV-04. Only derived review indexes are rebuildable. |
| P-06 | Immutable approval snapshot, staged immutable revisions, intent/outcome journal, pointer publication last. | Exact scope and base identity are checked. Cross-store atomicity is not claimed. Failure and interrupted-operation handling are defined below. |
| P-07 | Per-launch browser credentials, exact origin/host checks, rooted backend paths, safe rendering, CLI-owned account authentication. | No provider secrets in app history or configuration. Browser, filesystem, and CLI controls are separate boundaries requiring evidence. |
| P-08 | Built frontend assets embedded in Go; PDF.js for source display. | External CLI/PDF tool dependencies remain explicit. Backend extraction/OCR, release packaging, and supported versions are candidate/evidence work. |

[React](https://react.dev/learn/build-a-react-app-from-scratch) and [Vite](https://vite.dev/guide/build) document the build primitives; [Go embed](https://pkg.go.dev/embed) supports embedded assets. This supports the delivery choice, not a tested installation. [assistant-ui](https://www.assistant-ui.com/docs/runtimes/custom/overview) remains a component candidate; [LibreChat](https://www.librechat.ai/docs/local) remains a full-application comparison, with its own backend/storage assumptions. The [runtime rationale](local-runtime-spec.md) preserves alternatives.

## Modules and read/write ownership

Rows are internal responsibilities, not separate services. A browser tab never acquires canonical write authority.

| Owner | Reads | Writes or authorized actions |
|---|---|---|
| Browser UI | Authorized snapshots, source/candidate assets, progress, English guidance. | Submits commands; retains transient presentation state. No direct workspace/SQLite writes. |
| Source/evidence | Imported source and extraction artifacts. | Retained source, region references, display assets. Raw evidence remains available; fidelity is not inferred from successful rendering. |
| Scope/execution coordinator | User-approved requested/effective scope, exclusions, read-only context, frozen settings. | Durable plan and operational jobs/attempts. Dispatches only approved calls. |
| CLI adapters | Versioned launch profile, exact approved inputs, account route. | Staging outputs and observed process/provider events. They have no application authority to write current content. |
| Result/comparison | Retained source and per-call candidates. | Validated candidate records, alignment, comparison findings, generated review items. Compare structure before content. |
| Bibliography/naming | Source-backed bibliography, accepted mappings, current names. | Naming proposals and validation findings. It cannot invent bibliographic facts or apply names outside final approval. |
| Review/history | Item/candidate identities, source links, responses, eligibility state. | Immutable response/approval payloads and authoritative paper events; derived review indexes. |
| Review conversation | Explicit user message and selected same-paper context. | Separate conversation/session history and proposed responses. Chat turns are not votes or approval; rerun requests use the execution-plan gate. |
| Approval/Apply | Frozen preview, response/eligibility versions, base and proposed operations. | Intent, staged revisions, approved naming, active pointer, observed outcomes. |
| Handoff | User-selected result revision, assets, history references. | Explicit manual-download artifact. It does not send the result to another service. Exact package format remains deferred human design. |
| Storage/lifecycle | Paper authorities, operational SQLite, instance ownership. | Serialized DB writes, projections, notifications, redacted diagnostics, backup/recovery coordination. |

Scope records distinguish requested targets, effective targets, excluded edited elements, and additional read-only context. Resolve overlaps and materialize exact references before execution approval. Context remains within the same paper and does not authorize modification. Fail closed if the adapter cannot deliver the approved scope; do not silently broaden it.

Bibliographic content, naming metadata, source mapping, provenance, and narrative content are separate fields, not mandatory sequential processing stages. Help explains these distinctions without adding model calls. Manual handoff and optional review conversation remain independent entry paths.

### PDF input pipeline (LLM-Proposed)

```text
PDF → Import → Source evidence → Plan builder → [user approves] → Scheduler
    → Result validation → Markdown document → Check for omitted text → API snapshot
```

A plan with one call is a Markdown call. Its result is one document, without alignment, vote or review items. The suspended 3 and 5 votes and earlier runs use the JSON format and the steps Alignment, Vote and Review items of the table below.

| Step | Owner and record |
|---|---|
| Import | `pipeline/importer` retains the PDF by SHA-256 and records Poppler page geometry. |
| Source evidence | `source/evidence` retains each page's layout, text, and PNG by paper, page, Poppler version and DPI (130 for a Markdown call, as the protocol prompt states; proposed default 150 otherwise). |
| Plan and approval | `pipeline/plan` stages each call's exact input files and freezes route, prompt, schema and evidence digests. A plan holds one whole-paper call on one selected route ([2026-12-20 decision](../design-status.md#standard-parser-pipeline--2026-12-20)). Earlier plans may hold page calls and 3 or 5 votes. The user approves the displayed plan digest. |
| Prompt | `pipeline/protocol` holds copies of the p011 prompt files and builds the prompt. Codex gets all page images and the text layer on stdin. `claude` and `agy` read `paper.pdf`. |
| Dispatch | `scheduler` checks the approval and staged inputs and retains the observed outcome and payload. |
| Validation | `pipeline/result` validates each complete payload. A Markdown result needs one title and the ten protocol sections in order; otherwise it is kept as invalid with the reason. The proposed whole-paper schema extends the EV-02 outline with numbered page transcriptions. |
| Check for omitted text | `pipeline/completeness` compares a Markdown result with the page layouts and returns warnings only ([decision](../design-status.md#check-for-omitted-text)). |
| Alignment | `review/align` compares reading order and kind before applying the H-01 exact projection and near-match metric. |
| Vote | `review/vote` assesses each ordinal separately by run, page, and call kind (Confirmed). A whole-paper call contributes once to its own cohort on each covered page. |
| Review items | `review/items` exposes missing coverage, unresolved majorities, and near-match pairs. Each cohort retains its own items and discloses minority candidates. When both methods ran, the snapshot includes the other method’s same-page groups alongside each tally. Review at `/ui/#/paper/<id>/review` offers comparison. See [#28](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/28) for missing text and incorrect denominators. |
| Snapshot | `pipeline.Review` projects scheduler records for each approved run separately. `api` serves them through the guarded read-only `GET /api/review?paper=<id>`. |
| Benchmark | `pipeline/benchmark` projects existing scheduler observations and indexed `call_timings` through guarded `GET /api/benchmark` for the plan screen. The default method remains Unresolved pending benchmark data. |

**LLM-Proposed metric definitions.** Each row groups timed calls by kind, CLI, and model. Outcome rates use observed calls as their denominator. Wall times use nearest-rank p50 and p90 and the observed maximum in milliseconds. Token totals preserve reported field names and include the reporting call count. Missing usage is JSON null with `usage_source` set to `none`.

Agreement is the fraction of completed page cohorts in which every planned voter matched exactly at every ordinal. A mixed-profile cohort contributes once to each participating profile. Accuracy is the fraction of terminal call-pages whose complete ordered element types and text match the supplied reference exactly. A missing candidate scores zero. Either rate is null when its denominator is zero. To supply references at startup, pass `-benchmark-reference FILE` containing JSON shaped like `{"<paper-sha256>":{"1":[{"type":"paragraph","text":"…"}]}}`. Omitted pages remain unscored.

## Authority, durable saves, and event recovery

Status: **LLM-Confirmed** protocol; actual crash/durability evidence remains EV-04.

| Record | Authority |
|---|---|
| SQLite operational tables | Queue, dispatch/attempt state, application sessions, process ownership observations, and path-locator maintenance. A lease or PID is not proof that a process is alive. The entire DB is not a cache. |
| Paper `review/events.jsonl` plus immutable referenced payloads | Human responses, overrides, execution/Apply approvals, review transitions, and actual Apply history. Event sequence provides order; UTC time provides provenance. |
| Source, candidate files, per-call provenance | Retained evidence and observed call outputs/outcomes. SQLite indexes do not replace these facts. |
| Immutable current revision plus active manifest reference | Published content identity. `revisionId` identifies immutable content, not a mutable filename or a view counter. |
| SQLite review indexes and display caches | Derived projections with source event/revision watermarks. Rebuild only these categories. |

Save a response through the paper's serialized mutation path: authenticate/validate the request schema → look up the authoritative request identity and payload digest → return an identical persisted result or reject conflicting reuse → check freshness for a new request → write/sync immutable payload → append/sync referencing event → acknowledge. Deduplication precedes compare-and-set, so a lost-ack retry can return its original result even though its expected version is now old.

After authoritative commit, notification and derived-index update are independent follow-up paths. An index failure must not suppress the saved acknowledgement or notification. Snapshot reads use authoritative state while projection repair is pending; delivery failure requires reconnect/resync rather than treating an index update as the commit boundary.

A crash before the event can leave an orphan payload; retain it as uncommitted evidence, not an accepted response. A crash after the event can leave a stale index; authoritative replay restores the saved response. A lost HTTP acknowledgement does not justify creating a new command identity.

Replay validates schema, sequence continuity, referenced payload identity, and integrity. Preserve exact damaged bytes before repairing an incomplete final JSONL record; recover only the valid prefix and record the repair. Do not skip middle corruption or a complete record that fails validation. Make the affected paper read-only pending repair. Do not silently delete orphan evidence.

Operational SQLite reconciliation is separate from review-index rebuild. A damaged or missing operational DB cannot be replaced by a paper scan that claims all queued jobs or process ownership were recovered. Backup, migration, and manual deletion use the coordinated protocols in [runtime specification](local-runtime-spec.md).

## Review concurrency and approval freshness

Status: **LLM-Confirmed** mechanism. Shared field definitions belong to [contracts](contracts.md).

- Serialize paper-domain mutations while allowing unrelated papers and call execution to proceed.
- Response commands carry `expectedResponseVersion`; compare it after authoritative deduplication and before changing responses. Two new commands using the same version cannot both overwrite the newer response set.
- Bind preview and approval to `baseRevisionId`, base hash, `responseVersion`, `eligibilityVersion`, source/candidate fingerprints, exact operations, and settings.
- Increment response version for accepted response changes. Increment the paper's eligibility version for every admitted candidate change and relevant comparison/coverage change. A changed eligibility version requires a fresh preview; the extent of renewed human inspection remains H-04. Ordinary progress messages do not invalidate a preview.
- Return a conflict with the latest snapshot when a required version or fingerprint differs. Keep the client's unsaved input available for explicit reconciliation; never silently overwrite or merge contradictory choices.
- No returns to review and retains authoritative selections. An edit invalidates the old preview. A candidate arrival cannot silently alter the displayed approval set.
- Immediately before the first external naming operation, or pointer write if there is no external naming, acquire the exclusive paper mutation gate and recheck eligibility, response versions, base/source/candidate fingerprints, and operation preconditions as one serialized step. A mismatch requires a refreshed preview and approval before any canonical write. Hold the gate through the durable completed or recovery-required outcome; a failure retains review protection even after the execution gate is released.
- During that gate, collection may continue only without changing the approved canonical inputs or admitting competing paper-domain changes. Later candidate admission is serialized after the outcome. A paper-root rename has the additional subprocess/collector quiescence requirement below.
- Results admitted after Apply completes enter subsequent review state. They do not rewrite the recorded approval basis or retroactively change an observed Apply success.

**LLM-Proposed policy:** when a late result creates a genuinely new review obligation, show that obligation and retain the earlier inspection as historical evidence. The precise renewed-inspection action remains H-04 in [README](README.md), following the canonical late-candidate contract. Refreshing an approval snapshot does not by itself prove that new inspection occurred.

Keep pending reasons, inspection, response, selection basis, override, approval, and actual Apply outcome separate as defined in [contracts](contracts.md). Opening a panel is not inspection approval. Human-reviewed, unreviewed, overridden, and unresolved scopes can overlap; they are not exclusive completion percentages.

An illustrative response command is:

```json
{"schemaVersion":"1.0","requestId":"req-42","type":"review.response.set","paperId":"paper-1","itemId":"item-7","expectedResponseVersion":27,"baseRevisionId":"rev-3","candidateId":"call-2:candidate-7","action":"select"}
```

Its acknowledgement names the authoritative event and saved response version:

```json
{"requestId":"req-42","status":"saved","reviewEventId":"event-28","responseVersion":28,"indexStatus":"pending"}
```

Missing content can be represented by a schema-valid explicit absence with source references, status, and the user's recorded choice. Do not reject the entire structure merely because content is unavailable; do not treat absence as a valid scientific value. Review/override eligibility follows the separate gate contract, not schema validity alone.

## Dispatch, crash uncertainty, and termination

Status: **LLM-Confirmed** control protocol. Exact CLI profiles remain LLM-Proposed; capability tests remain EV-01.

Durably materialize the execution plan, input manifest, and approval before inserting an executable queue entry. The queue references their immutable identities. The scheduler dispatches only when these records are present and valid. A gap between paper and database writes cannot authorize launch.

| State or event | Required behavior |
|---|---|
| `queued` | Approved work is durable and has not entered dispatch. A unique call/attempt identity prevents duplicate queue insertion. |
| `dispatching` | Commit the dispatch claim before process start. Only its current owner may launch this attempt. |
| `running` | Record observed process identity, start evidence, provider session when available, and staging location. Continue observing rather than inferring success from launch. |
| Terminal observation | Preserve exit, output presence, validation, and provider outcome separately. Exit zero alone does not establish usable output. |
| Crash around spawn | If execution cannot be established or excluded, mark `execution_unknown`. Do not automatically start a replacement or claim exactly-once execution. |
| Restart | Reconcile paper intents, operational records, and safely attributable processes. Pause queued work until restart continuation is explicit. Never kill a process based on a reused PID alone. |

Use process-held instance ownership for the app; a stale PID file is not the instance guard. Serialize operational transitions through the dedicated SQLite writer. Resume a provider conversation only through its recorded matching session and verified profile; do not silently convert resume into another independent processing call.

Browser close and paper switching preserve acknowledged responses and do not imply process termination. Background mode keeps the backend active. Orderly exit stops new dispatch, preserves state, and waits for or requests supported termination of active work. Force stop records the request and whatever termination is actually observed. Neither mode promises that an already transmitted external request was cancelled.

Quit and close paths follow the [quit route decision](../design-status.md#quit-route-and-spine-panel--2026-12-12): the same three choices on every interactive path, an orderly stop that offers force termination when slow, and an orderly stop without a question on logout, restart or shutdown. A closed dashboard tab becomes a notification or the spine panel after a reconnection grace period; it never stops processing by itself.

Go supplies subprocess primitives, but `CommandContext` defaults to killing the direct process; process-group cleanup is additional design and verification. See [Go os/exec](https://pkg.go.dev/os/exec). Bounded escalation, pipe/backpressure handling, and startup reconciliation are required; numerical timeouts and queue/buffer limits use the LLM-Proposed U-07 profile until measured.

## Apply phases and protection release

Status: **LLM-Confirmed** protocol. This specifies backend phases, not new frontend controls.

| Phase | Durable facts and permitted actions |
|---|---|
| `reviewing` / `previewed` | Responses accumulate; current remains protected. Preview captures the exact set and freshness identities. No returns here without clearing responses. |
| `approved` | Yes records the immutable approval. Only the associated Apply operation receives scoped write authority; no general unlock occurs. |
| `prepared` | Persist intent, base/target identities, hashes, and every required operation. Complete and sync the immutable target revision with approved internal filenames. Validate prerequisites, destination collisions, and source identities. |
| `names_applied` | Execute required separate naming operations and record observed paths/outcomes. Preserve old revisions. Never invent a different suffix, overwrite another artifact, or alter the approved target silently. |
| `current_published` | After required naming succeeds, publish the active revision reference last. Recheck the approved base and actual prerequisites. Pointer publication is distinct from final history acknowledgement. |
| `completed` | Record the actual successful outcome durably after all approved operations are verified. Release review protection; ordinary write authorization rules still apply. Derived index lag does not erase completion. |
| `recovery_required` | A required operation failed or evidence is uncertain. Preserve actual paths and revisions, report the partial/unknown outcome, and retain protection. |

The first canonical-write boundary is the earliest external naming operation, not the later pointer publication. Gate acquisition and freshness/precondition validation occur together before that boundary. Staging alone does not authorize a canonical mutation, and a published pointer alone does not release the gate or review protection.

`current/revisions/<revision-id>/` and the manifest active pointer are LLM-Confirmed engineering extensions of the accepted `current/` baseline. Their compatibility and crash behavior require EV-04. Naming inside a new revision is materialized during staging; it does not mutate a prior immutable revision.

When the paper root itself is renamed, use stable paper identity, the intent's old/new locator, and an open root handle to retain access. Maintain an app-level pending locator record before that rename; after a crash, validate the paper ID at the recorded locations before repair. The locator identifies where to find paper authority; it is not a competing content authority. Never search arbitrary directories and adopt the first matching filename.

An open backend root handle does not preserve an external CLI's absolute input paths. Before root rename, require same-paper subprocess and collector quiescence unless a separately verified delivery profile preserves all required input/output access across that rename. Reserve the paper against new dependent work until the rename outcome is recorded, while allowing existing work and its final collection to drain before the canonical gate. If quiescence is absent, stop preflight before canonical writes; wait or use an explicitly authorized stop, then revalidate the preview. Other papers may continue. No stable-delivery capability is assumed under EV-01.

**LLM-Proposed restriction:** initial Apply supports same-filesystem operations in the registered workspace only. Refuse cross-volume moves as unsupported rather than silently converting them to copy/delete. A broader move protocol and its user-visible consequences need review and evidence.

A genuinely empty operation set can produce a durable `completed_no_content_change` outcome referencing the existing revision; no artificial correction/revision is needed. Perform the same serialized gate/freshness check immediately before that terminal outcome when no canonical file mutation exists. If the review changes the document's provenance summary or references, include those metadata writes in the preview and run the corresponding Apply phases. No scientific correction does not imply no filesystem writes.

Only a durable successful terminal outcome releases this review's protection. No, rejection, an approval record, process exit, or a partial write does not do so. A successful subset Apply records exactly that approved subset; unresolved/unreviewed items remain visible and are not relabeled as completed human review.

## Recovery decision matrix

Status: **LLM-Confirmed** reconciliation rules. Filesystem durability and recovery fixtures remain EV-04; all-store atomicity is not claimed.

| Observed evidence after interruption | Required recovery |
|---|---|
| Intent exists; no canonical operation occurred | Keep the prior current revision. Record whether the same approval, base, and operation preconditions still match. The user-facing continuation option remains Proposed/H-02. |
| Some naming succeeded; pointer remains old | Show actual paths and completed operations; retain protection. No invisible retry or assumed rollback. Under the Proposed/H-02 continuation option, only remaining identical approved operations are eligible after explicit choice and revalidation. |
| All approved operations match their intended results; terminal event absent | Record a reconciliation outcome from verified evidence. Do not repeat file mutations. Release protection only after that outcome is durable. |
| Pointer, content hashes, paths, or intent disagree | Preserve evidence and mark `recovery_required`. Changed scope/content/names require a new preview and approval; ambiguous ownership is not repaired by guessing. |
| External target appeared or changed | Stop before overwrite. Any revised collision suffix or destination must be shown and approved again. |
| Authoritative save failed or disk is full | Do not report saved/completed. Keep the previous valid authority and explain which operation failed. |
| Review event saved; derived index failed | Return/reconstruct the acknowledged response from authoritative history and repair the projection. |
| Operational DB damaged or process state uncertain | Stop affected dispatch, retain files, and expose missing operational knowledge. No automatic rerun to fill the gap. |

Reconciliation may repair bookkeeping from already completed facts. It may not silently perform new canonical operations, discard retained evidence, or turn a partial outcome into success. Backup/restore and migration use the publication barrier and version checks in [runtime specification](local-runtime-spec.md).

Continuation, destructive repair, rollback, and referenced-asset deletion remain subject to H-02. The engineering mechanism determines what still matches the recorded approval; it does not choose a destructive user outcome. Preserve a recovery report even when no safe continuation is available.

## Dashboard clients

**Confirmed target.** The native window, launcher panel and Chrome Dashboard must each provide access to the other two. Only one Chrome Dashboard can operate per app session. Native views remain available. This policy does not limit pipeline concurrency. See the [UX decisions](../design-status.md#frontend-and-launcher-decisions).

**Current implementation.** The launcher opens a URL in Chrome. The backend counts `tab` and `spine` event streams. A stream count cannot establish browser tab identity. The app has no full native Dashboard yet.

**LLM-Proposed.** Let one backend coordinate navigation and enforce Chrome access on state-changing commands. Identify live browser clients per app session. Resolve simultaneous opens, reconnects and stale clients without discarding drafts. Keep the existing freshness checks. Display active pipeline counts from work state. Track browser connections separately. Automatic tab activation and public tab counts remain open.

## Snapshot and SSE delivery

Status: **LLM-Confirmed** protocol; numerical replay limits and reconnect timing remain LLM-Proposed U-07 choices.

Create a random server epoch at backend start and a monotonically increasing notification sequence within that epoch. A cursor is `epoch:sequence`, separate from paper event sequence, UTC timestamps, response versions, and eligibility versions. Notify only after the authoritative change commits. Notification scheduling does not wait for derived indexing; failed projection updates cannot suppress committed-state notifications.

Create the initial snapshot and its cursor at one consistent publication boundary. The client connects from that cursor; replay covers changes after the snapshot. On epoch change, expired cursor, or overflow, require a fresh snapshot. A bounded per-client queue must trigger resync/connection closure rather than silently lose state changes. Progress may be coalesced when its newest value is sufficient.

```text
id: launch-a:305
event: review.changed
data: {"paperId":"paper-1","responseVersion":28,"eligibilityVersion":9,"reviewEventId":"event-28"}

```

Use an authenticated fetch stream and a standards-conforming event parser with explicit reconnect logic. Preserve complete event boundaries; tolerate duplicate delivery and ignore superseded versions. Notifications are hints to authoritative state, not approval or a durable copy. Fetch an authoritative snapshot when a gap cannot be resolved.

The [SSE standard](https://html.spec.whatwg.org/multipage/server-sent-events.html) defines stream framing and event IDs. Its native `EventSource` constructor exposes no custom Authorization-header option. Therefore this bearer profile uses fetch-based SSE; replay, acknowledgement, and snapshot consistency remain our application responsibilities.

## Browser, data, and filesystem boundaries

Status: **LLM-Confirmed** controls; exact bootstrap UX/expiry and browser support are LLM-Proposed. Browser/auth/path verification is EV-05; subprocess restrictions and packaging additionally require EV-01/EV-06.

1. Bind to loopback and validate the exact expected Host and port. Serve bootstrap/static assets without paper credentials. All APIs, snapshots, paper bytes, downloads, and SSE require a launch-scoped bearer token, except the narrowly scoped bootstrap-redemption endpoint described next.
2. The launcher opens a single-use bootstrap code in the URL fragment. The UI removes it from browser history and redeems it in a same-origin POST for the session token. Redemption authenticates with the valid single-use code rather than an existing bearer token and grants no paper access before success. Do not put credentials in URL queries or logs. Expire/reject replayed codes.
3. Keep the token in browser memory by default. `sessionStorage` for reload continuity is an LLM-Proposed UX option; it is distinct from provider credentials and never becomes a paper-history field. Backend restart invalidates the launch token.
4. Require exact Origin for mutating requests, including bootstrap redemption, and JSON content type for commands. Reject foreign origins; do not enable permissive CORS. Authenticate reads as well. These checks do not claim protection against hostile software already running as the user.
5. Fetch source/PDF/image bytes with authorization before rendering; use controlled local/blob resources where an element cannot send the header. Do not embed a bearer token in image or download URLs.
6. Treat extracted/model Markdown and HTML as untrusted. Disable raw HTML by default; use reviewed sanitization if it is later required. Block active scripts, unsafe URLs, and automatic remote images/fonts or other paper-driven requests.
7. Apply CSP restricting scripts/workers/connect destinations to the required local application resources; disallow framing and object content. Allow only necessary local/blob display paths. Do not weaken the policy merely to render an arbitrary source asset.
8. Resolve registered paper IDs to open root-scoped handles. Validate typed relative paths and allowed file roles; do not accept arbitrary client command strings or filesystem paths. Import bytes into owned regular files rather than adopting untrusted hard links, devices, or links in place.

[CSP](https://www.w3.org/TR/CSP3/) supplies resource-execution/fetch restrictions; it does not replace content sanitization. [Go os.Root](https://pkg.go.dev/os#Root) constrains traversal beneath a directory and generally tracks an opened directory across a move. It does not prohibit every filesystem boundary/device access, provide a hard-link policy, or sandbox CLI processes. Do not substitute `DirFS` or a working directory for these controls. macOS behavior and allowed path operations still require fixtures.

CLI account authentication remains CLI-managed. Record selected input references, requested/effective settings, and observed outputs; exclude provider credentials and authentication headers. Path validation and structured arguments govern app-mediated actions. A CLI launch profile must independently demonstrate its restricted access before execution is enabled.

## Six scenarios and concrete traces

| ID | Preserved scenario | Added design coverage |
|---|---|---|
| SC-01 | First launch/account setup → source import → approve plan → independent outputs while review begins. | Bootstrap, scope/input manifest, durable dispatch barrier, bounded incremental notifications, and no all-calls-complete review barrier. |
| SC-02 | A / A / missing / missing / missing → failed outcome and 2/5 → original screenshot inspection → human selects A. | Keep planned denominator and failure history; record human choice separately from majority and usable-output count. |
| SC-03 | Accumulate responses → confirmation → No → retained selections → edit → Yes → content/naming Apply → actual history. | CAS, response/eligibility freshness, scoped authority, pointer-last phases, and no-change handling. |
| SC-04 | Approved rerun during review → retain old/new candidates separately → inspect provenance. | Requested/effective scope and edited exclusions; no silent cross-run voting; late relevant findings invalidate a pre-Apply preview. |
| SC-05 | Paper switch/browser close/orderly exit/force stop → resumption. | Acknowledged state, retained protection, paused startup dispatch, attributable process observations, and explicit continuation. |
| SC-06 | Interrupted naming/content/file/DB writes → reconciliation → backup/restore/migration. | Intent/actual-state comparison, path locator, terminal outcome, operational DB retention, and derived-index repair. |

**2/5 trace:** preserve all five planned slots and three missing outcomes. After the user selects A, the response records that choice and source basis. It does not rewrite agreement to 2/2, erase failure, or declare source fidelity proved.

**No and stale preview trace:** preview S1 captures response version 28. No retains those responses. A later response saves version 29. A command expecting 28 conflicts; S1 cannot authorize version 29. A late relevant disagreement also changes eligibility version and requires a fresh preview before Apply.

**Save/index-lag trace:** event 28 and its payload persist; the index update fails. Acknowledgement still identifies the saved event. Reopened views replay authoritative history. If payload/event persistence failed, no saved acknowledgement is issued.

**Missing-content trace:** a schema-valid absence remains visible with its source scope and unresolved reason. A recorded user decision/override can authorize the displayed result under the review gate; absence is never silently converted into extracted content or completed inspection.

## Candidate protocols and remaining evidence

U-series areas now have candidate protocols rather than blanket-open architecture questions. [README](README.md) owns the authoritative human-policy list and EV-01–EV-07 gates; [runtime specification](local-runtime-spec.md) supplies candidate detail. Evidence gates are Unresolved even where the design mechanism is LLM-Confirmed.

| Area | Candidate or adopted protocol | Remaining evidence or human decision |
|---|---|---|
| U-01 | LLM-Proposed versioned CLI profiles within the LLM-Confirmed fail-closed adapter/dispatch contract. | EV-01: actual input, permissions, child-process control, session resume, and provider outcome observation. |
| U-02 | LLM-Proposed native-text/Poppler plus conditional Tesseract sidecar pipeline; PDF.js display remains separate. | EV-02: source fidelity, OCR triggers, coordinates, reading order, figures/captions, scientific notation, and packaging. |
| U-03 | LLM-Proposed modernc.org/sqlite first candidate with a CGO alternative; dedicated-writer design is LLM-Confirmed. | EV-03: pinned driver/runtime, platform build, connection settings, migration, backup, and cancellation. |
| U-04 | LLM-Confirmed phase/reconciliation protocol; recovery UX and broader move/retention policies remain separately labeled. | EV-04: crash matrix, sync/durability, damaged-tail repair, partial rename, restore, migration, and deletion fixtures. |
| U-05 | Confirmed run-scoped voting cohort. Preserve strict majority, original-query-1 boundaries, and human choice. | H-01 excludes cross-run pooling. At the query-1 fallback, a missing query 1 selects the first usable candidate in original call order. |
| U-06 | LLM-Proposed executable/launcher distribution and browser profile, within the adopted local credential boundary. | EV-06: supported macOS/architectures/browsers, installation, signing, bootstrap, dependencies, and license checks. |
| U-07 | LLM-Proposed configurable initial limits within adopted bounded queues/pipes/replay/cancellation mechanisms. | EV-07: representative resource, concurrency, latency, interruption, usage, and cost measurements. |

EV-05 separately validates browser bootstrap/authentication, content/path access, multi-tab conflicts, and snapshot/SSE consistency. See [README](README.md) for the decisions and remaining validation work under H-03–H-06.

[PDF.js page APIs](https://mozilla.github.io/pdf.js/api/draft/module-pdfjsLib-PDFPageProxy.html) normalize extracted whitespace and may lack a structure tree. Display success therefore does not establish the source-preservation contract. Documentation evidence throughout this draft remains distinct from tested integration, verified durability, or final user policy approval.
