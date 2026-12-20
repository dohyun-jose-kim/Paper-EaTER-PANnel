# System design — draft 0.2

Updated: 2026-12-20.

The user delegated design review and engineering refinement, requested five status categories, and expressed a tentative preference for Go. This draft adopts the reviewed engineering core as **LLM-Confirmed**. It preserves user decisions and keeps human preferences and missing empirical evidence explicit. Application implementation and model evaluation have not started.

Read the [connection diagram — HTML](diagrams/system-connections.html) / [SVG](diagrams/system-connections.svg), [review and improvement inventory](review-improvements.md), [requirements](requirements.md), [architecture](architecture.md), [runtime specification](local-runtime-spec.md), and [shared contracts](contracts.md). The [V2.3 frontend baseline](../diagrams/app-data-flow-v2.3.html) and [companion review flow](../diagrams/review-workflow.html) remain the frontend references. Detailed screen design is deferred.

## Five statuses and separate evidence

| Status | Authority and required basis |
|---|---|
| **Confirmed** | An explicit user decision, with its original scope and source. The user's Go preference is tentative; it does not confirm the whole stack. |
| **LLM-Confirmed** | An engineering design selected by the assistant under the 2026-11-17 delegation. Record its scope, rationale, constraints, and remaining validation gates. This is not user approval, tested runtime behavior, or proof of source fidelity/security. |
| **Proposed** | A product-policy or preference proposal retained for human judgment. State the concrete alternatives and their consequence. Do not decide it merely to increase the status count. |
| **LLM-Proposed** | A concrete assistant candidate for a previously incomplete detail. Evidence or a human choice is still needed before engineering acceptance. |
| **Unresolved** | No adequate answer or observation exists yet. Name the missing fact, affected capability, and required evidence or decision. |

These categories identify authority and design maturity. They are not measured confidence scores. Keep implementation evidence as a separate field: documented capability, design-reviewed contract, or executed verification. The December 12 evidence run partially observed all seven gates. Full acceptance remains open. Existing **provisionally accepted** and **deferred** qualifications remain attached to their original decisions. The complete historical six-stage workflow is not promoted as a package.

## Confirmed constraints carried forward

[Requirements](requirements.md) traces the accepted baseline to [design status](../design-status.md). It includes local macOS/browser and English UI, the Bash routes `claude`, `codex` and `agy`, approved 1/3/5 independent calls, source fidelity, structured comparison, item responses, final Yes/No, explicit override, failure disclosure, manual output deletion, and separate processing/review/Apply history.

The review also restores missing traceability: edited-content inclusion/exclusion and effective rerun scope; naming/bibliographic decisions; mandatory figure inspection and override help; optional review conversation; one configured workspace root and ABOUT/setup; equal human/LLM consumer priority; manual handoff and the three deliverable modes. Restoring these records does not add new user requirements or mandate implementation of every future mode now.

## Promotion ledger — engineering core

P identifiers are stable references inherited from draft 0.1. Their prefix no longer describes their current status. All eight cores below move from Proposed to LLM-Confirmed under the user's delegation. Each promotion has a bounded claim and an explicit residual gate.

| ID | LLM-Confirmed selection and reason | Boundary that is not promoted |
|---|---|---|
| P-01 | TypeScript + React + Vite for application-specific review views. Keep presentation state separate from durable backend state. | Detailed layout, modal choice, and summary wording remain H-04. Runtime/browser behavior needs EV-05/EV-06. |
| P-02 | One Go backend with internal modules and Go CLI adapters. Centralize scheduling and canonical state publication. This follows the user's tentative Go preference. | A final user language endorsement is not claimed. CLI capability remains EV-01. |
| P-03 | Loopback HTTP JSON commands and authenticated fetch-based SSE. Stable command IDs, version conflicts, epoch/cursor resync, and authoritative acknowledgements define consistency. | Transport/reconnect and authentication tests remain EV-05. |
| P-04 | Independent provider sessions and separate staging for each approved call; immutable input/profile manifests and fail-closed capability checks. | Exact route profiles are LLM-Proposed. Staging or process separation does not prove isolation; EV-01 is required. |
| P-05 | SQLite owns operational queue/lease/session facts; paper files own source/results/decisions/outcomes. Only derived indexes are rebuildable. | Preferred driver is LLM-Proposed; build, backup, and durability evidence remain EV-03/EV-04. |
| P-06 | Version-bound immutable approval; explicit Apply phases; staged revision/internal names, external naming operations, active pointer publication last, then durable outcome. | Files/DB/renames are not one atomic transaction. Empirical recovery evidence remains EV-04; destructive repair choices remain H-02. |
| P-07 | Protected loopback API/assets, scoped backend file access, untrusted-content rendering rules, and CLI-owned credentials. | No sandbox or confidentiality guarantee is inferred. Actual enforcement is EV-01/EV-05; encryption policy remains H-06. |
| P-08 | Embed built frontend assets in the Go executable; PDF.js displays source. Use Modern Web Guidance as a targeted implementation reference. | Extraction is a separate LLM-Proposed pipeline. Distribution/support and its verification remain H-03/EV-06. No guidance skill was installed. |

