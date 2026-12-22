# Paper-EaTER-PANnel

Project version: `v1.2` (2026-12-13).

Development README, revision 0.1. This revision identifies the document, not a software release.

## Status at a glance — 2026-12-17

![PDF path by layer](docs/diagrams/pdf-path-by-layer.svg)

[Open the diagram page](docs/diagrams/pdf-path-by-layer.html). Built and verified with fake CLIs only: launch, profile choice, import, plan, approval, calls, review, preview and Yes/No confirmation. Yes records the approval only. Apply writes, renames and export are not built, so the user does not yet receive a final output. Real provider calls need separate authorization.

- **Branches.** The first round continues from `dev` on `llm-centric-parser`, `front-n-back` and `ui-design`. Preserve the merged `output-spec` branch.
- **Current work.** See the [current handoff](docs/open-design.md#current-handoff) for scope and open checks. Profile acceptance remains open in [#24](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/24).
- **Parser history.** The [history of decisions and experiments](00_Bechmarking-History--putative/LLM-parser-decisions-and-experiments-history.md) is the entry point to the parser work.
- **Design.** Read the [frontend and launcher decisions](docs/design-status.md#frontend-and-launcher-decisions) alongside V2.3. The [parser draft](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/blob/6fc5cb636bfc2ae351f8c06fae3ade16692f5b41/00_Bechmarking-History--putative/000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROTOCOLS/v0.1-draft/README.md) and the app output specification in [#18](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/18) have different scopes.
- **API and flags:** the [UI loop routes, profile routes and command-line flags](docs/system-design/local-runtime-spec.md#profile-routes-as-built-2026-12-13).

The [local profile implementation and acceptance record](docs/open-design.md#implementation-verification) lists the tested workflows and remaining user walk-through.

## Purpose

This project aims to deliver information from scientific papers to an LLM without omission or distortion. Source fidelity is the primary objective. This objective is not a claim that the project can guarantee error-free delivery.

The design must address text, numbers, symbols, equations, figures, tables, captions, references, and their relationships. A readable output alone does not establish fidelity. The design must also address how a user or model can check information against the source.

## Design checkpoint — 2026-11-17

Historical context. Use the current handoff above for priorities.

Current frontend baseline: [V2.3 application flow and three-screen wireframe](docs/diagrams/app-data-flow-v2.3.html) · [overview SVG](docs/diagrams/app-data-flow-v2.3.svg) · [wireframe SVG](docs/diagrams/review-wireframe-v2.3.svg).

The user designated V2.3 as the final frontend planning baseline for this stage. It consolidates Review workspace, Final confirmation, and Review summary responsibilities and accepted transitions. Detailed screen layout and controls are deferred until actual screen design. Existing flowchart geometry and the supplied blue/aqua/yellow palette are retained. Open backend mechanisms and the historical six-stage state machine are not thereby approved.

The November checkpoint covered [system design draft 0.2](docs/system-design/README.md), the [22-item review ledger](docs/system-design/review-improvements.md), and the [system connection diagram](docs/system-design/diagrams/system-connections.html). The user delegated engineering refinement using Confirmed / LLM-Confirmed / Proposed / LLM-Proposed / Unresolved and expressed a tentative Go preference. The assistant selected eight engineering cores, including TypeScript/React, Go adapters, JSON/fetch-SSE and split storage authority, as LLM-Confirmed. Shared contracts and recovery protocols are now explicit. Concrete driver/extraction/profile candidates are LLM-Proposed. Human choices and empirical evidence remain separate; no product implementation or runtime verification is claimed. Detailed frontend layout remains deferred.

Latest [review-policy decisions](docs/design-status.md#review-policy-clarifications--2026-11-16) include retained selections, joint content/rename approval, explicit overrides, and missing-output handling. The document contains a provenance summary and references to full history in separate workspace files. The LLM-Confirmed storage design preserves that baseline: paper files own domain history; SQLite owns operational state and derived indexes. The entire database is not disposable. Driver/build and recovery evidence remain EV-03/EV-04.

Review detail: [interactive HTML/SVG flowchart](docs/diagrams/review-workflow.html). It separates accepted requirements from provisional/open transitions. [Issue update publication record](docs/design-status.md#issue-publication-and-vector-flowchart--2026-11-15).

Related decisions: [override help, one-stop termination, and provisional linked-change grouping](docs/design-status.md#follow-up-decision-override-help-termination-choices-and-provisional-dependencies). Joint content/rename approval and distinct processing/review/Apply completion levels are also recorded. These flows are consolidated in V2.3; detailed screen review is deferred until actual screen design. The Yes/No gate is Confirmed. Draft 0.2 selects scoped freeze, write-protection, and recovery contracts as LLM-Confirmed; destructive recovery choices remain H-02 and runtime evidence remains EV-04.

The [November handoff](docs/open-design.md#next-session-handoff--2026-11-16) and [review](docs/open-design.md#system-design-review--2026-11-17) preserve the earlier sequence.

Latest [review-policy answers](docs/design-status.md#review-policy-clarifications--2026-11-16): rejection leaves the item unresolved; users may approve an unchanged result at its review stage. Show review information in the completion summary. Let the user decide how to handle missing candidates. Strict majority must exceed one half of the planned calls; missing outputs do not reduce the denominator. A / A / missing / missing / missing is a disclosed overall failure with 2/5 agreement. Users may inspect the original screenshot and select A explicitly; retain the failure, agreement, and human-selection records separately.

## Current stage

The project is in system-design refinement. Draft 0.2 selects the engineering core while retaining human choices and empirical gates. Implementation started on 2026-12-12 on branch `implementation-v-1-2` with the [override vote resolution package](docs/design-status.md#first-implementation-override-vote-resolution--2026-12-12) (`internal/review/vote`, unit-tested only). The approved [EV-01–EV-07 evidence run](docs/design-status.md#evidence-run-ev-01ev-07--2026-12-12) (52 provider calls on fixture papers) followed; every evidence gate is now Partially observed, not closed. The [quit route](docs/design-status.md#quit-route-and-spine-panel--2026-12-12) was decided after a throwaway prototype (commit `d8777a9`, since removed). The launcher and scheduler were integrated on 2026-12-12. On 2026-12-13 the [one-loop UI](docs/design-status.md#one-loop-ui-implementation--2026-12-13) was merged: upload, plan, approval, fake-CLI calls, review and Yes/No confirmation, with Apply writes excluded. The December 13 implementation handoff reports that the revised dev launcher check passed outside the sandbox. The user completed the [C6 walk-through](docs/design-status.md#c6-user-walk-through) with the fake Codex route and a one-page extract. The user confirmed [clickable native launcher notices](docs/design-status.md#native-launcher-notices) for CLI-change pauses and pending review; the launcher now shows both. "Account" means a [user profile](docs/design-status.md#user-profile-account--2026-12-13). Profile steps 7–9 (ownership and migration, batch import and bibliography, scheduler limits and quota holds) are in `dev` (commit `4cb8be8`). See [profile acceptance](docs/open-design.md#implementation-verification).

### Toolchain

Observed on the development Mac on 2026-12-13. These are the versions the code is built and tested with, not a support matrix.

| Tool | Version | Role |
|---|---|---|
| macOS | 27.2.1, Apple M5 Pro (arm64) | target platform (H-03) |
| Go | 1.27.5 (`toolchain go1.27.5` in `go.mod`) | backend; `build-app.sh` builds with `GOPROXY=off` and `-mod=readonly` from the local module cache |
| Node / npm | v26.8.1 / 11.19.0 | **build time only**: `web/` is built with Vite and embedded in the Go binary; users need no Node |
| Swift | 6.4.2 (Command Line Tools, no Xcode) | `.app` launcher |
| Google Chrome | 158 | supported browser; `scripts/test` uses it headless |
| Poppler | 26.12.0 | `pdfinfo`, `pdftotext`, `pdftoppm` for import and evidence |
| Python | 3.12, standard library only | `build/macos/check-launcher.py`; no virtual environment needed |

Frontend packages are pinned at exact versions in `web/package-lock.json` (`npm ci`). PDF.js comes from `pdfjs-dist` 6.5.438 and is bundled.

Two scripts run the current source with fake provider CLIs. Neither makes a model call or uses the real `Application Support` folder.

```sh
scripts/dev              # build, run the app on .tmp/dev/data and open Chrome
scripts/dev --app        # same data, through the dev app bundle (menu bar, native windows)
scripts/dev --data .tmp/dev/fresh-1   # a new data folder under .tmp/ for a fresh start
scripts/test             # one-off lifecycle check in headless Chrome; removes its data after a pass
scripts/test --keep      # keep the data, log and screenshots of the check
```

- `scripts/dev` keeps its data between runs. The data folder must be under `.tmp/`. `--no-browser` prints the launch URL instead of opening Chrome. `--app` uses `build/macos/build-app.sh --dev` and sets no new bundle ID.
- `scripts/test` builds the app, starts it on a new folder `.tmp/test-run.*`, and runs `scripts/test-ui/lifecycle-flow-check.mjs`: profile, Home, Import (non-PDF stop, three PDFs in one batch), Plan (single-paper halt), Run (preview and run on one screen), Review, Finalize, Done (export), the Dashboard Done filter, and the shell layout at 800×600, 1024×768 and 200 % zoom. It needs Node 22+, Google Chrome and the fixture PDFs in `testdata/fixtures/`. After a failure it keeps the folder and prints its path.

The product UI is at `/ui/`; `/` redirects there. Without `-data-root`, fake mode uses its own data root (`Paper-EaTER-PANnel-dev`).

With profiles, the browser first asks whose profile to use. Legacy single-root workspaces need migration: run `-migration-inventory` first. `-migrate-owner NAME` and `-rollback-profile-migration` act on a stopped app; real migration needs the user's approval. All flags are listed in the [runtime specification](docs/system-design/local-runtime-spec.md#command-line-flags-as-built-2026-12-13).

Build the ad-hoc signed dev app and run its fake-CLI and quit checks in a temporary home directory. The dev launcher accepts `--dev-data-root DIR`.

```sh
build/macos/build-app.sh --dev
python3 build/macos/check-launcher.py
```

Required tools and local environments may be installed when needed for agreed work. No environment is required for the current document edits. Environment setup does not select the final implementation language or authorize model evaluation.

Go is the LLM-Confirmed backend baseline under the delegated design review. The user's Go preference remains tentative; this is not final user approval of the stack. The local installation was verified on 2026-11-13: `go version go1.27.4 darwin/arm64`. On 2026-12-12 the user upgraded to `go1.27.5` to clear two standard-library vulnerabilities reported by `govulncheck`. These observations are not a supported-version pin. For setup on another Mac with Homebrew, install and verify it with:

```sh
brew install go
go version
```

See the [Homebrew Go formula](https://formulae.brew.sh/formula/go) and the [Go installation guide](https://go.dev/doc/install). The installation request does not authorize project implementation or evaluation.

This project has an independent design scope. The previous project's extractors, processing sequence, output format, and evaluation boundaries do not constrain this design. Previous work remains unchanged and can provide historical evidence.

Integration with `caffeine-pour-over` is outside the current scope.

## First-version scope confirmed on 2026-11-14

Build a minimal local macOS web app, used through a browser, wrapping LLM-assisted PDF documentation. Support both Codex CLI and Claude Code through local execution. All interface text is English; multilingual UI is deferred. LibreChat and assistant-ui are comparison candidates, not selected dependencies. Possible later RAG document search informs that comparison but is outside the first-version requirement.

Serve existing LLM users who repeatedly study papers in depth, including users with limited computer skills. Reuse existing PDF text and consider OCR where necessary. Initial inputs are English online academic PDFs, normally not physical-print scans, in expected batches of up to ten papers (not a hard application cap). Preserve original wording, content order, human-readable characters, complete figures, captions, equations, tables, references, line breaks, and paragraph boundaries. Layout cleanup must respect those requirements; visual-wrap handling remains to be designed. Do not add translation, summaries, or explanations to the documented source.

Support reading the result in the app and manually downloading it for another LLM with equal priority. Keep files and results locally; input transmission to the selected model service is explicitly permitted. Preserve external links. Web full-text/supplementary retrieval is a possible later feature; if added, use a selection list before retrieval. Exact export formats, supported external material, and source-navigation precision remain open.

Use one user-designated local storage root. Users can configure a preferred location within their own directory as the default storage path; do not hard-code a project-owned output location. The initial fallback path and behavior when changing this setting remain open.

Each processor LLM call sees only one paper or its selected portion; batches keep paper contexts separate. Later cross-paper integration and use are left to the user.

**Changed by the [2026-12-20 decision](docs/design-status.md#standard-parser-pipeline--2026-12-20):** a run is one whole-paper call. Page calls, page selection, partial reruns and 3 or 5 votes are not offered. The two paragraphs below and the partial-rerun rules record the earlier design.

Support multiple papers and parallel calls with a near-real-time queue Dashboard. Users choose whole-paper or partial scope and 1/3/5 vote configurations. Each selected method has its own cohort of 1, 3 or 5 independent voters for each covered page. A whole-paper call contributes once per covered page. Reruns have separate cohorts. Pending items can trigger a user-selected independent run of a portion or the whole paper, with fresh model and CLI choices. Users assign the CLI and model per call. Initially populate calls with the same setting, allowing individual changes or the same model for all calls.

The pending review interface must offer partial rerun and whole-paper rerun (total rerun), with a fresh choice of 1/3/5 voters per selected method and per-call CLI/model settings. An app-proposed rerun is another available option: the app proposes the scope and CLI/model configuration, and the user reviews and approves the configuration before execution. This proposal route is optional; users can configure a rerun directly. Additional pending actions and the detailed interaction remain open. Approval to execute a rerun is separate from Apply confirmation for document changes; automatic extra calls without user approval are not authorized by this requirement.

When a rerun scope overlaps user-edited content, show the overlap and let users choose whether to include those portions for comparison or exclude them from processing. Default to inclusion: preserve the current edited document and retain new outputs separately for comparison. Only user-selected changes confirmed with Apply update the document. Show any exclusions in the effective processing scope, including for whole-paper selections. Retain previous execution results until the user manually deletes them. Do not automatically delete results based on age, execution count, or storage usage. Detailed deletion controls and handling of linked assets remain to be designed.

Disclose minority candidates under a strict majority. Minority status alone creates no review item. Every near-match still requires user judgment. The additional safeguard in [#17](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/17) remains unselected. The default call method still awaits benchmark evidence. Mark uncertain items `pending` without stopping ongoing work, remaining portions, or other papers. Review or independent reruns may occur while processing continues. Dashboard distinguishes processing completion from review completion.

Comparison first aligns structure, then examines content within corresponding elements, including sentences and characters within paragraphs. Provenance records generation metadata; different CLI/model values do not themselves constitute content disagreement. Normal review requires human inspection of every figure against the source for identity, complete area coverage, and caption association, even when automated comparisons agree. Explicit override after warning may proceed with unreviewed figures; preserve the unreviewed status and override history. Figures awaiting review remain pending without blocking processing. The UI must distinguish required figure review from a detected discrepancy. Users can approve an unchanged result at the relevant review stage; exact controls remain to be designed. Corrections still require Apply.

Result inspection starts with the paper title. Bibliographic information supports citation and naming. The user-defined filename stem is `<년도>__<저널>__<약칭>__<타이틀>__<기타 사항>`; the abbreviation uses a paper-stated method/tool/database or similar resource name first, then a user-defined short identifier if no such name exists, and finally an app-proposed identifier for user review if neither is available. Preserve original resource names and distinguish proposed identifiers from source-derived names. Other field details and filesystem normalization remain to be specified. The local workspace baseline is accepted: a per-paper directory containing source/, runs/, current/, and review/, with Markdown/JSON documents, separate figure/table/equation assets, BibTeX from confirmed bibliographic metadata, and readable proposal/approval records. Approval decisions and successful application are recorded separately, referencing stable IDs and revisions. Paragraphs are addressable within section files rather than separate files by default. See the detailed layout in docs/design-status.md. Precise metadata fields remain to be specified; downstream export packaging remains deferred.

For the filename year, use the official citation publication year for the input paper version; for a preprint, use the release year of the input version. If unavailable, use unknown-year and request user confirmation. Show the year and its source evidence for review and correction. DOI is included in bibliographic metadata when available, with source evidence; it is not an additional filename field.

For the filename journal field, use an abbreviation only when config/journal-abbreviations.json contains a matching entry; otherwise use the full journal name. The table is initially empty. Replace spaces in this filename field with hyphens, preserving the full name in bibliographic metadata. Preprints use the input repository name; unidentified journals/repositories use unknown-journal with user confirmation. This journal mapping is separate from the method/tool/database abbreviation field.

The filename title uses the full title of the input version, preserving case, numbers, and scientific notation, with spaces replaced by hyphens. Preserve the original title in bibliographic metadata. Filename conversions require user confirmation of the original and proposed values. Preserve Greek letters and subscript/superscript notation where representable; do not silently transliterate, flatten, delete, summarize, or truncate. Unsupported notation and filesystem-limit cases require reviewed alternatives. config/filename-title-mapping.json records the design rules and explicitly provisional character mappings; exact replacements and filesystem validation remain detailed design work.

When filename conversion is needed, the accepted fallback order is character-name notation (for example [solidus]), then explicit Unicode code-point notation (for example [U+002F]) if a reliable name representation is unavailable. If neither name nor code point can be identified, use a numbered placeholder such as [unknown-symbol-01], linked to source evidence while preserving the original title. The computer selects the appropriate fallback level and constructs the complete proposed filename automatically. The user reviews and confirms the final proposal before application, regardless of which fallback levels were used. Do not request separate approval at each fallback step or for each individual character. Show all conversions and their levels within the final proposal. Approving a placeholder does not establish the scientific meaning of the symbol. The selected policy is conservative portability: propose conversion for characters or names that can cause problems in other major environments, and also validate the actual destination. This does not authorize transliteration of representable scientific notation or guarantee compatibility with every environment.

The other-details suffix follows `__` and contains an LLM-proposed, very short subject/category descriptor at the specificity of the paper's keywords. General papers use the subject alone; append preprint/review information only when applicable, after the subject. Preserve source keywords separately from generated labels. Users can edit identifying text; version/collision disambiguation may be proposed when needed. Do not automatically add Run IDs, CLI/model, or approval status. An empty entry receives a proposed descriptor rather than silent omission. Exact vocabulary, delimiters, and unavailable-subject handling remain to be designed; the final filename is reviewed and approved as a whole.

For filename collisions, append a proposed -v<n> discriminator to the other-details field and obtain approval of the complete filename before application. Never overwrite an existing result or shorten the full title automatically. The collision counter is separate from the paper's actual publication/preprint version and execution revisions.

If length constraints require shortening, propose a sufficiently shortened filename for final user approval and append the exact marker shortend-file last within the existing other-details field, before the extension and after any collision suffix. It is not a separate filename field. Validate the complete candidate including all suffixes and its destination path. Preserve the original full title and the naming exception in metadata; no automatic truncation or silent application is permitted.

Users select candidates per paragraph, figure, table, and bibliographic field, including results from different calls. Assemble selected changes into a visible change set for final approval and Apply; show dependencies such as figure/caption together for review. Candidate selection alone does not approve or apply changes.

Run one application instance at a time, with parallel paper processing and CLI/model calls inside that instance. While a document is under active review, additional change proposals may be shown, but Apply and application-controlled updates to that document are blocked. Store candidate outputs separately and allow other work to continue. The Yes/No approval route and retained-selection return are accepted. Draft 0.2 specifies the instance, review-mutation, and versioned approval boundaries as LLM-Confirmed in [architecture](docs/system-design/architecture.md). Enforcement and multi-tab behavior remain unverified under EV-04/EV-05; no automatic unlock or unsolicited Apply is implied.

The result-selection and approval interface must expose the internal structured output and all items subject to approval, not only figure/caption previews. This includes the extracted paper title, structured content, source mapping, relationships, uncertainty, provenance, citation information, and proposed result file/folder names or renames where present. Users must be able to inspect the approval scope and proposed changes before approval. Distinguish source-derived bibliographic information, execution metadata, and filesystem proposals. Existing naming decisions remain Confirmed. Draft 0.2 selects minimum field groups and snapshot-bound approval as LLM-Confirmed in [shared contracts](docs/system-design/contracts.md). Citation formats, detailed naming validators, and remaining element fields still need specification; screen-level approval controls remain H-04.

Offer optional in-app CLI-based review chat in a workspace with source images and intermediate questions/choices. Show before/after changes. Save review responses separately from final approval and actual Apply; users can approve unchanged content without a correction. [Shared contracts](docs/system-design/contracts.md#independent-review-facts-and-eligibility) specify these independent facts and normal completion as LLM-Confirmed engineering. Review pending is distinct from execution waiting; exact controls and completion wording remain H-04.

The accepted common internal representation preserves the source section hierarchy (including the abstract), with body text organized into paragraphs within sections and available for paragraph-level viewing. It covers text, equations, figures, tables, captions, references, source page/region mapping, relationships, uncertainty, and run/CLI/model/scope provenance. Figures remain separately accessible. Outputs are aligned by corresponding source regions, with uncertain correspondence marked pending. This is the current conceptual design baseline; future changes require design updates. [Shared contracts](docs/system-design/contracts.md) now select minimum entity fields, identity, serialization, and immutable references as LLM-Confirmed. Exact validators and alignment algorithms remain engineering work; the coordinate candidate and fidelity evidence remain EV-02/EV-03/EV-05. Compare outputs alongside their source PDF region. Agent edit/rename proposals pass through the backend's scoped approval and publication controls; permission enforcement and rename recovery remain unverified under EV-01/EV-04/EV-05. Use application-specific screens with chat UI where needed and an `ABOUT` page for guidance. Local authentication and safe-rendering contracts are LLM-Confirmed; setup/support preferences remain H-03, screen details H-04, and encryption expectations H-06.

Direct PDF region drawing is deferred. Partial reruns are removed by the [2026-12-20 decision](docs/design-status.md#standard-parser-pipeline--2026-12-20); the rest of this paragraph records the earlier design. Partial rerun scope can be selected by page range or document element. The app must offer scope recommendations for a pending item, and users must also be able to select a scope directly without first requesting a recommendation. The selection UI must support visual comparison of candidate scopes and their source coverage, for both app recommendations and user selections. Other scope units, recommendation rules, and the detailed UI remain to be designed. Current work is documentation and design only; implementation is explicitly excluded.

All three overall product modes below remain required. First-version review chat is separate from manual downstream handoff and does not settle the full reading-workflow design. See [confirmed decisions](docs/design-status.md#decisions-confirmed-on-2026-11-14) and the [numbered remaining questions](docs/open-design.md#remaining-design-sequence).

## Version control workflow

Use the [three-branch plan](docs/open-design.md#current-handoff) from 2026-12-15. Check live Git status before starting a task. Earlier instructions for `big-pic-design` and `implementation-v-1-2` are historical.

## Public repository and secrets

The public repository is [Paper-EaTER-PANnel](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel), with `main` as its default branch and current design work on `big-pic-design`. Keep local secrets in `.env`. The repository's `.gitignore` excludes `.env` and its variants, except `.env.example`. The example file must contain only comments or placeholders, never credentials. Required variable names will be added when the configuration requirements are known.

Environment files do not load automatically. The loading method remains a design decision. Do not place secrets in source files, documentation, logs, or generated outputs. Before publication, check the files selected for publication and the Git history for secrets. Ignore rules do not remove files that Git already tracks or secrets in earlier commits.

## Provisional conceptual pipeline

The diagram below is an agreed starting point for discussion. It separates conceptual roles. It does not specify required execution stages, interfaces, or a fixed execution order. All three handoff modes are required user choices in the planned product. They are not yet implemented.

```text
Provisional conceptual pipeline

                    [Scientific paper]
                            |
                    [Input delivery]
                   PDF / text / images
                            |
                    [Model execution]
                            |
               [Comparison and source check]
                            |
                         [Handoff]
                            |
              +-------------+-------------+
              |             |             |
       [Transcript and  [Source-aware    [Both]
        source images]   reading workflow]

Cross-cutting concerns:
Source links | Execution state | Security | Usage and cost

Independent variables:
Execution count | Concurrency | Conflict-resolution policy
```

Input delivery must distinguish available source files from the text and images that a model actually receives. Saving an image or placing its link in Markdown does not establish that a receiving model can inspect it.

Comparison between outputs and checking against the source have different purposes. Agreement between outputs does not establish source fidelity. The comparison unit and policy details remain open. The first-version pending review and user-confirmed Apply flow is established above.

## User choices and defaults

The product must provide defaults and let users change supported settings. Providing these choices is an established direction. The 1/3/5 choices apply per method and cohort. The [2026-12-12 defaults](docs/design-status.md#platform-and-execution-defaults--2026-12-12) select `codex` with pinned `gpt-6.3-astra` at `medium` effort ([changed on 2026-12-20](docs/design-status.md#whole-paper-call-default-for-codex--2026-12-20)), per-CLI pinned defaults `claude-sonnet-5-6` and `gemini-4-neon-medium`, concurrency 1, Chrome, and a quit prompt without a preselected choice. Notification timing, the per-account call-limit value, and other limits still need design or EV-07 evidence.

| Variable | User choice | Remaining design decisions |
|---|---|---|
| Model selection and combination | Select the model or supported combination of models. | Specific models and combinations, capability differences, integration for both required CLIs, API scope, and defaults. |
| Execution count | Set the number of model executions for a defined unit of work. | Precise partial-work units and initial defaults; 1/3/5 total independent calls with per-call CLI/model assignment are established. |
| Concurrency | Set how many executions may run at the same time. | Default 1 (Confirmed 2026-12-12). Upper limits from access, resources, usage, and cost. |
| Conflict-resolution policy | Select a supported procedure for handling disagreement between results. | Supported policies, default, source-check triggers, and unresolved-result handling beyond the established pending review flow. |

Execution count, concurrency, and conflict-resolution policy are independent variables. Multiple executions do not require concurrent execution or voting. The supported choices and their defaults must be distinguished from the values a user selects for a task.

The wrapper should support changes in models and in CLI or API access. Existing subscriptions are an initial access preference. API use remains an option. Codex CLI and Claude Code are required first-version access routes. The Go internal-adapter boundary is LLM-Confirmed. Specific models, exact route profiles and integration evidence, future API scope, and handoff formats remain open within H-05, EV-01, and deferred export design.

## GUI and informed choice

A GUI is part of the established product direction. It must help users understand variables, available choices, and the effects of their combinations. Users must be able to understand the defaults and actively adjust supported settings for their task. Control layout, explanations, and interaction details still need design.

The original frontend requirement did not prescribe a language or framework. Draft 0.2 now selects TypeScript/React/Vite for the browser UI and Go for the backend as LLM-Confirmed engineering choices. V2.3 remains the information baseline; detailed screens remain H-04 and browser compatibility remains EV-05/EV-06. GUI technology and downstream handoff formats are separate decisions.

## User-selectable deliverable modes

The product must support all three modes and let the user choose:

1. A faithful transcript with source images for another LLM.
2. A source-aware reading workflow that checks the paper while performing a requested task.
3. Both.

Support for these modes is an established requirement, not a claim of completed implementation. The default mode, full reading-workflow behavior, and downstream handoff mechanisms still need design. The conceptual internal representation is Confirmed; draft 0.2 supplies LLM-Confirmed identity, reference, and serialization contracts. Exact element schemas and alignment still need refinement and EV-02 evidence. Downstream handoff formats, including JSON, HTML, and Markdown, remain deferred design decisions; this does not reopen the accepted local history formats.

## Collaborative design process

The user and the agent develop the design through staged review. Current records use [Confirmed / LLM-Confirmed / Proposed / LLM-Proposed / Unresolved](docs/system-design/README.md#five-statuses-and-separate-evidence). Preserve historical provisional/deferred qualifications. Evidence records separately distinguish documented capability, design-reviewed contracts, and executed verification; an engineering selection is not a passed runtime test.

Design status and user configurability are separate dimensions. A user-selectable variable can be an established requirement while its supported range and default remain design decisions. Internal architecture and security policies are not automatically user settings.

The review sequence covers document structure and the diagram, this README, the design documents, and final consistency checks. The 2026-11-17 delegation permits scoped engineering refinement without repeated approval. Human policy and preference decisions remain H-01–H-06. Silence does not count as agreement, and accepted decisions do not need repeated approval. Product implementation and model evaluation require a separate scope change.

When feedback changes a decision, the documents must update its status and basis. New requirements or differences in interpretation remain open until resolved. Completing these documents does not complete the project design or authorize implementation or evaluation.

## Technical design refinement

A [technical refinement draft](docs/design-status.md#technical-refinement-draft-naming-revisions-comparison-and-review) proposes detailed naming/Unicode handling, revision-aware approvals, structure-first comparison, figure coverage, and review UI behavior. It distinguishes accepted requirements from proposed mechanisms and unverified CLI/security capabilities. No application implementation or model evaluation is included.

## Related documents

The following design documents are drafts for user review:

- [PDF path by layer](docs/diagrams/pdf-path-by-layer.html): implementation snapshot of the layers and the built and missing stages (2026-12-13).
- [Design status](docs/design-status.md): established direction, evidence and limitations, provisional design, candidates, and deferred proposals.
- [Design language](docs/design-language.md): visual rules for every screen (arXiv + sourcehut direction, no generated look).
- [User choices and remaining design decisions](docs/open-design.md): intended user controls and behavior, unresolved details, and information needed to decide.

Reusable design tool: [System diagram prompt](docs/tools/diagram-design-prompt.md), with the V2.2 palette, connector-routing conventions, responsibility separation, and communication guidance for other projects.

The previous project README (`../PAPER-pdf-transit/README.md`, in a sibling project outside this repository) is retained as an optional historical reference. It is not a basis for the current design drafts.
