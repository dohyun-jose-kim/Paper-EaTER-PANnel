# System design review and improvements — 2026-11-17

Review baseline: commit `1b725d3`, system design draft 0.1. Scope: design documents and diagrams, not product implementation or model evaluation.

The user delegated a full review, requested all justified design improvements, introduced Confirmed / LLM-Confirmed / Proposed / LLM-Proposed / Unresolved, and expressed a tentative preference for Go. Existing user decisions retain their authority. LLM acceptance concerns engineering design; it does not assert a tested implementation.

## Completed review inventory, before remediation

The following inventory was completed before editing the design specifications. It combines requirements, architecture, runtime, persistence, and browser-boundary review. The target status below is a remediation target, not a claim that a check has already passed.

| ID | Finding in draft 0.1 | Planned correction | Target status / residual boundary |
|---|---|---|---|
| R-01 | A single Proposed category mixes engineering choices, user policy, and missing empirical evidence. | Define all five requested statuses and separate implementation evidence from decision authority. | LLM-Confirmed status contract; Confirmed delegation. |
| R-02 | Core stack and component choices remain blanket-open despite a reviewable rationale. | Adopt scoped P-01–P-08 engineering decisions. Record Go as the user's tentative preference and the LLM-selected backend baseline. | LLM-Confirmed core; no final user stack approval. |
| R-03 | Requirements omit existing edited-content rerun, naming/bibliography, help, conversation, and handoff constraints. | Restore traceability to the existing decision record without creating new product requirements. | Confirmed requirements; LLM-Confirmed ownership. |
| R-04 | Normal review eligibility and override provenance are not a complete executable design contract. | Separate pending reasons, inspection, explicit response, override basis, approval, and actual application. Preserve majority/query-1 boundaries and human choice. | LLM-Confirmed record/gate contract; human policy proposals remain Proposed. |
| R-05 | IDs, schema versions, event ordering, references, and API freshness fields are underspecified. | Add a shared contract specification with typed identities, immutable digests, ordered events, and explicit coordinate/offset conventions. | LLM-Confirmed common contract; coordinate transform candidate LLM-Proposed. |
| R-06 | PDF extraction/OCR remains only a question. | Specify a candidate Poppler/native-text plus conditional Tesseract sidecar pipeline; preserve original and raw text. | LLM-Proposed; source fidelity and delivery tests remain Unresolved. |
| R-07 | SQLite driver and dependency strategy have no preferred candidate. | Propose modernc.org/sqlite first, retain a CGO alternative, and define version/pin and capability evidence. | LLM-Proposed driver; exact verified build remains Unresolved. |
| R-08 | A single backend is confused with serialized SQLite connection ownership. | Specify a dedicated writer connection, per-connection settings, short transactions, and separate file authority. | LLM-Confirmed; driver/durability tests outstanding. |
| R-09 | Responses can overwrite newer selections from another tab; previews can become stale. | Add response-version compare-and-set, per-paper serialization, immutable approval fingerprints, and conflict outcomes. | LLM-Confirmed. |
| R-10 | JSONL corruption and lost acknowledgements lack a recovery contract. | Order payload/event/ack/index writes; persist command identity; preserve and quarantine torn tails; stop on middle corruption. | LLM-Confirmed; crash evidence outstanding. |
| R-11 | Runtime and revision notes imply different content/rename publication orders. | Define Apply phases, stage internal names, complete external naming first, publish the active pointer last, then record completion. | LLM-Confirmed protocol; no cross-store atomicity claim. |
| R-12 | No-content-change completion and exact protection release are unspecified. | Record no-change completion separately, preview any provenance write, and release protection only after a durable terminal outcome. | LLM-Confirmed; UI wording remains human review. |
| R-13 | A durable queue does not prove a CLI was launched exactly once. | Add durable dispatching state, launch observations, and execution_unknown after ambiguous interruption. | LLM-Confirmed; no automatic duplicate call. |
| R-14 | Browser close, shutdown, restart, and single-instance ownership lack concrete mechanisms. | Separate lifetimes, pause new dispatch on shutdown, reconcile before restart, and use process-held ownership rather than PID alone. | LLM-Confirmed protocol; timing profile LLM-Proposed. |
| R-15 | SSE replay lacks an epoch, atomic snapshot boundary, and slow-client policy. | Add epoch/sequence cursors, commit-before-notify, snapshot resync, and bounded replay. | LLM-Confirmed; numerical limits LLM-Proposed. |
| R-16 | Loopback authentication, untrusted content rendering, and path controls are incomplete. | Specify bootstrap and protected fetch/SSE, exact request origin/host checks, restricted asset rendering, and root-scoped backend file access. | LLM-Confirmed boundaries; browser/security fixtures Unresolved. |
| R-17 | CLI launch profiles are assumed rather than versioned and capability-gated. | Freeze profile/input manifests; require fail-closed preflight; separate process failure, missing output, invalid structure, and content disagreement. | LLM-Confirmed contract; exact profiles LLM-Proposed. |
| R-18 | Backup does not define a consistent point across operational DB and paper history. | Add a publication barrier, DB snapshot, paper watermarks and checksums, separate restore target, and interrupted-job reconciliation. | LLM-Confirmed protocol; restore tests outstanding. |
| R-19 | Migration and manual deletion could invalidate retained references or recreate deleted index entries. | Add maintenance-gated migration, version checks, deletion intents/tombstones, and missing-reference handling. | LLM-Confirmed mechanics; destructive dependency policy Proposed. |
| R-20 | Queue, pipes, retry, timeout, and buffer bounds lack actionable defaults. | Separate bounded mechanisms from a conservative configurable initial profile and measured limits. | LLM-Confirmed mechanisms; initial profile LLM-Proposed; measurements Unresolved. |
| R-21 | Packaging and browser support have no concrete candidate; user preferences are mixed with engineering evidence. | Propose an executable/launcher package and browser support policy, retaining human OS/support, startup, encryption, and recovery preferences. | LLM-Proposed technical package; human policy Proposed; evidence Unresolved. |
| R-22 | Diagrams and entry documents cannot communicate the new authority model or residual gates. | Update the five-state legend, cross-document references, promotion ledger, human decisions, and evidence gates. Preserve V2.3 geometry. | LLM-Confirmed artifact consistency after validation. |

