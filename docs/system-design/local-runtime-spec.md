# Local runtime specification — design draft 0.1

Updated: 2026-11-16.

Scope: system design only. This document creates no application runtime, database, user data, or model evaluation. The V2.3 frontend planning baseline remains unchanged.

| Status | Meaning in this document |
|---|---|
| **Confirmed** | An existing accepted product constraint. Technical observations are labeled separately as Observed or Documented evidence; they do not approve a product design or establish working project integration. |
| **Proposed by us** | A concrete design for review. Proposal IDs P-01–P-08 identify the shared design across these documents. |
| **Unresolved / unfilled proposal** | A necessary choice or guarantee lacks evidence. U-01–U-07 identify the reason and required follow-up. |

Accepted product decisions remain authoritative in [design-status.md](../design-status.md). See [requirements](requirements.md) for constraints and [architecture](architecture.md) for transport, component ownership, and recovery flows. Earlier provisional decisions retain their qualification; this draft does not approve the whole six-stage workflow.

## Existing baseline and open technology choices

**Confirmed product constraints:** local macOS browser UI, English interface, Codex CLI and Claude Code as initial access routes, source preservation, and explicit approval before current-document Apply. Sources: [confirmed requirements](../design-status.md#decisions-confirmed-on-2026-11-14), [access preference](../design-status.md#access-preference), and [review lock](../design-status.md#confirmed-single-instance-execution-and-review-lock).

| Proposal | Concrete runtime design | Status and boundary |
|---|---|---|
| P-01 | TypeScript + React UI, built with Vite into static assets. | **Proposed by us.** Build-time tooling does not imply a Node.js runtime on the user's machine. Detailed screens remain deferred. |
| P-02 | Go backend with internal Go adapters that launch the selected CLIs as subprocesses. | **Proposed by us.** No additional Python runtime, separate SDK language, or desktop shell is required by this draft. |
| P-03 | Backend serves the UI and loopback HTTP JSON APIs; SSE carries progress events. | **Proposed by us.** See [architecture](architecture.md) for connection and event contracts. |
| P-04 | One subprocess and staging area per approved independent call. | **Proposed by us.** Working directories do not prove filesystem isolation; launch profiles remain U-01. |
| P-05 | SQLite owns app operational state and derived indexes; paper files own domain history. | **Proposed by us.** The whole database is not disposable. Driver and build choices remain U-03. |
| P-06 | Frozen approval preview, staged current revisions, and an Apply intent. | **Proposed by us.** No cross-store atomicity guarantee is claimed. See the persistence sequence below. |
| P-07 | Loopback token, Origin and path checks, and CLI-managed authentication. | **Proposed by us.** Provider credentials stay outside paper files and diagnostics. |
| P-08 | Embed built frontend assets in the Go binary; use PDF.js for source display. | **Proposed by us.** PDF extraction/OCR and release packaging remain unresolved. |

The comparison of LibreChat and assistant-ui remains recorded in [technology candidates](../design-status.md#technology-candidates). Optional assistant-ui can support later conversation controls; it is not a foundation requirement. LibreChat remains a whole-application alternative, not an assumed drop-in component of this stack.

### Stack rationale and alternatives — 2026-11-16

Status: assistant rationale and documented evidence, not a stack approval. The user requested a comparison of frontend, backend, and CLI-wrapper responsibilities. No framework, package, skill, or runtime was installed for this review.

| Layer | Proposed responsibility | Boundary |
|---|---|---|
| Frontend: TypeScript / React | Display source/candidates, collect item responses, show the final approval scope and separate processing/review/Apply outcomes. | Browser code sends commands and displays acknowledged state. React state is not the durable review record. |
| Backend: Go | Own approved execution plans, scheduling, canonical file publication, SQLite operational state, review persistence, Apply, and recovery. | Runs locally. Browser lifetime and job lifetime are separate. The language does not supply approval or recovery guarantees. |
| CLI wrapper: Go adapters inside the backend | Translate an approved call request into route-specific arguments, input, environment, and permissions. Collect events, output, errors, and cancellation observations. | Not a third application or a separate language requirement. Codex CLI and Claude Code remain external subprocesses. The wrapper does not decide scientific correctness or grant Apply approval. |

Example: selecting candidate A sends a frontend command to the backend, which durably records the response. This does not require a model call or modify current content. An approved rerun instead reaches the scheduler and CLI adapter, then returns separate candidates. Final Yes authorizes the shown change set; the backend Apply module records actual application outcomes.

TypeScript is the source language, React is the UI library, and Vite is the build tool. Browser execution uses the built JavaScript/CSS/HTML. TypeScript provides static checking, not runtime validation of external JSON. The React choice is motivated by component/state coordination across source, candidate, selection, and confirmation views, plus the optional assistant-ui conversation path. These are design judgments, not evidence that other UI libraries cannot implement the workflow. See [TypeScript](https://www.typescriptlang.org/docs/handbook/intro.html), [React build-tool guidance](https://react.dev/learn/build-a-react-app-from-scratch), and [assistant-ui custom runtime](https://www.assistant-ui.com/docs/runtimes/custom/overview).

React's documentation generally favors frameworks for common application concerns. A Vite client application leaves routing, data fetching, and state synchronization to us. The proposed local browser application currently has no established server-rendering or public-search requirement; that makes a static frontend with a separately owned local backend a reasonable proposal. It does not remove the need to design reconnection, loading, errors, accessibility, or runtime schema validation. [Vite builds](https://vite.dev/guide/build) produce static assets; their build toolchain need not be the installed application's server runtime.

Go is proposed because the current backend primarily coordinates external calls and local state, and because [Go embed](https://pkg.go.dev/embed) supports including built UI assets in the executable. [Go os/exec](https://pkg.go.dev/os/exec) supplies subprocess primitives. This is a packaging and maintenance judgment, not a measured performance advantage. Go still requires a TypeScript/Go contract, a selected SQLite driver, tested shutdown behavior, and any CLI/PDF dependencies. A single application binary does not mean a dependency-free installation. Command cancellation does not automatically terminate every descendant or enforce a sandbox.

| Backend alternative, retaining the browser UI | When it becomes attractive | Cost or evidence to examine |
|---|---|---|
| Go — current P-02 proposal | Executable-centered local distribution and explicit backend ownership receive priority, and maintaining Go is acceptable. | Two languages/toolchains; JSON contract synchronization; SQLite build and process-lifecycle verification. |
| TypeScript / Node.js — closest alternative | One implementation language and frequent coordinated UI/workflow changes receive priority. Shared types can reduce duplicated declarations. | Runtime validation remains necessary. Packaging, native dependencies, durable jobs, and shutdown still need design. Node supports asynchronous CLI processes and single-executable packaging; user-installed Node is not an unavoidable requirement. |
| Python | An evaluated Python PDF/OCR library becomes central to source preparation, or Python maintenance expertise provides a concrete advantage. | Extraction is still U-02. Interpreter/native-library packaging and per-platform verification remain necessary; they can be bundled rather than imposed on users. |
| Rust | Native components or team expertise justify it within the required local application. | Ownership/memory safety does not implement CLI isolation or Apply recovery. Current requirements do not demonstrate a need for this additional design/maintenance commitment. |

Primary capability references: [Node child processes](https://nodejs.org/api/child_process.html), [Node single-executable applications](https://nodejs.org/api/single-executable-applications.html), [PyInstaller operating model](https://pyinstaller.org/en/stable/operating-mode.html), and [Rust ownership](https://doc.rust-lang.org/book/ch04-00-understanding-ownership.html). Relative development effort and suitability above are our inferences. No project benchmark or packaging test was run.

Frontend alternatives are a separate decision. Vue or Svelte can be assessed against the same review requirements; React is not mandated by Go or by Modern Web Guidance. [Vue](https://vuejs.org/guide/introduction.html) and [Svelte](https://svelte.dev/docs/svelte/overview) document component-based UI development. No alternative prototype has been compared. The retained assistant-ui candidate can be used for a conversation component. [LibreChat](https://www.librechat.ai/docs/local) is a complete self-hosted application with its own services and deployment assumptions. Adopting it would change more than the UI library. A desktop shell is another independent decision; the browser baseline does not require one.

### Modern Web Guidance applicability — 2026-11-16

The user supplied [GoogleChrome/modern-web-guidance-src](https://github.com/GoogleChrome/modern-web-guidance-src). It is the source repository for authoring and evaluating coding-agent guidance. The consumption repository is [GoogleChrome/modern-web-guidance](https://github.com/GoogleChrome/modern-web-guidance). Treat it as a frontend development reference, not an application framework, backend choice, or runtime dependency. Its authoring environment is not a requirement for app users.

**Proposed use:** consult relevant browser-platform guides when detailed screen implementation is authorized. The guidance can inform React-generated HTML/CSS/browser behavior. Adapt examples to React lifecycle and DOM ownership. It does not define React application state, CLI permissions, storage authority, or Apply recovery.

| Project use | Relevant guide | Limit |
|---|---|---|
| Source/candidate panels | [Size-aware styling](https://github.com/GoogleChrome/modern-web-guidance/blob/main/skills/modern-web-guidance/guides/css/size-aware-styling.md) | Container-based layout can preserve the V2.3 information structure; it does not select a new screen layout. |
| Candidate/source differences | [Highlight text ranges](https://github.com/GoogleChrome/modern-web-guidance/blob/main/skills/modern-web-guidance/guides/ui-behaviors/highlight-text-ranges.md) | A visual highlight does not supply source alignment or an accessible semantic review state. |
| Final confirmation | [Dialog](https://github.com/GoogleChrome/modern-web-guidance/blob/main/skills/modern-web-guidance/guides/ui-components/dialog.md) | Modal use remains unselected. Only explicit Yes can issue approval; dismissal or stale return values must not do so. |
| Rename and review input | [IME-safe Enter submission](https://github.com/GoogleChrome/modern-web-guidance/blob/main/skills/modern-web-guidance/guides/forms/ime-safe-enter-submit.md) | English UI does not imply English-only user input. Avoid submission while composition is active. |
| Job and review status | [Progress](https://github.com/GoogleChrome/modern-web-guidance/blob/main/skills/modern-web-guidance/guides/ui-components/progress.md) | Domain rules still distinguish processing, review, and successful Apply. |
| Large review collections | [Break up long tasks](https://github.com/GoogleChrome/modern-web-guidance/blob/main/skills/modern-web-guidance/guides/performance/break-up-long-tasks.md) | Frontend responsiveness and model-call concurrency are separate concerns. |

The guidance uses Baseline Widely available by default and supports fallbacks for less widely available features. Choose our supported browser/version matrix under U-06 and validate those paths; macOS alone does not establish Safari/Chrome equivalence. See the [official compatibility policy](https://developer.chrome.com/blog/cross-browser-by-default). Built-in AI guidance does not change the selected CLI routes. Upstream evaluations do not validate this application's source fidelity, accessibility, or recovery. Installation and adoption as a project skill have not occurred.

## Local inventory

These locations are **Proposed by us**, not installed paths or newly created files. The user selects the existing paper workspace location; the app does not move it into app support storage.

| Location or category | Proposed content and ownership |
|---|---|
| Application binary | Go backend with embedded static frontend. The launcher opens the local browser. Installation destination is U-06. |
| User-installed CLI tools | Codex CLI and Claude Code, discovered by configured binary path or PATH. Availability is checked without reading credentials. |
| `~/Library/Application Support/Paper-EaTER-PANnel/settings.json` | Versioned app preferences, configured workspace roots, CLI paths, and non-secret route settings. |
| `~/Library/Application Support/Paper-EaTER-PANnel/app.sqlite` | Jobs, leases, app sessions, and derived paper/review indexes. Backend is the writer. |
| `~/Library/Logs/Paper-EaTER-PANnel/` | Redacted diagnostic logs: failures, timing, and recovery observations. Exact rotation/deletion policy is U-04. |
| `~/Library/Caches/Paper-EaTER-PANnel/` | Reconstructible display assets only. Source evidence, accepted revisions, and uncommitted operation evidence do not belong here. |
| User-selected paper workspace | Accepted source, call results, current result, review history, and proposed per-call work artifacts listed below. |
| Credentials | Existing CLI-managed authentication. No copied token store, credential inspection, or paper-level secret fields. |

Transient request buffers and subprocess pipes are memory state. Staging needed for an incomplete call or Apply is recovery evidence, not automatically a disposable temporary file. A retained source screenshot is also not a cache merely because it can be displayed again.

## Accepted per-paper layout and formats

**Confirmed design baseline:** the [workspace and naming decision](../design-status.md#naming-convention-and-proposed-workspace-structure) remains authoritative. These files describe the agreed application layout; they are not claimed to exist as generated user data. Preserve paper-directory naming and joint content/name approval.

| Workspace entry | Accepted purpose |
|---|---|
| `source/` | Original input PDF and source evidence. |
| `runs/<run-id>/calls/<call-id>/result/` | Independently retained call results. Incoming candidates remain separate from the current document. |
| `current/` | Current approved result. The exact revision/snapshot mechanism is still a proposal. |
| `review/` | Review proposals and decision/application history. |
| `manifest.json` | Stable paper identifiers and path mappings. |
| `run.json` | Run scope, configuration, and status. |
| Per-call `provenance.json` | Generation conditions for each call. |
| `review/proposals/<proposal-id>.json` | Proposed changes. |
| `review/events.jsonl` | Review decisions and actual application outcomes, recorded distinctly. |
| `review/review-summary.md` | Human-readable review history. |

The common result layout includes these formats:

| Result entry | Accepted content and boundary |
|---|---|
| `<paper-name>.md` | Whole-paper document beginning with the title. |
| `document.json` | Section and paragraph hierarchy, stable element IDs, source mapping, relationships, and uncertainty. Exact fields remain open. |
| `bibliography.json`, `citation.bib` | Bibliographic fields and evidence; BibTeX is generated from confirmed bibliographic information. |
| `sections/<section-id>.md` | Section text with individually addressable paragraphs. Separate files for each paragraph are not the default. |
| `figures/<figure-id>/` | Figure image, `caption.md`, and `figure.json`. Preserve original image formats where feasible; rendered PDF regions use PNG. |
| `tables/<table-id>/` | `table.json` for cells, merged-cell structure, and notes, plus a source image. CSV is an optional additional representation for simple tables. |
| `equations/<equation-id>/` | A `.tex` expression, source image, and JSON for mapping and uncertainty. |

Approval records identify the selected run/call, result revision, element scope, current/proposed values, source evidence, renames, decision time, and application outcome. The document contains a summary and references; full history remains in separate files. See [provenance placement](../design-status.md#initial-provenance-placement-and-next-scenario).

**Confirmed retention:** keep previous outputs until manual deletion. No automatic age-, count-, or storage-based deletion of retained evidence is authorized. Any future cache/log cleanup must define its scope separately. See [retention](../design-status.md#result-retention-clarified-on-2026-11-14).

### Proposed additions to the accepted layout

| Entry | Proposal and purpose |
|---|---|
| Per-call `input-manifest.json` | P-04: exact input paths, source hashes, page/region references, prompt/schema versions, approved call scope, and CLI capability snapshot. |
| Per-call `work/` | P-04: isolated candidate work and staged artifacts. Successful collection creates the retained `result/`; incomplete work remains identifiable. |
| Per-call `events.jsonl` and `stderr.log` | P-04: provider event envelope and redacted diagnostics. Preserve unknown event types; exclude credentials and auth headers. |
| `current/revisions/<revision-id>/` | P-06: immutable, validated result revisions. The common result layout is stored inside each revision. |
| `manifest.json` active-revision reference | P-06: identifies the active result revision using stable IDs and relative paths. Its exact schema is proposed. |
| `review/responses/<response-id>.json` | P-05/P-06: immutable response payload referenced by a durable review event. |
| `review/apply/<apply-id>.json` | P-06: immutable intent containing approval reference, base/target revision, staged hashes, and proposed path changes; events record subsequent outcomes. |

These additions refine the [proposed revision contract](../design-status.md#revision-and-approval-contract). They do not replace the accepted files. `run.json` records observed run facts and configuration; it is not a second queue authority competing with SQLite.

## Separate state, history, logs, and caches

**Proposed by us (P-05):** assign one authority to each fact. A derived copy can lag its source, but must identify the last indexed event or revision.

| Purpose | Authority and writer | Recovery boundary |
|---|---|---|
| Operational state | App SQLite; backend scheduler owns jobs, process leases, and app sessions. | Database loss loses operational facts. Paper history alone cannot recreate every lease or queued action. |
| Review / provenance history | Paper files; backend review and collection services serialize changes per paper. | Replay acknowledged events and referenced immutable payloads. Never infer approval from a UI selection or database index alone. |
| Current approved content | Immutable revision plus manifest active-revision reference; backend Apply service. | Recover against the durable Apply intent and recorded outcomes. A pointer and external rename are not one transaction. |
| Diagnostic logs | App log files and per-call diagnostics; backend logger. | Useful for diagnosis; not authoritative evidence of approval or successful Apply. |
| Derived indexes / caches | SQLite index tables and reconstructible cache files. | Rebuild from paper files using stable IDs, revisions, and event watermarks. |

For a review response, first write and sync its immutable payload, then append and sync the referencing JSONL event. Only then acknowledge the response as saved to the UI. A crash before the event leaves an unacknowledged orphan payload. A crash after the event can leave the database index behind; replay catches it up.

Event IDs and client request IDs support duplicate detection after a lost acknowledgment. Recovery must detect an incomplete final JSONL record and avoid treating it as a committed response. Exact filesystem sync and repair behavior remains U-04; this sequence is a design proposal, not a proven durability guarantee.

## Optional SQL database investigation

The earlier optional-SQL investigation now has a concrete **Proposed by us** choice, P-05: files plus database-owned operational state. File-only storage and files plus a wholly rebuildable database remain alternatives, but are not the active draft. SQLite is not yet user-confirmed or instantiated.

| Logical table group | Proposed role |
|---|---|
| Jobs and call attempts | Approved execution references, queue/dispatch state, and attempt identity. Observed process outcomes reference authoritative per-call provenance; any indexed outcome is a derived copy. |
| Leases and app sessions | Single-instance coordination, active process ownership, and reconnectable app state. A lease does not prove that a process is alive. |
| Paper / review indexes | Searchable projections of manifests, revisions, items, responses, and review summaries. These tables are derived. |
| Schema metadata | Schema version, migration record, and per-paper index watermark. Exact SQL columns and driver remain U-03. |

Propose a single serialized database writer and short transactions. Do not hold a database transaction across CLI execution or filesystem work. Paper-file durability and index updates use explicit intent/outcome records; they do not pretend to share one commit.

Propose explicit `PRAGMA journal_mode=DELETE` and `PRAGMA synchronous=EXTRA` on the writer connection, then read back the effective values. SQLite documents one writer at a time; EXTRA adds directory synchronization after journal removal in DELETE mode. These settings do not establish cross-store durability or a filesystem guarantee for this app. See [SQLite transactions](https://sqlite.org/lang_transaction.html) and [synchronous](https://www.sqlite.org/pragma.html#pragma_synchronous).

Back up operational SQLite state using a consistent database backup or a verified quiescent-copy procedure. A live `.db` file copy is not the backup design. Coordinate the database snapshot with paper event/revision watermarks and settings; define which jobs restore as interrupted. See [SQLite backup API](https://www.sqlite.org/backup.html). Cross-store backup, restore, and deletion behavior remains U-04.

For Apply, persist the frozen approval and intent, validate and sync the staged revision, then publish its active-revision reference and record the observed outcome. Naming operations require their own recoverable steps. A partial content/rename outcome must remain visible; it cannot be relabeled as complete. See [architecture](architecture.md) for the full P-06 sequence.

## CLI adapter and runtime evidence

**Observed local evidence, 2026-11-16:** version/help commands reported Codex CLI `0.169.0` and Claude Code `2.1.325`. These are observed versions, not supported-version pins. No model call, login, credential inspection, or project integration test was performed. Codex help emitted a PATH-alias permission warning but still returned help.

| Route | Documented / locally observed capability evidence | Unverified project behavior |
|---|---|---|
| Codex CLI | Local help and official docs show `exec`, `--json` JSONL events, `--output-schema`, `-o` final output, `--image`, and explicit session-ID resume. | Model access, source completeness, output fidelity, cancellation durability, and a restricted launch profile. Direct PDF attachment was not established. |
| Claude Code | Local help and official docs show `-p`, JSON/stream-json, `--json-schema`, explicit resume, `--restricted`, and `--safe-mode`. | Exact combined launch behavior, inherited policy effects, source completeness, and artifact handling. |

Codex runs read-only by default. Permission profiles and legacy sandbox settings do not compose; MCP and other external tool surfaces have separate controls. Working directory selection alone is not an isolation contract. Sources: [noninteractive mode](https://learn.chatgpt.com/docs/non-interactive-mode), [command reference](https://learn.chatgpt.com/docs/developer-commands?surface=cli), and [permissions](https://learn.chatgpt.com/docs/permissions).

Claude `--restricted` confines built-in file tools to working directories; `--safe-mode` disables customizations while preserving normal authentication. Managed policy still applies. Bash sandboxing does not cover every tool or integration. Sources: [CLI reference](https://code.claude.com/docs/en/cli-reference) and [sandboxing](https://code.claude.com/docs/en/sandboxing).

Claude `--bare` does not use OAuth/keychain login, so it is not the proposed subscription-auth default. `--permission-prompts none` denies unresolved prompts. Structured output can be absent; inspect the final result as well as exit status. SIGTERM leaves an unfinished turn; SIGINT and resume have different semantics. Source: [programmatic execution](https://code.claude.com/docs/en/headless).

Claude Read supports images and PDFs. Images may be resized; PDF page-range reads depend on `pdftoppm`, and pages are bounded per read. This does not demonstrate source fidelity for the project. Source: [Read tool behavior](https://code.claude.com/docs/en/tools-reference#read-tool-behavior). Packaging this dependency remains U-02/U-06.

### Proposed Go adapter contract

| Operation | P-02/P-04 contract |
|---|---|
| Probe | Report binary/version/capabilities without treating availability as successful authentication. |
| Prepare | Freeze run/call ID, model route, input manifest, prompt/schema versions, approval reference, staging path, and permission profile. |
| Start | Launch argv directly with controlled environment and stdin; do not construct a shell command from user text. Start a fresh session for each independent call. |
| Observe | Consume stdout and stderr separately. Normalize lifecycle events and preserve provider types, session ID, and raw payload references. |
| Collect | Validate final event, exit status, schema, artifact presence, and permitted paths. Missing output, observable failure, and semantic disagreement remain distinct. |
| Cancel / resume | Track process ownership, request interruption, and bound escalation. Resume only the recorded provider session; never silently turn recovery into another independent call. |

The proposed contract gives candidate-producing processes no write permission to the active document. The backend Apply service owns canonical publication. Before enabling route execution, require a verified input and permission profile; an unsupported profile must not launch with broader access. Exact executable permissions, child-process cleanup, symlink/path enforcement, input limits, and cancellation behavior remain U-01. Do not silently add replacement calls, paid API fallback, or new model routes.

### PDF display and extraction boundary

P-08 proposes PDF.js for source display, page navigation, and region overlays. Its text API normalizes whitespace, and its structure tree can be absent. It therefore does not establish the required lossless document-extraction contract. See [PDFPageProxy](https://mozilla.github.io/pdf.js/api/draft/module-pdfjsLib-PDFPageProxy.html).

Use matching PDF.js library and worker versions in a future build. See the [PDF.js FAQ](https://github.com/mozilla/pdf.js/wiki/Frequently-Asked-Questions). Backend text extraction, reading order, table/equation mapping, crop fidelity, and conditional OCR remain an unfilled proposal, U-02. Do not add a Python dependency or OCR engine without resolving that evidence.

## Installation and lifecycle evidence still needed

P-08 proposes a Go executable with embedded frontend assets. The user runs the local backend and opens its browser UI. Selected CLIs remain separately installed and authenticated. A separate desktop shell is not required by this draft. Exact install location, supported versions, signing, and update mechanism remain U-06.

P-07 proposes loopback binding, a per-launch token, accepted-Origin checks, and backend validation of paper IDs and resolved paths. Browser requests cannot supply unrestricted filesystem paths or command strings. Authentication remains CLI-managed. See [architecture](architecture.md) for transport and access boundaries.

| Unresolved ID | Unfilled part and reason | Evidence required before implementation |
|---|---|---|
| U-01 | CLI launch, input, isolation, and cancellation are documented only in parts. | Verify exact flags with fixtures; demonstrate allowed source access, blocked current writes, complete input delivery, and child-process termination. |
| U-02 | Extraction/OCR fidelity has no selected implementation. | Define preservation criteria and compare text, reading order, tables, equations, crops, and scanned-page handling when evaluations are authorized. |
| U-03 | SQLite driver/version/build are not selected. | Compare Go integration and packaging implications; specify supported versions, schema constraints, migration procedure, and checked PRAGMA behavior. |
| U-04 | Crash durability, rename recovery, backup, and deletion span stores. | Verify Darwin file/directory synchronization, pointer publication, incomplete JSONL recovery, disk exhaustion, restore, and explicit deletion behavior. |
| U-05 | Cross-run vote grouping and unavailable query-1 fallback remain incomplete. | Define cohort identity and fallback evidence without changing accepted strict-majority or user-choice rules. |
| U-06 | Distribution, minimum macOS, architectures, signing, and licenses are unselected. | Produce a dependency/license inventory and installation/update matrix, including optional PDF tools. |
| U-07 | Resource measurements and defaults do not exist. | Measure memory, disk, rendering, CLI concurrency, startup, and interruption behavior when implementation/evaluation is authorized. |

Browser closure and backend exit are separate events. Preserve the accepted background, force-stop, and orderly-exit choices; do not infer that closing a tab cancels jobs. Update/migration must preserve prior paper files and verify schema compatibility before writes. Removal must distinguish the application, operational database, caches, and user-retained workspaces.

No automatic cleanup, credential migration, architecture acceptance, or implementation completion follows from this draft. The next review can accept or revise P-01–P-08 and schedule evidence for U-01–U-07 without reopening the accepted frontend or paper-file baseline.
