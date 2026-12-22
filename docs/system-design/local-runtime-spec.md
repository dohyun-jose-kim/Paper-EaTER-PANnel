# Local runtime specification — design draft 0.2

Current execution scope (2026-12-12): use local Bash entry points `claude`, `codex` and `agy`. Direct model-provider APIs are outside scope. The `agy` invocation profile still requires characterization. Target the current Mac for runtime validation. See the [decision tracker](../open-design.md#user-decisions--2026-12-12).


Updated: 2026-12-20.

Scope: system design only. This document creates no application runtime, database, user data, or model evaluation. The V2.3 frontend planning baseline remains unchanged.

| Status | Meaning in this document |
|---|---|
| **Confirmed** | A user-approved requirement or decision. Technical documentation and local help are evidence, not user approval. |
| **LLM-Confirmed** | An engineering design choice accepted by the agent under the delegated design review. It is not an implementation or verification result. |
| **Proposed** | A human policy or preference awaiting user judgment. |
| **LLM-Proposed** | A concrete agent candidate that still needs evidence or a choice. |
| **Unresolved** | A necessary answer or observation is still missing. |

The [system-design README](README.md) owns the shared status legend and evidence gates. Accepted product decisions remain authoritative in [design-status.md](../design-status.md). See [requirements](requirements.md), [architecture](architecture.md), and the canonical [data and interface contracts](contracts.md). The recorded [review inventory](review-improvements.md) precedes this revision. Earlier provisional decisions retain their qualification; this draft does not approve the entire six-stage workflow.

The user has expressed a tentative preference for Go. P-02 is now **LLM-Confirmed** as the working engineering design; this does not turn that preference into final user confirmation. P-01–P-08 core choices below are LLM-Confirmed. Their implementation evidence and candidate dependencies have separate statuses.

## Existing baseline and open technology choices

**Confirmed product constraints:** local macOS app with browser and native views, English interface, the selected Bash routes `claude`, `codex` and `agy`, source preservation, and explicit approval before current-document Apply. Sources: [confirmed requirements](../design-status.md#decisions-confirmed-on-2026-11-14), [access preference](../design-status.md#access-preference), and [review lock](../design-status.md#confirmed-single-instance-execution-and-review-lock).

| Design ID | Concrete runtime design | Status and boundary |
|---|---|---|
| P-01 | TypeScript + React UI, built with Vite into static assets. | **LLM-Confirmed.** Build-time tooling does not imply a Node.js runtime on the user's machine. See the [UX decisions](../design-status.md#frontend-and-launcher-decisions) for screen requirements. |
| P-02 | Go backend with internal Go adapters that launch the selected CLIs as subprocesses. | **LLM-Confirmed.** No additional Python runtime, separate SDK language, or desktop shell is required by this draft. |
| P-03 | Backend serves the UI and loopback HTTP JSON APIs; SSE carries progress events. | **LLM-Confirmed.** See [architecture](architecture.md) for connection and event contracts. |
| P-04 | One subprocess and staging area per approved independent call. | **LLM-Confirmed.** Working directories do not prove filesystem isolation; versioned launch profiles remain LLM-Proposed; execution evidence is EV-01. |
| P-05 | SQLite owns app operational state and derived indexes; paper files own domain history. | **LLM-Confirmed.** The whole database is not disposable. The driver candidate and build evidence are specified below. |
| P-06 | Frozen approval preview, staged current revisions, and an Apply intent. | **LLM-Confirmed.** No cross-store atomicity guarantee is claimed. See the persistence sequence below. |
| P-07 | Loopback token, Origin and path checks, and CLI-managed authentication. | **LLM-Confirmed.** Provider credentials stay outside paper files and diagnostics. |
| P-08 | Embed built frontend assets in the Go binary; use PDF.js for source display. | **LLM-Confirmed.** Extraction/OCR and release packaging candidates remain LLM-Proposed. |

The comparison of LibreChat and assistant-ui remains recorded in [technology candidates](../design-status.md#technology-candidates). Optional assistant-ui can support later conversation controls; it is not a foundation requirement. LibreChat remains a whole-application alternative, not an assumed drop-in component of this stack.

### Stack rationale and alternatives — 2026-11-16

Historical rationale retained from 2026-11-16. P-01/P-02/P-08 are now LLM-Confirmed engineering choices under the 2026-11-17 delegation. Alternatives remain documented for reconsideration. No framework, package, skill, or runtime was installed for this review.

| Layer | LLM-Confirmed responsibility | Boundary |
|---|---|---|
| Frontend: TypeScript / React | Display source/candidates, collect item responses, show the final approval scope and separate processing/review/Apply outcomes. | Browser code sends commands and displays acknowledged state. React state is not the durable review record. |
| Backend: Go | Own approved execution plans, scheduling, canonical file publication, SQLite operational state, review persistence, Apply, and recovery. | Runs locally. Browser lifetime and job lifetime are separate. The language does not supply approval or recovery guarantees. |
| CLI wrapper: Go adapters inside the backend | Translate an approved call request into route-specific arguments, input, environment, and permissions. Collect events, output, errors, and cancellation observations. | Not a third application or a separate language requirement. Each selected CLI runs as an external subprocess. The wrapper does not decide scientific correctness or grant Apply approval. |

Example: selecting candidate A sends a frontend command to the backend, which durably records the response. This does not require a model call or modify current content. An approved rerun instead reaches the scheduler and CLI adapter, then returns separate candidates. Final Yes authorizes the shown change set; the backend Apply module records actual application outcomes.

TypeScript is the source language, React is the UI library, and Vite is the build tool. Browser execution uses the built JavaScript/CSS/HTML. TypeScript provides static checking, not runtime validation of external JSON. The React choice is motivated by component/state coordination across source, candidate, selection, and confirmation views, plus the optional assistant-ui conversation path. These are design judgments, not evidence that other UI libraries cannot implement the workflow. See [TypeScript](https://www.typescriptlang.org/docs/handbook/intro.html), [React build-tool guidance](https://react.dev/learn/build-a-react-app-from-scratch), and [assistant-ui custom runtime](https://www.assistant-ui.com/docs/runtimes/custom/overview).

React's documentation generally favors frameworks for common application concerns. A Vite client application leaves routing, data fetching, and state synchronization to us. The local browser application currently has no established server-rendering or public-search requirement. The agent therefore selects a static frontend with a separately owned local backend. It does not remove the need to design reconnection, loading, errors, accessibility, or runtime schema validation. [Vite builds](https://vite.dev/guide/build) produce static assets; their build toolchain need not be the installed application's server runtime.

Go is selected at the LLM-Confirmed design level because the current backend primarily coordinates external calls and local state, and because [Go embed](https://pkg.go.dev/embed) supports including built UI assets in the executable. [Go os/exec](https://pkg.go.dev/os/exec) supplies subprocess primitives. This is a packaging and maintenance judgment, not a measured performance advantage. Go still requires a TypeScript/Go contract, a selected SQLite driver, tested shutdown behavior, and any CLI/PDF dependencies. A single application binary does not mean a dependency-free installation. Command cancellation does not automatically terminate every descendant or enforce a sandbox.

| Backend alternative, retaining the browser UI | When it becomes attractive | Cost or evidence to examine |
|---|---|---|
| Go — current P-02 design | Executable-centered local distribution and explicit backend ownership receive priority, and maintaining Go is acceptable. | Two languages/toolchains; JSON contract synchronization; SQLite build and process-lifecycle verification. |
| TypeScript / Node.js — closest alternative | One implementation language and frequent coordinated UI/workflow changes receive priority. Shared types can reduce duplicated declarations. | Runtime validation remains necessary. Packaging, native dependencies, durable jobs, and shutdown still need design. Node supports asynchronous CLI processes and single-executable packaging; user-installed Node is not an unavoidable requirement. |
| Python | An evaluated Python PDF/OCR library becomes central to source preparation, or Python maintenance expertise provides a concrete advantage. | Extraction fidelity remains EV-02. Interpreter/native-library packaging and per-platform verification remain necessary; they can be bundled rather than imposed on users. |
| Rust | Native components or team expertise justify it within the required local application. | Ownership/memory safety does not implement CLI isolation or Apply recovery. Current requirements do not demonstrate a need for this additional design/maintenance commitment. |

Primary capability references: [Node child processes](https://nodejs.org/api/child_process.html), [Node single-executable applications](https://nodejs.org/api/single-executable-applications.html), [PyInstaller operating model](https://pyinstaller.org/en/stable/operating-mode.html), and [Rust ownership](https://doc.rust-lang.org/book/ch04-00-understanding-ownership.html). Relative development effort and suitability above are our inferences. No project benchmark or packaging test was run.

Frontend alternatives are a separate decision. Vue or Svelte can be assessed against the same review requirements; React is not mandated by Go or by Modern Web Guidance. [Vue](https://vuejs.org/guide/introduction.html) and [Svelte](https://svelte.dev/docs/svelte/overview) document component-based UI development. No alternative prototype has been compared. The retained assistant-ui candidate can be used for a conversation component. [LibreChat](https://www.librechat.ai/docs/local) is a complete self-hosted application with its own services and deployment assumptions. Adopting it would change more than the UI library. A desktop shell is another independent decision; the browser baseline does not require one.

### Modern Web Guidance applicability — 2026-11-16

The user supplied [GoogleChrome/modern-web-guidance-src](https://github.com/GoogleChrome/modern-web-guidance-src). It is the source repository for authoring and evaluating coding-agent guidance. The consumption repository is [GoogleChrome/modern-web-guidance](https://github.com/GoogleChrome/modern-web-guidance). Treat it as a frontend development reference, not an application framework, backend choice, or runtime dependency. Its authoring environment is not a requirement for app users.

**LLM-Confirmed reference use:** consult relevant browser-platform guides when detailed screen implementation is authorized. The guidance can inform React-generated HTML/CSS/browser behavior. Adapt examples to React lifecycle and DOM ownership. It does not define React application state, CLI permissions, storage authority, or Apply recovery.

| Project use | Relevant guide | Limit |
|---|---|---|
| Source/candidate panels | [Size-aware styling](https://github.com/GoogleChrome/modern-web-guidance/blob/main/skills/modern-web-guidance/guides/css/size-aware-styling.md) | Container-based layout can preserve the V2.3 information structure; it does not select a new screen layout. |
| Candidate/source differences | [Highlight text ranges](https://github.com/GoogleChrome/modern-web-guidance/blob/main/skills/modern-web-guidance/guides/ui-behaviors/highlight-text-ranges.md) | A visual highlight does not supply source alignment or an accessible semantic review state. |
| Final confirmation | [Dialog](https://github.com/GoogleChrome/modern-web-guidance/blob/main/skills/modern-web-guidance/guides/ui-components/dialog.md) | Modal use remains unselected. Only explicit Yes can issue approval; dismissal or stale return values must not do so. |
| Rename and review input | [IME-safe Enter submission](https://github.com/GoogleChrome/modern-web-guidance/blob/main/skills/modern-web-guidance/guides/forms/ime-safe-enter-submit.md) | English UI does not imply English-only user input. Avoid submission while composition is active. |
| Job and review status | [Progress](https://github.com/GoogleChrome/modern-web-guidance/blob/main/skills/modern-web-guidance/guides/ui-components/progress.md) | Domain rules still distinguish processing, review, and successful Apply. |
| Large review collections | [Break up long tasks](https://github.com/GoogleChrome/modern-web-guidance/blob/main/skills/modern-web-guidance/guides/performance/break-up-long-tasks.md) | Frontend responsiveness and model-call concurrency are separate concerns. |

The guidance uses Baseline Widely available by default and supports fallbacks for less widely available features. Resolve the user support scope and verify the browser/version matrix under EV-06. macOS alone does not establish Safari/Chrome equivalence. See the [official compatibility policy](https://developer.chrome.com/blog/cross-browser-by-default). Built-in AI guidance does not change the selected CLI routes. Upstream evaluations do not validate this application's source fidelity, accessibility, or recovery. Installation and adoption as a project skill have not occurred.

## Local inventory

**LLM-Confirmed path authority:** use the locations below for the non-sandboxed local application design. Resolve the user Library directory through platform-aware APIs rather than assuming a particular home path. One configured workspace root contains the user-selected paper directories; the app does not move them into app support storage. These are design paths, not newly created files.

| Location or category | LLM-Confirmed content and ownership |
|---|---|
| Application binary | Go backend with embedded static frontend. A small native launcher starts the backend, opens the local browser, shows the menu bar and Dock spine panel, and handles quit events ([quit route](../design-status.md#quit-route-and-spine-panel--2026-12-12)). Implemented as a Swift launcher (`CFBundleExecutable`) that runs the Go backend as a child with `-launcher`; see the [implementation record](../design-status.md#launcher-integration--2026-12-12). Distribution and installation profile remain LLM-Proposed. |
| User-installed CLI tools | Discover `claude`, `codex` and `agy` by configured binary path or PATH. The `agy` invocation and non-secret account metadata still require verification. Availability is checked without reading credentials. |
| `~/Library/Application Support/Paper-EaTER-PANnel/settings.json` | Versioned app preferences, one configured workspace root, CLI paths, and non-secret route settings. |
| `~/Library/Application Support/Paper-EaTER-PANnel/app.sqlite` | Jobs, leases, app sessions, and derived paper/review indexes. Backend is the writer. |
| `~/Library/Logs/Paper-EaTER-PANnel/` | Redacted diagnostic logs: failures, timing, and recovery observations. Rotation/deletion policy remains Proposed for human review. |
| `~/Library/Caches/Paper-EaTER-PANnel/` | Reconstructible display assets only. Source evidence, accepted revisions, and uncommitted operation evidence do not belong here. |
| User-selected paper workspace | Accepted source, call results, current result, review history, and the per-call work artifacts listed below. |
| `<workspace-root>/.paper-eater-quarantine/<operation-id>/` | Reserved removal staging/retention governed by the deletion intent. Excluded from paper discovery and automatic cleanup. Reject an existing unmanaged collision; default removal disposition remains H-02. |
| Credentials | Existing CLI-managed authentication. No copied token store, credential inspection, or paper-level secret fields. |

Transient request buffers and subprocess pipes are memory state. Staging needed for an incomplete call or Apply is recovery evidence, not automatically a disposable temporary file. A retained source screenshot is also not a cache merely because it can be displayed again.

A paper ID resolves to a path beneath the configured root. The backend rejects traversal and unauthorized symlink resolution. A changed source/base fingerprint blocks use as the approved input or revision and blocks publication against that base. It does not forbid scoped, read-only recovery inspection: expose the changed bytes as quarantined evidence with their own observed digest, under the same path and untrusted-content controls. Do not overwrite the approved identity or silently adopt the changed file. A configuration edit does not silently adopt a second root or move papers. App support, logs, and reconstructible caches remain separate from portable paper history. Apple's [filesystem guidance](https://developer.apple.com/library/archive/documentation/FileManagement/Conceptual/FileSystemProgrammingGuide/FileSystemOverview/FileSystemOverview.html) supports this directory-purpose split; it does not validate this application's path checks.

## Accepted per-paper layout and formats

**Confirmed design baseline:** the [workspace and naming decision](../design-status.md#naming-convention-and-proposed-workspace-structure) remains authoritative. These files describe the agreed application layout; they are not claimed to exist as generated user data. Preserve paper-directory naming and joint content/name approval.

| Workspace entry | Accepted purpose |
|---|---|
| `source/` | Original input PDF and source evidence. |
| `runs/<run-id>/calls/<call-id>/result/` | Independently retained call results. Incoming candidates remain separate from the current document. |
| `current/` | Current approved result. Its accepted purpose is unchanged; the revision mechanism below is LLM-Confirmed. |
| `review/` | Review proposals and decision/application history. |
| `manifest.json` | Stable paper identifiers and path mappings. |
| `run.json` | Run scope, configuration, and status. |
| Per-call `provenance.json` | Generation conditions for each call. |
| `review/proposals/<proposal-id>.json` | Proposed changes. |
| `review/events.jsonl` | Review decisions and actual application outcomes, recorded distinctly. |
| `review/review-summary.md` | Human-readable review history. |

**Changed on 2026-12-20, Confirmed (user):** a result has one Markdown file and one flat `figures/` folder for the images of figures, tables and display equations. This replaces the `figures/<figure-id>/`, `tables/<table-id>/` and `equations/<equation-id>/` rows below ([result decisions](../design-status.md#result-decisions)).

The common result layout includes these formats:

| Result entry | Accepted content and boundary |
|---|---|
| `<paper-name>.md` | Whole-paper document beginning with the title. |
| `document.json` | Section and paragraph hierarchy, stable element IDs, source mapping, relationships, and uncertainty. Shared field definitions are maintained in [contracts](contracts.md). |
| `bibliography.json`, `citation.bib` | Bibliographic fields and evidence; BibTeX is generated from confirmed bibliographic information. |
| `sections/<section-id>.md` | Section text with individually addressable paragraphs. Separate files for each paragraph are not the default. |
| `figures/<figure-id>/` | Figure image, `caption.md`, and `figure.json`. Preserve original image formats where feasible; rendered PDF regions use PNG. |
| `tables/<table-id>/` | `table.json` for cells, merged-cell structure, and notes, plus a source image. CSV is an optional additional representation for simple tables. |
| `equations/<equation-id>/` | A `.tex` expression, source image, and JSON for mapping and uncertainty. |

Approval records identify the selected run/call, result revision, element scope, current/proposed values, source evidence, renames, decision time, and application outcome. The document contains a summary and references; full history remains in separate files. See [provenance placement](../design-status.md#initial-provenance-placement-and-next-scenario).

**Confirmed retention:** keep previous outputs until manual deletion. No automatic age-, count-, or storage-based deletion of retained evidence is authorized. Any future cache/log cleanup must define its scope separately. See [retention](../design-status.md#result-retention-clarified-on-2026-11-14).

### Proposed additions to the accepted layout

Historical anchor retained. These P-04/P-05/P-06 additions are now **LLM-Confirmed**. Shared identities, timestamps, digests, schema versions, and coordinate references use [contracts](contracts.md), rather than independent definitions here.

| Entry | Engineering design and purpose |
|---|---|
| Per-call `input-manifest.json` | P-04: exact input paths, source hashes, page/region references, prompt/schema versions, approved call scope, and CLI capability snapshot. |
| Per-call `work/` | P-04: separate candidate work and staged artifacts; filesystem isolation remains unverified. Successful collection creates the retained `result/`; incomplete work remains identifiable. |
| Per-call `events.jsonl` and `stderr.log` | P-04: provider event envelope and redacted diagnostics. Preserve unknown event types; exclude credentials and auth headers. |
| `current/revisions/<revision-id>/` | P-06: immutable, validated result revisions. The common result layout is stored inside each revision. |
| `manifest.json` active-revision reference | P-06: identifies the active result revision using stable IDs and relative paths. Use the shared contract schema. |
| `review/responses/<response-id>.json` | P-05/P-06: immutable response payload referenced by a durable review event. |
| `review/apply/<apply-id>.json` | P-06: immutable intent containing approval reference, base/target revision, staged hashes, and proposed path changes; events record subsequent outcomes. |

These additions refine the [proposed revision contract](../design-status.md#revision-and-approval-contract). They do not replace the accepted files. `run.json` records observed run facts and configuration; it is not a second queue authority competing with SQLite.

## Separate state, history, logs, and caches

**LLM-Confirmed (P-05):** assign one authority to each fact. A derived copy can lag its source, but must identify the last indexed event or revision.

| Purpose | Authority and writer | Recovery boundary |
|---|---|---|
| Operational state | App SQLite; backend scheduler owns jobs, process leases, and app sessions. | Database loss loses operational facts. Paper history alone cannot recreate every lease or queued action. |
| Review / provenance history | Paper files; backend review and collection services serialize changes per paper. | Replay acknowledged events and referenced immutable payloads. Never infer approval from a UI selection or database index alone. |
| Current approved content | Immutable revision plus manifest active-revision reference; backend Apply service. | Recover against the durable Apply intent and recorded outcomes. A pointer and external rename are not one transaction. |
| Diagnostic logs | App log files and per-call diagnostics; backend logger. | Useful for diagnosis; not authoritative evidence of approval or successful Apply. |
| Derived indexes / caches | SQLite index tables and reconstructible cache files. | Rebuild from paper files using stable IDs, revisions, and event watermarks. |

For a review response, first write and sync its immutable payload, then append and sync the referencing JSONL event. Only then acknowledge the response as saved to the UI. A crash before the event leaves an unacknowledged orphan payload. A crash after the event can leave the database index behind; replay catches it up.

Event IDs and client request IDs support duplicate detection after a lost acknowledgment. Recovery must detect an incomplete final JSONL record and avoid treating it as a committed response. Preserve a damaged final fragment separately before repairing an incomplete JSONL tail. Stop replay on corruption in the middle; do not skip unknown missing history. The protocol is LLM-Confirmed; actual filesystem sync, recovery, and fault behavior remain EV-04.

## Optional SQL database investigation

Historical anchor retained. P-05 is **LLM-Confirmed**: files own domain history; SQLite owns operational state and derived indexes. File-only storage and files plus a wholly rebuildable DB remain alternatives. The entire SQLite database is not disposable. No database has been created.

| Logical table group | Authority and role |
|---|---|
| Jobs and call attempts | Approved execution references, queue/dispatch state, and attempt identity. Observed process outcomes refer to authoritative per-call provenance. |
| Leases and app sessions | Process ownership and reconnectable app state. A lease does not prove a process is alive after restart. |
| Paper / review indexes | Derived projections of manifests, revisions, responses, and summaries. Rebuild with an event watermark; do not overwrite operational records. |
| Schema metadata | Schema version, ordered migration history, compatibility range, and projection watermark. Shared identities follow [contracts](contracts.md). |

### Connection and driver design

**LLM-Confirmed:** use one serialized writer service with one dedicated physical connection. The Go `database/sql` handle is a pool; an unrestricted handle is not the promised single writer. Set writer pool capacity to one, keep statements/transactions short, and route all writes through this service. Any later read pool must be bounded and separately configured. See [Go database/sql](https://pkg.go.dev/database/sql#DB.SetMaxOpenConns).

The service sets and checks `journal_mode=DELETE`, `synchronous=EXTRA`, and `foreign_keys=ON` on each newly opened writer connection before accepting writes. Use an application-owned DSN and bound SQL parameters; the browser cannot supply DSN or PRAGMA text. Do not hold DB transactions across CLI work or file publication. SQLite supports one simultaneous writer, and EXTRA adds journal-directory synchronization in DELETE mode. These choices do not prove cross-store or hardware durability. See [transactions](https://www.sqlite.org/lang_transaction.html) and [PRAGMAs](https://www.sqlite.org/pragma.html).

| Driver | Status and rationale | Remaining evidence |
|---|---|---|
| `modernc.org/sqlite` | **LLM-Proposed first candidate.** Its CGo-free driver, documented Darwin arm64/amd64 support, and backup primitives fit the Go packaging direction. | Pin an exact release and its matching `modernc.org/libc` dependency; verify connection setup, cancellation, backup access, binary size, and supported platform builds. |
| `github.com/mattn/go-sqlite3` | **LLM-Proposed alternative.** It exposes `SQLiteConn.Backup` and uses SQLite through CGO. | Requires a C compiler/CGO build path. Establish linking and cross-build implications before substitution. |

The driver docs identify BSD-3-Clause for modernc and MIT for mattn, with separate SQLite source provenance. These are inventory labels, not a legal compatibility conclusion. Sources: [modernc driver](https://pkg.go.dev/modernc.org/sqlite), [mattn build requirements](https://github.com/mattn/go-sqlite3), and [mattn backup API](https://pkg.go.dev/github.com/mattn/go-sqlite3#SQLiteConn.Backup). Exact version/build selection and observed behavior remain **Unresolved, EV-03**; source documentation is not a project test.

### Backup, migration, and publication

**LLM-Confirmed backup protocol:** hold a coordinated dispatch/publication/mutation/deletion/rename barrier for the entire backup. First acquire the scheduler's claim-to-spawn gate. Settle every pre-barrier dispatch claim with observed launch or no-launch evidence, or mark it `execution_unknown`; no claim may spawn after the barrier is established. Drain the writer and in-progress canonical publication steps before selecting a backup generation. Existing CLI work may continue only in verified isolated staging outside the captured artifact set. If containment cannot be established, wait, use an explicitly authorized stop, or refuse the backup rather than claim consistency.

Capture settings, the consistent SQLite snapshot, included paper event watermarks/byte boundaries, active revisions, referenced immutable artifacts, and deletion/locator bookkeeping. Exclude mutable staging, or label a separately captured incomplete-work snapshot. Copy and validate every captured file before publishing the backup manifest with its digests. Keep the barrier through all copies and successful manifest validation/publication; a fixed file list alone does not permit release. This prevents deletion or rename from invalidating a file while backup copies it. On failure, mark the backup incomplete, preserve the previous valid backup, and release the barrier only after the failed operation has settled.

Use SQLite's backup API or an explicitly verified quiescent-copy path. Do not copy a live `.db` file without a consistency mechanism. SQLite's [backup API](https://www.sqlite.org/backup.html) supplies a database snapshot; the barrier and manifest supply our cross-store coordination. During the barrier, the UI reports maintenance. Newly submitted mutations receive a retryable maintenance result and no saved acknowledgement. Read-only inspection may continue if it cannot change captured state.

Restore into a separate destination. Verify digests, schemas, event boundaries, deletion records, and referenced revisions before switching the app to it. Fence dispatch for **every restored nonterminal job, including `queued`**: execution after the snapshot is unverified, so even a snapshot's queued call may have run later. Retain the snapshot state as evidence and require reconciliation plus an explicit authorized continuation decision. A restored lease cannot resurrect a process. Rebuild derived indexes after restoring authorities, honoring deletion tombstones. Never automatically launch or rerun a restored nonterminal model call.

**LLM-Confirmed migration protocol:** enter maintenance mode, stop new writes/dispatch, check app/DB/paper-schema compatibility, and capture a validated backup before mutation. Apply ordered DB migrations in transactions with checksums and a recorded target version. Stage any paper-format conversion separately and publish it through recoverable file intents. A newer unsupported schema opens without writes or stops with an explanation. Do not silently downgrade or erase the previous usable generation. The specific SQL migrations and filesystem crash evidence remain EV-03/EV-04.

**LLM-Confirmed Apply order:** persist the exact approval and intent; prepare immutable content and its internal names; validate/sync the staged revision; complete approved external naming operations first; publish the manifest active-revision pointer last; then append/sync the terminal outcome. Record actual paths after each external operation. If a step fails, retain protection and report partial or unknown state. See [architecture](architecture.md) for recovery branches. Unchanged content can still require new provenance/summary references; skip publication only when the approved content, names, and required metadata are all unchanged.

**Confirmed.** Offer continuation only when the approval, base and remaining operations match. Otherwise request fresh approval. Rollback moves the current pointer and retains revisions. Show dependents before moving items to Trash. Use Time Machine and check consistency after restore. The 30-day retention period is LLM-Proposed. **Confirmed.** Use OS protection, a `0700` data root and a first-run FileVault check. Warn once and continue if FileVault is off. Exports remain plain Markdown. Backup and sync protection depend on OS settings. See the [December 13 decisions](../design-status.md#user-decisions-on-open-items--2026-12-13). Log and cache removal still require separate rules.

### User profile migration

**Baseline inspected in source.** A legacy root contains `papers/<digest>/source.pdf`, `paper.json`, evidence, runs and a paper-local review log. The live UI writes review payloads, previews and events under `review/`. The [SQLite migrations](../../internal/store/sqlite/migrate.go) create judgment and timing indexes, app sessions, approved plans, jobs, process leases and CLI-change pauses. In that schema, `jobs.owner` is an app session. A user profile requires a separate owner reference. The [#15 layout decision](../design-status.md#user-decisions-on-open-items--2026-12-13) uses stable directory identifiers. Renaming a paper or profile must preserve its references.

**Approved implementation scope (step 6).** Preserve existing source paths and digests. Use a catalog reference for each logical paper and an explicit owner for each library entry and new run. Store new profile-specific artifacts under `profiles/<profile-id>/papers/<paper-id>/` in the data root. Keep a versioned locator for legacy run and review paths. The new reader resolves old immutable references through that mapping. Adding ownership outside signed or hashed payloads preserves their original bytes. The logical catalog and committed registration receipts belong in SQLite. Keep profile-owned review events and run evidence as durable files with rebuildable operational projections.

1. Exercise migration on an isolated copy or synthetic fixture. Require the user to choose the destination profile when migrating a real legacy library. Present inventory counts before assignment. Identify settings, naming mappings, papers, existing results or exports, approvals, jobs, unresolved pauses and historical evidence by their actual presence. A missing optional feature from an older release does not create a fabricated record.
2. Quiesce dispatch and publication under the existing maintenance barrier. Resolve active leases using the existing recovery protocol. Produce a consistent SQLite snapshot and file manifest with identities, sizes, hashes and counts. Capture the migration version and the selected owner. Validate available space before staging.
3. Prepare the migrated generation under private staging. Keep original paper/run/call IDs and frozen approvals, and map each legacy history stream to the chosen owner. Index each source once. Preserve CLI-change baselines and process-lease facts. Rebuild private review, benchmark and usage views from attributable evidence. Mark unavailable historical usage unknown. Do not count the same start twice.
4. Verify the staged generation before activation. Compare original bytes, plan and approval digests, events in order, owner counts and relationships. Reopen representative source pages, approvals, prior results and unresolved pauses through normal application reads. A second empty profile should discover shared catalog entries while its library history, review and usage remain empty.
5. Switch the active generation at one durable publication boundary while the app is quiescent. Test interruption before and after that boundary. Retry reconciles the migration record and verifies the selected generation. Keep the legacy generation until acceptance. Roll back to it while writes remain quiescent. If new profile writes already exist, preserve that generation and require reconciliation before switching back. Stop on a digest mismatch, a missing required reference or an unassignable owner. Production data migration requires explicit approval of the target and inventory.

**Old-writer compatibility (approved at step 6).** Preserve the original session and lease evidence while assigning each run its owning profile. Resume a paused call only after its owner is mapped and its ordinary resume conditions hold. Prevent the old executable from writing to either the active data or the retained rollback copy after cutover. Cover both SQLite and file-backed artifacts. On a disposable clone, try the legacy executable with the new app running and again after it quits. Verify the retained manifest and check for unintended writes in the active generation. Test shared catalog lookup, legacy artifact routes, private judgment and timing views from an empty profile. Require those checks to pass before any real cutover.

**Observed compatibility limit.** In an isolated SQLite fixture, the current v4 migrator opened a database with an additional synthetic v5 migration, returned version 4 without error, and the v4 scheduler wrote an active app session. A future-version marker alone provides no write fence. This check did not exercise a migrated product root or prove the future cutover implementation.

### Manual-deletion bookkeeping

**LLM-Confirmed mechanism:** support exact-scoped quarantine and purge intents with distinct observed outcomes. The preview states the selected disposition and affected references. Quarantine retains recoverable bytes and must not be described as permanent erasure. Purge requires explicit authorization for its targets and dependency effects. One approval may authorize both quarantine staging and purge; do not require another confirmation for the same already approved scope. There is no automatic purge, cascade, rollback, or removal from existing backups.

**H-02.** The user confirms the item and its dependents before moving them to Trash. Emptying Trash or reaching the retention period triggers permanent removal. **LLM-Confirmed:** `trashRetentionDays` in `settings.json` sets the period in whole days, 1–365, default 30; the app removes expired items when it starts. A stored value of 0 loads as 30, a value from 366 to 3650 stays in use until the user sets a new one, and any other value outside the range makes the file broken, so nothing expires. Same-filesystem quarantine is LLM-Proposed.

| Phase | Required durable record and permitted action |
|---|---|
| Scope | Bind the user's approval to target identities, current digests/paths, the disposition of affected references, and whether the operation is removal or permanent purge. Stop if dependency treatment is unresolved or the approved targets change. Do not infer extra deletions from a parent-folder selection. |
| Gate / intent | Serialize affected paper mutations and fence dispatch, Apply, rename, and backup. Wait for active users of a target or obtain an authorized stop. Persist the intent and approval reference before moving anything. A backup already holding its barrier delays deletion until backup completes. |
| Quarantine | Use a reserved, backend-managed quarantine area beneath the configured workspace root. Reject a conflicting unmanaged directory or cross-filesystem operation. Record each source/destination and operation ID, then move only approved targets without overwriting a destination. Record and sync observed progress after each operation. |
| Verify / tombstone | Check actual absence at every original location and identity/digest at each quarantine destination. Persist a terminal `quarantined` tombstone and outcome before acknowledging removal. Preserve reference history with explicit removed/missing status. This outcome is distinct from `purged`. |
| Replay / reconciliation | Apply tombstones when rebuilding derived indexes and exclude quarantine from ordinary discovery. After interruption, compare both locations and recorded identities. Reconcile already observed moves; if evidence is incomplete or targets changed, retain a recovery-required state. Do not silently continue new moves or resurrect a deleted entry from an older event. |
| Explicit purge | Use the approved intent and the same gates. If the original scope authorized only quarantine, obtain an explicit purge decision for a new intent. Otherwise retain the existing authorization. Record per-target removal progress and verify actual absence before a terminal `purged` tombstone. Report partial or unknown outcomes; do not claim secure erasure. |

For removal inside a retained paper, the paper's review history owns the intent, approval, progress, and terminal tombstone. Keep these records outside the selected removal targets. For whole-paper removal, move that full domain history with the paper into quarantine. Before the move, persist an app-level operational locator/intent; afterward retain a minimal operational tombstone outside the paper in SQLite. It records operation/paper identity, approved scope reference, old/quarantine locator, and observed disposition, not a replacement copy of document content or full domain history.

Whole-paper purge can remove the quarantined domain history only when that history is explicitly within the user's approved purge scope. The minimal operational tombstone remains so ordinary scans and index rebuilds do not recreate the paper. Its later removal is another explicit H-02 decision, not a cache cleanup. Backup manifests include the relevant operational tombstones and captured domain records; restore uses the state of that backup and must not pretend to include deletions made after its snapshot. Restoring removed data therefore requires the explicit restore scope and reconciliation already described above.

## CLI adapter and runtime evidence

**Observed local evidence, 2026-11-16:** help/version commands reported Codex CLI `0.169.0` and Claude Code `2.1.325`. These are observations, not supported-version pins. No model call, login, credential inspection, or integration test was performed. Codex help emitted a PATH-alias permission warning but returned help. The evidence below documents available primitives; it does not confer Confirmed product status.

| Capability | Codex CLI evidence | Claude Code evidence |
|---|---|---|
| Noninteractive execution | `exec`; prompt stdin; JSONL with `--json`. | `-p`; text/JSON/stream-json, with `--verbose` for the documented stream workflow. |
| Final result structure | `--output-schema` and `-o` final message. | `--json-schema`; structured payload can be absent. |
| Source access | `--image` confirmed by help. Direct PDF attachment not established. | Read supports images/PDFs; images can be resized and PDF ranges can require `pdftoppm`. |
| Permissions | Read-only default; sandbox/profile controls have distinct precedence. Other tool surfaces need separate controls. | `--restricted`, `--safe-mode`, tool restrictions, and `--permission-prompts none` are documented. Managed policy remains applicable. |
| Resume / cancellation | Explicit session-ID resume; complete signal/child-process behavior remains unverified. | Explicit resume; SIGTERM can leave an unfinished turn. It is not equivalent to a successful result. |

Sources: Codex [noninteractive mode](https://learn.chatgpt.com/docs/non-interactive-mode), [commands](https://learn.chatgpt.com/docs/developer-commands?surface=cli), and [permissions](https://learn.chatgpt.com/docs/permissions); Claude [CLI reference](https://code.claude.com/docs/en/cli-reference), [programmatic execution](https://code.claude.com/docs/en/headless), [Read](https://code.claude.com/docs/en/tools-reference#read-tool-behavior), and [sandbox scope](https://code.claude.com/docs/en/sandboxing).

### Versioned route-profile candidates

**LLM-Confirmed contract:** a route profile freezes executable/version capabilities, input manifest, permitted tools/paths, environment policy, output schema, session behavior, and cancellation strategy. Require a verified supported profile before enabling execution. Reject unsupported flags, unavailable required tools, or broader effective access; do not silently relax permissions. One call receives only the approved paper/scope. Fields use [contracts](contracts.md).

Immediately before spawning, within the scheduler's claim-to-spawn gate, revalidate the executable identity/version, input digests and resolved paths, and the effective profile against the frozen approval. A successful enqueue-time check is insufficient. Changed binary capabilities, model/account selection, approved scope, or effective permissions block dispatch until the affected approval/profile is reconciled. Use supported non-secret account metadata when available; if account equivalence cannot be established, require explicit account/profile confirmation rather than inspecting credentials. Routine credential renewal for the same approved account is not a scope change. Never persist credentials or their hashes as identity or freshness evidence.

| Profile candidate | LLM-Proposed execution mode | Gate still Unresolved (EV-01) |
|---|---|---|
| Codex candidate reader | Fresh `exec` session; prepared text/images; schema-constrained final response collected by Go; read-only source access; no agent-owned current/result publication. Disable unrelated integrations in the effective profile. | Verify settings precedence, allowed reads, denied writes, tool surfaces, complete inputs, and interruption outcomes. No assumed all-purpose PDF flag or approved escalation. |
| Claude candidate reader | Fresh print session; prepared source files; Read-only tool availability; restricted/customization-disabled profile preserving CLI-managed login; no unresolved permission prompts. Go collects and publishes the result. | Verify the combination of documented restrictions, managed settings, source access, output shape, and process cleanup. This table is not an executable flag recipe. |

Claude `--bare` does not use OAuth/keychain login, so it is not the subscription-auth profile. Working directory selection and separate processes do not establish isolation for either route. CLI-managed credentials remain separate; environment filtering must preserve the chosen auth path without copying secrets into manifests or logs.

### Proposed Go adapter contract

Historical anchor retained. The following adapter contract is **LLM-Confirmed**; the profile candidates above remain LLM-Proposed.

| Operation | P-02/P-04 contract |
|---|---|
| Probe | Report binary/version/capabilities without treating availability as successful authentication. |
| Prepare | Freeze approved run/call scope, input and schema references, route profile, and staging destination. Resolve all paths before launch and validate output paths again before publication. |
| Start | Revalidate executable, inputs, and effective profile immediately before spawn under the dispatch gate. Launch argv directly with controlled environment and stdin. Do not interpolate a shell command. Use a fresh session for each independent call. |
| Observe | Drain stdout and stderr concurrently into bounded collectors. Preserve provider event types/session identity, with credential redaction before persistence. Report unsupported or oversized events without silently losing required evidence. |
| Collect | Check final event, exit status, schema, artifact presence, and source/scope references independently. Classify launch/auth/permission/process failure, missing result, invalid structure, and content disagreement separately. |
| Cancel / resume | Persist stop intent, signal the tracked process group under the authorized stop, drain and wait, then record the observed outcome. Resume only the recorded session through a verified profile; recovery is not an extra independent call. |

The backend Apply service alone publishes current content. A candidate process never receives that authority. A nonzero exit, a valid schema, or a stream ending is insufficient on its own to establish scientific correctness or complete output. Unknown remote work after local termination stays unknown. Go [CommandContext](https://pkg.go.dev/os/exec#CommandContext) kills its Process by default and leaves WaitDelay unset; the adapter needs an explicit lifecycle policy rather than relying on that default for descendant cleanup.

### PDF display and extraction boundary

**LLM-Confirmed:** PDF.js displays source pages and region overlays using a matching library/worker version. It is not the authoritative extraction layer. Its text API normalizes whitespace and its structure tree may be absent. Sources: [PDFPageProxy](https://mozilla.github.io/pdf.js/api/draft/module-pdfjsLib-PDFPageProxy.html) and [PDF.js FAQ](https://github.com/mozilla/pdf.js/wiki/Frequently-Asked-Questions).

**LLM-Proposed extraction pipeline:** preserve original bytes, use native text first, collect coordinate evidence, and render source regions for comparison. Use the shared [source/region and raw-versus-normalized contracts](contracts.md); do not define a second coordinate system here.

| Stage | Candidate tool and retained evidence | Limit and gate |
|---|---|---|
| Native text and layout | Poppler `pdftotext -cropbox -layout` plus `-cropbox -bbox-layout` outputs. Retain each raw output and invocation/version. | Physical layout is best effort. Reading order, encodings, hyphens, and whitespace can change; no normalization may replace retained raw evidence. |
| Source image | Poppler `pdftoppm -cropbox` PNG rendering with recorded page, box, rotation, resolution, and crop transform. Optional `pdfimages` can retain embedded assets. | An embedded image need not be a complete figure. Raster crop/coordinate fidelity needs fixtures. |
| Conditional OCR | Tesseract TSV/hOCR sidecar for a page/region with absent or unusable native text, or explicit user request. Retain language/model data and OCR reason. | OCR supplements source/native extraction; it never silently replaces them. Confidence is not correctness, and table/equation structure is not established. |
| Structural mapping | Go orchestration assembles referenced evidence for selected CLI processing and later review. | General table/math extraction, multi-column order, caption association, and completeness remain EV-02. |

Poppler's developer manual documents best-effort layout and block/line/word boxes. Direct upstream source access failed in this review; the [pdftotext manual hosted by Debian](https://manpages.debian.org/unstable/poppler-utils/pdftotext.1.en.html) and [pdftoppm manual](https://manpages.debian.org/unstable/poppler-utils/pdftoppm.1.en.html) supply the tool documentation. Tesseract documents [TSV/hOCR output](https://tesseract-ocr.github.io/tessdoc/Command-Line-Usage.html) and [table-recognition limitations](https://tesseract-ocr.github.io/tessdoc/ImproveQuality.html).

**Observed host evidence, 2026-11-17:** the Codex-provided environment exposes `pdftoppm 26.05.0` help; `pdftotext`, `pdfimages`, and `tesseract` were not found on PATH. No source PDF was processed. A Codex-managed helper path is not an installed dependency of this application. Exact extractor versions, packaging, OCR triggers beyond explicit absence, and fidelity remain Unresolved. No Python runtime is introduced by this candidate pipeline.

**Coordinate status (2026-12-18).** The parser scripts and the app use the CropBox. The app's [word extraction and rendering](../../internal/source/poppler/poppler.go) pass `-cropbox`. The unrotated page size fields are now `CropW` and `CropH`; they always held the `pdfinfo` "Page size", which is the CropBox. The evidence cache key includes the page frame (LLM-Proposed), so evidence cached in the MediaBox frame is not reused; old cache directories stay on disk. [PDF.js](../../web/src/components/PdfPage.tsx) needs no change. The browser check of the Review outline remains open ([contract](contracts.md#source-coordinates-and-comparison-views), [#39](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/39)). The 200 dpi crop setting is specific to protocol image assets.

## Dashboard and notification behavior

The [UX decisions](../design-status.md#frontend-and-launcher-decisions) define the target. The launcher opens Chrome, provides the menu bar panel and hosts a native Dashboard window (SwiftUI). Chrome duplicate restrictions are implemented. The native window and the navigation between the three views still need acceptance in the real macOS app ([#38](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/38)).

- Native window (LLM-Confirmed): one instance, read-only. The sidebar has Attention (the review, run error and CLI change alerts; review shows `k/n`) and the seven stages with paper counts. The detail lists the papers of the selected item. A paper opens in Chrome at its stage. It reads `/api/profiles`, `/api/papers`, `/api/alerts` and the launcher's event stream. It shows no call counts; the panel, menu bar title and Dock badge show paper progress.
- Navigation: the window has `Show panel` and `Open in Chrome`; the panel has `Open window` and `Open dashboard`; the Chrome Dashboard has `Open native window` and `Show panel` while a launcher is connected. The Chrome actions send `POST /api/launcher/show`, which publishes a `show` event to the launcher. `POST /api/dashboard/navigate` refuses with 409 when no Dashboard tab is open, and the launcher then opens a tab. No navigation action approves, runs or switches the profile.
- Keep navigation among all three views separate from activation of a specific Chrome tab. If an existing tab cannot be focused, explain that the Dashboard is already open. A new connection must not silently replace unsaved work.
- macOS shows four alerts: import finished, run error, review needed and CLI change (Confirmed (user), 2026-12-22, [#41](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/41)). A successful Run end is part of review needed, which counts `k/n` per import batch: `n` is the papers (role main) of the batch, `k` those whose latest run waits for review (LLM-Confirmed). There is no completion alert and no stage-progress setting. Preserve independent review and CLI-change links. Recheck the target before handling an action (LLM-Proposed).
- Preserve the current tab-close grace period and reconnect handling. Suppress the tab-close notice after an explicit background choice. Check the case where the native window remains open. Keep the notification preference separate from the OS permission.
- Keep temporary icon resources replaceable. Test the app and Dock icons, menu bar icon, progress badge and Chrome favicon.

## Installation and lifecycle evidence still needed

### Distribution and compatibility profile

**LLM-Proposed:** distribute an executable/launcher bundle containing the Go application and embedded UI assets. Consider signing and notarization for distribution; do not select a desktop shell or automatic updater. Keep user-managed CLIs external. PDF/OCR utilities may be external prerequisites initially; bundling remains a separate dependency/license and platform review. Apple documents the [notarization process](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution); see [#23](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/23) for the remaining release evidence.

**LLM-Confirmed version contract:** record app build, Go toolchain, frontend lockfile digest, SQLite driver/core, CLI profile/version, PDF renderer/extractor, and OCR language-data versions in a support manifest. Installed versions and upstream latest versions do not become support pins automatically. Compatibility checks run before opening writable state. No automatic upgrade of tools or paper formats is inferred.

Tesseract's [license](https://github.com/tesseract-ocr/tesseract/blob/main/LICENSE) identifies Apache-2.0. Exact Poppler release/dependency license notices were not retrieved from the blocked upstream source and remain a packaging evidence gap. Maintain an inventory of all shipped code, data, and notices; do not infer distribution permission from a tool being separately executable. This is an evidence inventory, not a legal conclusion.

H-03 targets macOS 27.2.1 on Apple M5 Pro (arm64) with Chrome. The terminal and macOS launcher are available. Preserve the [interactive quit choices and logout exception](../design-status.md#quit-route-and-spine-panel--2026-12-12). The update method remains open. App removal does not automatically delete the operational database or user workspace.

### Resource and lifecycle controls

**LLM-Confirmed:** separate approved call count from active concurrency. Use bounded dispatch, streams, retained-event buffers, and reconnect delivery. Preserve authoritative events even when UI progress is coalesced. Buffer overflow, disk exhaustion, or unavailable durable storage must produce a visible interrupted/error outcome; do not acknowledge unsaved work or erase retained evidence. Browser closure does not terminate backend jobs.

### H-05 account and quota policy

For each approved CLI call, keep login and token renewal in the CLI. Exclude provider credentials from settings, manifests, paper files and diagnostics. Before sending paper input, compare supported non-secret account metadata with the approved snapshot. If the CLI logged out, or its executable, version, auth method, plan or subscription signal, or (for `claude`) identity changed, pause dispatch and ask the user (see the change pause below). Verify this behavior separately for `claude`, `codex` and `agy` (EV-01).

**Superseded on 2026-12-13:** the earlier rule "if its identity cannot be verified, hold dispatch for explicit account confirmation" no longer applies. "Account" now means a [user profile](../design-status.md#user-profile-account--2026-12-13), and CLI logins are shared by all profiles. Phase C removed that hold and the plan-route `accountConfirmed` input (`28a910f`).

**Change pause (Confirmed 2026-12-13, decision A; mechanism LLM-Confirmed, `61dc89a`).**
- The scheduler gate compares the executable digest and a fresh account snapshot with the run's accepted baseline. The baseline is the approved plan's snapshot, or the latest state the user accepted with Continue.
- A difference pauses the call and every queued call of the same run and CLI. Jobs enter `change_paused`, a non-terminal state; the review projection treats them as not finished. The claim lease is released because no process started. Integrity failures (approval, inputs, symlinks, a pinned fake binary) still hold the call as before.
- Pauses are stored in `change_pauses` (migration 4) and survive restart. Progress reports `callsPaused`.
- `GET /api/pauses` lists open pauses: paper, run, CLI, reasons, detection time and call count.
- `POST /api/pauses/resolve {id, decision}`:
  - `continue` re-probes the CLI. If it matches the state the pause showed, that state becomes the accepted baseline for this run and CLI, and the calls are queued again. Call timings record the version the call ran under.
  - If the CLI changed again, the pause shows the new state and the request returns 409 `cli_changed_again`.
  - If the CLI is logged out, Continue returns 409 with the reason; Cancel stays available.
  - If the CLI returned to its approved state (for example after logging in again), Continue releases the calls without a new baseline.
  - `cancel` records the paused calls with outcome `cancelled`; they count as missing outputs.
- Each decision is logged in the paper's review events as `cli-change-decision` (provenance only).
- The gate probes a changed executable (`--version` and status commands) before asking. Plan build probes installed CLIs the same way. No paper input reaches a changed CLI before the user's decision.

Track the app-level call limit per CLI within the profile that approved the run. A hard limit holds new calls. A warning-only threshold reports usage and permits dispatch. An observed provider quota exhaustion has a separate hold reason. Report unavailable provider quota as unknown (EV-07). The [profile dispatch contract](#profile-dispatch-and-usage) specifies the proposed accounting boundary.

Confirmed defaults ([decision](../design-status.md#platform-and-execution-defaults--2026-12-12)): CLI `codex`; pinned full model names and effort per CLI, recorded in provenance: `codex` `gpt-6.3-astra` with `medium` effort ([changed on 2026-12-20](../design-status.md#whole-paper-call-default-for-codex--2026-12-20)), `claude` `claude-sonnet-5-6` with `medium` effort, and `agy` `gemini-4-neon-medium` (effort tier in the ID; its interaction with `--effort` needs EV-01); concurrency 1; no automatic wait limit or cancellation, with repeated user notifications; daily per-account accounting reset at local midnight. Notification timing and the per-account call-limit value wait for the user's choice among EV-07 candidates; until a limit is set, hold only on observed quota exhaustion. Remaining values below are proposals.

The profile below is **LLM-Proposed** except where a row says Confirmed. Account choice remains the user's per-plan decision. Numeric candidates do not establish measured limits or account entitlement.

| Setting | LLM-Proposed initial candidate | Remaining evidence |
|---|---|---|
| Active model-call concurrency | Confirmed default: 1 globally, configurable independently from the approved call total. | Parallel throughput and account/resource effects remain EV-07. |
| Automatic model retries | 0; no automatic paid fallback. | Any future retry policy requires explicit scope and provenance; no extra call is inferred from a process error. |
| Model-call deadline | Confirmed: no automatic deadline or cancellation. Notify the user repeatedly while a call runs long; the user decides whether to cancel. Notification timing waits for the user's choice among EV-07 candidates (observed page-call maximum 58.8 s). | Different calls/routes need measurement; lack of events is not proof of failure. |
| Authorized graceful stop | Request interruption; allow 10 seconds, then TERM for 5 seconds before KILL if still running. Record escalation and uncertain remote state. | Verify each CLI/process-group behavior under EV-01. These durations are configurable candidates, not measured guarantees. |
| SSE replay | Candidate cap: 2,048 events or 5 minutes, whichever expires first; then require a snapshot. | Follow [architecture](architecture.md) for epoch/cursor consistency and slow-client handling. |
| Byte, artifact, and queue limits | Bounded and explicit in the eventual profile; concrete values remain Unresolved. | Profile stdout/stderr, source size, memory/disk, and oversized-event behavior under EV-07. |

Orderly exit drains or explicitly stops approved work according to the user's choice, then flushes recorded state. Force termination leaves recoverable evidence and unknown in-flight work; it does not authorize silent re-execution. Backup and migrations use the maintenance/publication controls above.

### Profile dispatch and usage

**Confirmed.** An approved run retains its owner, route, model, effort, voter count, source inputs and settings through profile switches. A later limit change governs the owner's next dispatch. On a hard-limit decrease the user chooses whether to include prior usage for the local day or start a new allowance of N at the change. Resetting the allowance preserves observed usage history. For example, with 7 counted starts and a new limit of 5, retroactive application leaves 0 starts available. Reset permits 5 additional starts. The next local midnight starts a new daily period.

**Approved implementation scope (step 6).**

| Setting or transition | Proposed behavior and verification |
|---|---|
| Setup and copy | Require a user-supplied profile name and a choice of settings origin. Present Global defaults as the initial choice and show the resulting settings for review. Offer limits per CLI at setup and later. An unset limit has no numerical threshold. Copying an existing profile replaces target settings and presets after showing the scope. It preserves usage, history and paper-specific corrections. If the copy lowers a hard limit, obtain the retroactive/reset choice before saving. New-profile creation stores exactly the settings shown for review; a later change to the source profile does not reach the new profile (Confirmed, 2026-12-13). |
| Preset boundary | A run preset contains call kinds, CLI routes, models, efforts and repeats. Keep daily limits in profile settings. Do not copy the source profile's consumed allowance, last reset or provider hold as preset data. A preset edit affects future plans. |
| Start and failure accounting | Serialize a reservation for the owner and CLI with the final permission to spawn. Check counted starts plus outstanding reservations against the applicable allowance, including after a policy change or midnight. Convert a reservation once on observed process start. A proven pre-spawn failure releases it. A failure or cancellation after start remains counted. An uncertain start after a crash holds capacity pending reconciliation, without reporting a verified start or automatically retrying. |
| Warning or hard limit | Warn when usage reaches the chosen threshold. A hard limit holds the next call while a warning allows it. Leave held jobs durably queued and keep the reason visible. Serialize a reset against in-flight starts so a call belongs to one allowance period. Keep approval scope and history when a hold clears. |
| Provider quota | An explicit exhaustion signal holds new dispatches using the affected shared CLI account across profiles. With no reliable account identity, conservatively scope the hold to that machine CLI. Unknown usage, a generic process failure or a local limit does not establish exhaustion. Release on supported recovery evidence. If none is available, offer a user-authorized attempt with one still-pending approved call. Persist the outcome and restore the hold on renewed exhaustion. Switching profiles, local limit reset and local midnight do not clear a provider hold. |
| CLI-change pause | Preserve the existing run-and-CLI Continue baseline. Show the notice on the current screen. Navigate to the owning profile for Continue or Cancel. A batch blocks switching until registration or discard. A Continue rechecks the supported CLI and the current limit/quota gates before dispatch. Other runs retain their own baselines. |
| Launcher navigation | Read the independent pause and review counts under the [confirmed notice rules](../design-status.md#native-launcher-notices). With one eligible destination, open it directly. With several, show the corresponding pending targets for selection. Respect profile ownership and the batch lock. Resolve stale notices against current state before offering a decision. |

**Allowance boundary (approved at step 6).** Store the approving profile, CLI, call/attempt ID and allowance period for each reservation. The serialized final dispatch grant immediately before spawn selects the local day and reset period. If a queued or provisionally reserved call crosses midnight or a limit change, check capacity under the new policy at that grant. Record the observed process start separately. A crash between grant and durable start evidence leaves a possible start charged against capacity for its assigned period only. Reconcile using durable launch/outcome evidence. A retroactive limit includes possible starts covered by the selected day's allowance. A fresh allowance excludes earlier grants. At the next local day, retain the uncertainty record and release its effect on that day's capacity. Any retry requires new authorization. A local CLI start measures app activity. Provider billing or remote execution remains a separate observation.

**Quota recovery (approved at step 6).** Allow at most one outstanding recovery attempt for the same shared hold across all profiles. Before spawn, durably claim that hold generation for a specific pending call and its approving profile, subject to the owner's local limit and CLI-change gates. Accept recovery evidence only if its scope matches the hold and it postdates the exhaustion signal. An estimated reset time alone is insufficient. If the attempt succeeds with appropriate evidence, close that hold generation. Renewed exhaustion, an inconclusive result or an interrupted attempt with no conclusive durable outcome keeps the hold active and consumes the attempt authorization. Restart must not replay it. A later authorized attempt requires a still-pending approved call. Other profiles see the shared hold status while the run and its outcome stay with the owner.

**Acceptance.** Race two approved calls for the last slot, lower the limit with calls queued, exercise both reset choices and cross midnight. Inject failures before and after spawn and during recovery. Switch profiles and compare owner usage and history. Exercise provider exhaustion across two profiles with fake signals, then exercise CLI-change Continue while a limit still holds. A foreign-profile pause notice must remain accessible during Batch Review without disclosing review responses or discarding selections.

Also test a pre-midnight reservation that reaches the final grant after midnight. Only the new period can authorize it. Race two recovery requests against one shared hold, interrupt the winning attempt and restart. Expect at most one start, no automatic retry and a continuing hold unless a durable, matching recovery outcome exists.

### Remaining evidence and human decisions

The [README](README.md) owns EV-01–EV-07 and H-01–H-06. Former U-01/U-02/U-03/U-04/U-06/U-07 map to their corresponding evidence groups. Former U-05 voting policy maps to H-01, not EV-05. H-04 preserves deferred screen choices; H-05 contains the initial configurable profile; H-06 remains an unanswered encryption question.

| Evidence group | Design advanced in this revision | Still Unresolved |
|---|---|---|
| EV-01 / U-01 | Versioned CLI profiles, fail-closed preflight, result taxonomy, and cancellation phases. | Actual input completeness, settings precedence, path isolation, signals, descendants, and remote-call uncertainty. |
| EV-02 / U-02 | Poppler/Tesseract candidate pipeline and source contract references. | Extraction choice validated on scientific fixtures, OCR triggers, geometry, table/math mapping, and fidelity. |
| EV-03 / U-03 | Dedicated DB connection contract and modernc-first driver candidate. | Exact versions/builds, driver backup/cancellation integration, migration SQL, and actual SQLite behavior. |
| EV-04 / U-04 | Durable acknowledgement, backup/restore, migration, and ordered Apply protocols. | Darwin file/directory durability, crash points, torn-tail recovery, external edits, rename/disk-failure outcomes. |
| EV-05 | Protected browser commands/assets, path authority, response freshness, and bounded notifications follow [architecture](architecture.md). | Auth/bootstrap, untrusted-content rendering, multi-tab conflicts, path access, snapshot/SSE resync, and accessibility fixtures. |
| EV-06 / U-06 | Bundle candidate, version manifest, dependency inventory, and path authority. | Supported installation/browser/OS matrix, signed distribution, licenses, update and removal verification. |
| EV-07 / U-07 | Bounded controls and conservative configurable initial candidates. | Measured throughput, memory/disk, appropriate sizes/timeouts, and account-specific entitlement/usage limits. |

Core engineering design has advanced to LLM-Confirmed; candidate dependencies and unobserved behavior retain their stated limits. No implementation, installation, model evaluation, automatic cleanup, or final user stack approval follows from this document.

### UI loop routes (LLM-Proposed)

The product UI is served at `/ui/`; `GET /` redirects there, and the launch URL is `/ui/#t=<token>` (`965a834`). The temporary development shell (`/app/`), the document compare-and-set route (`/api/doc`) and the vendor route were removed in Phase C. The loopback API authenticates reads and writes with the launch token. POST requests also need the exact launch origin and `application/json`, except the multipart upload. Contract examples, including conflict bodies and SSE events, live in `internal/api/testdata/contract/`.

| Method and path | Request and result |
|---|---|
| GET /api/routes | Default CLI, model and effort choices with executable availability and a reason for disabled routes. In fake mode availability refers to the configured fake executables. |
| GET /api/notices | Pending browser notices, each with an acknowledgement ID. |
| POST /api/notices/ack | Send `{id}` after displaying a notice. Returns the acknowledged ID. |
| GET /api/papers | Paper summaries, latest run and review counts. |
| POST /api/papers | One multipart `file` part, up to 200 MiB for the entire request. Returns the digest-addressed paper. |
| GET /api/papers/{id} | Summary, draft and approved runs, review snapshot URL. |
| POST /api/plans | Paper and one route. The plan covers the whole paper with one call ([2026-12-20 decision](../design-status.md#standard-parser-pipeline--2026-12-20)). Other counts return 400. Returns the draft digest, call count and matching benchmarks. |
| POST /api/plans/{runId}/approve | Approve the displayed digest and enqueue once. A stale digest returns 409. |
| GET /api/review?paper={id} | Run-scoped review facts, item states, saved responses and both versions. |
| POST /api/review/responses | Save an item decision with a request ID and both base versions. Kinds are `select`, `edit`, `judgment`, `acknowledge-absence`, `approve-current`, `reject`, and `unresolved`. An unsure judgment leaves the item unresolved. |
| POST /api/changeset/preview | Paper and run. Optional `override: true` enables fallback for unanswered items. Returns `previewId`, `digest`, `changes`, `unresolved` and `warnings`. |
| POST /api/changeset/confirm | Preview ID, digest and explicit yes/no. Yes records approval for later Apply. No keeps the selections. A stale snapshot or a Yes with unresolved items and override off returns 409. Override Yes preserves every fallback, warning and unresolved item in the immutable approval. |

Plans validate every profile before probing any account. Models match `^[A-Za-z0-9][A-Za-z0-9._:-]{0,79}$`. Effort accepts an empty string, `minimal`, `low`, `medium`, `high`, `xhigh` or `max`. Unknown CLI names and invalid fields return 400.

The preview digest is SHA-256 over the compact Go JSON encoding of `{changes,unresolved,warnings}` in that field order. Confirmation independently rechecks the frozen run, base revision, selections and versions. The preview emits at most one change per element in a run, page, call kind and reading order. Each change lists all its item IDs in `items` and identifies the deciding item in `item`. A selection, edit, acknowledged absence (null proposal) or approval of current content takes precedence. Approval of current content produces no change. Conflicting explicit content decisions yield one unresolved entry with reason `conflicting responses`, including under override.

A `same` judgment merges candidate groups. When the re-tallied group has a strict majority of planned calls and no outstanding prompt needs an answer, the preview proposes its earliest candidate in original call order with basis `majority-after-judgment` and warning “majority formed by your same judgment”. A `different` or `unsure` judgment leaves the groups intact. An unanswered coverage or near-match prompt still counts as pending. With no explicit content decision, override chooses once per pending element using the strict majority, then query 1, then the first usable candidate in original call order. Each fallback has a warning. Failed cohorts retain their disclosure.

**Fixed defect F1 (2026-12-13, `33f9ec0`):** the first built preview also applied the query-1 and first-usable fallbacks to failed cohorts (usable outputs at most half of planned calls) and to undetermined cohorts (calls still running). This contradicted the Confirmed [failure boundary](../design-status.md#failure-boundary-for-the-override-route--2026-12-12): those cases require a user decision. The preview now calls `vote.ResolveOverride` and leaves those items unresolved with the reason. If every call lacks usable content, the preview records the item and reason in `unresolved`.

### Profile routes (as built, 2026-12-13)

These routes were added with the profile implementation (`4cb8be8`). Every scoped route needs the `X-Profile-Scope` header of the current profile choice. A switch rotates the scope. A request with a stale scope returns 409 "Choose the current profile again." A paper, entry or approval of another profile returns 404.

| Method and path | Request and result |
|---|---|
| GET /api/profiles | Whether profiles are enabled, the profile list, the active profile and its scope. Unscoped. |
| GET /api/profiles/settings?from={id} | Settings to show at setup: Global defaults without `from`, otherwise the named profile's current presets and limits. Unscoped. |
| POST /api/profiles | Choose `{id}`, or create `{name, copyFrom, settings}`. Creation stores exactly the displayed `settings` (Freeze). `copyFrom` without `settings` returns 400. An open import batch blocks a switch. |
| GET /api/settings | The active profile's presets and limits (`?from=` reads another profile for a copy). |
| POST /api/settings | `{base, settings, apply, copyFrom}`. A decreased hard limit needs `apply` per CLI: `retroactive` or `reset`. A missing choice returns 400. A changed `base` returns 409. |
| GET /api/usage | Per CLI: counted and possible calls in the current allowance period, warning state, provider quota hold and pending calls. |
| POST /api/quota/attempt | `{cli, generation, call}`. Authorizes one trial call after a provider quota hold and wakes pending work. |
| GET /api/catalog | Shared catalog papers. Each shows its effective title and journal for this profile, with the value source (PDF metadata, Global or This profile only) and revision. |
| POST /api/catalog/link | `{paper, role, request}`. Links a catalog paper into this profile's library as a main paper or a supplement. Replays by request ID. |
| POST /api/library/unlink | `{entry}`. Marks this profile's library entry unlinked. The entry record and the retained source stay. |
| POST /api/bibliography | `{paper, field, scope, value, revision}`. Corrects `title` or `journal` for Global (`""`) or This profile. A stale base `revision` returns 409. |
| GET /api/batch/status | The open import batch of this profile, if any. |
| POST /api/batch/open | Multipart PDF files. Opens a batch review with one row per file. The temporary [UI restriction](contracts.md#batch-review-and-registration) applies before upload. |
| POST /api/batch/register | Registers every resolved row of the batch at once, with receipts. |
| POST /api/batch/discard | Discards the batch selections and temporary input. |
| GET /api/papers/{id}/approvals | Accepted execution approvals of this profile for the paper. |
| GET /api/attention?kind=pauses or reviews | Targets `{profile, paper, count}` for paused calls or waiting review items, across profiles, for notice navigation. |

### Command-line flags (as built, 2026-12-13)

| Flag | Effect |
|---|---|
| `-data-root DIR` | Application data directory. |
| `-dev-fake-cli DIR` | Use fake provider executables from `DIR` and the separate dev data root. |
| `-browser chrome\|none` | Open Google Chrome, or print the launch URL. |
| `-launcher` | Print launcher credentials on stdout without opening a browser. The macOS launcher uses it. |
| `-benchmark-reference FILE` | Optional JSON reference transcripts by paper digest and page. |
| `-migration-inventory` | Show the number of legacy papers and exit. |
| `-migrate-owner NAME` | Migrate the stopped legacy workspace to the named profile. Needs the user's approval for real data. |
| `-rollback-profile-migration` | Roll back an untouched migrated generation while the app is stopped. |

The dev launcher accepts `--dev-data-root DIR` and passes it as `-data-root`. A release launcher ignores it.

`-data-root` defaults to `~/Library/Application Support/Paper-EaTER-PANnel/`. Uploads stage under `tmp/`. The file service exposes only `papers/`. Each paper retains its source, frozen plans under `runs/`, and review events, payloads and previews under `review/`. The production operational database keeps its existing Application Support location. Each launch checks FileVault. An off period has one notice ID. Fetches and SSE warning hints leave it pending until the browser acknowledges it. An on result clears the issued marker.

The macOS dev build (`build/macos/build-app.sh --dev`) packages `cmd/fakecli` at `Contents/Resources/fakecli/fakecli`. It sets `PEPDevFakeCLI` to true in Info.plist and writes `"dev": true` to the support manifest. When the key is true, the launcher passes `-dev-fake-cli <Resources/fakecli>` to the backend. `InstalledRoutes` falls back to the shared executable for all three providers. The default build omits the key and the fake executable. It records `"dev": false`. Both builds run the scheduler. The build script signs each bundled executable before it signs the app.

For offline development, build `./cmd/fakecli` as `DIR/fakecli`. Provider-named copies or links in the same directory also work. Start the backend with `-dev-fake-cli DIR`. Its default root is `Paper-EaTER-PANnel-dev/`, with its own `app.sqlite`. Each selected route has a CLI, model and optional effort. To emulate a CLI change, write `DIR/fakecli.version` (the reported version) or create `DIR/fakecli.logout`. Three voters exercise a split on page 1, a near pair on page 2 and missing coverage on page 3. SSE notifications identify the paper, run where applicable and a launch-local snapshot version. After resync, refetch the paper list and active paper/review snapshots.