Further LLM-Confirmed contracts address response concurrency, schema identity, durable event acknowledgement, naming authority, review-chat scope, job/termination state, backup/migration, and deletion bookkeeping. They are specified in [contracts](contracts.md), [architecture](architecture.md), and [runtime](local-runtime-spec.md), with review findings in [R-01–R-22](review-improvements.md).

## Previously unresolved areas — concrete answers now available

The U identifiers preserve draft 0.1 traceability. Each domain is split into a design answer and its remaining human/evidence boundary. No domain is declared experimentally solved.

| Former area | Advanced design answer | Remaining boundary |
|---|---|---|
| U-01: CLI integration | LLM-Confirmed adapter, profile, input, result, and cancellation contracts; LLM-Proposed route-specific launch profiles. | EV-01: actual allowed/forbidden access, delivery, cancellation, and provider-session behavior. |
| U-02: extraction/OCR | LLM-Proposed Poppler native text/layout and rendering, with conditional Tesseract sidecars. LLM-Confirmed separation of original evidence, raw extraction, and normalized comparison views. | EV-02: coordinate transforms, layout/notation/table/equation fidelity, actual model input delivery. |
| U-03: SQLite/build | LLM-Proposed modernc.org/sqlite as first driver candidate, with a CGO alternative. LLM-Confirmed dedicated writer, connection settings, schema/version checks, and migration boundary. | EV-03: exact pinned dependency/build, backup API, migration, cancellation and effective PRAGMAs. |
| U-04: recovery | LLM-Confirmed phase/reconciliation, backup, migration and tombstone protocols. Restore/replay cannot authorize a new model call or arbitrary current-document writes. | EV-04: Darwin crash/directory durability, partial rename, disk exhaustion, and restore; H-02: destructive repair/deletion choices. |
| U-05: voting edge cases | Confirmed independent cohorts per run, page and method. Keep original call order, the planned denominator, failure disclosure and human selections. | Verify equivalence and alignment against fixtures under EV-02. |
| U-06: distribution | LLM-Proposed executable/launcher package and browser compatibility profile; LLM-Confirmed local path/credential/cache and version-manifest contracts. | H-03: browser, installation and lifecycle choices; EV-06: signed package, supported versions, dependency/license inventory. |
| U-07: resources | LLM-Confirmed bounded queue, pipe draining, backpressure and observable overflow; LLM-Proposed conservative configurable initial limits. | EV-07: measured resource/usage/timeout behavior; H-05: account and user-facing defaults. |

## User decisions — 2026-12-12

