# Shared data and command contracts — draft 0.2

Updated: 2026-12-13.

**Implementation note (2026-12-13).** The one-loop UI implements a subset of these contracts. Its wire shapes are in the [UI loop routes](local-runtime-spec.md#ui-loop-routes-llm-proposed) and the contract examples in `internal/api/testdata/contract/`. Known differences:
- **Paper identity:** a paper is identified by its source SHA-256 digest, not a generated UUID. This follows the #15 layout the user accepted on 2026-12-13 (`papers/<paper-id>/`, never renamed).
- **Plan routes:** a route is a CLI profile only; the `accountConfirmed` flag was removed in Phase C ([user profile](../design-status.md#user-profile-account--2026-12-13)).
- **CLI change pauses:** `GET /api/pauses` and `POST /api/pauses/resolve` ([H-05 change pause](local-runtime-spec.md#h-05-account-and-quota-policy)).

Status: **LLM-Confirmed engineering contract**, except explicitly labeled candidates. The user delegated this design refinement. Existing product behavior remains Confirmed only through the [decision record](../design-status.md). See the [five-state legend and evidence gates](README.md). These are design schemas and invariants, not implemented validators or verified storage guarantees.

## Identity, serialization, and references

| Topic | LLM-Confirmed contract |
|---|---|
| Identity | Use opaque generated UUIDs for paper, plan, run, call, item, response, approval, Apply and revision identities. Never recover identity by parsing a display name or filename. Provider session IDs remain separate namespaced observations. |
| Immutable evidence | SHA-256 identifies original source bytes and immutable stored payload bytes. Retain the bytes used for each digest. Do not hash a JSON object after an unspecified reserialization and assume the digest is unchanged. A digest is an integrity reference, not scientific verification. |
| Time and order | Use UTC RFC 3339 timestamps with available fractional precision. A per-paper event sequence defines mutation order; wall-clock order does not. Capture actor and settings-at-time references. |
| Serialization | UTF-8 JSON for records, one complete versioned JSON event per JSONL line, UTF-8 Markdown for readable projections. JSON examples below are illustrative. Versioned JSON Schema Draft 2020-12 is the schema baseline; schema IDs and hashes accompany records. |
| Compatibility | Unknown major schema versions are read-only and block affected mutations/replay. Preserve original bytes. Optional additive fields do not change the meaning of existing fields. Unknown domain event types require a compatible replay handler; do not silently skip them. |
| Paths | Paper-relative references use `/` separators, a declared paper ID, and asset/revision identity. Reject absolute paths, `..`, ambiguous encodings and root escapes in application commands. Resolve through the backend's configured root/asset registry. Names and locations may change; identities do not. |
| Assets | Store MIME/type, byte size, digest and source reference. An explicitly missing asset has a typed absence record and reason; it is not an empty verified figure or invented source text. |
| Validation | Validate command schemas and semantic authorization in Go. Validate responses at the browser boundary as well. Shared schema-generated types may reduce drift, but compile-time types do not replace runtime validation. |

[JSON Schema Draft 2020-12](https://json-schema.org/draft/2020-12) supplies schema vocabulary. The selected field meanings and semantic invariants here are application decisions. Exact generator/validator package pins are part of EV-03/EV-05.

## Minimum entity records and authority

These field groups define required information. A field can hold a typed unknown/absence when the source does not provide a value. Do not invent a bibliographic value, process outcome, or inspection fact to satisfy a schema.

| Entity | Required field groups | Authority |
|---|---|---|
| Paper / source | `paperId`, `sourceId`, original-byte digest, media type, imported version, source path mapping, source language observations. | Paper manifest and retained source. |
| Element / source reference | `elementId`, type, parent/order, text or asset references, source-region references, relationships, uncertainty and provenance. | Versioned `document.json` and immutable result assets. |
| Bibliography / naming | Raw source metadata and evidence; confirmed values; naming proposal; mapping revision/digest; approved target names; actual paths/outcomes. | Bibliography records, approval snapshot and Apply outcomes. Filename parsing is not metadata evidence. |
| Execution plan | `planId`, source/current revisions, requested/effective scope, edited-content inclusion/exclusions, approved call count, original call order, per-call CLI/model/settings, input/profile/prompt/schema references, approval reference. | Immutable paper-local plan and execution approval. |
| Run / call | `runId`, `callId`, original order, plan reference, purpose, provider session observations, start/exit/cancel observations, input-delivery evidence, output/artifact availability, schema validation findings. Wall time and resources use the LLM-Proposed [`call-timing/v1`](../design-status.md#follow-up-decisions-on-the-evidence-run--2026-12-12) record; its outcome class (`usable`, `invalid`, `absent`, `cancelled`, `spawn_failed`) comes from the result payload, never from the exit status alone. | `run.json` and per-call provenance/events. SQLite operational projections reference these facts. |
| Candidate | `candidateId`, call/source/scope references, immutable result revision/digest, structure-validation result, aligned/uncertain elements, available/missing records. | Retained call result and validation records. |
| Review item | `itemId`, affected elements and candidate/source revisions, independent pending reasons, inspection evidence, explicit response reference, chosen values and selection basis. | Paper review history and versioned projections. |
| Response | `responseId`, request identity, response version, scope, user action, selected/current/missing-content choice, evidence and settings references, actor/time. | Immutable response payload plus authoritative review event. |
| Approval preview | `snapshotId`, exact stored-byte digest, base revision/digest, response and eligibility versions, relevant candidate/source fingerprints, scope, names, dependency groups, missing/override disclosures, settings and proposed operations. | Immutable preview payload. |
| Approval | `approvalId`, preview ID/digest, explicit user command identity, actor/time/settings, granted operation scope. | Review event referencing the exact preview. |
| Apply | `applyId`, approval reference, base/target identities, immutable intent, operation IDs, phase, actual paths/hashes, partial/no-change/terminal outcomes. | Paper-local intent and outcome events. |
| Deletion | Operation/request identity, approved exact targets and disposition, affected-reference decisions, precondition digests/paths, intent, observed per-target progress, quarantine/purge outcome and tombstone. | Retained paper history for domain actions; minimal app operational locator/tombstone for whole-paper removal. See the runtime deletion protocol. |
| Operational job | Job/attempt identity, plan/call references, queue/dispatch state, process ownership observations, lease, reconciliation status. | SQLite. A lease/PID is not proof of a live process or completed remote call. |
| App session / index | Session and server epoch; paper/root registry; derived record watermark; replay cursor. | SQLite operational session fields; derived tables are rebuildable. Credentials are not stored here. |
| Diagnostics | Severity, correlation IDs, observed error/timing/size, redacted context. | Diagnostic files; not approval or result authority. |

Processing requests receive one paper or its selected scope. A read-only context extension must be shown in the approved input manifest. Rerun defaults include edited portions for comparison while preserving current content; exclusions change the effective scope explicitly. Scope, concurrency and total calls remain separate.

Deletion replay respects durable tombstones before rebuilding indexes. A backup/restore includes the corresponding bookkeeping and never assumes that its snapshot includes later deletions. The [manual-deletion protocol](local-runtime-spec.md#manual-deletion-bookkeeping) separates recoverable quarantine from explicit purge. Default disposition and dependent removal remain H-02; comprehensive history retention is not automatic cleanup authority.

## Independent review facts and eligibility

The backend records these dimensions separately rather than using one completion boolean:

- `pendingReasons`: disagreement, uncertain alignment, mandatory figure inspection, missing content, rejected/unresolved, and any documented validation issue.
- `inspection`: the exact source/result/figure/caption revision and the user's explicit inspection response. Rendering or opening a panel is not an inspection approval. Mandatory inspection is not extended to every paragraph/table/equation.
- `response`: select candidate, approve current unchanged, provide edit/input, reject, or request an approved rerun. Candidate rejection remains unresolved. No at final confirmation is a return, not a rejection.
- `selectionBasis`: explicit human selection, accepted override-majority rule, accepted original-query-1 fallback, or explicitly acknowledged absence. Human selection takes precedence over automatic fallback.
- `override`: affected reasons/elements, warning acknowledgement, contemporaneous settings, basis and time. An overridden figure remains unreviewed if no human inspection occurred.
- `approval` and `applyOutcome`: reference separate records. Saved selection does not establish either.

Normal final completion requires all three recorded dimensions for the relevant scope: processing completion, normal review completion with pending reasons resolved, and successful Apply completion or a durable approved no-change outcome. Processing completion means an observed terminal outcome, not necessarily processing success. Review can begin before all calls finish. Applying a subset does not complete the remaining scope. A saved response, an approval, or a single completed dimension cannot establish final completion.

Explicit override can proceed after disclosure under the accepted policy. It does not become normal human review. The A/A/missing/missing/missing failure remains a processing fact even after human selection and successful Apply. Keep the final human-facing aggregation label under H-04; never erase failure, unresolved scope, or override coverage to simplify the label. A structurally valid record of user-acknowledged missing content must be accepted by the validator; it must not be rejected merely because the missing content has no asset. Structural invalidity and disclosed scientific absence are different conditions.

`reviewCoverage` reports human-reviewed, unreviewed, overridden and unresolved scopes with their references. These can overlap and are not percentages that must sum to 100. Processing result, review coverage, approval, and actual Apply are separate summary fields. Human-readable summaries are projections of the event/payload records.

## Voting and late candidates

LLM-Confirmed mechanics preserve the accepted rules:

1. Retain planned call IDs and original order. Missing candidates do not reduce the denominator. A still-running or uncertain call is not silently labeled failed.
2. Normal review leaves content disagreements pending despite a majority. Override help explains strict majority, arbitrary original-query-1 fallback, and their limits.
3. Preserve the accepted override order: explicit human choice first; otherwise strict majority; otherwise original query 1 when that rule is applicable and query 1 has a usable result. If query 1 is unavailable at this fallback, automatically select the first usable candidate in original call order and record the fallback basis.
4. In the accepted A/A/missing/missing/missing case, disclose overall failed output and 2/5 agreement; preserve candidates and obtain the user's choice. Do not silently apply arbitrary fallback or relabel the earlier failure as successful majority. The [Confirmed failure boundary](../design-status.md#failure-boundary-for-the-override-route--2026-12-12) generalizes this case: when usable candidates are at most half of the planned calls, even counting every non-terminal call as potentially usable, the item has an overall failed outcome and the override route makes no automatic selection. This boundary keeps rule 3's first-usable fallback reachable.
5. Every admitted candidate addition or change increments the paper's eligibility version. An isolated staging result is not yet admitted. Admission never mutates an existing approval payload or pools votes across runs without an explicit policy.

**LLM-Proposed cohort policy (U-05/H-01):** define a voting cohort by one approved run, source revision and aligned effective scope. Show reruns separately. Snapshot the cohort and terminal/arrival observations at confirmation. Cross-run automatic pooling requires a human policy decision. The confirmed missing-query-1 fallback uses original call order.

**Equivalence profile (U-05/H-01):** the [Confirmed equivalence decision](../design-status.md#candidate-equivalence-near-match-review-and-judgment-log--2026-12-12) makes exact matches automatic and sends near-matches (similarity at or above the review threshold, initially 99.80%, below 100%) to a user judgment every time; only `same` merges votes, and each judgment is logged for calibration. The engineering profile below remains LLM-Proposed. Count at most one vote per original call for an aligned review item. Compare a versioned value projection containing the item's exact text/notation or typed values, relationships and referenced asset digests; exclude call IDs, timestamps and other generation metadata. Preserve the compared projection bytes and comparison-profile version. Uncertain alignment cannot establish an equivalent vote. Do not introduce semantic similarity, silent whitespace/notation normalization, threshold-based automatic merging or cross-run pooling as an automatic match. Near-match similarity uses code-point edit distance over the exact projection. This conservative profile may expose extra disagreements for human review; equivalence acceptance and source fixtures remain H-01/EV-02.

Freshness checks are LLM-Confirmed: source/base fingerprints, response version and paper eligibility version must match the approved preview. Immediately before the first canonical external naming operation or active-pointer write, acquire the exclusive paper mutation gate and recheck these preconditions in one serialized step. Hold the gate through the durable terminal outcome or protected recovery handoff. Do not let a candidate admission or response mutation race that check. The detailed prompt for renewed inspection remains LLM-Proposed/H-04. During Apply, late results remain in isolated staging; admit them to a subsequent review state after the gate permits domain mutations. They cannot retroactively rewrite an approval.

## Command and notification envelopes

Every mutating command includes `requestId`, `schemaVersion`, `paperId`, operation type, expected base revision and `expectedResponseVersion` when it changes review state. A preview approval also includes `snapshotId`, snapshot digest and `expectedEligibilityVersion`.

```json
{"schemaVersion":"1.0","requestId":"opaque-request-id","type":"review.response.set","paperId":"opaque-paper-id","baseRevisionId":"revision-3","expectedResponseVersion":28,"itemId":"item-7","action":"select","candidateId":"call-2:candidate-7"}
```

The version above names the design's first wire-contract version; it is not a released software version. IDs in this example abbreviate opaque identifiers.

Serialize domain mutations per paper. After authentication, authorization and schema checks, look up the durable request identity and payload digest before checking current versions. An identical retry returns the original acknowledgement even if its expected version is now old; an in-progress operation returns its existing operation identity and observed state. Reuse with a different payload is a conflict. Only a new command proceeds to version checks. A version conflict returns the current authoritative state reference without overwriting it. Apply locks block review mutation while canonical publication is in progress.

```json
{"requestId":"opaque-request-id","status":"saved","reviewEventId":"event-29","responseVersion":29,"indexStatus":"pending"}
```

A saved acknowledgement follows the immutable payload and authoritative event's durable write boundary, not the derived SQLite index. An event envelope includes `eventId`, monotonic paper sequence, schema version, event type, actor, UTC timestamp, request ID/digest, payload/digest references, base/result revisions and settings reference. Interrupted write and replay rules are in [architecture](architecture.md).

Error classes separate `invalid_request`, `version_conflict`, `permission_denied`, `capability_unavailable`, `save_failed`, `recovery_required` and `execution_unknown`. Include retryability and observation references. A UI retry of the same command is not authorization for a new model call.

SSE cursors use `serverEpoch:sequence`; snapshot data and cursor come from one serialization boundary. Notifications follow authoritative commits. Duplicate/old messages are tolerated. Epoch changes, expired cursors or client overflow require a fresh snapshot. The [architecture](architecture.md) defines authenticated fetch/SSE and resumption.

## Source coordinates and comparison views

**LLM-Confirmed preservation contract:** retain original PDF bytes, raw extraction bytes, source images and transform/version references. Normalized text exists only as a separate comparison view with an offset map. Never silently replace source text with whitespace normalization, dehyphenation, OCR or inferred reading order. Source line/paragraph relationships and uncertainty remain inspectable.

**LLM-Proposed coordinate profile (U-02):** use a one-based source page index; normalized `[0,1]` rectangles with origin at the top-left of the unrotated CropBox; retain original MediaBox/CropBox, PDF page rotation, coordinate units, render scale and forward/inverse transform. CLI crop images and browser overlays reference this same record. Text offsets use Unicode code-point units within an identified immutable text version; the frontend explicitly converts JavaScript UTF-16 offsets. No normalization can silently preserve an old offset map.

EV-02 must check rotated/cropped pages, ligatures, combining characters, scientific symbols, multi-column layout, OCR-only pages and bounding-box drift. No alignment threshold is selected without that evidence. Uncertain correspondence creates a review reason rather than forced alignment. A retained image/path does not prove that a model received or inspected it; record observed delivery separately.

## Conversation, naming, and handoff boundaries

An optional review-chat session has `purpose=review_chat`, paper/source scope, provider/session identity, settings, user-request references and its own history. It is separate from `purpose=processing` calls and never silently adds a processing vote or replaces the approved call count. A user message can authorize its stated conversation turn; an automatic extra processing call still requires the accepted execution approval. Suggestions from chat are proposals until recorded and approved through the appropriate workflow.

Naming records distinguish source metadata, app-proposed abbreviations/shortening, confirmed bibliographic fields, mapping version, approved file/folder names and actual paths. Preserve the established naming rules and exact scientific source text. Apply checks collision and target validity again; it must not invent an unapproved suffix or silently overwrite a target. Selecting an unknown resource name remains a user choice, not a value inferred from a filename.

Manual handoff references a selected result revision, Markdown/structured artifacts and associated source images. It records what was prepared, not that a receiving model consumed all assets. Equal human/LLM consumer priority and the three deliverable modes remain the product baseline; downstream export packaging and full reading-workflow detail remain deferred. No automatic upload or new model service is introduced by this contract.

## Remaining gates

Detailed field validators, generated language bindings and semantic fixtures belong to future implementation. EV-02 covers source/coordinate accuracy; EV-03 covers storage/schema migration; EV-04 covers crash integrity; EV-05 covers auth, stale-command handling and notification consistency. User preference H-01/H-02/H-04/H-06 remains distinct from these evidence gaps. No experiment or product code was executed to establish this contract.