## Remediation outcome

All 22 findings now have a design correction or a concrete candidate with an explicit remaining boundary. The eight P-01–P-08 engineering cores are LLM-Confirmed. This count refers to scoped design decisions, not eight tested components. Existing Confirmed user requirements retain their scope; no human policy is promoted by count alone.

| ID | Recorded improvement | Remaining boundary |
|---|---|---|
| R-01 | [Overview](README.md) defines the five authority statuses separately from verification evidence. Stable P/U IDs remain traceable. | No design status implies an executed test. |
| R-02 | [Promotion ledger](README.md#promotion-ledger--engineering-core) adopts all eight scoped engineering cores with rationale. | Go remains a tentative user preference; H/EV boundaries remain explicit. |
| R-03 | [Requirements](requirements.md) restores the missing accepted constraints and traces them to existing decisions. | Deferred product modes and screen detail remain deferred. |
| R-04 | [Review facts](contracts.md#independent-review-facts-and-eligibility) separate processing, normal review, override, approval and Apply. Normal final completion requires the applicable completion dimensions together. | Processing failure is retained after human selection; aggregate UI wording remains H-04. |
| R-05 | [Shared contracts](contracts.md) define identity, immutable bytes/digests, versioned records, typed absence, source references and command envelopes. | Exact validator pins and coordinate fidelity need EV-02/EV-03/EV-05. |
| R-06 | [PDF pipeline](local-runtime-spec.md#pdf-display-and-extraction-boundary) proposes Poppler native text/layout plus conditional Tesseract sidecars. | Candidate only; scientific fidelity and delivery remain EV-02. |
| R-07 | [Runtime specification](local-runtime-spec.md) selects modernc.org/sqlite as the first driver candidate and retains a CGO alternative. | Exact compatible pins, build and backup behavior remain EV-03. |
| R-08 | [Storage contract](local-runtime-spec.md) specifies a dedicated physical writer, per-connection settings/readback and short transactions. | Database properties remain untested under EV-03/EV-04. |
| R-09 | [Concurrency protocol](architecture.md#review-concurrency-and-approval-freshness) adds compare-and-set responses, eligibility versions, immutable previews and the serialized Apply gate. | Browser/concurrency and crash fixtures remain EV-04/EV-05. |
| R-10 | [Durable history](architecture.md#authority-durable-saves-and-event-recovery) orders authority writes before acknowledgement. Durable dedup precedes version checks; index and notifications are independent. Damaged event bytes are preserved. | Torn-record, lost-ack and replay tests remain EV-04/EV-05. |
| R-11 | [Apply phases](architecture.md#apply-phases-and-protection-release) unify staging, external naming, pointer-last publication and terminal recording. Root renaming requires safe job/input preconditions. | No global transaction claim; recovery evidence remains EV-04 and destructive choices H-02. |
| R-12 | [Apply phases](architecture.md#apply-phases-and-protection-release) distinguish no-content-change from metadata writes. Protection releases only after durable completion; failure retains protection. | Exact labels remain H-04; crash tests remain EV-04. |
| R-13 | [Dispatch protocol](architecture.md#dispatch-crash-uncertainty-and-termination) records dispatch intent before spawn and preserves execution uncertainty after ambiguous interruption. | No exactly-once external-call claim; actual observations require EV-01/EV-04. |
| R-14 | [Lifecycle protocol](architecture.md#dispatch-crash-uncertainty-and-termination) separates browser, backend and CLI lifetimes; restart requires reconciliation and explicit continuation. Process-held ownership replaces PID-only inference. | Timing/profile evidence and quit preferences remain EV-01/EV-07 and H-03/H-05. |
| R-15 | [Notification contracts](contracts.md#command-and-notification-envelopes) define epoch/sequence cursors, consistent snapshot boundaries, bounded replay and resync. | Exact measured bounds and browser behavior remain EV-05/EV-07. |
| R-16 | [Browser boundary](architecture.md) specifies bootstrap redemption, bearer-authenticated fetch/SSE/assets, origin/host checks, restricted rendering and root-scoped reads. | Enforcement remains EV-01/EV-05; encryption expectations remain H-06. |
| R-17 | [CLI profiles](local-runtime-spec.md#versioned-route-profile-candidates) now have explicit candidates, immutable manifests, pre-dispatch drift checks and a verified-capability gate. | No profile is release-verified; EV-01 remains. |
| R-18 | [Backup protocol](local-runtime-spec.md#backup-migration-and-publication) holds a publication/dispatch barrier through the consistent copy and validated manifest. All restored nonterminal jobs retain execution uncertainty. | Restore evidence remains EV-04; backup destination remains H-02. |
| R-19 | [Storage lifecycle](local-runtime-spec.md#backup-migration-and-publication) defines migration maintenance, exact deletion intent, observed removal/tombstones and interrupted-operation reconciliation. | No automatic cascade, rollback or pruning; destructive scope remains H-02. |
| R-20 | [Runtime profiles](local-runtime-spec.md) define bounded collectors/queues and a configurable conservative first profile, including concurrency 1 and no automatic replacement calls. | Numeric defaults are LLM-Proposed; measurements remain EV-07 and preferences H-05. |
| R-21 | [Distribution candidates](local-runtime-spec.md) specify the executable/launcher direction and explicit dependency/version inventory. | Install/support/startup choices remain H-03, encryption H-06 and release evidence EV-06. |
| R-22 | [Connection diagram](diagrams/system-connections.html), root decision/tracker documents and entry links now use draft 0.2 and the five statuses. V2.3 frontend geometry is preserved. | Static artifact validation does not verify browser or application behavior. |

The second, cross-document review also corrected lost-ack retry ordering, the exact first-mutation gate, backup/dispatch fencing, restored queued-job uncertainty, root-rename input stability, pre-launch profile drift, deletion tombstones and controlled inspection of externally changed bytes. These refinements are included in the rows above, not counted as separate completed runtime features.

## Remaining human choices and empirical work

[H-01–H-06](README.md#human-decisions-intentionally-retained) retain voting/fallback, destructive recovery/deletion, support and lifecycle preferences, deferred screen detail, account/default preferences, and encryption expectations. [EV-01–EV-07](README.md#unresolved-empirical-gates) identify the required execution evidence. A concrete LLM-Proposed candidate is now available for each U area where sufficient design information exists. The remaining Unresolved entries identify observations or user expectations that documentation cannot supply.

## Artifact validation

Static validation passed for local document links/anchors, SVG XML/IDs/references, three embedded/standalone SVG pairs, HTML IDs, viewer JavaScript syntax, illustrative JSON parsing, and diff whitespace. The pre-existing optional sibling-project README is absent and remains an explicit link-check exception.

V2.3 overview/wireframe SVG content and the detailed review-flow artifact match commit `1b725d3`. Only the V2.3 HTML's surrounding status text and current-system links changed. The system connection diagram now carries five statuses and the candidate source-preparation input path. Its full static render and detailed crop were inspected for label fit and connector clarity.

Browser interaction remains unverified: local HTML navigation was previously blocked by browser URL policy. Static rendering does not verify zoom, downloads, application behavior, or security. No product code, database creation, dependency installation, model call or push was performed. The user subsequently authorized a local checkpoint commit of these design artifacts. Runtime, database, source-fidelity, CLI-isolation and browser-interaction evidence gates remain Unresolved.