This table includes the [December 13 decisions](../design-status.md#user-decisions-on-open-items--2026-12-13) and the December 17 [UX decisions](../design-status.md#frontend-and-launcher-decisions). The dates of the original decisions remain in the linked record.

| Area | Current decision and remaining scope |
|---|---|
| H-01 · Voting | When the approved override reaches the query-1 fallback and query 1 has no usable candidate, automatically select the first usable candidate in original call order. Preserve the fallback warning, provenance, failure disclosure, explicit human choice, and the no-candidate path. [Failure boundary](../design-status.md#failure-boundary-for-the-override-route--2026-12-12): usable candidates at most half of the planned calls is an overall failed outcome; the override route then requires a user decision. [Equivalence](../design-status.md#candidate-equivalence-near-match-review-and-judgment-log--2026-12-12): exact matches count automatically; a near-match at or above the review threshold (initially 99.80%) needs a user `same` judgment every time, logged for threshold calibration. A rerun cannot inherit votes from earlier runs. |
| H-02 · Recovery and deletion | **Confirmed.** Offer continuation only when the approval, base and remaining operations match. Otherwise request fresh approval. Rollback moves the current pointer and retains revisions. Show dependents before moving items to Trash. Use Time Machine and check consistency after restore. The 30-day retention period is LLM-Proposed. |
| H-03 · Platform | Target and test the user's current Mac: macOS 27.2.1, Apple M5 Pro (arm64). Other OS and CPU configurations are outside the current test scope. Supported browser: Chrome. Development uses a terminal command or the macOS app bundle. When processing runs, quit always asks with no preselected choice: Stop and quit (orderly, with Force quit now if it takes long), Keep running in background, or Don't quit, on every path; logout, restart and shutdown stop in order without asking. A small native launcher adds a menu bar and Dock spine panel; the current Dashboard opens in Chrome. The [December 17 design](../design-status.md#frontend-and-launcher-decisions) adds a native Dashboard window alongside the existing panel ([quit route](../design-status.md#quit-route-and-spine-panel--2026-12-12)). The update method remains open. See the [decision record](../design-status.md#platform-and-execution-defaults--2026-12-12). |
| H-04 · Screens | **Confirmed.** Preserve V2.3, three-pane Review and explicit Yes/No. Use the shared grid, cover page and linked Dashboard in the [UX decisions](../design-status.md#frontend-and-launcher-decisions). Detailed controls remain open. |
| H-05 · Execution | Use local Bash terminal commands `claude`, `codex` and `agy`. Exclude direct model-provider API integration from the current design. Apply the [account and quota policy](local-runtime-spec.md#h-05-account-and-quota-policy): CLI-owned credentials, change detection before dispatch, per-CLI call limits within a user profile, and a hold on new calls after quota exhaustion. Since 2026-12-13, "account" means a [user profile](../design-status.md#user-profile-account--2026-12-13). Defaults: CLI `codex`; pinned per-CLI models `gpt-6.1-terra` (`codex`, effort `medium`), `claude-sonnet-5-5` (`claude`, effort `medium`) and `gemini-4-neon-medium` (`agy`); since 2026-12-20, `gpt-6.3-astra` (effort `medium`) for `codex` whole-paper calls ([decision](../design-status.md#whole-paper-call-default-for-codex--2026-12-20)); concurrency 1, no automatic wait limit with repeated notifications, and daily per-account accounting reset at local midnight ([decision record](../design-status.md#platform-and-execution-defaults--2026-12-12)). Notification timing and the per-account call-limit value wait for EV-07 measurement. CLI capabilities require verification. See [issue #16](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/16). |
| H-06 · Encryption | **Confirmed.** Use OS protection, a `0700` data root and a first-run FileVault check. Warn once and continue if FileVault is off. Exports remain plain Markdown. Backup and sync protection depend on OS settings. |

## Unresolved empirical gates

| ID | Evidence still required | What a design promotion does not prove |
|---|---|---|
| EV-01 | Version-specific CLI isolation, input delivery, cancellation, session/resume, and output fixtures. | No supported CLI execution profile is release-verified. |
| EV-02 | Scientific source fixtures for text/line breaks/notation, layout, figures/captions, tables/equations, transforms, and model delivery. | No extractor, alignment threshold, or fidelity guarantee is verified. |
| EV-03 | Pinned Go/SQLite driver builds, connection settings, migrations, backup and cancellation tests. | No database/runtime dependency set is installed or validated by this design. |
| EV-04 | Crash-point matrix, torn records, directory sync, partial rename, external edits, disk full, backup/restore and deletion tests. | No global atomicity or durability guarantee is established. |
| EV-05 | Browser auth/bootstrap, untrusted content, path access, multi-tab conflicts, snapshot/SSE resync, and accessibility fixtures. | The HTML diagrams and documented primitives are not a security or UI behavior test. |
| EV-06 | Installation/update/signing, dependency notices, minimum OS/architecture/browser support, and startup fixtures. | A candidate package is not a distributable verified release. |
| EV-07 | Representative sizes, memory/disk/latency, concurrency/cancellation, usage and account entitlement observations. | Proposed numeric defaults are not benchmark results or verified cost estimates. |

The [2026-12-12 evidence run](../design-status.md#evidence-run-ev-01ev-07--2026-12-12) moved every gate to Partially observed on one Mac with three fixture papers. The table lists what each gate still requires in full.

## Authority, scope, and validation

[Design status](../design-status.md#delegated-system-design-review--2026-11-17) records the delegation and promotion boundaries. [Open design](../open-design.md#current-handoff) tracks H-01–H-06 and EV-01–EV-07. Detailed documents implement the design decisions; they do not invent user approvals.

The [review ledger](review-improvements.md) records what changed and what remains. Static artifact checks cover links, SVG consistency/geometry, and viewer syntax. Browser interaction remains unverified because local HTML navigation was previously blocked by browser URL policy. No model evaluations, product implementation, database creation, package installation, or push is included in this revision. The user subsequently authorized a local checkpoint commit.
