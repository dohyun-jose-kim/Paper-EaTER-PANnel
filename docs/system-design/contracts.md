# Shared data and command contracts — draft 0.2

Updated: 2026-12-17.

**Implementation note (2026-12-13).** The one-loop UI implements a subset of these contracts. Its wire shapes are in the [UI loop routes](local-runtime-spec.md#ui-loop-routes-llm-proposed) and the contract examples in `internal/api/testdata/contract/`. Known differences:
- **Paper identity.** The legacy paper ID is a SHA-256 digest. In profile mode, distinguish the library entry ID, catalog ID and original source digest. See [ownership](#user-profile-ownership).
- **Plan routes:** a route is a CLI profile only; the `accountConfirmed` flag was removed in Phase C ([user profile](../design-status.md#user-profile-account--2026-12-13)).
- **CLI change pauses:** `GET /api/pauses` and `POST /api/pauses/resolve` ([H-05 change pause](local-runtime-spec.md#h-05-account-and-quota-policy)).

Status: **LLM-Confirmed engineering contract**, except explicitly labeled candidates. The user delegated this design refinement. Existing product behavior remains Confirmed only through the [decision record](../design-status.md). See the [five-state legend and evidence gates](README.md). These are design schemas and invariants, not implemented validators or verified storage guarantees.

## Identity, serialization, and references

| Topic | LLM-Confirmed contract |
|---|---|
| Identity | Use stable identifiers for paper, plan, run, call, item, response, approval, Apply and revision records. The legacy paper ID is the source digest. The profile design distinguishes its catalog and source references as specified below. Never recover identity by parsing a display name or filename. Provider session IDs remain separate namespaced observations. |
| Immutable evidence | SHA-256 identifies original source bytes and immutable stored payload bytes. Retain the bytes used for each digest. Do not hash a JSON object after an unspecified reserialization and assume the digest is unchanged. A digest is an integrity reference, not scientific verification. |
| Time and order | Use UTC RFC 3339 timestamps with available fractional precision. A per-paper event sequence defines mutation order; wall-clock order does not. Capture actor and settings-at-time references. |
| Serialization | UTF-8 JSON for records, one complete versioned JSON event per JSONL line, UTF-8 Markdown for readable projections. JSON examples below are illustrative. Versioned JSON Schema Draft 2020-12 is the schema baseline; schema IDs and hashes accompany records. |
| Compatibility | Unknown major schema versions are read-only and block affected mutations/replay. Preserve original bytes. Optional additive fields do not change the meaning of existing fields. Unknown domain event types require a compatible replay handler; do not silently skip them. |
| Paths | Paper-relative references use `/` separators, a declared paper ID, and asset/revision identity. Reject absolute paths, `..`, ambiguous encodings and root escapes in application commands. Resolve through the backend's configured root/asset registry. Names and locations may change; identities do not. |
| Assets | Store MIME/type, byte size, digest and source reference. An explicitly missing asset has a typed absence record and reason; it is not an empty verified figure or invented source text. |
| Validation | Validate command schemas and semantic authorization in Go. Validate responses at the browser boundary as well. Shared schema-generated types may reduce drift, but compile-time types do not replace runtime validation. |

[JSON Schema Draft 2020-12](https://json-schema.org/draft/2020-12) supplies schema vocabulary. The selected field meanings and semantic invariants here are application decisions. Exact generator/validator package pins are part of EV-03/EV-05.

## User profile ownership

**Current implementation.** The [app](../../cmd/paper-eater-pannel/main.go) configures a profile workspace. The [paper detail handler](../../internal/api/loop.go) uses a library entry ID in the wire field `digest`, the original PDF hash in `sourceDigest` and the logical paper reference in `catalogId`. Profile metadata supplies the title. The filename-derived title is a fallback on the legacy path. Review and approval history belong to the profile entry. CLI profiles identify execution routes.

**Confirmed ownership rules.** Profile names are user-defined. CLI login belongs to the machine. The following scopes apply to persisted records and to the lists, counts, rankings and notifications derived from them.

| Scope | Record and identity | Observable behavior |
|---|---|---|
| Shared original | SHA-256 of the original PDF bytes | Two identical uploads share one retained original, including when their filenames differ. Different bytes retain distinct digests even when the user relates them to the same paper. |
| Shared catalog | Stable logical paper reference and shared bibliographic fields | Every profile can find a registered paper and compare its title and journal. A profile may link from search or import a PDF and confirm a candidate. New catalog entries and explicit Global corrections can change shared search results. |
| Profile library | Owner profile and its library entry, with source-to-paper links | Membership, main/supplement roles, accepted and rejected candidates, and confirmation state belong to the deciding profile. Searching the catalog does not enroll a paper or confirm a relationship. With the same catalog and query, another profile's private decisions cannot change candidate inclusion, order or preselection. |
| Bibliographic corrections | Paper and field, with explicit Global or This profile only scope | A local correction affects its owner. A later Global update to the same field takes display precedence, including for a profile with an older local correction. Editing the journal does not displace a local title. Keep source observations, filename fallback and corrections distinguishable. |
| Run and review | Approving profile, run and frozen input scope | Bind source digests, selected pages and execution settings at approval. Calls, responses, approvals, change sets, results, usage and benchmark records follow that owner through queueing, execution and profile switches. A later attachment or role correction cannot expand or replace approved inputs. |
| Settings and presets | Owning profile | Setup offers Global defaults or an explicit full settings-and-presets copy from a chosen profile. Copying replaces those target settings and presets. Each profile retains its paper corrections, library decisions, history, results and usage. |

**LLM-Confirmed engineering contract.** Carry separate references for source bytes, logical paper, profile library entry and approved run inputs. Validate owner and record together for history reads, writes, response replay and result lookup. A stale tab keeps its original command scope through a profile switch. A mismatched command must not write into the newly selected profile. Group benchmark queries and counters by owner before projecting them. A cross-profile CLI-change notice can direct the user to the owner for a decision. Review contents and user responses stay with the owner. The physical layout and legacy ID mapping belong to migration.

**Acceptance cases for implementation.**

1. Two profiles import identical bytes. The first accepts the file as a supplement. The second finds the shared paper and rejects that link. Verify one source copy, independent library entries and no change to either profile's decisions when revisiting the other.
2. Hold the shared catalog fixed. Correct a title locally, reject a candidate and answer a review item. The other profile's search order, confirmation indicators, review counts and results stay as before. Then publish an explicit Global title update. Both profiles see that title, and any local journal correction still applies.
3. Approve a run on page 1 of one source, link another PDF as a supplement, then switch profiles. Queued calls still use the original digest and page 1. Results, review, benchmark and usage accrue only to the approving profile. Copy its settings into the other profile and repeat the history checks.
4. Remove one profile's reference while another profile still references the original. Reopen the retained reference and its approved inputs. Verify the original digest and the other profile's decisions. The disposition of a final reference is a separate lifecycle policy.

**Last unlink and purge (approved at step 6).** A committed catalog entry with zero memberships remains discoverable. Unlink changes membership only. Cleanup must consult the committed catalog and publication receipts before treating unregistered bytes as abandoned. For an explicit H-02 purge, serialize the final dependency check with new links, batch publication and approval creation for that source. Include all catalog references, memberships, approved inputs and retained evidence. A newly acquired reference outside the approved deletion scope makes the preview stale. Test a concurrent relink and purge on the same digest, alongside an interrupted upload. Verify that each surviving reference resolves and that cleanup preserves the committed, unlinked entry.

**Title and journal revisions (approved at step 6).** Assign an internal commit order shared by Global and private edits of the same paper and field. Compare the latest applicable Global and owner-local revisions in that order. Expose only an opaque reference to the effective revision. A deliberate local edit based on the current field can supersede a Global update. If the edit was based on a superseded value, show the current value before accepting the correction. For fields shown for approval, bind the value, source and effective revision to the preview. Recheck these under the confirmation gate. A changed effective field requires a fresh preview. An edit private to another profile must not invalidate it. Keep older revisions under the existing retention and explicit deletion policy. Protect those needed by surviving approvals.

For acceptance, open a preview showing a Global title, update that title in another window and submit the old preview. A fresh preview must show the new Global value and preserve the local journal. After approval, edit the title locally. The approving profile sees its new title, another profile sees the Global title, and reopening the approval reproduces the value originally approved.

## Batch Review and registration

**Confirmed temporary restriction ([#34](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/34)).** Keep the controls and stop any selection of two or more PDFs before upload, including a main paper with its supplement. Preserve single-file import. Display these two lines exactly.

> we are currently working on batch input stability issue.<br>
> thank you for your patience.

The current API still accepts multiple files. The restriction is a UI requirement awaiting implementation. Preserve the registration contract and test it separately.

**Underlying batch workflow.** Select one or more PDFs. For each file, show the filename, available title and journal, their sources, and candidates from both the shared catalog and main papers in the same batch. Label filename-derived titles as fallbacks. Show an unknown journal as unknown. The user compares candidates and chooses to register a paper, link to a paper with a role, or exclude this file. A byte match can suggest reuse. Only the user's decision establishes the relationship. Searching the catalog directly also supports linking an existing original into the current profile.

| State or event | Required outcome |
|---|---|
| Review in progress | Pending decisions belong to the current profile and batch. Block profile switching across its app windows. A cross-profile pause notification remains visible. If a proposed parent is excluded or replaced, return its dependent rows to undecided and explain which target changed. |
| Quit or discard before submission | Warn on orderly exit and let the user stay or discard. Discard all unregistered selections and temporary inputs on exit. After a forced exit, reclaim abandoned staging on restart. The user starts again by selecting files. Preserve source files and existing registrations. |
| Final registration | Enable submission only after every row has a valid disposition. Revalidate owner, targets, dependencies and source digests together. An excluded row creates no registration. A stale target returns to review with no partial publication. |
| Submission outcome unknown | Reconcile the submitted request against a durable receipt. A committed batch is visible in full, including after restart. A failed publication leaves no visible partial batch. The receipt records a submitted operation and never restores an unfinished review. |

**LLM-Confirmed engineering contract.** Use a distinct row identity even for identical bytes. Identify final submission by owner and request ID, and bind that ID to the exact decisions and target references. Replay of the same payload returns the original receipt. Reuse of the ID with different decisions returns a conflict. A later intentional link starts a new review and request. Check existing equivalent relationships before inserting an edge. Registering the same bytes twice never duplicates the retained source.

**Approved publication design.** Stage and verify new bytes outside public reads. Publish immutable bytes with digest checks before a single SQLite transaction exposes catalog entries, owner links, decisions and the receipt. Concurrent publishers may reuse verified bytes. Every reader, including search and direct asset lookup, must consult committed references. A directory scan cannot publish a batch. After a crash, remove only unreferenced staging with no active publisher or committed reference. Verify both filesystem bytes and SQLite rows at failure boundaries.

**Acceptance.** Exercise renamed identical files in one selection, an existing paper and a same-batch parent, a rejected suggestion, a removed parent, two concurrent submissions of one request, a lost success response, an intentional later link, an invalid file, and quit before submission. Interrupt before and after the visibility transaction. For every case check the original count, visible references, owner-specific roles and receipt. Reopening after an abandoned review must offer a fresh file selection.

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
2. Disclose minority candidates under a strict majority. Minority status alone creates no review item. Every near-match still requires user judgment. The additional safeguard in [#17](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/17) remains unselected. Override help explains strict majority, arbitrary original-query-1 fallback, and their limits.
3. Preserve the accepted override order: explicit human choice first; otherwise strict majority; otherwise original query 1 when that rule is applicable and query 1 has a usable result. If query 1 is unavailable at this fallback, automatically select the first usable candidate in original call order and record the fallback basis.
4. In the accepted A/A/missing/missing/missing case, disclose overall failed output and 2/5 agreement; preserve candidates and obtain the user's choice. Do not silently apply arbitrary fallback or relabel the earlier failure as successful majority. The [Confirmed failure boundary](../design-status.md#failure-boundary-for-the-override-route--2026-12-12) generalizes this case: when usable candidates are at most half of the planned calls, even counting every non-terminal call as potentially usable, the item has an overall failed outcome and the override route makes no automatic selection. This boundary keeps rule 3's first-usable fallback reachable.
5. Every admitted candidate addition or change increments the paper's eligibility version. An isolated staging result is not yet admitted. Admission never mutates an existing approval payload or pools votes across runs without an explicit policy.

**Confirmed cohort policy (H-01).** Suspended for new runs by the [2026-12-20 decision](../design-status.md#standard-parser-pipeline--2026-12-20); it still applies to earlier runs. Count votes separately for each approved run, covered page and method. Keep reruns separate. Never pool earlier votes. The missing-query-1 fallback uses original call order.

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

**Coordinate contract (D23, Confirmed).** Use the displayed CropBox after page rotation for every protocol `bbox`. Measure in PDF points from the top-left, with x increasing rightward and y downward (C13, LLM-Confirmed). This supersedes the proposed normalized, unrotated rectangle for interchange. Preserve original page boxes, rotation, units and transforms. Convert any internal representation explicitly before comparing regions. See the [protocol decisions](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/blob/6fc5cb636bfc2ae351f8c06fae3ade16692f5b41/00_Bechmarking-History--putative/000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROTOCOLS/v0.1-draft/protocol-decisions.md) and [#39](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/39).

**Verification (2026-12-18).** Four synthetic fixtures (an offset CropBox, `/Rotate 90`, both, and a control) are in the protocol's [`SCRIPTS-without-LLM/fixtures/`](../../00_Bechmarking-History--putative/000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/SCRIPTS-without-LLM/README.md#fixtures). On all four, these cover the known markers at their designed coordinates: the app's word boxes and page render ([`cropbox_fixture_test.go`](../../internal/source/poppler/cropbox_fixture_test.go)), the protocol crop script, and the PDF.js 6.5.438 viewport (a one-off Node check of the text origins; no automated web test). **Open:** the Review outline in the browser at two viewport widths. The user deferred this check on 2026-12-18 until the screen design (#36) is applied, so #39 stays open. The existing transcription parser does not populate candidate boxes.

**LLM-Proposed text offsets.** Use Unicode code points within an immutable text version. Convert JavaScript UTF-16 offsets explicitly. Rebuild the offset map if normalization changes the text.

EV-02 must check rotated/cropped pages, ligatures, combining characters, scientific symbols, multi-column layout, OCR-only pages and bounding-box drift. No alignment threshold is selected without that evidence. Uncertain correspondence creates a review reason rather than forced alignment. A retained image/path does not prove that a model received or inspected it; record observed delivery separately.

## Conversation, naming, and handoff boundaries

An optional review-chat session has `purpose=review_chat`, paper/source scope, provider/session identity, settings, user-request references and its own history. It is separate from `purpose=processing` calls and never silently adds a processing vote or replaces the approved call count. A user message can authorize its stated conversation turn; an automatic extra processing call still requires the accepted execution approval. Suggestions from chat are proposals until recorded and approved through the appropriate workflow.

Naming records distinguish source metadata, app-proposed abbreviations/shortening, confirmed bibliographic fields, mapping version, approved file/folder names and actual paths. Preserve the established naming rules and exact scientific source text. Apply checks collision and target validity again; it must not invent an unapproved suffix or silently overwrite a target. Selecting an unknown resource name remains a user choice, not a value inferred from a filename.

Manual handoff references a selected result revision, Markdown/structured artifacts and associated source images. It records what was prepared, not that a receiving model consumed all assets. Equal human/LLM consumer priority and the three deliverable modes remain the product baseline; downstream export packaging and full reading-workflow detail remain deferred. No automatic upload or new model service is introduced by this contract.

## Remaining gates

Detailed field validators, generated language bindings and semantic fixtures belong to future implementation. EV-02 covers source/coordinate accuracy; EV-03 covers storage/schema migration; EV-04 covers crash integrity; EV-05 covers auth, stale-command handling and notification consistency. User preference H-01/H-02/H-04/H-06 remains distinct from these evidence gaps. No experiment or product code was executed to establish this contract.
