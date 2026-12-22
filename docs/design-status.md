# Design status

Status: Confirmed requirements preserved; system design draft 0.2 separates LLM-Confirmed engineering, human proposals, and evidence gaps.

Updated: 2026-12-21.

Project version: `v1.2` (2026-12-13).

## Paper lifecycle redefinition — 2026-12-21

The user redefined the confirmation steps after the first UI walk-through. The old design had a person check each section. The new flow has the user check the LLM result and confirm it once. Rerun stays possible. These decisions supersede parts of the [result decisions](#result-decisions) and the [backend implementation record](#backend-implementation-record--2026-12-20); each replaced item is named below.

```text
Profile → Import → Plan → Run → Review → Finalize → Done
                    ↑                │
                    └── Re-run ──────┘   (through Plan approval)
```

**Confirmed (user)**
- **Seven stages.** The pipeline has Profile, Import, Plan, Run, Review, Finalize and Done.
- **Finalize.** Finalize is the step from the Review confirmation to Done. It writes the result files. A stopped write is inspected and continued here.
- **Done.** Done holds only fully finished papers. It is the later entry to an LLM-WIKI. That design does not exist and is out of scope.
- **Paper tabs.** Plan, Run, Review, Finalize and Done. The Run tab is new: progress, elapsed time and Cancel. The Confirm tab is removed.
- **One confirmation in Review.** Review shows the name editor. One confirm approves the Markdown result and the name together. This moves the [joint approval](#result-decisions) from Confirm to Review. Finalize then starts.
- **Finalize detail.** Finalize shows the remaining writes, the blocking reason, the error sentence and `Continue Apply`. It also shows each write step as done, stopped or waiting, with the stopped file. It does not show raw logs.
- **Done tab.** The written result (read-only), the revision history (view only) and the export. This removes the rollback and the later name change of the [Result tab](#paper-names-and-export). Name management waits for the LLM-WIKI design.
- **Rerun.** Two buttons, `Re-run` and `Re-run with custom prompt`, exist only in Review. A rerun goes through Plan approval again. The CLI and the model are chosen in Plan. The earlier result stays in the run history. Review shows and confirms only the latest run's result.
- **Custom prompt.** By default the user adds instructions to the standard prompt. An advanced mode replaces the whole prompt. Its editor is filled with `p011-base.md`; the CLI input instructions (`input-*.md`) stay fixed and hidden. A replacement prompt gives a warning on the Plan approval screen and is not blocked. The existing omitted-text check still applies.
- **Named prompts.** A custom prompt must get a name before it is saved. Names are unique per profile. The content is fixed: a change needs a new name. Rename and hide are allowed. The user selects a saved prompt in Plan. Copy between profiles is out of scope. The record keeps the base prompt version.
- **Provenance.** The run record and the result revision keep the prompt name, its text and the base prompt version.
- **Earlier records.** A written result shows as Done. An unconfirmed result shows as Review. A stopped Apply shows as Finalize, with `Continue Apply`.
- **Earlier routes.** `confirm` redirects to Review, or to Finalize when the result is already confirmed. `result` redirects to Done. The backend keeps the change-set and Apply endpoints that the new flow uses and removes the ones it no longer uses.
- **Home.** `#/home` is the Peter Pan cover with a “Continue <profile>” card in place of the active profile. The card shows one status word: running, waiting, error or done. The lifecycle continues while the cover is shown.
- **Pipeline bar.** Click goes directly to the context of the stage, without exception. Ink text on Gold, an outer ink ring for the selection, a solid warning fill for stopped stages, and the frontier rule for the workspace. No “Viewing” text. Selection causes no layout shift.
- **Done in the Dashboard.** Done is a Dashboard filter that lists the finished papers. The Library stays the full list.

**LLM-Proposed.** When states overlap, the Continue card shows the first of error, running, waiting and done.

**Confirmed (user), 2026-12-22**
- **Top bar layout S-A.** Bar 1 is a dark app bar with the brand, Dashboard, Library, Settings, Trash, the profile and `Quit…`. Bar 2 is a light workflow panel: a status row (active pipelines, elapsed time, the review link, `Cancel current call…`) above the seven stage boxes. `Import` exists only as a pipeline stage. A selected menu item gets a 2 px white bar in a slot that is always reserved. Candidates: `.tmp/ui-candidates/top-bar/` (local only).
- **Endpoint removal.** Remove `POST /api/result/revision` (rollback), `POST /api/name` (later rename) and `POST /api/name/check`. Keep `GET /api/name`, so Done can show the stored name read-only. The review log still reads earlier rollback records.

**Status on 2026-12-21:** decided, implementation started on `front-n-back` (backend) and planned on `ui-design` (screens).

### Backend implementation — 2026-12-22 (`front-n-back`)

**Implemented**, checked with the fake CLI and unit tests only. The screens do not use it yet; that is `ui-design` work.
- **Stage summary.** `GET /api/papers`, `GET /api/papers/{id}` and `GET /api/result` carry `stage` (import, plan, run, review, finalize, done), `status` (running, waiting, error, done), `confirmed`, `finalize` (remaining writes, blocking reason, last error) and `current` (revision and run). One list request gives the stage of every paper.
- **Finalize steps.** The pending Apply in `GET /api/result` lists the write steps (images, document, published, pointer, name, record) as done, stopped or waiting, with the target file. The last Apply error sentence is kept in `review/apply-errors/<previewId>.json`; the cause stays in the server log. No new review-log event type was added.
- **Custom prompt.** `POST /api/plans` accepts `prompt`: added text, a replacement, or a saved prompt. The standard prompt bytes are unchanged. A replacement gets a warning in the draft. Nothing is called before approval.
- **Named prompts.** Table `named_prompts` in `app.sqlite`; routes `GET /api/prompts` (with the `p011` base text), `POST /api/prompts`, `/api/prompts/rename`, `/api/prompts/hide`. Text and mode cannot change.
- **Provenance.** The frozen call in `plan.json` and the route in `provenance.json` hold the prompt mode, name and text; the prompt version stays the base version.
- **Removed endpoints.** `POST /api/result/revision`, `POST /api/name`, `POST /api/name/check`. `GET /api/name` stays.

**LLM-Proposed**
- Run states: queued, dispatching and running → run/running; paused, change_paused, hard_limit and provider_quota → run/waiting; interrupted and unknown states → run/error.
- Custom prompt text is at most 64 KiB. Added text follows the standard prompt under `# Additional instructions`. A replacement without `{{INPUT_SECTION}}` gets the input section appended.
- Prompt names have 1–80 characters and are unique per profile without regard to case, hidden ones included.

**Known limits.** A paper in Finalize makes the list request inspect its pending Apply; many stopped papers slow the list. The current screens on `front-n-back` still call the removed endpoints from the Result tab. Browser tests that open the `confirm` route will fail after the `ui-design` change and are not fixed now: `TestUIMarkdownResult`, `TestUINameAndExport`, `TestUIReviewFailures`, `TestUILoop`.

### Screen implementation — 2026-12-22 (`ui-design`)

**Implemented**, checked with the fake CLI in an isolated data root and headless Chrome only. Not yet seen by the user. Sitemap: [app-sitemap-2026-12-22.html](diagrams/app-sitemap-2026-12-22.html).
- **Routes.** `#/home` (cover), `#/dashboard[/<stage>]`, `#/library`, `#/settings`, `#/trash`, `#/paper/<id>/<tab>` with tabs Plan, Run, Review, Finalize, Done. Old links: `#/cover` → Home; `/result` → Done; `/confirm` → Finalize when confirmed, else Review. Unknown hashes → Home.
- **Shell.** Top bar S-A: dark bar 1 (brand, Dashboard, Library, Settings, Trash, profile control, Quit) and light bar 2 (status row with fixed slots, then the seven-stage pipeline bar). Home shows bar 1 only.
- **Home.** Cover with a Continue card for the selected profile and its status word; profile buttons when none is selected.
- **Paper tabs.** Run: state, current call, elapsed time, `Cancel current call…`. Review: `Re-run`, `Re-run with custom prompt`, one `Confirm` for the Markdown result and the name. Finalize: remaining steps, blocking reason, error, `Continue Apply`. Done: read-only result, revisions, stored name, export, run history.
- **Prompts.** Plan selects the standard prompt or a saved prompt; Rename and Hide for saved prompts. The prompt editor has Add (default) and Advanced (replace, prefilled with the base text). Saving opens Plan with the new prompt selected.
- **Dashboard.** Stage cards Profile to Done; `#/dashboard/done` filters finished papers.
- **Checked flows.** Import, Plan, Run, Review → Confirm → Finalize → Done on one paper. Re-run with a saved custom prompt on a second paper; the frozen `plan.json` holds the prompt. Shell rectangles (bar 1, bar 2, menu items, stage boxes) are identical across eleven routes at 800×600, 1024×768 and 200 % zoom: no layout shift on selection. Home controls are visible at 800×600.

**LLM-Proposed**
- Home status word priority: error > running > waiting > done, over all papers of the profile; no counts.
- Pipeline box text: the paper's status at its stage, `done` before it, an en dash after it, `unsaved` for a dirty Plan or Review draft. With no paper open: `<n> <worst status>` of the papers at that stage.
- Gold marks only the current stage; the Profile box is Gold only while the profile has no paper. Only `error` gets the solid fill.
- The profile control is hidden on Home, because the cover selects profiles. Selecting a profile on Home stays on Home.
- `#/dashboard/import` lists papers at stage Import; the Profile card opens Home. The selected stage card uses an inset shadow, so its border stays 1 px.
- The paper header shows one badge, `<Stage>: <status>` or `Done`.
- Confirm approves the change set that is on screen. Confirm is hidden while an earlier run's result is shown.
- Run tab: the latest non-draft run; the current call only if it belongs to this run; elapsed time never negative.
- A stopped Apply uses a solid warning fill `#f2c14e` with ink text.
- Below 960 px, bar 1 tightens and the “Profile” label is visually hidden; stage names and attention links end with an ellipsis.
- Review findings and their handling: 14 fixed, none rejected (local record).

**Known limits.** At 200 % zoom on a 1024 px window, bar 1 takes two rows (the same on every route). While a saved prompt loads, the prompt select can briefly show “Standard prompt”; `Build plan` is disabled during that time. Earlier voted runs still show the three-pane queue in Review without Confirm. The four browser tests named above still fail; Phase T replaces them.

### Screen revision U2 — 2026-12-22 (`ui-design`)

The user reviewed screenshots of the first screen implementation and asked for the changes below. Two review rounds (U2, U2b) followed. **Implemented**, checked with the fake CLI in an isolated data root and headless Chrome only. These decisions replace the paper tabs and the paper header of the [screen implementation](#screen-implementation--2026-12-22-ui-design).

**Confirmed (user)**
- **Stage title.** The screen title is the stage name: Import, Plan, Run, Review, Finalize, Done. No paper title as the title and no descriptive sentence under a heading.
- **No paper tabs.** The paper tab row is removed. Only the pipeline bar moves between stages. The paper title and meta line (badge, file name, pages, PDF digest) leave the title area. The Library back link is removed, because bar 1 has Library. Routes `#/paper/<id>/<stage>` stay.
- **Home title.** Capitals are green, a blend of the mascot's tunic green `#658330` toward a light yellow-green (result `#9bb659`). Lowercase letters keep the cover ink and are 3 pt smaller. A round info icon at the lower right of the title links to the repository README in a new window.
- **Import.** Title “Import”; the name “Batch Review” and its explanation line are removed. The picker stays on the screen, so a batch can get more PDFs. Several PDFs can be picked or dropped at once; import and registration work. A selection with a non-PDF file still stops. Layout: a drop box with the picker on the left; one aligned row per file on the right (File, Title with its source, Journal, Action). Extra information sits under the row.
- **Plan.** Left: “Select papers” with checkboxes for the profile's papers at Import or Plan; the current paper is checked. Right: “LLM execution plan” with the preset, the route table, the prompt choice and `Build plan`. With two or more papers the screen shows a three-line notice (batch input stability; single-paper pipeline only, no batch process; thanks) and disables `Build plan`.
- **Run.** One screen for preview and progress. On top, the facts: Putative title, Prompt, State, Run, Current call, Elapsed, This call; they replace the separate Scope and Prompt lines. Then the route table (Route, Calls, Total; no Kind column), the plan digest, and `Approve and run (n LLM call(s))`, `Cancel current call…`. Benchmark records are not shown. The item name “State” stays. Its value is “Run - Preview” before approval and “Run - Running” during the run; an ended run shows its state (for example Finished, Interrupted).
- **Review.** A left list “Processed papers” of the current profile only (not other profiles, not Trash), grouped by status word: Running, Waiting, Error, Done. Empty groups are hidden. The PDF and the Markdown stay side by side.
- **Finalize and Done.** Version B: the same left list, with the papers at that stage. Version A (one column) was compared and not selected.

**LLM-Proposed**
- The selected list entry has a fill and a left bar of fixed width: selection causes no layout shift.
- The Review list is 180 px wide; other stage lists are 240 px. Below 720 px the list moves above the content. Below 1280 px the Review queue (earlier voted runs) moves above the documents, so the PDF and the Markdown stay side by side down to 600 px.
- Adding PDFs to an open batch discards it and opens one batch with all files; decisions on the earlier files carry over.
- The built plan waits in memory (per profile) between Plan and Run and marks Plan as `unsaved`. A page reload loses it; the user builds it again.
- Run keeps the approved state until the paper's run list shows the run, so no earlier run appears in between.
- The Plan notice has a fixed three-line slot, so `Build plan` does not move.

**Checks.** Three PDFs (two picked, one added) form one batch and register. Plan with one paper enables `Build plan`; with two it is disabled at the same position. Run element positions are the same before and after approval. Review panes are side by side at 1024 and 800 px. Rectangles are identical on twelve routes at 800×600, 1024×768 and 200 % zoom. Review of the U2 code: 12 findings, 11 fixed, 1 partly fixed (local record).

**Known limits.** The side list reloads briefly when the paper changes. At 800 px the PDF pane toolbar takes two rows. The browser tests `TestProfileImportStopsMultiplePDFs` and `TestImportDropStopsMultiplePDFs` expect the old stop for several PDFs and now fail; Phase T replaces them. Batch runs stay blocked in Plan.

### Scripts “dev” and “test” (Phase T) — 2026-12-22 (`ui-design`)

**Confirmed (user, 2026-12-21).** Two scripts: “dev” runs the current source; “test” replaces the separate headless Chrome UI tests in `internal/api/`. A test run is temporary and leaves no data.

**Implemented**
- `scripts/dev` builds the UI, the backend and the fake CLI and runs the app on `.tmp/dev/data` (or `--data` under `.tmp/`). It opens Chrome, or prints the URL with `--no-browser`. `--app` runs the dev app bundle through `build/macos/build-app.sh --dev` with the bundle ID in `Info.plist`.
- `scripts/test` builds the current source into a new `.tmp/test-run.*` folder, starts the app and a headless Chrome there and runs `scripts/test-ui/lifecycle-flow-check.mjs` (26 checks). It removes the folder after a pass and keeps it after a failure.

**LLM-Proposed.** The scripts reject data folders outside `.tmp/` before they create anything. The check uses the fixture PDFs in `testdata/fixtures/`. A failed run keeps its folder for inspection.

**Checks.** `scripts/test` passed twice (26 of 26, about 53 s); the second run removed its folder. `scripts/dev --no-browser` started on `.tmp/dev/data-check`. `scripts/dev --app` was not run: it builds the bundle and starts the launcher, which registers with macOS.

**Old browser tests (2026-12-22).** One run of the browser tests in `internal/api/` on this branch: nine failed (`TestBrowserPrimitives`, `TestBrowserQuit`, `TestDuplicateDashboardTab`, `TestUIMarkdownResult`, `TestUINameAndExport`, `TestProfileImportStopsMultiplePDFs`, `TestImportDropStopsMultiplePDFs`, `TestFirstProfileSetup`, `TestUIPlanFollowsInputs`). The package hit the 10-minute test limit before `TestProfileBatchAndRunInChrome`, `TestUIReviewFailures`, `TestUILoop` and `TestFakeQuotaAndRecovery` reported. `TestUIServing` (no browser) passes.

**Confirmed (user, 2026-12-22).** The old browser tests are no longer used and are removed: `browser_test.go`, `dashboard_ui_test.go`, `document_ui_e2e_test.go`, `export_ui_e2e_test.go`, `import_selection_test.go`, `plan_ui_e2e_test.go`, `profile_e2e_test.go`, `quota_e2e_test.go`, `review_ui_e2e_test.go`, `ui_e2e_test.go` in `internal/api/`. `chromedp` left `go.mod`. `TestUIServing` stays. The remaining `internal/api` tests pass. Some checks of the removed tests are not covered by `scripts/test`: the quota hold and recovery, a duplicate Dashboard tab, failed review loads, unsaved edits and the plan preset race (#31). Whether to restore them is open.

### Backend reinforcement plan — 2026-12-22 (`front-n-back`)

**Confirmed (user, 2026-12-22).**
- The server work happens on `front-n-back`. It is then merged into `ui-design`.
- The run of several papers at once is deferred. Plan keeps blocking two or more papers.
- The checks of the removed browser tests come back as Go tests at the server level. They run without a browser.
- `ui-design` and `front-n-back` were pushed. Then every branch except `main` was brought to the same commit as `dev` (`ae78965`) and pushed. This pulls `dev` forward now; the earlier order merged into `dev` only at the end of the round.

**Goals.**
- G1: a reload of the Run screen keeps the plan table, the prompt name and the plan digest.
- G2: the paper list does not read the files of every paper again. The list comes in pages.
- G3: the side list and the stage bar change without a reload flicker.
- G4: PDFs can be added to an open import batch. The batch and the chosen actions stay.
- G5: the five situations of the removed browser tests are checked by Go tests without a browser.

**Out of scope.** The run of several papers at once, #22, #41, #38, #34, #39 and the name spelling change #45.

**Implemented (G1, plan read-back).**
- `GET /api/plans/{runId}` returns the same draft response as `POST /api/plans`: run ID, digest, call count, calls per route, benchmark rows and the prompt (mode, name, base version, warning). It reads the frozen `plan.json`. The prompt comes from the frozen calls.
- The route checks that the paper belongs to the active profile, like approve.
- After a reload, Run restores the newest draft as an approvable draft, or shows the plan of the shown run. A restored draft sets no unsaved flag: the server already keeps it.

**Implemented (G4, add PDFs to an open batch).**
- `POST /api/batch/append?batch=<id>` takes PDFs as `file` parts and returns the whole batch. Existing rows keep their IDs. New rows come last. A wrong or missing batch gives 409. If one file fails, the batch keeps its old rows.
- Import calls append when a batch is open, so the chosen actions stay. A new batch starts with blank actions. After a 409, Import closes its batch only when the server has no open batch.
- Duplicates follow the existing rule: a PDF added twice becomes its own row with the same digest; the library hint comes from `workspace.Similar`. The user chooses an action per row.

**LLM-Proposed.** The batch ID of append is a query parameter, so the body holds only PDFs.

**Implemented (G2, list summary and pages).**
- The server keeps each paper's list record in memory. Every `notify` drops the record of its paper; a notification without a paper drops all records. A metadata correction drops all records.
- `GET /api/papers` without `limit` still returns the whole list. With `limit` (1–500), `offset` and `q` (text in title and file name) it returns `{items, total}`. Library asks for pages; the "All" view uses the whole list.

**LLM-Proposed (G2).**
- The summary is not written to a file. A crash between a state change and its notification would leave a stale file. The memory cache is rebuilt on demand after a start.
- A paper in the Run stage and a paper with an unfinished Apply are not cached. A run changes state without a notification. The blocking reason of an Apply can depend on the names of other papers.
- There is no warm-up at start. The first list after a start computes the records as before.

**Implemented (G3, live rows).**
- After each notification with a paper, the server computes that paper's record in the background and sends one `paper-summary` event. It never computes inside `notify`, because callers can hold the paper lock. Several notifications for one paper give one computation.
- With profiles, the event goes out only for a paper of the active profile. Notifications stay profile-scoped.
- The screens share one paper list per profile (`web/src/lib/papers.ts`). A `paper-summary` event replaces one row. `paper`, `trash`, `resync` and `profile` events fetch the list again. A screen that opens later shows the kept list at once, so the side list and the stage bar do not flicker.

**Implemented (G5, restored checks).** `internal/api/restored_checks_test.go` checks at the server level, without a browser:
- `TestQuotaHoldAndRecovery`: a provider quota holds two of three calls; an attempt with a wrong generation gives 409; after recovery the run settles with three counted calls.
- `TestDuplicateDashboardStream`: a second page gets no stream and is not counted; its commands give 403; a reload of the same page is not a duplicate; after the first page closes, the second can claim.
- `TestReviewReadFailures`: an invalid or unknown paper gives an error and no snapshot; a paper without a run gives an empty snapshot; a failed preview writes nothing.
- `TestEditedResponseVersionConflict`: an edit on an old response version gives 409 `version_conflict`, writes nothing, and succeeds on the current version.
- `TestTwoDraftsApproveOnlyMatchingDigest` (#31, server part): two drafts of one paper; an approval with the other draft's digest gives 409 and queues nothing; only the approved draft runs.

**Not covered (browser only).** Screen texts, Retry, disabled buttons, a kept edit after a failed save, and the dropped draft when a preset loads during a slow build. A preview carries no snapshot version, so a stale preview is refused only at confirm (existing `TestLoopIntegration`). The version-conflict test uses the suspended three-call page run, because a whole-paper run has no review items to edit.

**Checks (2026-12-22).** `go vet ./...` and `go test ./...` pass, including the restored checks. `npm run typecheck` passes. `scripts/test` passes 27 of 27; the new check reloads the Run screen before approval and finds the same plan table, prompt and Approve button. The driver accepts leave-page dialogs.

**Commit and sync (2026-12-22).** `cd5b61c` on `front-n-back`; `ui-design` fast-forwarded to it. A record commit for the two design documents follows it.

**Confirmed (user, 2026-12-22).** Commit the record on both branches and sync: `dev`, `front-n-back`, `llm-centric-parser`, `output-spec` and `ui-design` move to the same commit and are pushed. `main` stays.

### Next-round decisions and goals — 2026-12-22 (all branches)

Decided before one combined run of the three branches. The user confirms the run before it starts.

**Confirmed (user, 2026-12-22).**
- **Native alerts ([#41](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/41)).** macOS shows four alerts. (1) Import finished. (2) Run error. (3) Review needed. A successful Run end and Review needed are one alert. Its text counts `k/n`: `n` is the number of papers of the same import batch, `k` the number of them that wait for review. A paper imported alone gives `1/1`. (4) CLI change: the existing alert stays. It reports calls paused because the CLI differs from the approved state; it is not a CLI error. The `complete` alert and the optional stage-progress setting are removed. This replaces the optional progress column of #41.
- **Native Dashboard window ([#38](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/38)).** SwiftUI. Tailscale (macOS app) and Stats (exelban/stats) are references for principles only. The window shows a Dashboard summary. The work screens and the working Dashboard role stay in Chrome.
- **Test papers ([#43](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/43)).** The user always chooses the test papers. The three named papers are used; the missing conditions stay open. [Record](../00_Bechmarking-History--putative/LLM-parser-decisions-and-experiments-history.md#6-test-papers-for-display-equations-2026-12-22-43).
- **Not now.** Real runs and macOS checks (#23), profile acceptance (#24), several papers in one run.

**LLM-Confirmed (2026-12-22, delegated; the user may change them).**
- Trash period in Settings ([#22](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/22)): whole days, 1–365, default 30.
- Native window: variant B, sidebar and detail ([comparison](../design/ui-design-comparisons/issue-38-native-dashboard-window-swiftui-alternatives.html)). The sidebar has Attention (review `k/n`) and the stages with paper counts; the detail lists the papers of the selected stage. A click opens the paper in Chrome at its stage. Toolbar: `Show panel`, `Open in Chrome`. Read-only. Not chosen: A stage rows, C paper table.
- Menu bar panel: the line “x of y calls done” and the call progress bar go, because the Screen consequences forbid call counts; the panel shows paper progress instead.
- Open layout items ([comparison](../design/ui-design-comparisons/ui-design-open-layout-items-review-settings-import-library-alternatives.html)):
  - O1 Review below 960 px: variant B, the paper list becomes one select above the panes. Not chosen: A short labels.
  - O2 Settings: variant A, label | value | help rows in sections. Finalize, Done and Trash keep the screen mapping of the design language. Not chosen: B stacked form, C settings table.
  - O3 Import same-paper hint: variant A, a one-line notice under the row. Not chosen: B marker, C grouped first.
  - O4 Library bottom: variant A, the duplicate links go; the Catalog stays under a rule heading. Not chosen: B tabs, C Catalog in Import.

**Goals.**
- `front-n-back`: F1 trash period field (#22). F2 test for a cancelled file picker (#34). F3 Go tests with the CropBox and `/Rotate 90` fixture PDFs of the LLM-free scripts: word box and page size cover the known marker (#39). F4 the alert set above (#41). F5 the native window and the six navigation directions, with the panel change (#38).
- `llm-centric-parser`: P1 add `arxiv18` to the local paper list with its equation counts. P2 run the equation-number check without a model; list false positives and misses as counts. P3 record the development and unseen split (#43).
- `ui-design`: U1 backlog reconciliation (done, [open-design.md](open-design.md#layout-backlog-for-ui-design)). U2 implement O1–O4. U3 after `front-n-back` is merged: the Review outline check on the fixture PDFs at two widths (#39).

**Order.** F1 and F4 share Settings and the alerts; F4 and F5 share the launcher. So F1 → F4 → F5 in order; F2 and F3 run beside them. O2 waits for F1 in `ui-design`. P1–P3 run beside all. Each task is committed on its branch. A Claude Code Sonnet subagent implements each task; `gemini-4-neon-medium` in `agy` reviews the diff (user, 2026-12-22).

**Acceptance limits.** macOS alerts and the native window are checked with unit tests, the Swift typecheck and the fake CLI. Their check in the real macOS app stays with the user.

#### Results of the combined run — 2026-12-22

The user confirmed the run. All goals are implemented and committed locally; nothing is pushed. A Sonnet subagent implemented each task; Gemini reviewed each diff; the valid findings were fixed.

| Goal | Commit | Check | Open |
|---|---|---|---|
| F1 trash period (#22) | `7a050b5` | Go tests, `scripts/test` | A stored period of 366–3650 days loads and stays until changed |
| F2 cancelled picker (#34) | `167c1b6` | `scripts/test`: 31 passed | — |
| F3 CropBox and `/Rotate 90` Go tests (#39) | `dabcc84` (earlier) | `go test ./internal/source/poppler/` | — |
| F4 four alerts (#41) | `d4ab301` | Go tests, Swift typecheck | Real macOS alerts. An earlier race can repost old review alerts when the app starts |
| F5 native window and navigation (#38) | `de0ff3e` | Go tests, Swift typecheck, `scripts/test` | Real macOS window, activation and the #38 matrix |
| O1, O3, O4 (U2) | `0189d27` | `scripts/test` | User visual review |
| O2 Settings rows (U2) | `9c822b2` | `scripts/test` | User visual review |
| U3 Review outline check (#39) | `27eeaec` | `scripts/test-outline`: 36 passed | — |
| P1–P3 (#43) | `916c844` (`llm-centric-parser`) | Equation-number check without a model: 7 of 8 printed numbers found, 0 false positives | One miss on `arxiv18` (label 2) |

`front-n-back` is merged into `ui-design` (`2b67414`, `02c6fe2`).

**LLM-Confirmed during the run.**
- Alerts: `n` and `k` count papers with role main. The import alert counts all imported PDFs, supplements included.
- Review outline: an outline box is clamped to the displayed page and a box with no area on the page is not drawn, as `poppler.Crop` limits a figure crop to the page. Before, a box partly off a CropBox page extended past the page.
- `POST /api/dashboard/navigate` answers 409 when no Dashboard tab is open; the launcher then opens a tab.
- The menu bar title, Dock badge, tab-close notice and quit alert show paper progress instead of call counts.

**Open after the run.**
- The panel and Chrome still show “N calls paused after a CLI change”. It is a count of paused calls, not a progress count. Whether the Screen consequences cover it is not decided.
- The native window lists each failed run as its own Run error row, so one paper can appear twice.
- A restarted test data folder showed “Records and files disagree in 2 places … The entry folder is missing”. It is not investigated.

### Fixes after the first release-build use — 2026-12-22 (`dev`)

The user used the release build and asked for three changes, made on `dev`. The state before them is tagged `pre-real-use-fixes`.

**Confirmed (user, 2026-12-22).**
- **Home.** All profiles are listed from top to bottom in creation order. The active profile keeps the size of the main Continue box, in its own position. The other profiles are smaller rows.
- **Import.** Import from the pipeline bar shows the papers already imported. The import box is on their left. Before, it showed only an empty import box.
- **Review PDF.** The PDF pane scrolls through all pages. A red box over the PDF marks each region whose four coordinates the result gives, so the user sees which areas were cropped as images. The layout of PDF left and Markdown right stays.

**LLM-Confirmed (2026-12-22).**
- Creation order is the SQLite `rowid` order of `user_profiles`; profiles have no creation time. Profiles are only inserted and their settings updated, so the order holds. A database restored from a `VACUUM INTO` backup may renumber it. The Profile select in the top bar and the copy-settings list follow the same order.
- The Import list is the Dashboard paper table (`PaperTable`) without the Persistence column, for all stages. With an open batch, the list sits below the batch rows. The single-workspace Import has the same layout. The two boxes stack at 960 px and below.
- Red boxes cover figures, tables and display equations, because the app crops all three as images. Only pages near the visible area are drawn. The attention outline of “Show on page” is drawn 2 px outside the red box, so both stay visible.
- Checks: `scripts/test` and `scripts/test-outline` with the fake CLI. The fake CLI's coordinates do not match the fixture PDFs, so the red boxes in test screenshots sit on body text.

## Standard parser pipeline — 2026-12-20

**Confirmed (user).** The whole-paper pipeline of the LLM-feed protocol is the standard parser pipeline.

```text
PDF ─ Poppler ─ whole-paper call: all page images + text layer ─ Markdown (10 sections) ─ check / judge
```

The judge at the end of this line runs in development only. The app stops at the Markdown and the LLM-free check for omitted text.

- **Basis.** With this pipeline, `gpt-6.3-astra` transcribed two papers completely ([experiment record](../00_Bechmarking-History--putative/LLM-parser-decisions-and-experiments-history.md#5-model-and-effort-comparison-2026-12-18-to-2026-12-20)).
- **Confirmed (user): no per-page test.** The comparison of page calls on a full paper will not be done. The split into an outline and page-group calls ([#44](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/44), option 2) is not taken up.
- **Confirmed (user): remove the app's page call.** The app will offer whole-paper calls only. This supersedes the page, whole-paper or both choice in the [2026-12-12 decision](#call-methods-and-benchmark-records--2026-12-12). It also ends the page-call default `gpt-6.1-terra`, `medium`.
- **Confirmed (user): no page selection.** A run always covers the whole paper. Processing or rerunning selected pages is removed. The user can run the whole paper again.
- **Confirmed (user): one run per paper.** The 3 and 5 vote configurations are suspended. The app does not offer them and shows no control for them. Current design work does not consider them. They are not rejected permanently.
- **Confirmed (user): protocol prompt and Markdown.** The app will use the prompt of the LLM-feed protocol and its Markdown output as the final form. The user's wording names the prompting; the agent reads it as prompt and output together.
- **Confirmed (user): no judge and no loop in the app.** Both are the user's development tools. This does not cover the LLM-free check.
- **Confirmed (user): the app checks for omitted text and only warns.** The check uses no LLM. It never rejects a result and never blocks an approval ([details](#check-for-omitted-text)).
- **Confirmed (user): no CLI version restriction.** The app accepts every installed version of `codex`, `claude` and `agy`. A change of CLI version during a run still pauses the calls ([decision A](#user-profile-account--2026-12-13)).

| Decision | App state on 2026-12-20 |
|---|---|
| Whole-paper calls only, no page selection, no page rerun | Implemented. Earlier runs with page calls stay readable. |
| One run per paper | Implemented. The API rejects other counts. The vote code stays for earlier runs. |
| Codex default `gpt-6.3-astra`, `medium` | Implemented |
| No CLI version restriction | Implemented |
| Protocol prompt and page images | Implemented with prompt p011. Codex gets all page images at 130 dpi and the text layer, as in the protocol runner. `claude` and `agy` read `paper.pdf`; `claude` was never run this way. |
| Markdown result | Implemented. A result without one title and the ten sections in order is kept as invalid, with the reason. The suspended 3 and 5 votes and earlier runs keep the JSON format. |
| Review with PDF and Markdown | Implemented. The Markdown is read-only, as [decided](#result-decisions). |
| Confirm | Implemented. Yes approves the whole Markdown result of the latest run, as [decided](#result-decisions), and writes the [result files](#backend-implementation-record--2026-12-20). |
| Check for omitted text | Implemented. It only warns. |

All rows were checked with the fake CLI. On 2026-12-21 one real call with Codex ran through the pipeline ([record](#first-real-run--2026-12-21)). `claude` and `agy` made no real call with the app.

### Screen consequences

Every screen design must follow this list.

| Screen | Must not show | Must show |
|---|---|---|
| Plan | Page calls, page selection, vote or repeat count, agreement between calls | One route choice, whole-paper scope, one call |
| Review | Rerun of selected pages, judge result, vote counts | PDF on the left, result Markdown on the right, one toggle between preview and raw Markdown |
| Dashboard and pipeline status | Call counts such as “3 of 5”, a judge or loop stage | Progress per paper |
| Settings and presets | Call kinds, pages, repeats | One route |

**Confirmed (user): Review shows the result.** With one run there is no vote to resolve. Review shows the source PDF on the left and the result Markdown on the right. A toggle switches the right side between a Markdown preview and the raw Markdown.

**Confirmed (user): layout work belongs to `ui-design`.** The open layout work is collected in the [layout backlog](open-design.md#layout-backlog-for-ui-design).

### Check for omitted text

**Confirmed (user):** run it in the app and show warnings only. The measures and limits below are **LLM-Proposed**.

| Measure | Warning |
|---|---|
| Share of the PDF's eight-word sequences that the Markdown contains, without numbers | Below 0.6. The warning names pages with a share below 0.3. |
| Entries in section 08 against the last reference number in the PDF | Fewer entries |
| Notes that replace paper text, such as `[Text omitted.]` | Any |

- **Basis.** The check ran on the 68 stored results of six papers (2026-12-15 to 2026-12-20). All 7 incomplete or empty results gave a warning (share 0 to 0.32). None of the 61 complete results did (share 0.70 to 0.92).
- **Difference from the Python script.** The script counts numbers. Printed line numbers in a preprint then lower the share of a complete result to 0.455.
- **Limit.** The omission of a paragraph or of one page can stay below the limit. No warning does not prove a complete result.

### Result decisions

**Confirmed (user), 2026-12-20:**

- **One flat image folder.** A result has one Markdown file and one `figures/` folder. The folder holds the images of figures, tables and display equations. This replaces the separate `figures/<figure-id>/`, `tables/<table-id>/` and `equations/<equation-id>/` folders of the [earlier layout](#naming-convention-and-proposed-workspace-structure).
- **Read-only Markdown.** The user cannot edit the Markdown in Review for now. Yes at Confirm approves the whole Markdown result.

- **Stable IDs.** Keep the current identifiers. The original PDF is identified by the SHA-256 of its bytes. A library entry has a random 256-bit ID, because one PDF can have separate review records in several profiles. Entries migrated from the first version keep the SHA-256 as their ID. Internal folders never use a title or a journal name.
- **Name mapping in SQLite.** A table in the existing `app.sqlite` maps the entry ID to the approved name fields and the complete name. A rename adds a row; it never renames an internal folder. This replaces the proposed `names.json`.
- **One naming rule for the export.** The export folder and its Markdown file both use the [agreed name](#naming-convention-and-proposed-workspace-structure) `<year>__<journal>__<short-name>__<title>__<other-details>`. This replaces the proposed `exports/<date>-<short-name>/`.
- **Export package.** `exports/<name>/` holds `<name>.md`, `figures/` and `provenance.json` with the stable ID and the source SHA-256. An export never overwrites an existing one.
- **Joint approval.** Confirm shows the proposed name, and the user can edit it. One Yes approves the content and the name.
- **Languages.** Naming, mapping and export are written in Go. The screens stay in TypeScript.

These decisions are implemented. See the [backend implementation record](#backend-implementation-record--2026-12-20).

**Unresolved:** the export contents for the other deliverable modes ([#18](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/18)).

## Backend implementation record — 2026-12-20

State of the branch `front-n-back`. The checks of 2026-12-20 used the fake CLI. The [first real run](#first-real-run--2026-12-21) followed on 2026-12-21.

### Result files

**Implemented.** Yes at Confirm writes `result/<revision>/{paper.md, figures/<id>.png, provenance.json}` in the folder of the library entry. `current.json` names the active revision. The Result tab shows the images, lists the revisions and can make an earlier one current. After an interruption, nothing continues by itself: the tab shows the number of remaining changes, and the user continues.

**LLM-Proposed**
- A revision is a four-digit number in creation order. A number is never used again, also when its revision is in the trash.
- The remaining changes are: each missing image, the document, the pointer and the record.
- A missing or unusable image region does not stop the result. The tab lists the image and the reason.
- When writing fails, the approval stays recorded and the response carries the reason.

**Known limits.** A crash between the pointer move and its record leaves a rollback without a history entry. Abandoned staging folders are not removed. An older app version refuses a review log that contains the new event types.

### Paper names and export

**Implemented.** Confirm proposes the name from the bibliographic metadata of the Markdown. The user edits five fields, and one Yes approves the Markdown and the name. The table `paper_names` in `app.sqlite` keeps every approved name. The Result tab can change the name later and can export the current revision to `<workspace root>/exports/<name>/`.

**LLM-Proposed**
- The proposed short name is the word before the first colon of the title, otherwise the family name of the first author. The proposed other details are the first keyword, then `preprint` or `review` when that applies.
- An edited name must be checked again before Yes. The check shows the complete name and each conversion.
- An empty year, journal or title blocks Yes. `unknown-year` and `unknown-journal` are accepted.
- Two papers never share an approved name, also across profiles and when one is unlinked. The second one gets `-v2`.
- A later rename changes no folder, also no earlier export.
- When the export folder exists with other content, the app proposes the next free name with `-v<n>`. The Result tab shows the exact folder before the export. The same revision with the same name is not exported twice.
- The exported `provenance.json` also holds the result and name revisions, the image list, the warnings and the model route. It holds no local path, account or profile name.

**Known limits.** The comparison of names ignores case but does not treat equivalent Unicode forms as equal. A crash during an export can leave a hidden staging folder in `exports/`. A paper restored from the trash can have the same name as a newer paper; its export then gets `-v<n>`.

### Deletion, trash and consistency

**Implemented** for papers and runs: the list of dependents before deletion, the trash with restore, the 30-day period, and the read-only consistency check ([H-02 decision](#user-decisions-on-open-items--2026-12-13)).

**LLM-Proposed**
- The trash is `<workspace root>/trash/<item>/`, with one record in the SQLite table `trash_items`.
- Each profile lists and empties its own items. The 30-day period applies to all profiles and is checked at the start of the app.
- The run behind the current result cannot be deleted alone. The user first makes another revision current or deletes the paper.
- The consistency check runs at every start in the background, because the app cannot detect a restore.

**Known limits.** The review log is append-only, so records of a deleted run stay in it and are hidden. Emptying the trash does not remove a source PDF. The consistency check does not hash source PDFs. Deleting a paper does not delete its exports.

### App settings, Dashboard role and alerts

**Implemented**
- `settings.json` in the data root holds the number of simultaneous model calls and the trash period. Settings shows the first value for all profiles. A change applies at once. A lower value stops no running call ([#4](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/4)).
- One browser page holds the working Dashboard role. Another page explains this, opens no event stream and cannot change state. The top bar shows the number of active pipelines ([#40](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/40)).
- The launcher posts a notification for a result that waits for review, a CLI change that needs a decision, a complete pipeline and a failed pipeline ([#41](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/41)).

**LLM-Proposed**
- The highest accepted number of simultaneous calls is 8. The supported maximum stays undecided in #4.
- A damaged `settings.json` is reported and never overwritten. The app then uses the defaults, and no trash item expires.
- The role stays with a page for 10 s after its connection ends, and for 45 s when the connection is open but silent. A closed or reloaded page frees it at once.
- A result that waits for review gives only the review notification. Alerts of other profiles do not name the paper. Alerts that exist at launch are not announced again. A run that the user cancelled gives none.

## First real run — 2026-12-21

The user authorized one run: the Nature Genetics pangenome review, `gpt-6.3-astra`, `medium`, with separate test data. The measured values are in the [experiment history](../00_Bechmarking-History--putative/LLM-parser-decisions-and-experiments-history.md#first-run-with-the-app-2026-12-21-p011-natgen-review14).

| Step | Result |
|---|---|
| Plan and call | Pass: one call, 412 s, usable result without a warning |
| Review | Pass: the PDF page and the Markdown are shown side by side |
| Name proposal | Pass: all five fields were filled from the Markdown without an edit |
| Confirm, result files, export | Pass, on a copy of the test data in headless Chrome. The exported Markdown is identical to the model output. The three figures are complete |
| Notification | Pass after the user allowed it in System Settings: the review notification was posted, and a click on it was recorded |

**Defect found and fixed.** An app opened from Finder gets only the system `PATH`. It found no model CLI. The backend now appends `/opt/homebrew/bin`, `/usr/local/bin` and `~/.local/bin` at the start when they are missing. Entries that exist keep their order. `claude` and `agy` were not found in the test, because the test used another home folder; check them in the installed app.

**Notifications need no signing identity on this Mac.** The app was signed ad hoc. This corrects the assumption in the [launcher prototype results](#quit-route-and-spine-panel--2026-12-12). The app stopped while the macOS permission question was open, and every later request was refused. That the stop caused the refusal is inferred. The user can allow the app in System Settings.

**Small screen defects**
- The same run had two short names. Fixed in the [identifier review](#identifier-review--2026-12-21).
- Not fixed: Confirm shows `Unknown journal` from the PDF metadata directly above the journal that the name editor took from the Markdown.

**Not covered:** other papers, `claude` and `agy`, several papers at once, a failed or long real call, trash and restore with real results.

## Identifier review — 2026-12-21

`gemini-4-neon-high` reviewed the identifiers at the user's request. The findings below were checked against the code, and the user approved the changes. The formats of the IDs did not change.

**Confirmed (user): a preprint and its published version are separate papers.** The app never merges them. It shows a hint when another catalog paper has the same DOI or the same title. The hint never blocks a step.

| Problem | Change |
|---|---|
| A paper could not be put back from the trash after another paper got a name, because both used the same order number | A restored row gets a new order number |
| The paper list scanned whole tables for each paper and read each result twice | Indexes for approved plans, calls, bibliography and trash. Each result is read once |
| An unlinked paper lost its claim on its approved name. After linking it again, two papers could have the same name | Names of unlinked papers stay taken |
| An export did not name its run, call and approval | The exported `provenance.json` holds the run, call and approval IDs, the override flag, and the digest of the prompt |
| Screens showed different short forms of the same ID | One short form per ID type, with the label `PDF` for a source digest |
| `-v2` did not fit on a name near the length limit | The title is shortened further |
| A damaged record of a migrated paper was reported to every profile | Only its owner sees it |
| An ID in capitals was accepted | Refused |

**LLM-Proposed**
- An approval records the DOI of the Markdown result for its source PDF, in the table `source_dois`. At import, the app compares the first DOI on page 1, which can belong to another paper.
- The title comparison ignores case, spaces and punctuation. It skips titles with fewer than 10 letters and digits. It uses the shared catalog and the approved names of the current profile only.

**Measured.** One request for the list with one real paper took 15.4 ms before and 2.3 ms after, with database tables of the size for 10,000 papers. From these values the list needs about 2 s for 1,000 papers and 23 s for 10,000; before, about 5 s and 150 s. These totals are calculated, not measured.

**Known limits**
- The list still reads the files of every paper. A library of thousands of papers needs a stored summary or pages.
- After a rename the app does not find earlier exports. The files stay.
- A paper that is unlinked while its page is open can still be approved. Its name is then stored only after it is linked again.
- A crash directly after a result is written, followed by the deletion of its run, can lead to a reused revision number.

## Whole-paper call default for Codex — 2026-12-20

**Confirmed (user).** A whole-paper call that uses Codex defaults to `gpt-6.3-astra`, effort `medium`. This changes the [2026-12-12 default](#platform-and-execution-defaults--2026-12-12) for this call kind only.

**Confirmed (user): model tags for whole-paper calls.** The tags describe the results with prompt p011 (protocol v0.1.6). They do not apply to page calls.

| Model and effort | Tag | Evidence |
|---|---|---|
| `gpt-6.3-astra`, `medium` | `default` | Complete on two papers |
| `gpt-6.3-astra`, `low` | `available` | Complete on the same two papers |
| `gpt-6.1-terra`, `medium` | `not-qualified` | Omitted most of the text on two papers |
| `gpt-6.1-terra`, `high` | `not-qualified` | Refused the transcription on one paper |
| All other models and efforts | `not-tested` | No run with p011 |

`gemini-4-neon-high` and `claude-sonnet-5-5-high` are `not-tested` under this definition. They completed runs with earlier prompts (p001–p009). The whole-paper defaults of `claude` and `agy` stay selected, but they are `not-tested`.

**Unresolved.** Whether the app shows the tags, and whether it warns about or blocks a `not-qualified` model. The tags are a record only.

- **Basis.** With the same prompt, paper and CLI version, `gpt-6.3-astra` transcribed the whole paper. `gpt-6.1-terra` omitted most of it at `medium` and refused at `high`. `low` was equally complete on two papers and gave no saving over `medium`. See the [experiment record](../00_Bechmarking-History--putative/LLM-parser-decisions-and-experiments-history.md#5-model-and-effort-comparison-2026-12-18-to-2026-12-20).
- **Page calls.** This decision did not change their default. A [later decision of the same day](#standard-parser-pipeline--2026-12-20) removes page calls from the app.
- **Unchanged.** The `claude` and `agy` defaults and the user's choice per call also stay.
- **Limits.** One paper for the model comparison, two for `low` and `medium`, one run per condition and paper, with the LLM-feed protocol prompt. The app's whole-paper prompt and schema were not tested.
- **Implemented.** The app has whole-paper calls only, so `DefaultProfiles` in `internal/cli/run.go` holds this default for Codex. The app does not show the model tags.

## LLM-feed protocol decisions that affect the product — 2026-12-17

Source: the LLM-feed protocol draft on branch `llm-centric-parser` ([`Protocol-for-LLM-Feed-v0.1.6.md`](../00_Bechmarking-History--putative/000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROTOCOLS/v0.1-draft/Protocol-for-LLM-Feed-v0.1.6.md), [`protocol-decisions.md`](../00_Bechmarking-History--putative/000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROTOCOLS/v0.1-draft/protocol-decisions.md)). The full record stays there. This section lists only the decisions that the app must follow or reconcile. No product implementation follows from this record.

| Protocol decision | Content | Status |
|---|---|---|
| D16 | The converted paper is one Markdown file with a `figures/` folder. Image links point into `figures/`. | Confirmed (user) |
| D21, D22 | The model gives `page` and `bbox` for each figure and table. Poppler `pdftoppm` crops `figures/<id>.png` (PNG, 200 dpi, 4-point margin). A missing `bbox` gives no image and is a reported failure. | Confirmed (user); crop settings LLM-Confirmed |
| D23 | Every `bbox` is in PDF points in the CropBox frame, origin at the top-left corner after rotation. Every Poppler call that reads positions or renders pages uses `-cropbox`. | Confirmed (user) |
| D24 | Each display equation gets `id` (`eq-N`), `page`, `bbox`, and an image `figures/eq-N.png`. | Confirmed (user); notation open |

**Decided on 2026-12-20:** the flat `figures/` folder of the protocol applies ([result decisions](#result-decisions)). The next paragraph is the earlier state.

**Earlier state: relation to the accepted result layout.** The [accepted layout](#naming-convention-and-proposed-workspace-structure) stores `figures/<figure-id>/` (image, `caption.md`, `figure.json`), `tables/<table-id>/`, and `equations/<equation-id>/` (`.tex`, image, JSON). The protocol output keeps captions and positions inside the Markdown and puts all images, including tables and equations, in one flat `figures/` folder. Neither replaces the other yet. Whether the protocol output becomes the readable `<paper-name>.md` of a result, an export, or a separate artifact is owned by #18.

**App defect fixed on 2026-12-18 (`front-n-back`).** `internal/source/poppler/` now reads word boxes and renders pages in the CropBox frame, like `pdfinfo` page size and the PDF.js Review outline. A fixture test covers an offset CropBox, `/Rotate 90`, and both. The browser check of the Review outline at two viewport widths is deferred by the user until the screen design (#36) is applied; issue #39 stays open. Details: [contracts](system-design/contracts.md#source-coordinates-and-comparison-views).

## Frontend and launcher decisions

**2026-12-17 · Confirmed direction.** These decisions extend the V2.3 planning baseline. They supersede the Chrome-only target and qualify the earlier multi-file import plan. They do not establish implementation or test results. The app currently has a Chrome Dashboard, native launcher panel and browser file inputs.

| Area | Decision and reason | Issue |
|---|---|---|
| Import | Temporarily stop a selection of two or more PDFs before upload, including a main paper with its supplement. Preserve single-file import and the batch controls. This limits exposure while batch stability is investigated. | [#34](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/34) |
| Pipeline | Keep a compact diagram visible, provide a standalone Dashboard and let users open the selected stage there. Show active work, counts, actions, confirmation and persistence separately so users can locate unsaved work. | [#35](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/35) |
| Layout and entry | Align the workspace on a shared responsive grid. Use a cover page for profile selection or creation, then open that profile’s Dashboard. | [#36](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/36), [#37](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/37) |
| Navigation | Allow the native Dashboard window, menu bar panel and Chrome Dashboard to open one another. The Dock remains an entry point to the panel. | [#38](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/38) |
| Chrome | Allow one working Dashboard per app session. Identify tabs and explain restrictions to duplicate tabs. Show active pipeline counts. Collect connection information separately. Parallel work remains available. | [#40](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/40) |
| Notifications | By default, notify users when action is required or a pipeline completes or fails. Settings can also enable major stage updates. | [#41](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/41) |
| Identity | Use replaceable Peter Pan artwork for the app and Dock, with simplified menu bar and Chrome icons. Cover artwork remains optional. Usage terms are separate. | [#42](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/42), [#20](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/20) |

**Unresolved.** Automatic Chrome tab activation, user-visible tab counts, optional notification milestones and the final icon artwork remain open. See [current work](open-design.md#current-handoff).

**Reported issues.** Check layout ([#25](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/25), [#26](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/26), [#27](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/27)), comparison and review behavior ([#28](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/28), [#29](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/29), [#30](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/30)), plan freshness and first-launch setup ([#31](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/31), [#32](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/32)). Each issue identifies its evidence and acceptance checks. Registration does not establish a fix.

### UI design baseline and scope — 2026-12-21

- **Baseline tag (Confirmed):** Commit `62ba9b3` on `ui-design` is tagged and pushed as `pre-UI` before screen layout and cover changes begin.
- **Persistent compact pipeline stages (Confirmed, [#35](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/35)):** The compact pipeline diagram at the top of workflow screens includes `Profile` as its first node: `Profile → Import → Plan → Run → Review → Confirm → Result`.
- **Profile cover comparison scope (Confirmed, [#37](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/37)):** All workspace views from `Dashboard` onward strictly follow [design-language.md](design-language.md) (white background, flat 1 px rules, 0–2 px corners, no motion). For the initial `Profile cover` comparison only, dark-minimal cover and restrained entry-sequence alternatives (supporting `prefers-reduced-motion` and a deterministic `?vt=` settle mode) may be compared alongside flat/light alternatives.
- **Delegated `ui-design` implementation pass (LLM-Confirmed, 2026-12-21):** After the `pre-UI` tag and `#36` three-variant comparison (`design/ui-design-comparisons/issue-36-shared-responsive-layout-alternatives.html`), the user delegated carrying out the UI pass on `ui-design`. Agent-selected engineering choices below are **LLM-Confirmed** (not user-confirmed or browser-verified yet):
  - **Shared responsive layout ([#36](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/36)):** Fluid Left-Anchored Frame (Variant A). `TopBar`, `.profile-nav`, `PipelineBar`, and `<main>` share `--gutter: clamp(16px, 2.5vw, 32px)` with zero horizontal jump across screens and tabs. Narrow forms stay left-aligned at `--measure: 60rem`; `Plan` expands to `82rem`; `Review` spans `100%`. Paper management controls (`Unlink`, `Delete paper…`, `Runs`, `Bibliographic information`) sit in a compact `.paper-manage` disclosure in `.paper-head` so `<nav class="tabs">` stays at a fixed vertical origin.
  - **Persistent pipeline diagram and Dashboard ([#35](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/35)):** Added `PipelineBar` (`Profile → Import → Plan → Run → Review → Confirm → Result`) and standalone `Dashboard` (`#/dashboard`, `#/dashboard/<stage>`) driven from live paper, lifecycle, and in-memory unsaved-draft state (`web/src/lib/drafts.ts`), showing per-paper progress and separating processing, confirmation, and persistence. Removed the legacy call-count string (`done of planned calls done`) from `TopBar`.
  - **Profile cover and aligned setup ([#37](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/37), [#25](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/25)):** Scoped dark-minimal `Profile cover` (`#37`, `sand-build`-inspired layout with `prefers-reduced-motion` and `?vt=` settle support, optional replaceable Peter Pan mascot toggle, distinct existing-profile cards, activation error retry) and aligned 3-column CLI daily-limit rows (`#25`) shared with the workspace `New profile` drawer and `#/settings`.
  - **Plan, Review, Confirm, Result, Library, Settings, Trash ([#26](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/26), [#27](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/27)):** Container-queried `Plan` split (`5fr : 7fr` above `760px`, stacked below) with wrapping table headers and `.table-scroll` so the 6-column `Benchmark records` table stays inside `Plan preview`; adaptive `DocumentReview` 2-pane heights (`clamp(380px, calc(100dvh - 220px), 920px)`) with `.sheet` coordinate geometry preserved (`#39`); non-overlapping `.queue-label` wrapping and narrow-viewport stacking for legacy 3-pane `VoteReview` (`#27`); removed duplicate PDF `Unknown journal` line above `NameEditor` on `Confirm`; adaptive `NameEditor` grid; dedicated `#/settings` and `#/trash` routes; client-side status summary and pagination (`50 / 100 / All`) on `Library`.
  - **Replaceable Peter Pan icons ([#42](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/42)):** Added `design/icons/build-icons.py` and `design/icons/README.md` deriving `build/macos/launcher/AppIcon.icns`, monochrome template `MenuBarIcon.png` / `MenuBarIcon@2x.png`, `web/src/assets/favicon.png`, and `web/src/assets/mascot.svg` from unchanged master files, wired into `Info.plist`, `build-app.sh`, `main.swift`, and `web/index.html`.
  - **Verification status:** TypeScript (`tsc --noEmit`), Vite production build (`internal/api/ui/dist`), static CSP check of `internal/api/ui/dist/index.html`, and Swift 6 launcher typecheck (`swiftc -typecheck -swift-version 6 -warnings-as-errors`) passed locally. `go test ./internal/api -run TestUIServing` was blocked by the sandbox loopback restriction (`127.0.0.1` connect); live Chrome rendering, two-width `#39` outline inspection, and macOS Finder/Dock/menu bar visual checks remain pending user inspection.

## User decisions and implementation — 2026-12-13

### User profile ("account") — 2026-12-13

Status: **Confirmed** user clarification. It supersedes the definition of "account" in [User decisions on open items](#user-decisions-on-open-items--2026-12-13).

- **Meaning:** in this project, "account" means a **user profile**. It distinguishes users; it is not a privacy or security feature.
  - It has no password or authentication.
  - At launch, the app asks under whose name it runs, like a browser or streaming-service profile picker.
- **What a profile isolates:**
  - configuration customized beyond the shipped defaults, including run presets (for example, one for a generous token budget and one for a tight budget)
  - records tied to the attached CLIs: usage, daily limit and benchmark records
  - processing history (papers and runs)
- **Purpose:**
  - users who alternate two or three settings
  - several runs from one CLI
  - the user's own benchmarking
  
  The history does not change processing ability.
- **Touchpoints needed:**
  - profile setup
  - per-CLI usage counting with the daily limit (hard or warning; using it is optional)
  - the hold on observed quota exhaustion
  - change detection before dispatch
- **Timing:** setup is possible at first run **and** later.
- **Consequence for CLIs:** CLI logins are machine-level and shared by all profiles.
  - The agent-added rule that held dispatch whenever a CLI could not expose an account identity (`codex`, `agy`) has no basis in this intent. Phase C removed it (`28a910f`). The rule came from the 2026-12-12 system-design spec (`59afc43`) without a recorded user requirement.
  - Detected changes still stop dispatch; see the next item.
- **CLI change during a run (Confirmed 2026-12-13, decision A: pause and ask):**
  - Trigger: before a call starts, the CLI differs from the approved state (executable, version, logout, auth method, plan or subscription signal, or a different `claude` identity).
  - Effect: that call and the queued calls of the same run and CLI pause. They are not failed, so their cohorts stay undetermined. Other CLIs continue.
  - The user chooses **Continue** (run the paused calls with the CLI as shown) or **Cancel** (record them as missing outputs). Neither is preselected.
  - Rationale given to the user: the approved plan binds the CLI version and executable digest, so running a changed CLI needs a new approval; a silent hold can fail whole cohorts; Cancel gives the same outcome as a hold.
  - Option C (keep the terminal hold and only show the reason) was not chosen. Continuing without asking was excluded because it bypasses approval.
  - Implementation: `61dc89a`; mechanism in the [H-05 policy](system-design/local-runtime-spec.md#h-05-account-and-quota-policy).
- **Before the profile implementation (historical, 2026-12-13).** At this point there was no profile concept. One data root and one SQLite file used hard-coded defaults. Daily counting, limit modes, quota holds and setup followed in `4cb8be8` (see the implementation checkpoint below).
- **Sequencing (Confirmed):** finish Phase C of the one-loop UI first; user profiles follow as a separate plan. Open profile questions are tracked in [open design](open-design.md#user-profiles--2026-12-13).

**Profile implementation checkpoint (2026-12-13).** The user approved the step 6 package. The local implementation covers profile ownership, batch registration, field revisions, dispatch limits, quota holds and launcher navigation. Six independent implementation reviews and the isolated acceptance evidence are recorded in the [implementation verification](open-design.md#implementation-verification). The user walk-through and any real legacy migration have separate authorization boundaries.

**Step 10 acceptance fixes (2026-12-13).** An isolated Chrome acceptance run found two defects. (1) A title or journal draft took its base revision at save time. After a refresh, it silently replaced a newer correction. The editor now fixes the base revision when editing starts; a stale draft receives a conflict. (2) New-profile creation re-read the copy source at write time. It could store presets that the user never saw. **Confirmed:** creation stores the displayed setup (Freeze). A copied creation without the displayed settings is rejected. Restart checks and the user walk-through remain open.

**Mascot and design branch (2026-12-13).** **Confirmed:** the flying Peter Pan stays the project's independent mascot; it is not a variant of the separate personal mascot project. **Confirmed:** design assets live on a local `design` branch created from `dev`. It holds `design/mascot/peter-pan/` (approved PNG, traced SVG master, rendered PNG, rebuild files and an English README with provenance and limits) and `design/screens-e/` (the H-04 screen prototypes). The v1.0 package was dropped: its PNG is byte-identical to the v1.1 approved original. The local v1.1 source folder and ZIPs remain ignored. **Update (2026-12-15):** the user merged `design` into `dev` (`efe959a`) without a PR and published `dev`, so the mascot is public. **Unresolved:** usage terms of the mascot (#20).

**Step 3 ownership specification.** Identical source PDFs share one retained copy. A shared catalog exposes paper identity and bibliographic metadata. The user chooses Global or This profile only when correcting a title or journal. A later Global update takes precedence over an older local correction to the same field. Each profile owns its library links, roles, rejected candidates, review responses, execution history and results. The user can switch during a run. Pending and running calls retain the approving profile and approved inputs. An unregistered import batch blocks switching. Settings and presets can be copied as a complete group by explicit choice. Paper-specific corrections and processing records stay with their owners. These are Confirmed product rules. The [ownership contract](system-design/contracts.md#user-profile-ownership) records the distinct identities, current code gaps and acceptance cases.

**Step 4 batch decisions (Confirmed).** A single review includes registered papers and main PDFs from the same batch. The user resolves every file before a single registration. Closing an unfinished batch discards its selections and temporary input after an orderly-exit warning. There is no intermediate save. See [Batch Review and registration](system-design/contracts.md#batch-review-and-registration).

**Step 5 allowance decisions (Confirmed).** On a hard-limit decrease the user chooses retroactive counting or a fresh allowance from the change. Both preserve actual usage history and govern the next dispatch. Provider exhaustion remains a separate hold. Another profile may receive a CLI-change alert. The approving profile owns the answer and the run. The user subsequently approved the additional policies, migration design and six external implementation reviews in the [step 6 package](open-design.md#profile-implementation-approval).

### One-loop UI decisions — 2026-12-13

Status: **Confirmed** user decisions made while planning the first complete loop (upload → plan → approve → calls → review → Yes/No confirmation; Apply writes excluded).

- **Scope:** one full loop. Apply writes, rollback, trash, onboarding and settings screens, renames and the native file picker come later.
- **Import:** the design supports browser upload and a native picker; only browser upload is built now.
- **Frontend packages:** Claude installs the minimum npm packages once, at exact versions, with a lockfile. Node and npm are build-time only; the built UI is embedded in the Go binary. PDF.js (`pdfjs-dist` 6.5.438, Apache-2.0) is bundled, not loaded from a CDN.
- **Minority rule:** keep the 2026-12-12 rule. A minority under a strict majority is disclosed only and creates no review item. The not-chosen safeguard (content disagreements such as numeric, sign or script changes stay pending even under a majority) is recorded for a later critical-mistake review in [issue #17](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/17).
- **Near-match under a majority:** an implementation change that suppressed near-match prompts under a strict majority was **rejected and reverted**. Every near-match goes to the user (H-01).
- **Pending override:** implement now, following the Confirmed fallback order and the [failure boundary](#failure-boundary-for-the-override-route--2026-12-12).

### One-loop UI implementation — 2026-12-13

Status: implementation on branch `implementation-v-1-2`, local commits `583e192`…`2b21f37`, not pushed. Codex (`gpt-6.2-astra`, effort `medium`) wrote the backend routes in three rounds from Claude briefs. Claude built the frontend, reviewed every round adversarially and reran the checks. Codex sessions used: 12 of the 15 budgeted.

- **Backend (`b0b67e2`):**
  - routes: upload and import into `<data-root>/papers/`, server-owned plan drafts with validated route profiles, idempotent approval, review responses with response and eligibility versions and request replay, scoped reruns as separate cohorts, change-set preview and Yes/No confirmation, FileVault notices with acknowledgement, domain SSE events, `GET /api/routes`
  - `cmd/fakecli` passes the real dispatch gates
  - the contract examples are in `internal/api/testdata/contract/`
  - route details: [local runtime spec](system-design/local-runtime-spec.md#ui-loop-routes-llm-proposed)
- **Frontend (`c52b61b`…`8abd31a`):**
  - stack: Vite, React and TypeScript under `web/`, embedded from `internal/api/ui/dist` and served at `/ui/` under the existing CSP
  - screens: Library and Import, Plan (with benchmark records), the A 3-pane Review with PDF.js, Confirm (Yes and No, neither preselected), and a Result placeholder
  - `build/macos/build-app.sh` runs `npm ci` and the Vite build before `go build`
- **Verified (2026-12-13):**
  - `gofmt`, `go vet`, `go test ./... -race` (16 packages), `govulncheck` (no vulnerabilities), `tsc` and the Vite build
  - `build-app.sh` and `check-launcher.py` passed
  - a live run with fake CLIs in the Claude desktop browser pane (not the user's Chrome) covered upload, plan build, approval, 54 fake calls, SSE updates and the PDF.js page render under CSP
- **Fixed during the walk-through:**
  - `pdftotext` copied a U+0010 control character from the arXiv fixture's text layer, and the bbox parser rejected it
  - characters that XML forbids now become U+FFFD before parsing (uncommitted at the time of this record)
- **Known defects:** F1–F5 in [open design](open-design.md#one-loop-ui-known-defects--2026-12-13), all fixed in Phase C (see below).
- **Not verified:** real provider calls (authorization required) and the user's hands-on walk-through.
- **Phase C progress (local commits, not pushed):**
  - `c276522`: control characters in the PDF text layer no longer break plan build; plan-build failures are logged
  - `33f9ec0` (F1): the override preview calls `vote.ResolveOverride`; failed and undetermined cohorts stay unresolved for the user
  - `28a910f` (F2): the identity-confirmation hold and the plan-route `accountConfirmed` input are removed
  - `79dcce9` (F3–F5): progress counts review items, the run clock stops after the last call, headers and buttons keep words whole
  - `f518659`: the override explanation states the failure boundary
  - `61dc89a` (F2, decision A): CLI changes pause and ask
  - `965a834` (C2): `/ui/` is the only entry (`/` redirects); the temporary shell, `/api/doc` and the vendor route are removed. The browser tests now drive the product UI. Porting them found that the Quit dialog focused "Stop and quit" on open, against the no-preselection rule; focus now lands on the title. The doc two-tab conflict and vendor PDF.js checks were not ported: review-response conflicts are covered by HTTP tests, and C3 covers the review screen and PDF.js in Chrome.
  - `f9330de` (C3): `TestUILoop` drives one paper through the product UI in headless Chrome 158 with the fake claude CLI: no dispatch before approval, pause and Continue after a CLI change, the PDF.js page render, the override preview warnings, answers for all three item kinds, No keeping answers, a stale Yes, a page-1 rerun cohort, Cancel after a second change, and no CSP violation or uncaught exception. It found that the server panicked on plan build when started with a loop but without a benchmark source; `Start` now defaults it. Stable in three repeated runs; about 30 s.
  - `9d55385` (C4 packaging and C5 records). `build-app.sh --dev` writes `PEPDevFakeCLI = true` to Info.plist and `"dev": true` to the support manifest. The default build omits the key and the fake executable. It records `"dev": false`.
    - **LLM-Confirmed** — Package one executable at `Contents/Resources/fakecli/fakecli`. `InstalledRoutes` uses it for all three providers when the directory has no provider-named executables.
    - The dev launcher passes `-dev-fake-cli` with the bundled directory. Both modes use the scheduler. `TestLauncher` checks that each mode creates its own database and leaves the other root absent.
    - `check-launcher.py` launches a dev bundle with a temporary home directory. It imports the fixture and checks that the three page-1 calls wait for approval. It verifies the resulting `no-majority` item, then tests quit choices while review waits.
    - An earlier dev build passed signature verification and the launcher check. The tab-close notice arrived after 5.02 s. A separate LaunchServices launch imported the fixture and listed all three fake routes.
    - A separate release check verified that the bundle omitted `Contents/Resources/fakecli` and the `PEPDevFakeCLI` key. The manifest recorded `"dev": false`. The checker refused the bundle with `not a dev build`.
    - During C4 review, `gofmt -l internal cmd` listed no files. Go vet, the root-separation regression test and Swift 6 type checking passed. The default sandbox blocked loopback listeners. A loopback-only rerun passed the launcher tests. Chrome could not bind its profile socket in `TestBrowserPrimitives`, `TestBrowserQuit`, or `TestUILoop`.
    - The December 13 implementation handoff reports that the full Go race suite, the revised dev launcher check and the release packaging check all passed outside the sandbox after the final C4 change.
  - checked: `go test ./... -race`, `tsc`, Vite build, and a live run with fake CLIs in the Claude browser pane (pause strip, a second change before Continue, Continue, recorded version)

#### C6 user walk-through

The user completed the review and confirmation loop in the packaged macOS dev app on December 13. The tested bundle reported `6521164-dirty`. Before launch, the agent checked the dev flag, bundled fake CLI executable and bundle signature. The C4 source commit is `9d55385`.

| Check | Evidence and result |
|---|---|
| Import and scope | The user reached Execution plan after importing `arxiv-2612.17337v1.pdf` (27 pages). The initial Plan UI has no page selector. With the user's agreement, the agent extracted page 1 and compared its 100 dpi render with the original page. They matched. The approval screenshot identifies the extracted input as `arxiv-2612.17337v1-page-1.pdf`, paper digest prefix `7e1090c3e9d0`. |
| Plan and approval | The user chose Terra (`codex`, `gpt-6.1-terra`, `medium`) in the dev app and reported the button “Approve and run 3 calls”. The scope was one page with three fake page calls. Dispatch before approval was not measured in this session. The earlier C3 automated check is recorded above. |
| Review and No | The user saw “No majority” on page 1, selected a candidate, prepared the change set and chose “No, return to review”. The user confirmed that the same candidate still showed “Selected”. |
| Fresh preview and Yes | After preparing the preview again, the user supplied a screenshot of the active Confirm tab. It showed “Review complete” and “Approved and recorded” with change-set digest prefix `82f042969b8e0963`. The notice also stated that Apply was unavailable. The walk-through ended on Confirm. |

**Design-language check.** The [checklist](design-language.md#review-checklist) was applied to the visible area of the supplied Confirm screenshot. It shows a white background, a text heading, an underlined active tab and a flat status notice. No decorative treatments, promotional copy or competing primary buttons are visible there. The header reads “1 pages”. A still image provides no evidence about motion. The other screens have user-reported functional observations only. The Result tab and native launcher panel were not visually inspected during C6. [Open findings](open-design.md#c6-follow-up-and-launcher-wording)

#### Native launcher notices

**Confirmed.** The native launcher shows two independent, clickable messages. Each count controls its own message. Both messages appear when both counts are positive. A count of zero hides its message.

| Count | Message for one | Message for more than one | Click destination |
|---|---|---|---|
| Calls paused after a CLI change | 1 call paused after a CLI change | N calls paused after a CLI change | Open the pending CLI-change decision or decisions. The user inspects the change and chooses Continue or Cancel there. |
| Items waiting for review | 1 item waiting for your review | N items waiting for your review | Open the pending review work. The user inspects the source and candidates and responds there. |

The dev launcher implements both links. Chrome navigation and packaged fake execution have automated evidence. Native click-through remains in user acceptance. [Acceptance cases](open-design.md#c6-follow-up-and-launcher-wording)

## User decisions — 2026-12-12

The [December 12 checkpoint](open-design.md#user-decisions--2026-12-12) preceded the [recovery and encryption decisions](#user-decisions-on-open-items--2026-12-13) and the [frontend decisions](#frontend-and-launcher-decisions).

### Call methods and benchmark records — 2026-12-12

**Superseded on 2026-12-20** for new runs: whole-paper calls only, one run. See the [standard parser pipeline](#standard-parser-pipeline--2026-12-20).

- **Confirmed** — Each run has separate page and whole-paper cohorts for each covered page. Each cohort has 1, 3, or 5 planned voters.
- **Confirmed** — The user selects page, whole-paper, or both. Each cohort generates its own review items. **LLM-Proposed** — Disclose the other method’s same-page result alongside each tally.
- **Unresolved** — Choose the default method later from benchmark data. Plans require an explicit method and counts.
- **Confirmed** — Design read-only benchmark records now from scheduler observations and timings, grouped by call kind, CLI, and model. Record call counts, outcome rates, wall times, reported tokens, exact agreement, and optional reference accuracy. Benchmark execution is deferred.

### Failure boundary for the override route — 2026-12-12

Status: **Confirmed** user decision, given during implementation planning.

- **Decision:** a review item has an overall failed outcome when its usable candidates are at most half of the planned calls in the compared run. A strict majority is then impossible. In the explicit override route, such an item receives no automatic selection; the user chooses a candidate, provides input, proceeds with disclosed absence, or requests an approved rerun.
- **Basis:** the confirmed A / A / missing / missing / missing case (2/5) was the only recorded example. A broader rule ("any missing output without a majority is a failure") would make the H-01 first-usable fallback unreachable, because that fallback applies only when query 1 is missing. The selected boundary keeps both decisions consistent.
- **Examples:** A / A / missing / missing / missing fails. Missing / A / B does not fail (2 of 3 usable); with no strict majority, H-01 selects call 2. An explicit human selection in a failed cohort keeps the failure, agreement, and missing-output records.

### Candidate equivalence: near-match review and judgment log — 2026-12-12

Status: **Confirmed** user decision for the H-01 equivalence boundary. Engineering details below carry their own status.

- **Exact match:** identical value projections count as the same vote automatically. This keeps the current exact-bytes rule.
- **Near-match:** a pair with similarity at or above the review threshold and below 100% is shown to the user with its differences. The user judges it `same`, `different` or `unsure` every time. Only a `same` judgment makes the pair count as one vote. A near-match never becomes equivalent automatically.
- **Below the threshold:** the pair is different and stays a disagreement.
- **Initial review threshold:** 99.80%. This is the lower limit for asking the user, not an automatic-equivalence limit. The user expects suitable values to vary and will revise the threshold from logged judgments.
- **Judgment log:** record every near-match judgment so that a clean SQL query can show which similarity values people accepted as the same. Calibration remains a human decision; the log is evidence, not an automatic threshold update.

LLM-Confirmed details: similarity is `1 − edit distance / max length` over Unicode code points of the exact value projection, with no whitespace, Unicode or notation normalization. Each record stores the metric version, similarity, edit distance, both lengths, the difference classes (whitespace, punctuation, digit, math symbol, letter), the threshold in force, the element type, and the decision. The authoritative judgment is a paper review event (`review/events.jsonl`). A SQLite table is the cross-paper derived index for calibration queries, consistent with P-05. Until a `same` judgment exists, the override route treats a near-match as different. A judgment increments the paper's eligibility version.

LLM-Proposed details: the exact table columns, the difference-class vocabulary, and the calibration query. Short elements reach 99.80% only when they match exactly (one changed character in a 20-character caption gives 95%); the log reports length so this effect stays visible. Cross-run voting eligibility remains open under H-01. SQLite storage depends on EV-03.

### Platform and execution defaults — 2026-12-12

Status: **Confirmed** user decisions for H-03 and H-05, given one at a time. Each value is a default; per-call or per-plan changes remain available where the accepted requirements allow them. The evidence column names the verification that remains.

| Setting | Decision | Remaining evidence or open part |
|---|---|---|
| Default CLI | `codex` fills every call of a new execution plan. | Codex launch profile and account metadata: EV-01. |
| Default model and effort | Pin an explicit full model name and effort, pass them on every call, and record them in provenance. Defaults per CLI: `codex` → `gpt-6.1-terra`, effort `medium`; `claude` → `claude-sonnet-5-5`, effort `medium`; `agy` → `gemini-4-neon-medium` (the model ID carries the effort tier). These fill a call when the user assigns that CLI. **Changed 2026-12-20:** Codex whole-paper calls default to `gpt-6.3-astra`, `medium` ([decision](#whole-paper-call-default-for-codex--2026-12-20)). **Changed 2026-12-22 (Confirmed, user):** `claude` defaults to `claude-sonnet-5-6`, effort `medium` ([#48](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/48)). | Availability for the user's account and the interaction between the `agy` ID tier and its `--effort` option: EV-01. Scientific-figure quality across models: EV-02. |
| Concurrency | 1 active model call globally, configurable and independent of the approved 1/3/5 total calls. | Throughput and account effects: EV-07. |
| Wait limit | No automatic wait limit and no automatic cancellation. Notify the user repeatedly while a call runs long; the user decides whether to cancel. A cancelled call is recorded as observed, not as failed; no replacement call is sent. | First-notification time and interval are deferred until EV-07 measurement. |
| Accounting period | Count app-level calls per account per day, reset at local midnight. | — |
| Per-account call limit | Value deferred until EV-07 usage observation. Until then, hold new calls for an account only on an observed provider quota-exhaustion response. | EV-07. |
| Supported browser | Chrome on this Mac. Other browsers remain unverified. | EV-05/EV-06. |
| Installation and start | During development and verification, a terminal command starts the app and opens Chrome. Add a `.app` launcher for distribution. | Signing and notarization: EV-06. |
| Quit while processing runs | Always ask, with no preselected choice among background continuation, force termination, and orderly exit. Exit immediately when no work is running. Route, paths and the logout exception: [Quit route and spine panel](#quit-route-and-spine-panel--2026-12-12). | Recovery evidence: EV-04; destructive choices: H-02. |
| Update method | Open. Decide after the distribution form. | H-03. |

Observations on 2026-12-12, not verification: installed `claude` 2.1.327, `codex` 0.177.3 and `agy` 1.5.28. The default-model candidates came from the local Codex model cache (fetched 2026-12-12 by codex-cli 0.177.3). That cache lists `gpt-6.1-terra` with text and image input and a `low` default effort. A cache entry does not show that the user's account can use the model. The `claude` CLI has no model-list command; its `--model` option accepts an alias or a full name, and aliases move to newer models, so the default uses a full name. `agy models` (2026-12-12) listed Gemini 4 Neon, Carbon and Hydrogen, Orchestrator variants, and Claude Opus/Sonnet 5.5, each with effort-tier IDs. Model-selection evidence for `agy`: the official [Gemini 4 Neon model card](https://storage.googleapis.com/deepmind-media/Model-Cards/Gemini-4-Neon-Model-Card.pdf) and [Cloud documentation](https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/gemini/4-neon) list image and PDF input. Third-party comparisons place Neon between Hydrogen and Carbon and close to Carbon on OCR, at lower latency. No independent scientific-figure comparison was found. These are documented and reported capabilities, not project measurements.

### First implementation: override vote resolution — 2026-12-12

Status: implementation on branch `implementation-v-1-2`. Executed verification covers unit tests only.

- **Scope:** package `internal/review/vote` (Go module at the repository root). It tallies one aligned review item within one run cohort and resolves the explicit override route. Precedence: explicit human selection; strict majority (`votes × 2 > planned`); failed outcome or no usable candidate → user decision; undetermined state → user decision; query 1; first usable call in original order. It performs no I/O and makes no model call.
- **Confirmed rules implemented:** planned-call denominator (SR-06), override order and arbitrary-fallback warning (SR-17), missing-query-1 fallback (H-01), and the failure boundary above.
- **LLM-Proposed parts:** the exact-bytes equivalence profile `exact-projection/v0` (no whitespace, notation, or Unicode normalization; H-01 equivalence remains open). The `awaiting_calls` result applies when running or execution-unknown calls can still change the majority or failure outcome, or when query 1 is not terminal. Such calls are never relabeled as failed. Cohort snapshot timing remains LLM-Proposed.
- **Not covered:** dispatch, CLI output classification, alignment, cross-run pooling, persistence/events, notification, `<?>` help, and Apply.
- **Executed verification (2026-12-12):** macOS 27.2.1 (26B131), Apple M5 Pro, arm64, `go1.27.4 darwin/arm64`. `gofmt -l` reported no files; `go vet ./...` passed; `go test ./... -race -count=1` passed (47 test and subtest cases, 99.2% statement coverage). These results verify engine logic only. They are not EV-01/EV-02 evidence and do not show provider or CLI behavior.

### Evidence run EV-01–EV-07 — 2026-12-12

Status: executed observations on one Mac. Each gate is **Partially observed**. No decision is promoted by these observations alone. Raw records stay local and gitignored (`evidence-raw/`).

- **Environment:** macOS 27.2.1, Apple M5 Pro, `go1.27.4`; `claude` 2.1.327, `codex` 0.177.3, `agy` 1.5.30 (auto-updated from 1.5.28 during the day); Poppler 26.12.0, Tesseract 5.5.5, Chrome 158, PDF.js 6.5.438. Fixtures: three CC BY 4.0 arXiv papers (manifest in `testdata/fixtures/`).
- **Calls:** 52 of the approved 60 (claude 16, codex 18, agy 18), concurrency 1, default profiles except two `agy` probes. No stop condition occurred.
- **EV-01:** schema output, image delivery, fresh-session isolation, cancellation and read-only denial passed on all three CLIs. `claude` exits 0 after an interrupt but reports `is_error`; `agy` can report `SUCCESS` with an empty answer; `agy` rejects `--effort` with an effort-tier model ID before any model call. Account identity is verifiable only for `claude`.
- **EV-02:** Poppler word boxes match rendered ink within about 1 pt (per-page p95). Tables come out column by column; line-end hyphens remain. All three models gave the same element structure on six pages, word recall ≥ 0.979 against Poppler text. Equations differ in LaTeX spelling across models, so exact-bytes equivalence never matches them.
- **EV-03/EV-04:** SQLite settings, migrations, backup and cancellation passed without cgo. No acknowledged event was lost at 11 SIGKILL points. On APFS, disk-full surfaced at `fsync` after a successful `write`; the log now truncates to the last acknowledged size.
- **EV-05/EV-06:** loopback token, Host/Origin checks, CSP, two-tab conflict, SSE resume and PDF.js rendering passed in headless Chrome 158. The unsigned `.app` starts in 0.29 s and exits on SIGTERM, but ignores an Apple Event quit.
- **EV-07:** wall time per page task, p50 / max: claude 13.5 / 17.6 s, codex 30.6 / 41.6 s, agy 40.4 / 58.8 s. Peak process-group RSS 161–344 MB. Repeats of one page gave identical fidelity scores.
- **Not observed:** power loss, signing and notarization, accessibility, the user's own Chrome profile, papers beyond the three fixtures, and the user spot-check of agent-annotated ground truth.

LLM-Confirmed consequence: classify a call outcome from the CLI result payload, never from the exit status alone. LLM-Proposed consequence: deliver whole-paper input as attachments or inline text, because `agy` in plan mode was denied the shell it tried to use to read the file.

### Follow-up decisions on the evidence run — 2026-12-12

Status: **Confirmed** user decisions unless a detail is marked otherwise.

- **H-01 near-match judgments:** the user judged all three observed near-matches acceptable as `same`. These are the first calibration records. The review threshold stays at 99.80%.

| Page | Pair | Similarity | Edit distance / length | Difference |
|---|---|---|---|---|
| 2612.17337v1 p3 | agy / claude | 0.9989 | 1 / 944 | whitespace inside LaTeX: `(J, q)` vs `(J,q)` |
| 2612.17307v1 p2 | agy / claude | 0.9982 | 1 / 544 | punctuation: U+2019 vs U+0027 apostrophe |
| 2612.17307v1 p2 | claude / codex | 0.9982 | 1 / 544 | punctuation: U+0027 vs U+2019 apostrophe |

- **Instruction files read by the CLIs:** a CLI that runs in a project tree reads instruction files such as `AGENTS.md` from that tree; on another machine, that user's own files apply. The user accepts this as an inherent limitation of the local-CLI route, and possibly a benefit. Record it; do not try to defeat it. Observation: `~/.codex/AGENTS.md` exists but is empty. Korean replies appeared only while staging sat inside this repository (codex 1 of 6, agy 1 of 8 calls) and never after staging moved outside it (0 of 32). An earlier commit message that blamed the user-level file is therefore wrong. LLM-Proposed: stage calls outside project trees, and record the path and SHA-256 of each instruction file a CLI may load, never its content, in call provenance.
- **Wall-time record:** the user asked for wall time in a fixed format. LLM-Proposed format `call-timing/v1` (`internal/cli/timing.go`): call and run IDs; CLI, CLI version, model and effort; task kind and reference, prompt size, image count and input bytes; claim, spawn and exit times (UTC, ms) and `wall_ms` from the monotonic clock; outcome (`usable`, `invalid`, `absent`, `cancelled`, `spawn_failed`), exit code and signal; peak RSS, process count and concurrency; reported usage verbatim with its source; host OS, architecture, CPU and power source. The per-call record is authoritative; SQLite table `call_timings` (migration 2) is a derived index for grouped percentiles. The 52 earlier calls were backfilled; their claim time, input bytes and power source are null.
- **Go toolchain:** the user upgraded Go to 1.27.5 (`go1.27.5 darwin/arm64`). Afterwards `govulncheck ./...` found no vulnerabilities, so GO-2026-7052 and GO-2026-7038 are cleared; `go vet` and `go test ./... -race` passed.
- **Quit while processing:** decided below in [Quit route and spine panel](#quit-route-and-spine-panel--2026-12-12). Earlier observation: a 64 KB Swift AppKit launcher built with Command Line Tools only (no Xcode) received an Apple Event quit, deferred it with `terminateLater`, stopped its child process and exited.

### Quit route and spine panel — 2026-12-12

Status: **Confirmed** user decisions, made after the user tried the decision prototype. Engineering details carry their own status.

- **Historical baseline, superseded for the target UI by the [frontend and launcher decisions](#frontend-and-launcher-decisions).** The user sees only the Chrome tab. The design must not assume that the user knows a backend process exists. The dashboard, image views and review stay in Chrome. A small native launcher adds one app-owned panel (the spine) and handles quit events; it is not a browser shell.
- **Same choices on every path:** Stop and quit, Keep running in background, Don't quit. No choice is preselected.
- **D1 — Stop and quit:** an orderly stop: no new dispatch, running calls finish or receive a cancellation request, state is saved, then the app exits. If the orderly stop takes long, a **Force quit now** choice appears (INT → TERM → KILL; affected calls recorded as cancelled or `execution_unknown`). SR-10 force termination stays reachable.
- **D2 — Logout, restart, shutdown:** no question. The app performs an orderly stop with a short bound and exits, so logout is never blocked. Interrupted calls are recorded as interrupted or `execution_unknown`, and the next launch reports them. This is the only exception to "always ask while processing".
- **D3 — Spine form:** a menu bar icon with progress text plus a Dock icon with a progress badge. A click on either opens the spine popover; the popover can be dragged off as a small window. The spine shows state, progress, current item, elapsed time, long-call notice and waiting reviews, with Open dashboard, Cancel call… and Quit…. Decisions such as approvals stay in Chrome.

| Path | Behavior |
|---|---|
| Close the dashboard tab (or quit Chrome) | Chrome's fixed Leave / Cancel dialog; Cancel keeps the tab. After Leave, processing continues; after a 5 s grace period without reconnection, a notification offers Open dashboard and Stop & quit…. If notifications are not allowed, the spine opens instead. No dialog or notice after an explicit Keep running in background. |
| Dock Quit, app ⌘Q, spine Quit… | The launcher defers the quit and asks: in the dashboard tab if one is open, otherwise in a native dialog. |
| Logout, restart, shutdown | D2. |
| Quit… in the dashboard | Dialog in the tab. |

LLM-Proposed details: Swift (AppKit + SwiftUI) launcher built with Command Line Tools; the Go backend as its child process; the launch token passed over the child's stdout pipe; the spine as a fetch-SSE client of the same loopback API; a `pagehide` keepalive request that marks a close; the 5 s grace period. Product integration needs separate authorization.

Prototype observations (the decision prototype from commit `d8777a9`, removed on 2026-12-12; Chrome 158, launcher automation, and the user's hands-on test). These are observations, not release verification.

| Check | Result |
|---|---|
| `beforeunload` in Chrome | Pass: dialog type `beforeunload`; page text ignored (empty message); Cancel keeps the tab; Leave closes it. |
| User-activation rule for `beforeunload` | Undetermined: DevTools-driven close and navigation showed the dialog without a click. |
| `pagehide` keepalive request | Pass: reached the backend. |
| Tab-close detection | Pass: notice 5.1 s after the last tab closed; a reconnect within the grace period suppressed it. |
| Apple Event quit → question in the tab | Pass: question in 0.2 s; Don't quit and Keep running kept the app; Stop and quit ended backend and app in 2.6 s. |
| Quit reason | `osascript` quit carries no reason attribute. Dock Quit and logout reason codes: unverified. |
| Notification with actions | Unverified: authorization was denied for the ad-hoc-signed app; the spine-open fallback worked. Signing (EV-06) may change this. |
| SwiftUI launcher build | Pass: Command Line Tools only, no warnings, about 300 lines. |
| User hands-on | Most paths worked; not every path was checked. Cosmetic: the popover position shifts with the width of the menu bar text. |
| Logout path | Unverified: not executed. |

### Screen direction (H-04) — 2026-12-12

- Confirmed: paper-centric navigation (Library → paper → Plan · Review · Confirm · Result).
- Confirmed: the visual direction mixes the arXiv listing pages and sourcehut and removes the generated "AI look". The rules are in [design-language.md](design-language.md) (LLM-Proposed values).
- Confirmed (compared alternatives, 2026-12-12): the visual base is **V2 Workbench table** — tables and rule-separated sections, status and counts in aligned columns. Not chosen: V1 Dense list (compact list rows), V3 Calm reading (16 px body, more whitespace). The three variants are in the static draft `prototypes/screens-e/` on the local branch `screens-draft` (`85c7eff`, not merged).
- Confirmed (compared alternatives, 2026-12-12): the review layout is **A 3-pane** — item queue | source page with region highlight | candidates with vote counts. Not chosen: B 2-pane with a queue drawer, C single item card.

### User decisions on open items — 2026-12-13

- **H-05 daily limit (Confirmed):** both modes exist: **hard limit** (hold dispatch) and **warning only**. When the user connects a CLI account, the app asks which mode and which value to use, and stores the answer as a setting. ~~"Account" here means a connected CLI account route (`claude`, `codex`, `agy`), not the app user.~~ Superseded on 2026-12-13: "account" means a user profile, and the limit applies per CLI within that profile ([user profile](#user-profile-account--2026-12-13)).
- **First-run setup (Confirmed):** the user experience includes (1) settings the user must enter and the app stores, and (2) a review screen where the user checks the app's defaults. Both are part of onboarding and stay editable later.
- **H-01 cross-run eligibility (Confirmed):** do not pull results from an earlier run into a later vote. A rerun stands alone. Reason: an earlier result that the user passed over was set aside for a reason. This confirms the run-scoped cohort.
- **H-02 recovery and deletion (Confirmed, decided with the storage map):**
  1. *Interrupted Apply:* when the approval, base and remaining operations still match, the app **offers** "Continue the remaining N changes"; it runs only after the user presses it. If anything differs, the app builds a new preview and asks for a new approval. No silent retry.
  2. *Roll back a result:* allowed to any earlier result revision. Revisions are never deleted by a rollback; the app moves the current pointer and records the rollback in history, so the user can move forward again.
  3. *Delete a paper or a run:* the app lists the item and every dependent record (for example review responses of a run), asks for confirmation, then moves them to an app trash. Permanent deletion happens when the user empties the trash or after a retention period (30 days, LLM-Proposed, editable in settings). No silent cascade.
  4. *Backup and restore:* rely on Time Machine. The app keeps the data root backup-friendly. After a restore, the first start checks record consistency and reports any mismatch instead of repairing it silently.
- **H-06 encryption (Confirmed, option A):** rely on the operating system. The app creates the data root with `0700` permissions and checks FileVault at first run; if FileVault is off, it warns once and continues. The user does nothing when FileVault is on (it was on for this Mac on 2026-12-13). Not chosen: an encrypted volume for the data root (B), app-level encryption with a Keychain key (C), partial encryption (D). Scope note: `exports/` is plain Markdown for the wiki, and content sent to model providers is outside local encryption; backup and sync copies follow the user's OS settings.
- **#15 naming direction (Confirmed):** directory names stay stable machine identifiers (digest-like). Human-facing names and categories live in a mapping record; a rename or recategorization changes only the mapping value, never the directory path. File and folder details: proposal pending from the agent; the full naming rule can wait.
- **#15 file and folder layout (LLM-Proposed, accepted for the record by the user on 2026-12-13; the full naming rule is still open):** The [2026-12-20 decisions](#result-decisions) replace `names.json` and the `exports/` folder name below.

  ```text
  <data-root>/
  ├── papers/<paper-id>/            sha256 digest; never renamed
  │   ├── source.pdf                immutable
  │   ├── paper.json                digest, pages, detected bibliography
  │   ├── evidence/<tool-ver>/<page>-<dpi>/
  │   ├── runs/<run-id>/            plan.json · approval.json · calls/<call-id>/
  │   ├── review/responses.jsonl    append-only
  │   ├── result/<revision>/        paper.md · figures/fig-N.png · provenance.json
  │   └── current.json              pointer to the active result revision
  ├── names.json                    paper-id → title, short name, category path
  ├── settings.json
  ├── app.sqlite
  └── exports/<date>-<short-name>/  handoff; the only place with human-readable names
  ```

  A rename or recategorization edits only `names.json`. Human-readable names appear only in the UI and in `exports/`. `provenance.json` links each figure to its source page and region, so exported figures stay traceable.
- **Handoff format (direction, not final):** Markdown plus linked figure images. Figures should be linked so they can be reproduced or traced to the source. The downstream use is a personal LLM wiki that stores Markdown pages under evolving categories (see the user's wiki notes outside this repository). Exact package structure is not final.

### H-05 first long-call notice — 2026-12-12

Confirmed: the first long-call notice appears when one call has run for **120 s**. Basis: about twice the longest usable page call in EV-07 (58.8 s, agy). The per-account daily limit remains Unresolved.

### Launcher integration — 2026-12-12

Status: implementation on branch `implementation-v-1-2` (merged from `launcher-integration`), local only. It implements the [quit route](#quit-route-and-spine-panel--2026-12-12). Codex (`gpt-6.2-astra`, effort `medium`) wrote the code from Claude briefs in 3 sessions (the third ported the dashboard layout); Claude reviewed it and reran the checks.

- **Code:** `internal/lifecycle` (quit choices, slow-stop force offer after 10 s, logout bound 5 s, tab grace 5 s, ask broker, `FakeRun`); lifecycle routes in `internal/api`; web close guard and Quit dialog; `cmd/paper-eater-pannel -launcher` handshake; Swift launcher `build/macos/launcher/`; two-executable bundle from `build/macos/build-app.sh`; `build/macos/check-launcher.py`; the development dashboard uses the prototype layout (`5c1a9cc`).
- **LLM-Proposed** — Offer force stop after 10 s. Allow 5 s for logout. Wait 5 s after the last tab closes before sending the notice.
- **Confirmed** — Show the long-call notice after 120 s (H-05, 2026-12-12).
- **Verified (2026-12-12):** `go vet`, `go test ./... -race`, the Chrome close test, `govulncheck` (no vulnerabilities), a warning-free Swift 6 build, and the launcher check (cancel and background keep the app; tab-closed after 5.0 s; stop ends backend and launcher). The user tried the app hands-on.
- **Unverified:** logout, restart and shutdown; notification actions in a signed app; the native Force quit alert (the fake stop finishes in 2 s); signing and notarization. At the time of launcher integration, only the development fake supplied work.
- **Published:** progress comment on issue #9 (2026-12-12): https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/9#issuecomment-7652590101
- **Known gaps:** the three H-01 near-match judgments (`same`) exist only in this record; no product path writes them to the judgment log yet. `prototypes/quit-spine/` was removed on 2026-12-12 at the user's request; recover it from Git history (`d8777a9`).

#### Scheduler implementation

The backend uses `internal/scheduler` for both product and dev launches. Migration 3 records approved plan references, jobs, app sessions and process leases. Each claim checks the paper-local approval, executable, version, account, effective profile and staged input manifest before launch. The global concurrency default is 1, with configurable per-CLI limits. The spine uses the Confirmed 120 s threshold. Calls have no automatic wait limit.

Orderly stop pauses queued jobs and cancels active calls. Force stop can interrupt escalation. A new session marks unresolved claims interrupted with `execution_unknown`. Explicit continuation applies only to previously unclaimed jobs.

**LLM-Proposed.** Embed input manifests in the frozen plan, show the oldest running call in the spine, and retain the final payload and timing in per-call `observation.json`. For an unsuccessful start, the timing index uses the attempt timestamp and the lease has no PID.

**Unresolved.** Fake executables exercise dispatch, collection, shutdown and recovery. Live route permissions, account behavior, remote cancellation and filesystem crash durability still require evidence. The launcher starts idle on a fresh database. An approval-producing workflow and verified production route profiles are still needed for live dispatch.

## Delegated system-design review — 2026-11-17

Status: **Confirmed user direction:** review the entire system design, list improvements first, implement justified design refinements, and leave decisions requiring human choice or taste. The user requested the status sequence **Confirmed / LLM-Confirmed / Proposed / LLM-Proposed / Unresolved** and expressed a tentative preference for Go.

**Authority:** Confirmed remains an explicit user decision. LLM-Confirmed is an engineering choice selected by the assistant under this delegation, with scope, rationale and residual evidence gates. Proposed retains human policy/preferences for review. LLM-Proposed is a concrete assistant candidate that still needs evidence or choice. Unresolved identifies an insufficient answer or missing observation. These are not implementation-verification scores. Existing provisional/deferred qualifications and the unapproved historical six-stage workflow remain intact.

**Review result:** [draft 0.2](system-design/README.md) records the 22-item [review and improvement inventory](system-design/review-improvements.md), prepared before specification edits. The eight P-01–P-08 cores are now LLM-Confirmed: TypeScript/React/Vite; one Go backend and internal adapters; HTTP JSON/fetch-SSE and command/version contracts; independent call staging; SQLite operational state plus paper-file domain authority; snapshot-bound phased Apply; local access/rendering boundaries; embedded frontend/PDF.js display. The user's tentative Go preference supports the engineering baseline but is not final user approval of Go or the stack.

**Substantive refinements:** restored missing confirmed requirement coverage; added shared identity/schema/review/naming/chat contracts; prevented stale multi-tab and preview writes; specified durable event replay, execution-unknown handling, shutdown, authenticated notification resync, and no-change completion; unified Apply ordering so external naming precedes active-pointer publication; specified backup/migration/deletion bookkeeping and bounded execution. See [requirements](system-design/requirements.md), [contracts](system-design/contracts.md), [architecture](system-design/architecture.md), and [runtime](system-design/local-runtime-spec.md).

**Advanced candidates:** modernc.org/sqlite, Poppler/native-text plus conditional Tesseract, source-coordinate mapping, exact CLI launch profiles, distribution and configurable initial limits are LLM-Proposed. These replace unanswered design questions with concrete candidates. Their integration, fidelity, durability and compatibility remain unverified. Human voting/fallback, destructive recovery/deletion, installation/support/default behavior, screen preferences, account limits, and encryption expectations remain visible as H-01–H-06. EV-01–EV-07 separately track empirical gates.

**Current diagram:** [system connections HTML](system-design/diagrams/system-connections.html) / [SVG](system-design/diagrams/system-connections.svg). Preserve the V2.3 frontend geometry and its accepted behavioral scope. This design refinement does not authorize product implementation, model evaluation, or publication. The prior design checkpoint was committed as `1b725d3`; this new revision is separate work.

**Checkpoint authorization:** the user subsequently requested a local commit of the completed draft 0.2 review, contracts, diagrams and synchronized entry documents. This does not authorize a push or change any design status.

## System design draft 0.1 — 2026-11-16

Historical status before the 2026-11-17 delegation: the user authorized system design and requested three explicit categories: **Confirmed**, **Proposed**, and **Unresolved**. This supersedes the earlier preparation-only boundary. It does not approve the assistant's technical proposals or authorize product implementation or model evaluation.

- **Confirmed:** carry forward the existing product decisions with their original scope. V2.3 remains the final frontend planning baseline for this stage. Item-by-item review, retained selections, the final Yes/No gate, explicit override, failure disclosure, planned-call denominator, user choice, and provenance placement remain accepted. The complete historical six-stage workflow remains unapproved.
- **Proposed:** [system design draft 0.1](system-design/README.md) specifies P-01–P-08: TypeScript/React/Vite UI; one Go backend and Go CLI adapters; loopback HTTP JSON and SSE; independent approved call processes and staging; SQLite operational state with derived indexes; per-paper files as domain-history authority; immutable approval snapshots and staged Apply; local request protection; and embedded frontend assets with PDF.js source display. These are concrete assistant proposals, not new user decisions.
- **Unresolved:** U-01–U-07 identify incomplete answers: CLI input/isolation/cancellation profiles; source-faithful PDF extraction/OCR/alignment; SQLite driver/build details; crash/durability/rename/backup/deletion recovery; cross-run voting and missing-query-1 fallback; distribution support; and measured operational defaults. Each entry states the reason, needed evidence or decision, and affected capability.
- **Authority boundary:** the proposed SQLite database owns queue/lease/app-session state and also contains derived indexes. It is not wholly disposable. Per-paper files own source, candidates, review decisions, and actual Apply history. A saved review response is distinct from final approval and successful Apply. No transaction across SQLite, JSONL, assets, and filesystem renames is guaranteed by this draft.
- **Current artifacts:** [requirements](system-design/requirements.md), [local runtime specification](system-design/local-runtime-spec.md), [architecture and scenarios](system-design/architecture.md), and [proposed connection diagram](system-design/diagrams/system-connections.html) / [SVG](system-design/diagrams/system-connections.svg). These replace the earlier pending connection template. Keep detailed proposals here and outstanding review/evidence in [open design](open-design.md#system-design-review--2026-11-17).

Follow-up technology review: the user requested the responsibilities and alternatives behind TypeScript/React + Go, and an applicability check of GoogleChrome/modern-web-guidance-src. The [runtime rationale](system-design/local-runtime-spec.md#stack-rationale-and-alternatives--2026-11-16) now compares Go with TypeScript/Node.js, Python, and Rust. The [guidance assessment](system-design/local-runtime-spec.md#modern-web-guidance-applicability--2026-11-16) proposes targeted frontend reference use. Node.js remains a viable backend alternative; a CLI wrapper is proposed as an internal adapter, not another language or service. This research adds no stack approval, skill installation, or implementation authorization.

Evidence boundary: official technical documentation and local CLI version/help output informed the draft. Observed local versions are not supported-version pins. No project model call, database, implementation, recovery experiment, or authentication change was performed. Local document/SVG checks and static rendering inspect design artifacts only; browser interaction remains unverified. Technology capability evidence is not product approval.

## V2.3 frontend baseline and system-design preparation — 2026-11-16

Status: historical preparation scope, followed by the system-design authorization above. V2.3 consolidates the accepted review decisions as the final frontend planning baseline for this stage. Detailed screen placement, widgets, and controls are deferred until actual screen design. This closes the present frontend-planning iteration; it does not approve every proposed backend mechanism or the historical six-stage state machine.

- **Current artifact:** [V2.3 application flow and three-screen wireframe](diagrams/app-data-flow-v2.3.html), with separate [overview SVG](diagrams/app-data-flow-v2.3.svg) and [wireframe SVG](diagrams/review-wireframe-v2.3.svg). The [detailed review flow](diagrams/review-workflow.html) remains the companion artifact. Existing overview boxes and connector geometry are retained. The three-screen wireframe specifies information and accepted transitions, not a final pixel layout.
- **Included decisions:** item-by-item source/candidate inspection, retained responses, unchanged-result approval, rejection remaining unresolved, joint content/rename approval, Yes → Apply, No → review with selections retained, explicit figure override, user choice for missing candidates, 2/5 failure disclosure followed by human selection, and separate processing/review/Apply/provenance records. The earlier detailed records remain authoritative for their scope.
- **Frontend pause:** defer alternative screen layouts and detailed controls until actual screen design resumes. The later system-design authorization permits technology proposals within this baseline. The English UI and local macOS browser requirement remain in force.
- **Next preparation:** identify the backend responsibilities, frontend language/framework decision, execution-layer language decision, and CLI adapter/wrapper boundaries. A CLI wrapper and a desktop application shell are different roles; neither a second wrapper language nor a desktop shell is selected.
- **Local-system review:** prepare an inventory of what is installed or stored on the user's computer, which component reads or writes each category, and what selected inputs leave the computer. Retain the accepted per-paper workspace and file formats. Specific app-data locations, transport, process topology, and packaging remain unselected.
- **SQL and logs:** evaluate whether a small local SQL database is needed for internal state, indexes, and/or logs. This is a requested investigation, not approval of SQLite, a schema, or a replacement for the accepted JSON/JSONL/Markdown history files. Distinguish process provenance, operational state, diagnostic logs, and rebuildable caches.
- **Initial preparation boundary:** the user first requested the points needed to finish system design. The subsequent authorization above now permits concrete design proposals in [the system-design documents](system-design/README.md). Product implementation and model evaluation remain outside this task.

Documentation organization: the user first requested separate preparation documents under [docs/system-design/](system-design/README.md). The later design authorization develops those same documents and replaces the pending diagram with a proposed connection view. This file remains the decision record and open-design.md remains the work tracker. Reorganization or a completed draft does not approve an architecture.

Validation for V2.3: preserved all existing overview and detailed-flow boxes, connector paths, and viewBoxes. Checked both embedded/standalone SVG pairs, SVG XML/IDs/references, HTML IDs, local links/anchors, and JavaScript syntax. Inspected static SVG renders of the overview, review area, and new three-screen wireframe. Browser navigation to the local HTML was blocked by browser URL policy; zoom, navigation, and download behavior have not been verified in a browser. The pre-existing optional sibling-project README remains unavailable locally. No application implementation, database creation, model execution, commit, push, or publication was performed in this update.

## Follow-up: figure override, decision-time metadata, and provenance — 2026-11-16

Status: user-confirmed requirements below; technical proposals are labeled separately. These decisions refine the existing design. They do not approve the six-stage workflow or authorize implementation or model evaluation.

- **Unreviewed figures:** users may proceed through explicit override after the warning even when figures have not received human review. Normal review still requires inspecting every figure. Preserve the unreviewed status and record the override; proceeding does not turn the figure into a human-reviewed result. This resolves the earlier open question about whether override can bypass figure inspection.
- **Review exit and Apply:** the user confirmed the accumulated-change approval gate using the diagram: Yes proceeds to Apply; No returns to the Review workspace with prior selections retained. See the interaction record below. Exact freeze timing, write-protection handoff, and transaction/recovery details remain open; the complete six-stage workflow is not thereby approved.
- **Decision-time metadata:** distinguish outcomes using their time and the settings in effect at that time. Preserve the connection between the resulting document, its processing/review/application history, and that configuration. Timestamps alone must not be treated as evidence of review or successful application. Exact fields and completion labels remain open.
- **Comprehensive initial provenance:** initially retain comprehensive relevant process history rather than pruning it early. The user selected an initial placement baseline: put a provenance summary and references in the result document, and retain the full history in separate files within the paper workspace. Exact fields, file allocation, and reference mechanisms remain open. This does not settle interruption recovery, document-protection restoration, or partial-write/rename failure behavior.
- **Failure and voting:** the initial answer requested concrete scenarios rather than approving a denominator. The later review-policy clarification below establishes A / A / missing / missing / missing as 2/5 agreement and an overall failed outcome that must be disclosed. Explicit human selection remains available. Content disagreement alone is not evidence of execution failure; unavailable-query-1 fallback details remain open.

### Item-by-item review and Yes/No confirmation

Status: user-confirmed interaction on 2026-11-16, clarified using the V2.1 review/confirmation diagram.

- The program generates multiple review items. The user inspects them one at a time. Record and accumulate responses without applying them to the current document.
- Final confirmation presents the accumulated change set, including content and naming changes, for explicit approval immediately before Apply.
- **Yes:** approve the displayed change set and proceed to `Apply approved change set`. Only this stage applies the approved changes. Approval and successful application remain separate outcomes.
- **No:** return to the existing Review workspace. Restore the prior selections in their selected state so the user can continue from them. No does not apply changes, clear selections, or by itself reject the entire set.
- Partial selection/application and rejection of the whole proposed set are intended options. The latest clarification establishes No as the return route; exact controls for revising a subset or rejecting the set remain open. Only an approved change set may be applied.
- The cache-like continuity describes user-visible state retention on this return. It does not select an in-memory cache, disk persistence mechanism, or restart/recovery guarantee. Retain this distinction in lifecycle design.

The Yes/No gate and return-state retention are accepted. The complete historical six-stage workflow is not approved as a package. Exact set-freeze timing, write-protection handoff, transaction/rollback, recovery, and override completion labels remain open. Do not introduce a required separate `Finish review` action from the historical proposal.

### Review policy clarifications — 2026-11-16

Status: user-confirmed answers to the remaining review-policy scenarios. These decisions do not authorize product implementation.

- **Rejection:** rejecting a candidate, including rejecting the whole proposed set, leaves the affected item unresolved. Rejection does not complete its review. Final-confirmation No remains a return to review with selections retained; it is not a rejection action.
- **Review without correction:** the user can approve the current result at the relevant review item or stage when no correction is needed. Record that review response without requiring a content change. This approval does not apply accumulated changes or establish a mandatory separate approval for every document element. Exact controls, aggregate completion, and the no-content-change Apply outcome remain design work.
- **Completion after override:** show the review information for the resulting document, including which items received human review, which were overridden, and which remain unresolved. Keep approval and actual Apply outcomes distinct. The exact summary layout and aggregate label are design work; a single completion indicator must not hide the review information. Retain the accepted time and settings-at-time metadata.
- **Strict majority and missing outputs:** a majority must exceed one half of the planned calls in the compared run. Missing outputs do not reduce that denominator. The user explicitly confirmed A / A / missing / missing / missing as **2/5**, not 2/2. It has no strict majority. The eligible run and treatment of additional reruns still need specification.
- **Failure disclosure followed by user choice:** treat that five-call scenario as an overall failed outcome and disclose it to the user. Preserve the two available candidates. Show the expected/available/missing counts and observed missing status without inventing a failure cause. After disclosure, let the user inspect the original source screenshot alongside the available candidates and choose a result, provide input, or request an approved rerun. A user may select A despite its 2/5 agreement; majority agreement is not a prerequisite for explicit human selection. Record the basis as human selection, retaining the 2/5 agreement, missing-output information, and prior failed outcome. Do not silently turn this scenario into an arbitrary fallback or a successful execution. Selection still accumulates for final approval and Apply; it is not an immediate write.
- **No available candidate:** the user decides how to handle the item. Expose the missing content and allow a decision to proceed with that absence, provide input, or request an approved rerun. Do not silently invent a result or impose an automatic rerun. Proceeding must retain the missing/unresolved information and the user's decision; it does not establish reviewed content where none exists. Exact controls and completion display remain design work.

These outcomes are now included in the V2.3 frontend baseline. When actual screen design resumes, refine the review-to-final-confirmation wireframes. Include unchanged-result approval, rejection remaining unresolved, No returning with selections retained, and a user decision for missing content. Include the five-call failure disclosure followed by source-screenshot comparison and explicit selection of A at 2/5 agreement. Draft the review summary for visual review. Keep cross-run voting scope and unavailable-query-1 policy separate from presentation choices.

### Working proposal: observable outcomes and majority fallback

Status: accepted rules and remaining proposals are identified below. CLI behavior in this project workflow remains unverified; later documentation and local-help evidence are recorded in the [runtime draft](system-design/local-runtime-spec.md#cli-adapter-and-runtime-evidence).

Separate an observed execution event (for example, an error exit and no output file), a structurally unreadable output (for example, invalid JSON under a required JSON contract), an absent element, a still-running call, and a readable candidate that disagrees with another candidate. Record only what is observed. An error exit does not by itself invalidate an existing partial candidate. Structural validity does not establish scientific correctness; a missing aligned element may be a content omission rather than an execution failure.

Use the original planned call count for the compared run as the denominator; missing candidates do not vote and do not reduce it. This denominator is accepted in the later clarification above. Do not silently pool reruns or count unavailable outputs as agreement. Candidate equivalence, cross-run eligibility, and the time at which the eligible pool is fixed remain open. Review can continue while calls run; a running call must not be relabeled as failed. Explicit human selection does not require majority agreement and takes precedence over an automatic fallback. In the confirmed 2/5 failure scenario, disclose failure and obtain the user's choice before continuing.

| Example for one aligned element | Interpretation and decision status |
|---|---|
| Three calls return A, A, B | Content disagreement, not demonstrated execution failure. Keep pending in normal review; explicit override selects A on 2/3 agreement. |
| Three calls return A, A, no output | Record the observed absence and any execution evidence. Explicit override may select A on 2/3 agreement. |
| Five calls return A, A, with three unavailable candidates | Accepted: overall failed outcome, disclosed as two available and three missing; agreement is 2/5, not 2/2. Preserve A and let the user compare it with the original screenshot and explicitly select it despite the lack of a majority. Record human selection separately from failure and agreement. No silent arbitrary fallback. |
| No majority; original query 1 has no candidate for this element | Propose the earliest original-order call with an available candidate, with an explicit arbitrary-fallback warning. This extends the accepted query-1 rule and remains unapproved. |
| No candidate exists for the element | User-confirmed boundary: disclose missing content and let the user choose whether to proceed with the absence, provide input, or request an approved rerun. Do not invent content. Exact controls and completion display remain open. |

### Initial provenance placement and next scenario

Status: user-selected initial placement baseline on 2026-11-16. Put a provenance summary and references in the result document. Retain full history in separate files within the accepted local paper workspace. Keep the provenance summary distinct from the paper's source content. This selects the placement, not the exact summary fields, history schema, filenames, snapshot mechanism, or reference/identifier format.

Detailed record proposal: retain machine-readable process events and configuration snapshots, with a readable history view. Proposed fields cover timestamps, settings in effect, scope, run/call/model identity, source/result revisions, selections and their basis, unreviewed/overridden items, approvals, actual Apply/rename outcomes, and observable interruption events. Existing secret-handling rules still apply; process provenance is not credential storage.

Deferred screen-design scenario: a figure remains unreviewed at time t and the user explicitly overrides it. Inspect how the resulting document retains that fact and the contemporaneous settings. Specify which summary fields appear in the document and final-confirmation wireframe, and how their references resolve to the separate history files. V2.2 preserves the V2.1 boxes and existing connector geometry, with a new No feedback route for the accepted return to review. It shows item-by-item inspection, accumulated selections, explicit approval, override, and provenance refinements. Detailed fields, write mechanisms, recovery, and voting scope across reruns remain open. The planned-call denominator and human selection despite 2/5 agreement are now accepted as recorded above.

## Resume here: conversation handoff on 2026-11-15

This document and open-design.md preserve the decisions from the current conversation so work can resume without its chat history. Current entry point: [V2.3 and the current handoff](open-design.md#current-visual-checkpoint--2026-11-15). The table below and later decision sections preserve the requirement history. The project remains in design only: no application implementation, CLI trial, or model evaluation has been authorized by this handoff.

**Explicit approval boundary:** the user has NOT finally approved the assistant's last six-stage end-to-end workflow explanation. Do not treat the complete workflow, its buttons, state transitions, or completion/unlock semantics as an approved specification. Earlier individually accepted requirements remain in force. A request to explain a flow, or an acknowledgment of its general behavior, is not approval of all details introduced in that explanation.

### Consolidated accepted decisions

| Topic | Accepted requirement and detail location |
|---|---|
| Pending actions and reruns | Partial/whole-paper rerun, fresh 1/3/5 total independent calls, per-call CLI/model, direct configuration or app proposals approved before execution. See Pending rerun options. |
| Scope interaction | App proposes scope from a pending item; users may directly choose page ranges or document elements. Visually compare candidate coverage. Direct PDF drawing remains deferred. |
| Existing edits | Default to including edited portions for comparison while preserving the current edited document and retaining new outputs separately; offer exclusion per run. Show actual scope. |
| Result retention | Keep previous results until manual deletion. No age/count/storage-based automatic cleanup. |
| Internal representation | Section hierarchy and paragraph-level viewing, content elements, source mapping, relationships, uncertainty, provenance. This is the accepted baseline; future conceptual changes are design updates. |
| Comparison and figures | Structure first, content within aligned elements second. Provenance differences are generation metadata, not content disagreements. Normal review requires every figure's identity, completeness, and caption association to be checked. The 2026-11-16 decision permits explicit override after warning while retaining unreviewed status. |
| Result inspection | Title first; expose structured output and all approval targets, including bibliographic/citation data, content, relationships, uncertainty, provenance, and proposed file/folder names. |
| Local workspace | Accepted source/runs/current/review layout, whole-document and section Markdown, structured JSON, separate figures/tables/equations, BibTeX from confirmed metadata, readable review history. Detailed immutable snapshot mechanism remains a proposal. |
| Naming fields | `<년도>__<저널>__<약칭>__<타이틀>__<기타 사항>`; words inside fields use `-`. Preserve original metadata and scientific signs. |
| Year, journal, abbreviation | Input-version citation year; preprint-version release year; unknown-year if unavailable. Journal uses explicit mapping or full name; current journal mapping is empty. Resource name, then user identifier, then app-proposed abbreviation. DOI belongs to metadata. |
| Title and fallback | Full title by default. Computer chooses character name, known code point, or numbered unknown-symbol placeholder when conversion is needed. Preserve source evidence and scripts/Greek where representable. |
| Naming approval and portability | Conservative portability policy; user confirms the complete final filename, not each conversion step or character. |
| Subject suffix | LLM proposes concise keyword-level subject/category; append preprint/review only when applicable. User may edit. No automatic runtime/approval metadata in filenames. |
| Collision and shortening | Collision `-v<n>` within other-details, distinct from publication version. If sufficient shortening is needed and approved, exact `shortend-file` is last within other-details, after collision token and before extension. Never silently overwrite or truncate. |
| Selection and change set | Inspect items one at a time and retain accumulated responses. Final confirmation shows content and names together: Yes proceeds to Apply; No returns to review with selections retained. Review related elements together. |
| Instance and review protection | One application instance with internal parallel calls/papers. During active review, proposals may be shown but Apply and application updates to the reviewed document are blocked. Other processing continues. |
| Rerun during review | If no suitable result exists, users may rerun while reviewing. This is already established by the earlier rerun requirement, not dependent on acceptance of the six-stage workflow. Preserve existing results and current document; incoming results remain separate candidates. |

### Not approved: the last six-stage workflow

The assistant described: (1) start review, (2) compare/select, (3) rerun if needed, (4) collect a change set, (5) finish review and apply, (6) record application outcomes. This outline combined accepted requirements with new proposals. The user explicitly withheld final approval of the outline as a whole. The later 2026-11-16 clarification accepts the Yes/No approval gate and retention of selections on return, not this complete six-stage arrangement.

In particular, do not implement or record as accepted: a separate `Finish review` control; the exact `Reviewing -> Ready to apply -> Applying -> Completed` transitions; the action that freezes a change set; aggregate no-change completion or leaving/resuming a review session; the exact document-unlock point and failure behavior. The later decisions accept No returning to review with selections retained and approval of an unchanged result at the relevant review stage. No automatic release or Apply is authorized. Recording approval separately from application success was accepted earlier, but the detailed success/failure workflow and revision mechanism remain proposals.

### Preserved six-stage workflow proposal for the next review

**Status: not finally approved.** Retained at the user's request on 2026-11-15 so the next conversation can present and review the same proposal directly. This section is not an implementation specification. Accepted ingredients are identified; assembling them into this exact workflow remains a proposal.

| Stage | Proposed interaction and application behavior | Decision boundary |
|---|---|---|
| 1. Start review | Open the document and protect its current content against application updates. Show incoming candidates separately. Other papers and internal parallel calls continue. | Single instance and blocking Apply during active review are accepted. Review-entry event and lock lifecycle need design. |
| 2. Compare and select | Show the title first, then structured bibliographic/content/source/relationship/uncertainty/provenance fields and file/folder proposals. Compare structure before content. Review every figure. Select paragraph, figure, table, or bibliographic-field candidates across calls; show dependencies such as figure-caption together. | These inspection and selection requirements are accepted; exact screen layout and dependency controls are proposals. |
| 3. Rerun if no suitable candidate | During review choose partial/whole-paper scope, visually compare page/element scope candidates, choose 1/3/5 total independent calls and per-call CLI/model, then approve execution. Default to reprocessing edited portions for comparison while preserving them; exclusion is selectable. Continue reviewing while calls run. Show new outputs as separate candidates without replacing current content or previous selections. | Rerun during review and its configuration are accepted. Detailed rerun UI and execution scheduling remain to be designed. Rerun never permits Apply during active review. |
| 4. Assemble a change set | Collect selected modifications and display current values, candidates, source evidence, and linked dependencies. Selecting a candidate does not approve/apply it. Newly arriving suggestions are not automatically inserted. | Element selection and visible change-set approval are accepted. Exact change-set schema, dependency enforcement, and incorporation controls need design. |
| 5. Finish review and confirm application | Proposed `Finish review` freezes the selected change set and enters `Ready to apply`, showing the exact changes. Retain document protection; do not unlock it for arbitrary writes. Proposed `Apply` can apply only that fixed set after final confirmation. Proposed `Back to review` returns to editing the selection or rerunning and clears ready-to-apply status. | This transition, freeze mechanism, and button arrangement are NOT approved. It is a proposal for leaving active review, not an exception allowing Apply while active review continues. |
| 6. Record application outcome | Record the approval separately from actual application success. On success, record the new result revision and applied changes, then release protection. On failure, do not claim completion. | Approval/application distinction is accepted. Exact revision mechanism, unlock point, failure states, and recovery actions are NOT approved; detailed recovery remains deferred. |

Proposed state sketch, retained for discussion only:

```text
Reviewing (Apply blocked; current document protected)
  | compare/select; rerun returns additional candidates
  | Finish review [proposed]
  v
Ready to apply (fixed change set; document still protected)
  | Back to review [proposed] -> Reviewing
  | Apply [proposed transition after active review ends]
  v
Applying (only the approved set may write)
  | success [exact completion/unlock behavior unapproved]
  v
Completed
```

Branches from the prior explanation (current status noted individually):

- Later clarification: approve an inspected item at the relevant review stage when no correction is needed. The exact control and aggregate completion scope remain design work.
- Leave or postpone a review while preserving proposals/selections; lock release and resumption behavior remain undefined.
- Historical proposal: apply a subset while other items remain pending. The later decision below now permits an explicit override route; its detailed state transitions remain unapproved.
- Keep new suggestions separate after a change set is fixed; incorporating one would require returning to review. The precise freezing/version contract remains a proposal.

These branches must not be inferred from the existing requirement that pending review does not block unrelated processing. Do not introduce automatic unlock, automatic application, or model retries as part of documenting this sketch.

Historical opening question (deferred by the later decision below; do not request approval before the flowchart and UX review):

> 검토 중에는 문서를 보호하고 rerun·비교·선택을 계속할 수 있습니다. 제안한 전환은 `Finish review`로 선택한 change set을 고정한 뒤, 최종 확인 화면에서 `Apply`하거나 `Back to review`로 돌아가는 방식입니다. `Finish review`와 `Apply`를 분리하는 이 방식부터 확인해 주시겠습니까?

Present the six-stage table when useful, but ask for one focused decision at a time. Explicitly state that the preserved flow is a proposal awaiting approval; do not ask the user to reapprove the already accepted ingredients.

### Next design discussion and work boundary

Use the accepted Yes/No gate for the current visual review. Refine the remaining freeze, write-protection handoff, and completion mechanisms through the flowchart and wireframes. Preserve the six-stage proposal for that review. Ask one focused question at a time when that review resumes. Do not reopen the already accepted naming, preservation, rerun, single-instance, or active-review blocking requirements.

Other remaining work: concrete Unicode vocabulary/validation coverage, numbering scopes, suffix details and shortening strategy; structured schema fields/source coordinates; alignment criteria and figure completeness checks; permissions/deletion dependencies; instance scope and multiple tabs; CLI integration feasibility, security/encryption, onboarding, and evaluation criteria. The technical refinement section records proposals, not completed investigations or implemented features. Export packaging, detailed navigation precision, direct PDF drawing, multilingual UI, web retrieval, and RAG retain their existing deferred/later status. The later termination-choice decision opens that part of lifecycle design; detailed recovery mechanisms remain open.

Historical publication checkpoint: the initial handoff used commit ffb58e1 as its baseline; the consolidated handoff was subsequently committed as b9826cf. Later follow-up decisions are recorded below. Use Git history for the current commit status. Later issue comments were published, as recorded below. Local issue drafts were subsequently removed after reconciliation; Git history preserves them. Use the publication record and Git status rather than this historical checkpoint for current status. The temporary memo was later reconciled and removed; it was not the authoritative decision record.

## Follow-up decision: pending override and deferred workflow approval

Status: user-confirmed product behavior on 2026-11-15; detailed interaction and state transitions remain open.

- **Review exit and Apply (historical checkpoint):** this interaction was deferred for diagram/UX review. The 2026-11-16 clarification now accepts Yes → Apply and No → Review workspace with selections retained. The six-stage workflow as a whole and the detailed freeze/write-protection/recovery mechanisms remain proposals; a separate `Finish review` action is not selected.
- **Default:** resolve all pending items before finalization.
- **Exception:** permit the user to proceed with pending items remaining. This is supported but not recommended. Require an explicit override confirmation that states that pending regions remain. Exact English command/button wording is not selected.
- **Fallback for an unselected pending item in this explicit override:** if identical candidates form a strict majority (more than one half, such as 2/3 or 3/5), select that result. Display a popup-style notification stating which result will be selected and that the basis is majority agreement.
- **No strict majority:** select the result of query 1 by its original query order, not completion order. Display a warning that this is an arbitrary fallback because no strict majority could be established. Do not describe it as the best or verified result.
- This fallback addresses items for which the user has not chosen a candidate. It does not authorize replacing an explicit user selection. Show the chosen result and selection basis in the override interaction; detailed grouping and confirmation order remain to be designed.
- **Historical safeguard, superseded by the [December 13 minority rule](#one-loop-ui-decisions--2026-12-13).** Ordinary disagreement detection still marks affected content pending even when a majority agrees. Majority agreement does not automatically finalize content. The new fallback applies only to the explicit user override route, not normal processing or unsolicited Apply.
- The active-review Apply block remains in force. Permission to proceed with pending items does not define when the review lock is released or authorize writes during active review.

Remaining specification: candidate equivalence and voting scope across reruns; behavior if query 1 has no usable result; aggregate notification layout; and final status/provenance for overridden items. The 2026-11-16 clarification keeps missing outputs in the planned-call denominator. A / A / missing / missing / missing is a disclosed overall failure with 2/5 agreement; the user may inspect the original screenshot and select A explicitly. This human selection is distinct from automatic fallback. The follow-up also permits proceeding with unreviewed figures after explicit override and warning. Do not mark those figures as human-reviewed. Distinguish applying only selected changes from finalizing with fallback-selected pending content in the future flowchart. The unavailable-query-1 fallback remains a proposal.

## Follow-up decision: joint approval and completion levels

Status: user clarification on 2026-11-15.

- **Joint approval:** approve content changes and file/folder renames together. The final approval view must expose both. This resolves the separate-versus-joint approval choice; it does not yet specify filesystem transaction, rollback, or recovery mechanisms.
- **Distinct completion levels:** processing completion, review completion, and Apply completion are separate states. None alone means final completion. Normal final completion requires all three. The later explicit override can proceed with unreviewed figures, so its final label and aggregation must be specified separately. The 2026-11-16 follow-up requires time and contemporaneous settings metadata. Override must not be represented as human review or approval as successful application.
- **Review interruption/resumption:** the user requested clarification, not a policy decision. Explain leaving the review screen, switching papers, or closing the app with selections not yet applied, and distinguish persistence of selections from continued protection of the current document. Selection retention, lock lifecycle, and recovery behavior are not newly approved here.
- **Related changes (historical clarification):** at this point the user had not selected a dependency policy. The later follow-up below provisionally adopts the proposed criterion. The agent should propose criteria and concrete examples for linked changes (e.g. figure identity and caption association, citation and reference target). Do not treat this as approval to bundle every related element or to modify dependent content automatically. Joint inspection of related elements remains accepted.

## Follow-up decision: override help, termination choices, and provisional dependencies

Status: user-confirmed requirements on 2026-11-15, with the dependency policy explicitly provisional.

### Override process help

The user accepted the pending override route and its strict-majority / original-query-1 fallback notifications. Place a `<?>` help icon beside the override notification/confirmation. It opens a concise explanation of the complete override process with a compact diagram: normal pending resolution; explicit override confirmation; preserve explicit selections; for unselected items, strict majority selects the matching result, otherwise query 1 is the arbitrary fallback; disclose the chosen result and basis before approved application. This is explanatory help, not a substitute for the required notification or warning. Exact popup/help layout and write-protection/transaction mechanisms remain open; do not present the unapproved six-stage workflow as finalized.

### One-stop termination

Inform users that closing the visible app/browser interface does not necessarily terminate processing. Provide one place to choose the termination behavior rather than silently deciding to keep running or immediately terminate:

| Choice | Required behavior / explanation |
|---|---|
| Continue in background | Keep processing in the background after the visible interface closes. Inform the user that processing continues. |
| Force termination | Stop without background continuation. Distinguish abrupt termination from orderly shutdown; do not promise complete preservation of in-flight work. |
| Prepare for recovery, then exit | Allow a short wait to save recoverable state and perform orderly shutdown before exiting. Explain that termination is delayed for this preparation. |

The user selected this one-stop choice model. Exact labels, default choice, close/quit triggers, CLI subprocess handling, persistence/checkpoint granularity, timeout behavior, and recovery guarantees require technical design and platform feasibility checks. Do not claim browser-close interception is implemented or universally available. Unexpected process/OS termination is distinct from a user-requested orderly shutdown.

Selection persistence and active-review document protection must be considered in this lifecycle design. The prior suggestion to persist all selections and preserve protection through interruption/restart is not independently approved by this termination decision. Existing active-review Apply blocking remains accepted; exit/restart lock semantics remain open. Other papers and reruns may continue when background processing is chosen, within existing execution approvals.

### Provisional linked-change policy

Adopt the proposed dependency criterion provisionally: if applying only one change would make content or a relationship inconsistent, present the necessary changes together. Show the included elements and the reason for grouping, then obtain user confirmation. An independent caption typo correction need not be bundled with figure replacement; a figure identity correction requiring a caption reassociation should expose both changes together. A citation identifier change requiring a reference-target update should expose the linked changes together. Do not silently edit dependent content or bundle all related elements indiscriminately. Detailed dependency detection and transaction/recovery rules remain design work. This policy is provisional, not a final immutable decision.

### Review sequence and approval boundary

User-selected work order: first review usage scenarios using the integrated flowchart and wireframes; then decide result acceptance boundaries (mandatory inspection, override scope, and completion distinctions). See the [issue audit](open-design.md#pre-implementation-issue-audit-and-agreed-work-order--2026-11-15). This sequence does not approve unresolved workflow transitions.

Preserve the six-stage workflow as an unapproved historical proposal. The subsequent Yes/No gate and retained-selection return are accepted; use the flowchart and wireframes to refine the remaining write and lifecycle mechanisms. The next design artifact should integrate override help, the provisional dependency groups, joint content/rename approval, distinct completion levels, and one-stop termination into that reviewable flow. Do not request isolated approval of the old six-stage proposal as if these later decisions did not exist. Documentation does not authorize implementation or model execution.

## Scope and basis

This document records the current design of `Paper-EaTER-PANnel`. Its basis is the [development README](../readme-dev-v0.1.md) and the user's directions in the current discussion.

The user approved the conceptual diagram and authorized these design drafts. The user also directed that the new design remain independent of the previous project and that its records not be consulted further for this work. Previous extractor evaluations, recommendations, and processing rules are therefore not included as a basis for this design.

This document describes the current understanding. It is not an implementation specification. The design remains incomplete.

## Status terms

| Status | Meaning |
|---|---|
| Established direction | A direction accepted by the user. Details can remain open. |
| Observed / documented evidence | A local observation or documented capability with a stated scope. It is distinct from a Confirmed product decision and does not establish project integration. |
| Provisional design | A proposal for further discussion. It is not a selected implementation. |
| Open decisions | Product design details that still need a decision or supporting information, such as defaults, supported ranges, or implementation mechanisms. This status does not mean that user choice is undecided. |

Design status and user configurability are separate dimensions. For example, letting a user set execution count is an established requirement. The 1/3/5 total-call choices are established; the default still needs design. A user's choice for a task is not an unresolved product design decision. Internal architecture and security policies are not automatically user settings.

Historical proposals supplied in the task plan are labeled as such. They are not local evidence or current execution instructions. If feedback changes a decision, update its status and basis here and update the corresponding entry in [User choices and remaining design decisions](open-design.md).

## Established direction

| Direction | Current boundary |
|---|---|
| Source fidelity | Deliver scientific paper information to an LLM without omission or distortion. This is the objective, not a verified guarantee. Readable prose alone does not establish fidelity. |
| Information scope | Address text, numbers, symbols, equations, figures, tables, captions, references, and their relationships. The exact treatment of each remains open. |
| User choices and defaults | Provide defaults and let users select models and model combinations, execution count, concurrency, and conflict-resolution policy within supported bounds. Exact defaults, supported choices, and combination constraints still need design. |
| GUI and informed choice | Provide a GUI that helps users understand variables, choices, and the effects of combinations. Let users understand defaults and actively adjust supported settings. Detailed interactions and implementation technology remain design decisions. |
| Deliverable modes | Support all three user-selectable modes: a transcript with source images, a source-aware reading workflow, and both together. Default mode, detailed behavior, and delivery mechanisms still need design. This requirement does not indicate completed implementation. |
| Independent design | Do not inherit the previous project's extractors, architecture, processing sequence, output format, or evaluation boundaries as requirements. Preserve the previous work without changing it. |
| Current work | Gather requirements and develop the design through document review. Project implementation and model evaluation remain pending separate discussion. |
| Environment setup | Install required tools and environments when needed for agreed work. Go setup has been completed. Setup does not settle the implementation language. |
| Public repository | Repository setup is complete (issue #14). Keep local secrets separate from files intended for publication. |
| Version control workflow | Use project version `v0.2.1`. Create `dev` from `main` and `big-pic-design` from `dev`, then continue current design work on `big-pic-design`. This is the requested branch workflow, separate from the setup observations below. |
| Integration scope | Exclude `caffeine-pour-over` integration from current work. |
| Collaborative review | Present reviewable drafts. Obtain user direction at each agreed checkpoint. Do not treat silence as agreement or repeatedly request approval for accepted decisions. |

## Decisions confirmed on 2026-11-14

Basis: explicit user answers in the design conversation, recorded at the user's request. These are requirements, not implemented or evaluated capabilities. The earlier temporary local discussion memo (`tmp-2026-11-13_0.1.md`) was subsequently compared with the consolidated record and removed; see the [memo reconciliation](open-design.md#historical-memo-reconciliation--2026-11-15). Ongoing decisions belong in these design documents.

| Topic | Confirmed decision and remaining boundary | Related issues |
|---|---|---|
| Audience and purpose | Existing LLM users who repeatedly study papers and need precise understanding, including people with limited computer skills. Support understanding comparable to direct reading; this is a goal, not a verified guarantee. | [#1](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/1), [#13](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/13) |
| First version | Wrap LLM-assisted PDF documentation with a minimal GUI. Preserve original language, wording, content order, numbers, equations, figures, tables, captions, and references. Preserve human-readable characters, complete figures, captions, line breaks, and paragraph boundaries; layout cleanup must respect these requirements; do not add translation, summaries, or explanations to the documented source. | [#1](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/1), [#8](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/8) |
| Consumers and handoff | Give equal priority to reading inside the app and use by another LLM. Users download and manually transfer the result. Packaging and image delivery still need design. | [#8](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/8) |
| Inputs and linked material | Start with PDF and reuse existing text; consider OCR where needed. Preserve figures, captions, supplementary figures, and their relationships. If external retrieval is added, list linked material for selection. The latest direction prioritizes local inputs and defers web full-text/supplementary retrieval as a possible later feature; it is not a first-version requirement. | [#6](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/6), [#7](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/7) |
| Execution and visibility | Support multiple papers and parallel LLM calls toward a result. Show queue progress in a near-real-time Dashboard. Users select whole-paper or partial scope and 1/3/5 vote configurations. The vote count is the total number of independent calls for that scope, not a per-model multiplier or repeated turns in one conversation. Each call has a user-selectable CLI and model. Initially populate all calls with the same setting, then allow individual changes; all calls may use the same model. Content-affecting disagreement marks the affected portion pending even when a majority agrees. Scheduling, detailed comparison rules, and limits remain open. Multiple calls do not establish a correct answer. | [#3](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/3), [#4](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/4), [#9](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/9) |
| Review | Mark uncertain items `pending` without stopping ongoing work, other portions, or other papers. Users may review pending items or start independent reruns while remaining work continues. Distinguish processing completion from review completion in the Dashboard. Offer optional in-app conversation with a CLI-based LLM in a workspace while inspecting source images. Include questions and selectable answers during conversation. Show the source image and before/after changes. Later clarifications require a visible joint content/rename change set and block Apply during active review. Record review decisions, approvals, and successful application separately. The Yes/No gate is now accepted; exact freeze/write-protection mechanisms remain open. Conversation or candidate selection alone does not apply changes. | [#5](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/5), [#9](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/9), [#11](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/11) |
| Environment and access | First version runs locally on macOS with a browser UI and local workspace/CLI execution. Support both Codex CLI and Claude Code; this does not require using both on every task. Authentication and integration feasibility remain to be investigated. Local execution does not imply that model inputs stay on the computer. | [#2](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/2), [#10](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/10), [#11](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/11) |
| UI and later scope | All interface text, including controls, statuses, guidance, and errors, is English. Preserve source-document language. Compare LibreChat and assistant-ui; neither is selected. Multilingual UI is deferred. RAG document search is a possible later feature and a comparison consideration, not a first-version requirement. | [#11](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/11) |

All three product deliverable modes remain required. The first-version documentation scope and optional review chat do not define the complete future source-aware reading mode. Manual downstream handoff is separate from the app's CLI-based review conversation.

`pending` denotes unresolved content review, not queue waiting. Pending review does not pause document or batch processing. Processing can finish while review remains pending, and the Dashboard must distinguish those outcomes. The detailed execution state model, completed-review label, aggregation rules, and treatment of unresolved exports remain open. No retry count, automatic correction policy, numeric limit, or framework is selected here.

The user requested these decisions in both local design documents and related GitHub issue comments. Comments summarize the decisions; this document and open-design.md maintain the consolidated record. Publication status is recorded below after posting.

## Follow-up clarifications on the eleven design topics

Basis: the user's subsequent answers to topics 1–11 and explicit clarification of local storage versus model-service transmission. These refine the earlier decisions above.

- **Execution (topics 1–2):** Users choose whole-paper or partial processing and a 1/3/5 vote configuration at the start. The user clarified that 3 votes means three independent calls in total for the selected scope, not three turns within one conversation and not three calls per selected model. When pending content appears, offer an independent run with a fresh scope, model, and Codex/Claude route selection; either the affected portion or the whole paper may be rerun. Repeated runs aim to increase confidence. Do not infer three distinct models from three votes. The user selected pending review for any content-affecting disagreement, including numbers, signs, omitted text, and figure associations; majority agreement must not automatically finalize that portion or hide dissenting output. Exact comparison/alignment rules remain open. More runs may reveal disagreements; fewer pending items in a single run do not establish higher fidelity. The user confirmed per-call CLI/model selection: initially fill calls with the same setting and allow individual overrides, including repeated use of one model. The initial model/CLI default is not selected. The relationship between rerun proposals and Apply still needs design.
- **Comparable results (topic 2):** Agree on a common result format before execution. Preserve the paper's section organization, including the abstract, with figures separately accessible and connected to their captions. The comparison screen must show the actual PDF region and the different outputs for that region. The common conceptual representation is now accepted as recorded below; detailed schema fields and the alignment mechanism remain to be specified.
- **Input scope (topic 3):** English academic papers, including review papers with variable structure, normally in their online PDF form rather than scans of physical printouts. Expected batches do not exceed ten papers and use local computing. Ten is a workload assumption, not an enforced application limit. OCR support for exceptional inputs remains to be decided.
- **Deferred choices (topics 4 and 6):** Export packaging and source-navigation precision are explicitly on hold. Detailed cancellation, recovery, retry, and resume policies are also deferred; do not silently assign defaults.
- **Workspace (topic 5):** Use one user-designated local storage root. Users can configure a preferred location within their own directory as the default storage path; do not hard-code a project-owned output location. The initial fallback path and behavior when changing this setting remain open. Each processor LLM call sees only one paper (or its selected portion), without context from other papers. A multi-paper batch consists of separate per-paper processing; shared storage must not imply shared processor context. Later cross-paper integration and use are left to the user, not part of the processor workflow. This does not change the established 1/3/5 independent-call configuration. Coding agents/LLMs must be able to modify result files, including final directory and file names. The design must account for renames when tracking results and source links. The local layout and joint content/rename approval were subsequently accepted; exact fields, permissions, and failure/transaction behavior remain open; the existing Apply requirement for pending-content corrections remains in force.
- **Security and setup (topics 7 and 9):** Include security, API/login integration planning, installation support, manual user-input steps where needed, and encryption. What is encrypted, credential storage, and concrete authentication mechanisms remain design work. This does not select a first-version API route or a budget/retry policy. Provide an English `ABOUT` page for setup and explanatory guidance; detailed onboarding remains open.
- **Storage and network (topic 8):** Keep files and results locally. The user explicitly permits sending necessary inputs to the selected model service. No external hosting or publishing is requested. Finding full text or supplementary material on the web is a possible later feature, replacing the earlier assumption that selected linked resources must be fetched in the first version. Preserve source links even when retrieval is deferred. Previous execution results are retained until manual deletion by the user; automatic cleanup is not supported. Detailed deletion controls and handling of linked assets remain open.
- **UI (topic 10):** Build the application's own screens, using a chat interface such as LibreChat where needed. LibreChat and assistant-ui remain candidates, not a mandate to adopt an entire chat platform as the application shell.
- **Acceptance (topic 11):** Preserve human-readable characters, entire figures, captions, line breaks, and paragraph boundaries. This narrows the earlier permission to reflow PDF layout. The distinction between visual wrapping and meaningful line breaks needs examples and an explicit rule; no destructive normalization is authorized by default. Reference cases, assessment method, and thresholds remain open.

## Pending rerun options clarified on 2026-11-14

Basis: the user requested several choices within pending review and accepted app-proposed reruns as one optional route.

- Offer partial rerun and whole-paper rerun (the user's total rerun). Whole-paper scope refers to the affected paper, not the batch.
- Let users select 1/3/5 total independent calls for the rerun and configure CLI/model per call. Scope and call count are separate settings.
- Also offer an app-proposed rerun: propose the scope and CLI/model configuration, then obtain user approval before execution. Users may instead configure a rerun directly; the proposal route is not mandatory.
- A pending item is the starting point for a scope recommendation, not a scope unit alongside page range or document element. The app must offer recommendations using those units or other supported units. Users can accept or modify a recommendation, or directly select a scope without first requesting one. Additional scope units and recommendation rules remain open.
- The scope-selection UI must let users visually compare candidate scopes and the source content each includes before choosing. This requirement applies to app recommendations and direct user selection. The concrete layout and visual encoding remain design decisions.
- Execution approval does not apply document changes or complete content review. The existing Apply requirement remains in force. Detailed alignment of rerun outputs and generation of change proposals still need design.
- When a rerun scope includes user-edited content, show the overlap and let the user choose for that execution: include the edited portions for comparison, or exclude them from processing. The confirmed default is to include them, preserve the current edited document, and retain the new outputs separately for comparison. Only user-selected changes confirmed with Apply update the current document. Exclusion must be reflected in the displayed effective processing scope; a whole-paper selection with exclusions is not an unrestricted whole-paper rerun. The result-retention policy below also applies to these outputs.
- The pending action list is not exhaustive. Detailed controls, partial-selection interaction, defaults, and any future allowance for automatic extra calls without approval remain open. This decision does not authorize such automatic calls.

## Result retention clarified on 2026-11-14

Basis: the user selected preservation of previous results with manual deletion only.

Retain previous execution results until the user manually deletes them. Do not automatically delete results based on age, execution count, or storage usage. Detailed deletion controls and handling of linked assets remain to be designed. This decision concerns local execution results; it does not define retention by external model services.

## Accepted internal representation

The user accepted the proposed common internal representation as the current design baseline. Future changes belong to explicit design updates; the baseline is not an unresolved choice.

- Document structure preserves the source order and section hierarchy, including the abstract. Body text is organized into sections and paragraphs, not stored conceptually as one undifferentiated body block. Users must be able to view content at paragraph granularity within its section context.
- Content elements cover text, equations, figures, tables, captions, and references. Figures remain separately accessible.
- Source mapping associates elements with their PDF pages and regions.
- Relationships represent figure-caption links, in-text citation-reference links, and other source relationships.
- Uncertainty records reading uncertainty, possible omissions, and the associated source locations without adding commentary to the transcribed source.
- Provenance identifies the run, CLI, model, and processing scope for each result.

Outputs are aligned using corresponding source regions for comparison. Differences in section or paragraph segmentation must be handled; uncertain correspondence is marked pending for review. Detailed alignment algorithms, field definitions, identifier conventions, serialization details within the accepted file formats, and source-coordinate conventions still require specification within this accepted baseline. Export formats and packaging remain deferred. Acceptance of this representation does not authorize implementation or model evaluation.

## Comparison layers and figure review

Basis: the user distinguished structure from content within that structure, clarified provenance as metadata, and accepted human review of every figure because figures are important.

- Compare in two conceptual layers: first align document structure and element relationships, then compare content within corresponding elements. Paragraph content includes sentences, characters, numbers, and symbols. Detailed alignment and disagreement rules remain open.
- Provenance is metadata about generation conditions. Different run, CLI, or model values are not themselves source-content disagreements. Metadata remains available for traceability; source mapping and relationships still require correctness checks.
- Normal review requires every figure to receive human review, even when automated comparisons find no disagreement. Review checks figure identity against the source, inclusion of the complete figure area, and the correct caption association. Automated checks may assist but do not replace this review. The 2026-11-16 explicit override permits proceeding after warning without completing this inspection; record that exception without claiming human review.
- Figures awaiting human review remain pending without blocking processing. The UI must distinguish mandatory figure review from a detected discrepancy; pending does not by itself mean that a figure is incorrect.
- Users may approve the current figure at the relevant review stage when no correction is needed. Detailed controls remain to be designed. Actual document corrections still require Apply. This requirement does not extend mandatory review to all tables or equations.

## Structured result inspection and approval

Basis: the user clarified that inspection and approval must cover everything in the selected result that is subject to approval, not only the figure and caption. The internal structured output should be available in this interface.

- Let users select a result and inspect the full approval scope through its structured representation. Include the extracted paper title, section/paragraph content and other content elements, source mapping, relationships, uncertainty, provenance, citation information, and proposed result file/folder names or renames where present.
- Distinguish source-derived bibliographic information (such as title and citation fields) from execution provenance metadata and proposed filesystem changes. Their presence in one inspection interface does not make them the same data category.
- Make every item subject to approval visible and inspectable before approval, including proposed changes and relevant current values. Do not restrict inspection to figure/caption previews or apply changes outside the displayed approval scope. A structured tree, panels, or other navigation may be designed; showing structured output does not require a raw JSON-only interface.
- Compare source-derived information with the corresponding source. Show proposed file/folder names and renames as changes to generated result artifacts, rather than as paper content. Citation fields, naming rules, and citation formats still require detailed design.
- Detailed approval granularity, control labels, and whether content approval and filesystem changes share a transaction remain open. The earlier figure-only confirmation UI is superseded by this broader inspection requirement. Normal review requires human inspection of every figure, subject to the explicit override recorded on 2026-11-16; this does not establish a mandatory separate approval for every text element.

## Naming convention and proposed workspace structure

Confirmed: the first section of result inspection is the paper title. Bibliographic information supports both citation and file naming. The user specified the filename stem `<년도>__<저널>__<약칭>__<타이틀>__<기타 사항>` (year, journal, abbreviation, title, other details). Preserve this order and use double underscores between all fields. Within each field, join words with hyphens by replacing spaces; preserve original field values in metadata. This supersedes the earlier space-to-underscore rule. Do not rewrite scientific minus signs or existing meaningful notation as word separators. The abbreviation field uses the paper-stated name of a method, tool, database, or similar named resource first, preserving its original spelling. If no such name is available, use a user-defined short paper identifier. If neither is available, the app proposes a short identifier for user review in the filename approval interface. An app-proposed identifier must be distinguished from a name stated in the paper; it is not inferred source metadata. Selection among multiple eligible named resources remains to be designed. Remaining details include optional-field handling, filesystem validation, collision-counter allocation, and application-time checks. The collision suffix and reviewed shortening policy are accepted below; do not reopen those choices or invent missing metadata.

The user requested a concrete directory and file-format proposal, including separately stored paper elements and understandable metadata for proposed and approved changes. That request led to the accepted local layout and file formats recorded below. Detailed fields remain open; downstream export packaging remains deferred.

Confirmed year rule: use the publication year in the official citation information for the input paper version. For a preprint, use the release year of the input preprint version. If the year cannot be established, use the literal filename value unknown-year and request user confirmation. Show the selected year and source evidence in the approval interface, with user correction available. Do not substitute PDF creation or download year.

DOI is included in bibliographic metadata. Record the DOI associated with the input version when available, with source evidence; do not invent a DOI or silently substitute a DOI for another version. DOI is not an additional filename field under the accepted naming convention. Detailed DOI validation and representation of related-version identifiers remain to be designed; external lookup is not authorized by this metadata requirement.

Confirmed journal naming rule: use a journal abbreviation only when a matching entry exists in the explicit mapping table config/journal-abbreviations.json. The table maps full journal names to filename abbreviations and is initially an empty JSON object, so the current fallback is the full journal name. Do not infer or generate abbreviations when no mapping matches. Matching normalization and future table maintenance remain detailed design work.

For the filename journal field, replace spaces with hyphens after selecting the mapped value or full-name fallback. Preserve the full journal name with its original spaces in bibliographic metadata. For example, with the empty table, Nature Methods becomes Nature-Methods in the filename. For preprints, use the input version's repository name (such as bioRxiv, medRxiv, or arXiv); if the journal/repository cannot be identified, use unknown-journal and request user confirmation. The method/tool/database abbreviation field remains separate from this journal mapping.

The user accepted the proposed workspace layout and file formats as the current design baseline. Use a per-paper directory named with the specified stem, source/ for the input PDF, runs/<run-id>/calls/<call-id>/result/ for independently retained call outputs, current/ for the current approved result, and review/ for proposals and decision history. manifest.json holds stable paper identifiers and path mappings; run.json records execution scope, configuration, and status; provenance.json records each call's generation conditions.

The common result layout was accepted. Since 2026-12-20 the [flat `figures/` folder](#result-decisions) replaces its separate figure, table and equation folders:

- <paper-name>.md: a readable whole-paper document starting with the title.
- document.json: section/paragraph hierarchy, stable element IDs, source mapping, relationships, and uncertainty.
- bibliography.json: extracted bibliographic fields including DOI when available, source evidence, and uncertainty; citation.bib is generated from confirmed bibliographic information.
- sections/<section-id>.md: section-level text. Paragraphs remain individually addressable by stable IDs, but are not separate files by default.
- figures/<figure-id>/: figure image, caption.md, and figure.json for source mapping and relationships. Preserve original image formats where feasible; use PNG for rendered PDF regions.
- tables/<table-id>/: table.json for cells, merged-cell structure, and notes, plus a source image. CSV is an optional additional representation for simple tables.
- equations/<equation-id>/: a .tex expression, source image, and JSON for source mapping and uncertainty.

Review proposals are stored as review/proposals/<proposal-id>.json; review/events.jsonl records decisions and application outcomes; review/review-summary.md provides a human-readable account. Approval records identify the selected run/call, exact result revision, element IDs and scope, current/proposed values, source evidence, proposed renames, decision and timestamp, and application outcome. User approval and successful application are distinct events. Stable identifiers and revisions preserve traceability across path changes. The UI must make these records understandable without requiring users to read raw JSON.

This is an accepted design baseline, not implemented behavior. Detailed field definitions, selection among multiple eligible abbreviation candidates, missing-field handling, filename validation, collision-counter allocation/application-time checks, and concurrency behavior remain to be specified. The -v<n> collision policy and reviewed shortening exception are accepted. Downstream export packaging remains deferred. Previous results remain until manual deletion.

## Full-title filename conversion

Confirmed: use the input version's full title, preserving case, numbers, and scientific notation; replace spaces with hyphens in filenames. Preserve the original title before conversion in bibliographic metadata. Do not automatically summarize or truncate; if the target filesystem length limit is exceeded, propose an alternative for user confirmation.

Use an explicit conservative mapping table. config/filename-title-mapping.json records the accepted formatting/preservation requirements and separately labels candidate mappings as proposals. The candidate code-point tokens for portability-sensitive characters are not a universal filesystem standard or an approved final replacement vocabulary. Actual validity depends on the target filesystem; validation, reserved names, trailing characters, collisions, and mapping-table versioning remain detailed design work.

Any filename conversion must be shown with the original title, the proposed filename, changed characters or notation, and the reason, then confirmed by the user before application. Confirmation may be part of the existing naming approval interface; this does not require a separate modal for each character. Unknown or unsupported cases require a reviewed fallback, never silent deletion or guessed scientific meaning.

Preserve Greek letters, Unicode subscripts/superscripts, and other representable mathematical notation. Do not silently transliterate Greek letters or flatten scripts, accents, combining marks, or mathematical typography. Some PDF notation uses positioning rather than Unicode characters; retain source evidence and structured notation and request confirmation of a filename representation if faithful direct conversion is unavailable. Do not assume every unusual Unicode character is invalid in a filename. Full-title preservation and conversion approval are requirements; candidate replacement tokens still need review.

Documentation upkeep: reconcile accepted decisions from this conversation into the existing README, decision record, and open-design tracker, including superseded statements. The user requested completeness and consistency of these documents, not a separate feature-list artifact. Documented requirements are not claims of implemented features.

## Technical refinement draft: naming, revisions, comparison, and review

Status: engineering proposals for review, except subsections explicitly labeled Confirmed, which record subsequent user decisions. The latest approval boundary is in Resume here above. This section does not authorize application implementation, CLI/model trials, or deferred recovery/export work.

### Naming pipeline and source preservation

Keep three separate values: source title (with source evidence), structured title (including mathematical spans where needed), and approved filename. Do not reconstruct metadata by splitting underscores in filenames. Store the year, journal, resource abbreviation, title, and other-details fields explicitly; underscores may occur within every field.

Proposed sequence:

1. Collect each field with source page/region, extraction uncertainty, and origin (`source`, `user`, or `app_proposal`). Resolve the input version before selecting its year or DOI.
2. Select journal mapping by exact full-name match initially. No fuzzy matching, automatic case folding, or web lookup. Preserve both the matched key and original value; the current empty mapping produces full names.
3. Apply the explicit title rules once, in a deterministic order, using a pinned mapping revision. Keep unknown notation unresolved rather than inventing text. Apply field-specific rules before joining the filename stem.
4. Assemble the complete stem and extension; validate every actual directory/file component and the complete destination path. Validation applies to other fields too, but title mappings must not silently alter a journal or resource name.
5. Show original text, source rendering, proposed filename, and a change list. Obtain approval for the exact candidate and destination, including ordinary space substitutions when present. Revalidate at application time.
6. Record approved and applied outcomes separately. If validation fails or the destination changed, retain the current files and return the proposal for review. Processing can continue under stable internal IDs while final naming is pending; pending artifacts remain in runs/, not presented as approved current/ content.

### Unicode and mapping vocabulary

Confirmed: the user selected the conservative portability policy. Propose conversions for characters or names that can cause problems in other major environments even when accepted locally. Also validate the actual target volume. This is the selected policy, not a user-selectable two-policy feature. Preserve representable scientific notation; conservative portability does not imply ASCII-only filenames. Detailed platform coverage and validation rules require specification and verification, and universal compatibility is not guaranteed. The computer builds the candidate; the user reviews the complete final proposal before application.

Use character-name tokens first when conversion is needed, with explicit `[U+XXXX]` tokens as the fallback when a reliable name representation is unavailable. Neither form is an abbreviation of scientific meaning. Never infer that a slash means division or that a vertical bar means an absolute value. For code points above U+FFFF, use the full uppercase hexadecimal value if this token scheme is approved.

| Input class | Proposed handling | Review evidence |
|---|---|---|
| ASCII space U+0020 | Replace each occurrence with `-`; do not collapse repeated spaces silently | Original and proposed title |
| Greek letters and mathematical Unicode | Preserve where representable; no transliteration | Rendered title and original code points |
| Unicode superscripts/subscripts | Preserve; never apply NFKC/NFKD to source or display values | Source and rendered text |
| Combining marks or canonically equivalent sequences | Keep original sequence; optional NFC comparison key only for diagnostics, never as a rewrite | Code-point difference if relevant |
| PDF-positioned scripts or stacked formulas | Retain structured spans and source rendering; request a reviewed filename representation | Formula/title crop and explicit fallback |
| `/`, `\`, `:`, `*`, `?`, `"`, `<`, `>`, `|` | Character-name token first, then code-point fallback, only when target validation or a selected portability policy requires conversion | Rule and reason; user confirmation |
| NBSP, tabs, newlines, zero-width or directional controls | Flag for inspection; no blanket whitespace stripping or control removal | Visible escaped representation and source |
| Unknown/private-use/replacement glyph | Propose known-code-point fallback where available, otherwise numbered unknown-symbol placeholder; no application before review | Source crop, code point, missing-font/extraction status |
| Literal text resembling `[U+002F]` | Keep as literal source text; do not decode from a filename | Transformation event distinguishes literal from generated tokens |

The filename is not a reversible encoding. Different source strings can produce the same candidate, so preserve the original and conversion events and run collision checks. No rule may silently overwrite another result. Mapping-table edits produce a new revision; previously approved filenames do not change automatically.

A naming proposal contains: `proposal_id`, `paper_id`, `base_revision`, field inputs and origins, source references, `mapping_revision`, `mapping_digest`, requested destination, proposed filename, changed spans with code points and rule IDs, validation findings, and the target revision/digest to approve. Positions refer explicitly to the stored original string; rendered glyph groups and PDF spans are separately referenced. Invalid/unresolved candidates cannot be applied.

### Confirmed fallback precedence

The user selected character-name notation as the default conversion fallback (for example, `[solidus]`). If a reliable, unambiguous name representation is unavailable, use an explicit Unicode code-point token such as `[U+002F]`. If both the character name and code point are unidentified, use a numbered placeholder such as `[unknown-symbol-01]`. The computer selects the appropriate fallback level and constructs the complete proposed filename automatically. The user reviews and confirms the final proposal before application, regardless of which fallback levels were used. Do not request separate approval at each fallback step or for each individual character. Show all conversions and their levels within the final proposal. Preserve the original title and link each unresolved placeholder to its source location/image in metadata; do not conflate distinct unresolved occurrences. Placeholder approval authorizes the filename representation, not a claim that the scientific notation has been identified. Number allocation scope and stability across revisions remain to be specified. This supersedes the earlier code-point-first recommendation. Directly representable Greek letters, scripts, and other scientific notation remain preserved; the fallback policy does not require converting every special character.

Use a maintained character-name vocabulary; the mapping file now proposes name tokens for its existing characters and preserves code-point alternatives. Exact spelling/casing/word separators for labels other than the illustrated `[solidus]`, and the conditions for an unavailable name representation, still require detailed specification. An unidentified glyph does not have a known code point merely because it looks unusual; unresolved glyphs and positioned formulas require source inspection and a reviewed representation, including a numbered unknown-symbol placeholder when both identifiers are unavailable. The conservative portability policy is selected; precise platform coverage and validation cases remain detailed design work.

### Length, collisions, and unresolved naming fields

Validate the actual target filesystem and complete path rather than imposing a guessed universal character limit. Include extension, directory depth, and Unicode encoding in the check. A full title repeated in a folder and file can make path constraints more restrictive. Do not truncate either occurrence silently.

Collision checks compare actual destination entries and report case/canonical-equivalence ambiguities conservatively. A matching content digest may suggest an existing paper but must not silently merge records; DOI equality is not proof of an identical input version. Offer an existing record for inspection or a disambiguated candidate for approval, without overwriting.

Confirmed `<기타 사항>` behavior: use an LLM-proposed, maximally concise subject/category descriptor at the specificity of the paper's author-provided keywords, grounded in the paper. Preserve the distinction between source keywords and a generated catalog label in metadata. A general paper uses the subject alone; append preprint and/or review-paper information only when applicable, after the subject. Publication status and article type are separate attributes; a preprint can also be a review. The separator before this field is `__`, superseding the earlier single underscore. Do not automatically append an ordinary-paper label, Run ID, CLI/model, or approval status. Users may enter or edit identifying text. The app may propose version or collision disambiguation information when needed, and the complete filename is reviewed, editable, and approved by the user. An empty user field prompts a concise LLM proposal rather than silently omitting the suffix. The user's tentative mention of `v` does not define a universal fallback token. If a reliable subject cannot be proposed, show the uncertainty for final review; no fixed fallback or invented classification is selected. The hyphen joins words within the suffix; exact vocabulary, missing-keyword inference, and quantitative length limits still require design; do not invent a numeric cap. For an unavoidable length limit, offer a shorter user-approved path or the accepted shortening exception with a terminal shortend-file marker, retaining the complete title in metadata. Multiple method/tool/database names are presented as choices with source evidence; do not select one solely by occurrence count. Selection among eligible resource names and detailed validation mechanisms remain proposals. The confirmed suffix and shortening policies above do not require renewed approval.

### Confirmed collision suffix

The user selected `v<n>` for filename collision disambiguation. Propose appending `-v<n>` to the other-details field, preserving the full title and the `__` field separators. The computer detects the collision and proposes an available candidate; the user reviews the complete filename before application. Never overwrite an existing result. A collision suffix is naming metadata, not evidence of a published/preprint version or an execution revision. Keep its purpose separate from source-version information in metadata. Starting number, allocation scope, handling an existing version token, and final availability checks require specification; no automatic duplicate-paper merge is authorized.

### Confirmed shortening exception

When length constraints require shortening, the user permits a sufficiently shortened filename proposal, subject to final-result review. Append the exact literal `shortend-file` as the final token inside the existing other-details field, immediately before the extension. It is not a separate filename field. Preserve this user-specified spelling; do not silently correct it to `shortened-file`. Use the intra-field hyphen separator, and place the marker after any collision suffix: `...__<topic>-v<n>-shortend-file.ext`. The marker belongs to the other-details field as naming metadata, not to the original title or a publication type.

Shorten enough to satisfy the actual destination's filename and full-path limits with the extension, collision suffix, marker, and intended directory structure included. Do not merely remove one character or truncate automatically at a fixed guessed limit. Generate a concise, identifiable candidate and show the full original title, proposed name, and length/validation outcome together. The user may edit and approve the complete result; no shortening is applied silently. Preserve the unshortened title, approved filename, and exception reason in metadata. Whether particular directory names also need shortening is determined by path validation; the approved title remains unchanged in bibliographic content. Exact shortening strategy and any numeric headroom remain detailed design.

### Confirmed element selection and change-set approval

The user accepted selection of results per paragraph, figure, table, and bibliographic field, with the selected changes assembled into one visible change set for final approval and Apply. Users may combine elements from different independent calls. Show related dependencies, such as a figure and its caption, together for review. Before Apply, show the complete selected changes and their scope; individual candidate selection is not approval or application. This defines the user-facing approval unit; detailed dependency enforcement and transaction behavior remain engineering design. The subsequent review-lock requirement below prevents application-controlled updates to the document during active review; the Yes/No approval route is accepted, while the write-protection handoff mechanism remains to be designed.

### Confirmed single-instance execution and review lock

Run only one application instance at a time; parallel paper processing and LLM calls occur within that instance, including CLI subprocesses as needed. This is not a single-OS-process requirement. Instance-lock scope and multiple-browser-tab behavior still require detailed design.

While a document is under active review, it must not be updated. The app may generate, retain, and show additional change proposals, including results from parallel processing or reruns, but Apply to that document is blocked while review remains active. Candidate selection and proposal inspection remain available. Keep proposals separate from the document's current content; other documents and processing tasks can continue.

The block must be enforced by the application write path, not only by disabling a UI button. This includes application-mediated agent/CLI writes to the reviewed document; route generated candidates to separate outputs. Technical protection against external filesystem edits remains a separate design concern, not a guarantee supplied by single-instance execution.

The user confirmed Yes at final confirmation as the approval route to Apply, and No as a return to review with selections retained. Exact freezing and write-protection handoff remain to be designed; do not infer automatic unlock for arbitrary writes, unsolicited Apply, or a bypass for the reviewing tab. Only the approved change set may be applied. This supersedes the earlier assumption that ordinary parallel work may update the reviewed base document and require the user to repeatedly re-review it.

### Revision and approval contract

Propose stable `paper_id`, `run_id`, `call_id`, `element_id`, and immutable `revision_id` values, independent of filenames. A new extraction first has call-local element IDs. Alignment relates them to canonical elements; uncertain matches do not inherit a canonical ID automatically. Record split/merge lineage explicitly rather than reusing one ID for multiple new paragraphs.

Each approval proposal identifies its base revision, candidate revision, element/metadata/rename targets, differences, and required dependencies. Provide a readable structured view and source evidence before approval. Keep generation provenance distinct from bibliographic facts and content changes.

- `Approve review`: record inspection of the exact visible revision where no edit is needed. This is a proposed control, not a final UI label.
- `Apply`: approve and apply the displayed change set. The existing requirement remains; record application success separately from approval.
- Defensive proposal: if the base changes outside active review, or an external edit bypasses application controls, mark the proposal stale and refresh the comparison before any later Apply. During active review, normal application updates are blocked by the confirmed review lock; stale handling must not replace that lock. Never apply approval to a different revision.
- A content/asset change invalidates dependent review conclusions, including figure completeness or caption-link approval; unrelated elements keep their review records. A pure path rename does not invalidate scientific review when content identity is unchanged, but the rename itself remains an explicit operation.
- External agent edits are detected using revision/digest checks and shown as new candidate changes. They must not silently bypass content approval. Direct-edit detection mechanisms remain to be specified.
- Do not promise an atomic transaction across arbitrary filesystems. Preflight content and rename operations; publish the new current revision only when the required writes succeed. Record failure/partial application without misreporting review completion. Detailed recovery remains deferred.

Propose revision snapshots under current/revisions/<revision-id>/ with a manifest pointer to the active revision. This is an extension of the accepted current/ layout and requires review; previous approved results must remain available until manual deletion regardless of the mechanism selected. Deleting a run must show referenced current assets and review evidence; propose refusing deletion of shared referenced assets unless a reviewed preservation/copy plan exists. Retention of a deletion audit event is a further proposal, not authority to retain deleted source content.

### Structural alignment and content comparison

Align candidates using source-document identity, page/region overlap, element type, reading order, and section context. Text similarity is supporting evidence only. Allow one-to-many and many-to-one alignment for paragraph splits/merges. Do not force a match when columns, repeated captions, or overlapping regions create ambiguity. Thresholds require reference cases and remain unspecified.

After alignment, compare sentence/character content, numeric values as written, signs, scripts, units, equation structure, table cell/merged-cell structure, and element relationships. Preserve raw text. A separate diagnostic comparison view may identify encoding or visual-wrap differences, but must not silently reflow, dehyphenate, or remove source differences. Equivalent-looking equations are not automatically equivalent scientific content.

| Finding | Proposed review treatment |
|---|---|
| Different generation CLI/model | Metadata difference; not a content disagreement |
| Paragraph split with complete aligned content | Structural difference shown separately; resolve source paragraph boundaries if uncertain |
| Missing element, numeric/sign/script change, or wrong relationship | Historical proposal only. See the [December 13 minority rule](#one-loop-ui-decisions--2026-12-13) and [#17](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/17) for the unselected safeguard. |
| Uncertain source alignment or unreadable single-call content | Pending with the uncertainty reason |
| Identical outputs | Report agreement; do not label source fidelity verified |
| Any figure, including identical outputs | Human review remains pending until reviewed; explicit override may proceed after warning while preserving the unreviewed status |

Figure review includes identity, complete panels/labels/caption, and source association. Show all relevant source regions for multi-page content. The source inventory itself can be incomplete: missing-figure detection requires page coverage checks, not just review of extracted figures. Propose a coverage summary of pages and detected figure candidates for human inspection; the exact completeness procedure remains to be reviewed.

### Review interface and processing state

Propose a title-first header with bibliographic fields and naming preview, a section/paragraph/element navigation tree, source and selected-output panes, and a change/approval panel. Show provenance and uncertainty alongside the relevant item. A raw structured view is optional; it does not replace the readable view. Result selection supports choosing candidates per element as well as inspecting a whole call, with dependencies such as figure-caption links included visibly in any change set.

Rerun scope previews distinguish selected output targets, additional read-only context, and user-edited exclusions. Context may be needed to interpret a caption or equation, but must come only from the same paper; reading context does not grant permission to change it. Show page range and element-based candidates visually. A figure candidate includes its complete panels and caption by default in the proposal; boundary selection still requires user approval.

The display proposal must expose the accepted separate processing, review, and Apply outcomes. Proposed processing labels are `queued`, `running`, `finished`, and `failed`; proposed review counts include pending, reviewed, stale, and overridden items. Show approval separately from actual Apply success, partial application, or failure. Record time and contemporaneous settings. These labels and aggregation rules remain a draft, not finalized completion or recovery semantics. A single item may have several pending reasons, such as mandatory figure review plus disagreement. Completing a run must not clear any review reasons automatically. Show failed/missing calls in a 3/5-call group; never treat absent results as agreement. Do not silently add replacement calls.

### Adapter, security, and evaluation design backlog

Propose a common CLI adapter contract: availability/authentication check, model selection, one-paper input manifest, execution request, output collection, structured validation, and capability/error reporting. This is a required-capability list, not verified behavior of Codex CLI or Claude Code. The later [runtime draft](system-design/local-runtime-spec.md#cli-adapter-and-runtime-evidence) records official documentation and local-help evidence, with exact launch and permission profiles still unresolved. No API fallback, credential format, or model catalog is approved; proposed local transport is described in the system-design draft.

The browser/server boundary should be designed around local access, workspace-scoped file operations, source-aware sanitization, and redacted logs. A local browser connection does not authorize arbitrary filesystem access. Propose avoiding shell interpolation of paper metadata and treating extracted HTML/Markdown as untrusted display data. Credential storage and encryption need a separate threat model and platform review; no encryption claim is established here.

Before implementation, prepare reference examples for Unicode titles, many-to-many paragraph alignment, omitted figures, split captions, stale approvals, filename collisions, and edited-content reruns. Evaluate fidelity, traceability, review completeness, and naming correctness separately. No sample-size threshold, runtime benchmark, or model experiment is authorized by this draft.

### Design examples and review gates

| Example | Expected design outcome |
|---|---|
| `α₂ dynamics` | Candidate `α₂-dynamics`; preserve Greek/subscript; show space conversion for approval |
| `x² versus x2` | Preserve the distinction in title and content comparison |
| `A/B` | If conversion is required: `A[solidus]B`; code-point fallback `A[U+002F]B`; confirmation required |
| Literal `A[U+002F]B` | No decoding; collision with generated candidate requires review |
| PDF-positioned superscript with plain extracted `x2` | Do not accept flattened title silently; show source and request representation review |
| Very long title | No automatic truncation; retain full metadata and propose a reviewed alternative |
| Revision changes after approval preview | Stale proposal; refresh before Apply |
| Two calls omit the same figure | Agreement does not establish coverage; source inventory review remains needed |

After the current scenario/wireframe and provenance discussion, the technical backlog includes (1) detailed portability validation rules and character-name vocabulary within the accepted conservative policy and name-first fallback order, (2) detailed topic-suffix vocabulary and unavailable-topic handling within the accepted subject-first rule, and (3) revision/approval granularity. These questions are distinct from already accepted full-title preservation and confirmation of the final conversion proposal. CLI feasibility, security mechanisms, and evaluation criteria remain separate investigations; export packaging, direct PDF drawing, and detailed recovery stay deferred.

### Technical sources and limits

Unicode distinguishes canonical from compatibility equivalence; compatibility normalization can remove distinctions in mathematical characters and scripts. This supports avoiding NFKC/NFKD for source preservation; the product-specific approval design is our proposal. [Unicode UAX #15](https://www.unicode.org/reports/tr15/).

Windows filename rules include reserved characters/names, trailing-character constraints, and filesystem-dependent limits. They inform the selected conservative portability policy, not universal macOS rules. Target-volume validation on macOS is still required. [Microsoft: Naming Files, Paths, and Namespaces](https://learn.microsoft.com/en-us/windows/win32/fileio/naming-a-file).


## Decision reconciliation after commit ffb58e1

The conversation since the committed baseline has been reconciled with the README, this decision record, open-design.md, and the filename mapping design. No separate feature-list artifact was requested. These records distinguish confirmed naming behavior from engineering proposals.

| Topic | Confirmed current rule |
|---|---|
| Field boundaries | `<년도>__<저널>__<약칭>__<타이틀>__<기타 사항>`; words within fields use `-` instead of spaces. Original metadata and meaningful scientific signs remain preserved. |
| Fallback | Computer selects character-name notation, known Unicode code-point notation, then numbered unknown-symbol notation as needed. Source evidence remains linked. |
| Confirmation | User inspects/edits/approves the complete final filename; no intermediate per-level or per-character prompts. |
| Portability | Conservative portability is selected, with actual-destination validation; no ASCII-only rule or universal compatibility guarantee. |
| Topic suffix | LLM proposes a concise source-grounded subject/category; preprint/review information follows only when applicable. User editing remains available. Runtime metadata is not inserted automatically. |
| Collision | Use `-v<n>` within other-details, separate from actual publication-version metadata; never overwrite. If shortening applies, the collision token precedes shortend-file. |
| Shortening | Permit sufficient shortening only through final-result approval. `shortend-file` is the exact terminal token inside other-details; preserve the full source title and exception record. |
| Unchanged journal mapping | The journal-name table is still empty; full journal names are used until an explicit matching entry exists. |

Audit corrections: removed remaining journal space-to-underscore statements; updated proposed multiword character-name tokens to hyphens; clarified collision-token placement relative to the shortening marker; added the confirmed topic-suffix policy to the mapping design. Exact token vocabulary, validation coverage, counter allocation and stability, and shortening algorithms remain detailed design. Revision snapshots, stale-approval handling, alignment algorithms, figure coverage checks, CLI/security mechanisms, and evaluation procedures remain engineering proposals or investigations, not newly accepted requirements. No application implementation or model trial has been performed.

## Documentation checkpoint and deferred selection UI

The user has supplied enough product direction to prepare technical design proposals. This is not a decision-complete implementation specification. The user explicitly requested documentation only, with no implementation.

Direct drawing of a selection region on the PDF remains deferred. Subsequent user clarification establishes page-range and document-element selection, app recommendations based on pending items, independent direct selection, and visual comparison of candidate scopes. This supersedes the earlier unapproved status of page-range selection. It does not approve silently accepting an app recommendation or executing it without user approval. Detailed selection controls and source mapping remain to be designed.

Remaining user constraints include automatic extra-call allowances. Result retention is settled as manual deletion only; detailed deletion controls remain to be designed. The agent should propose comparison/alignment, detailed schema fields within the accepted internal representation, CLI integration, security/encryption mechanisms, layout, and evaluation methods. Export packaging/source-navigation precision and detailed recovery policies remain explicitly deferred. These open questions do not prevent recording the confirmed requirements.

## GitHub decision-comment publication

Published on 2026-11-14 at the user's request. Each product-design issue remains open; setup issue #14 was not changed. At the time of comment publication, the local document edits had not yet been committed or pushed.

| Issue | Published record |
|---|---|
| #1 | [Decision comment](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/1#issuecomment-6872051097) |
| #2 | [Decision comment](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/2#issuecomment-6872051805) |
| #3 | [Decision comment](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/3#issuecomment-6872052578) |
| #4 | [Decision comment](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/4#issuecomment-6872053323) |
| #5 | [Decision comment](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/5#issuecomment-6872053907) |
| #6 | [Decision comment](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/6#issuecomment-6872054638) |
| #7 | [Decision comment](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/7#issuecomment-6872055468) |
| #8 | [Decision comment](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/8#issuecomment-6872056222) |
| #9 | [Decision comment](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/9#issuecomment-6872057043) |
| #10 | [Decision comment](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/10#issuecomment-6872057688) |
| #11 | [Decision comment](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/11#issuecomment-6872058361) |
| #12 | [Decision comment](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/12#issuecomment-6872059061) |
| #13 | [Decision comment](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/13#issuecomment-6872059874) |

## Adaptability

The wrapper should support changes in models and CLI or API access. The design must consider differences in model capability and in the inputs that each access path can deliver.

User model selection and adaptability are established directions. Codex CLI and Claude Code are selected first-version access routes. The model catalog, combinations, defaults, adapter interfaces, API scope, and compatibility approach still need design.

## User configurability and design status

| Topic | User configurability or behavior | Design status |
|---|---|---|
| Model selection and combination | Users select a model or supported model combination. | Established choice. Codex CLI and Claude Code are required; model catalog, combinations, capability explanations, integration, and defaults need design. |
| Execution count | Users set the number of executions for a defined unit of work. | Established choice. Whole-paper/partial scope and 1/3/5 configurations are established. Per-call CLI/model selection with identical initial settings and individual overrides is established. Exact partial units and initial defaults need design. |
| Concurrency | Users set how many executions may run at the same time. | Established choice. Default and resource, access, usage, and cost constraints need design. |
| Conflict-resolution policy | Users select a supported procedure for handling disagreement. | Established choice. Policy set, default, comparison triggers, and source checks need design. The pending review and user-confirmed Apply flow is established above. Voting through 1/3/5 configurations is established. Content-affecting disagreement marks the affected portion pending regardless of majority agreement; detailed detection and alignment rules remain open. |
| Deliverable modes | Users choose a transcript with source images, a source-aware reading workflow, or both. | All three modes are required. Default mode, detailed behavior, and delivery mechanisms need design. |
| Input delivery | The workflow must establish what content a model receives. Which input controls users need remains to be designed. | PDF, text, and image paths and verification mechanisms remain design decisions. |
| Source relationships | Users need to connect results to images, captions, body text, and source locations. | Representation, location precision, and navigation behavior need design. They are not automatically configurable settings. |
| Internal representation and handoff format | The selected deliverable must reach its consumer. Which export-format controls users need remains to be designed. | The conceptual internal representation is accepted, including section and paragraph structure, content elements, source mapping, relationships, uncertainty, and provenance. Detailed schema fields and serialization conventions within the accepted local file formats remain to be specified. Handoff formats, including JSON, HTML, and Markdown, remain deferred design decisions. |
| Execution state and provenance | The workflow must address status, failure, cancellation, interruption, resumption, reuse, and input/output records. | Near-real-time Dashboard and optional pending review chat are established. State model, recovery, remaining controls, and provenance detail need design. |
| Security | Keep secrets out of tracked files. Authentication and permission interactions need design. | Environment file exclusions are in place. Authentication, transmission, logging, and GUI content security remain design decisions, not automatically user settings. |
| Implementation technology and GUI | A GUI must support informed, active user choice. | Local macOS browser UI, English interface, and in-app CLI review are established. LibreChat and assistant-ui are candidates; layout and integration need design. Go is available as a candidate. |
| Usage and cost | Users need to understand the usage and cost implications of choices. Specific controls remain to be designed. | Subscription/API constraints, reporting, limits, and defaults need design. |
| Acceptance criteria | The product must be assessed for fidelity, reproducibility, and traceability. | Criteria and evaluation methods need design. They are not automatically user settings. |

Multiple executions do not imply concurrent execution or voting. Matching outputs do not establish fidelity. Output comparison and checking against the source have different purposes.

## Provisional design

The user approved the [conceptual diagram in the development README](../readme-dev-v0.1.md#provisional-conceptual-pipeline) as a starting point. The diagram separates these roles:

| Conceptual role | Purpose | Unresolved boundary |
|---|---|---|
| Input delivery | Make relevant source content available to a model. | Input paths, processing units, context, and verification of received content. |
| Model execution | Perform the requested operation with the user's supported model and execution settings. | Supported choices, defaults, units of work, constraints, and execution interfaces. |
| Comparison and source check | Identify disagreement and check information against the paper using the selected supported policy. | Comparison units, policy set and default, source access, automated checks, and human review. |
| Handoff | Provide the user's selected deliverable mode to its intended user or model. | Default mode, detailed behavior, formats, source links, and actual delivery of text and images. |

These roles do not prescribe required stages, interfaces, or an execution order. Source links, execution state, security, usage, and cost apply across the roles.

All three deliverable modes are required user choices: a transcript with source images, a source-aware reading workflow, and both together. Their implementation remains to be designed. Saving an image or adding a Markdown image link does not establish that a receiving model can inspect the image.

## Technology candidates

Earlier setup made Go available without selecting the architecture. On 2026-11-17, the user expressed a tentative Go preference and delegated engineering refinement. Draft 0.2 now selects Go and TypeScript/React as LLM-Confirmed engineering baselines. This is not final user confirmation of the stack. Node.js, Python and Rust remain documented alternatives; exact dependency pins and supported builds require evidence.

A GUI is an established requirement. It must help users understand variables, choices, defaults, and the effects of combinations so that they can actively adjust supported settings. Control layout, explanations, and interaction details still need design.

The screen implementation is not limited to static HTML or a particular language or framework. React, TypeScript, and other suitable technologies may be used. Frontend technology remains conceptually separate from the execution layer. The later delegated review selects TypeScript/React and Go as LLM-Confirmed engineering choices, with browser, dependency, and source-fidelity gates retained. GUI implementation technology and handoff formats such as HTML, JSON, or Markdown are separate decisions.

## Access preference

Use of existing subscriptions is the initial preference. API use remains an option. Codex CLI and Claude Code are selected access routes. Account setup, API support in the first version, billing arrangements, and fallback behavior remain open; automatic paid fallback is not selected.

Current authentication, available models, usage limits, and costs have not been verified for a project workflow. A local environment file does not establish authentication. Required variable names and the method for loading `.env` remain open.

## Confirmed evidence and limitations

These observations concern this project's initial setup. They are not model or fidelity evaluations.

| Item | Basis | Confirmed scope and limitation |
|---|---|---|
| Go installation | User terminal output and a local `go version` check on 2026-11-13. | `go version go1.27.4 darwin/arm64`. This confirms the available toolchain command. No project build or application behavior has been tested. |
| Git initialization | User report and local Git status on 2026-11-13. | Local repository on `main`, with no commits at the time of the check. This does not indicate publication. |
| Environment file exclusions | Local `.gitignore`, Git status, and ignore checks. | `.env` and `.env.*` are excluded, except `.env.example`. `.DS_Store` is also excluded. These rules do not establish security of all future files or Git history. |
| Environment placeholders | Files created during initial setup. | `.env` and `.env.example` initially contain comments only. No credential or application configuration schema was supplied. |
| Design review | User direction in the current discussion. | The conceptual diagram, user configuration with defaults, GUI purpose, and all three deliverable modes were accepted. This establishes requirements, not implemented capability. Detailed design decisions remain open. |

No model run, input-delivery trial, or source-fidelity evaluation has been performed for this project. No evidence establishes that the proposed workflow avoids all omissions or distortions. Reproducibility and traceability also need explicit acceptance criteria.

## Research background

The supplied task plan refers to earlier tool research. This draft does not carry earlier tool recommendations or extractor evaluations into the new design. No researched tool is an adopted dependency. A preliminary UI documentation review occurred during the current discussion. The user retained only LibreChat and assistant-ui as comparison candidates; no runtime, footprint, or CLI integration test has been performed.

Future research should address a specific open design question. Findings must distinguish documented capability from behavior verified for the intended workflow.

## Deferred proposals

The supplied task plan contains the following historical proposals. They remain discussion material and do not constrain the independent design.

| Proposal | Current status |
|---|---|
| Terra checks page images and extracted text together. | Deferred. The model, input path, and need for extracted text remain open. No superiority claim is established. |
| Start an evaluation with six pages and expand it to 16 pages. | Deferred. This is not an approved evaluation protocol or sample requirement. Future evaluation must follow the selected workflow and acceptance criteria. |

## Review boundary

These documents are now at the design-document review checkpoint. The user should check the boundary between established direction and provisional design, identify missing requirements, and correct any interpretation that changes the intended workflow.

The user can set the order and priority of the remaining questions in [User choices and remaining design decisions](open-design.md). Review must distinguish established user choices from details such as defaults, constraints, and implementation mechanisms. Approval of this draft does not settle those details or authorize project implementation or model evaluation. Document completion and design completion are separate milestones.

## Issue publication and vector flowchart — 2026-11-15

At the user’s explicit request, posted the issue audit as comments on #1–13 and created [#15: bibliographic naming, workspace layout, and approved rename behavior](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/15). No existing issue was closed and issue bodies were not rewritten. #14 remains closed. The comments identify superseded body statements and distinguish partial design progress from implementation. Local commits were not pushed; comments contain the relevant decisions directly.

| Issue | Published update |
|---|---|
| #1 | [Design update](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/1#issuecomment-6891345762) |
| #2 | [Design update](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/2#issuecomment-6891345930) |
| #3 | [Design update](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/3#issuecomment-6891346131) |
| #4 | [Design update](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/4#issuecomment-6891346363) |
| #5 | [Design update](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/5#issuecomment-6891346552) |
| #6 | [Design update](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/6#issuecomment-6891346743) |
| #7 | [Design update](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/7#issuecomment-6891346946) |
| #8 | [Design update](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/8#issuecomment-6891347167) |
| #9 | [Design update](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/9#issuecomment-6891347412) |
| #10 | [Design update](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/10#issuecomment-6891347631) |
| #11 | [Design update](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/11#issuecomment-6891347807) |
| #12 | [Design update](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/12#issuecomment-6891348063) |
| #13 | [Design update](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/13#issuecomment-6891348284) |

The [HTML/SVG flowchart](diagrams/review-workflow.html) is a review artifact with three diagrams: review/application, explicit pending override, and one-stop termination. It distinguishes accepted requirements, provisional dependencies, and unapproved transitions; scenario controls and SVG downloads are local presentation features. It is not application implementation, a complete wireframe set, or approval of the six-stage state machine. Next: review this flow, develop corresponding wireframes, then decide acceptance boundaries.

Validation: checked HTML IDs/navigation/download targets, parsed all three SVG XML trees, and checked JavaScript syntax. Browser preview was unavailable because the browser access host was unavailable; visual rendering and browser interaction are not claimed as verified.

## Application-wide data-flow diagram — 2026-11-15

Historical: V1 introduced the whole-app diagram; V2 simplified the schema. Both were superseded by the V2.1 responsibility view, whose layout is carried forward in [current V2.2](diagrams/app-data-flow-v2.3.html) and removed from the working tree during cleanup. Earlier artifacts are preserved in commit `68bd425`; no obsolete version is an active design task.

## Simplified application data flow V2 — 2026-11-15

Retained dependency findings: independent calls may execute concurrently, subject to configured concurrency; candidate collection is not an all-calls-complete barrier. Readiness for partial comparisons remains open. Content, bibliography, source mapping and provenance are result fields, not mandatory sequential stages; naming depends on bibliography. Structure comparison precedes content comparison. Review may coexist with other papers/calls and approved reruns. In-app reading is not a prerequisite for manual handoff. Storage and lifecycle controls are cross-cutting responsibilities. These are design findings, not verified runtime behavior.

## Responsibility separation: user, frontend, backend, model service — 2026-11-15

The user requested explicit separation of the user level from frontend and backend processing. Execution-plan choices involve the user. The program generates review items; the user supplies responses. Independent calls are backend work and use the account/LLM route previously connected by the user. This establishes responsibility boundaries, not a specific authentication, transport, or process architecture.

V2.1, refined from V3, established the four lanes retained in the current [V2.3 HTML](diagrams/app-data-flow-v2.3.html) and [SVG](diagrams/app-data-flow-v2.3.svg): user decisions/responses; frontend display/input; local backend processing/state; external account/model service. Backend-generated review items travel to the frontend, while user selections return to backend state. Execution configuration and approval follow a separate user/frontend/backend interaction. The model service returns per-call candidates; a connected account is an access prerequisite, not bibliographic content or an instruction to put credentials in model input. Joint approval and current-document writes retain the active-review protection and unresolved review-exit transition. Comparison is a logical role, not authorization for automatic additional model calls.

The superseded V3 artifact remains in Git history only. The responsibility view is conceptual, not an implemented frontend/backend API contract. SVG/XML, unique IDs and embedded copy consistency, and JavaScript syntax were checked; browser rendering remains unverified.

## Review-area connector cleanup V2.1 — 2026-11-15

The user requested the screenshot’s frontend/backend diagram with cleaned connectors, labeled V2.1. It therefore derived from the prior V3 responsibility view, despite the requested version label. The same geometry is retained in the current [V2.3 HTML](diagrams/app-data-flow-v2.3.html) / [SVG](diagrams/app-data-flow-v2.3.svg). Model responses now enter candidates from the left, independently of the comparison-to-review route. User input enters the response-record node at its top; change sets leave from the right via a separate corridor. A bridge denotes the non-joining model-response/rerun crossing. No design policy or approval boundary changed. SVG and JavaScript syntax were checked; browser rendering remains unverified.

The user subsequently accepted V2.1’s visual layout and connector cleanup. V2.2 retains that visual baseline for the next wireframes. The later Yes/No gate is separately accepted; freeze/write-protection and recovery mechanisms remain open. See the [current visual checkpoint](open-design.md#current-visual-checkpoint--2026-11-15).

## Repository cleanup and issue-body reconciliation — 2026-11-15

At the user’s request, removed the published `putative-gh-issues/` drafts and superseded V1/V2/V3 whole-app diagrams from the working tree. They remain recoverable from commit `68bd425`. At that checkpoint, V2.1, the detailed review/override/termination diagram, and the unapproved six-stage proposal were retained. V2.2 subsequently replaced V2.1; the current V2.3 retains the overview geometry. Git history retains the earlier artifacts. The separate untracked memo was reconciled before deletion as recorded in open-design.md. Local AGENTS.md remains excluded from Git.

Issue bodies [#3](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/3), [#5](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/5), [#8](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/8) and [#9](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/9) were updated and read back successfully, reconciled with accepted decisions, remaining work and their original broad completion criteria. No issue closure, implementation, or model execution is part of this cleanup. Existing historical issue comments may link to retired draft paths; the current GitHub issues and this consolidated record are authoritative.


## V2.2 reconciliation and visual validation — 2026-11-16

Updated the current decision record, open-design tracker, README, and detailed review diagram to remove obsolete figure-override questions, distinguish accepted naming/layout policy from open engineering details, and align the next-work guidance. The later user clarification accepts item-by-item review, accumulated responses, Yes → Apply, and No → Review workspace with selections retained. At that visual checkpoint, the full six-stage proposal, freeze/write-protection mechanisms, recovery, and majority denominator were not promoted to accepted status. The subsequent review-policy clarification above accepts the planned-call denominator and explicit human selection at 2/5 agreement; the other listed mechanisms remain open.

At this earlier checkpoint, V2.2 replaced the active V2.1 artifacts. The current [V2.3 HTML](diagrams/app-data-flow-v2.3.html) and [standalone SVG](diagrams/app-data-flow-v2.3.svg) retain that overview geometry. The viewBox, existing boxes, and existing connector coordinates are preserved. Added only the newly accepted No feedback route, with a bridge at its non-joining crossing; labels change where the latest decisions require it. The fourth palette sampled from the user-supplied reference is `#192b8b`, `#3d6ed4`, `#76d1d1`, `#9ae6e5`, and `#fefcc6`, with light background tints. The detailed review/override/termination diagram uses the same palette and includes the No return route.

Validation: compared existing geometry against V2.1 and the prior detailed flow; parsed all four SVG trees; checked unique IDs, SVG references, embedded/standalone equality, local document links/anchors, and JavaScript syntax. Inspected Quick Look renders of the overview, review area, and all three detailed diagrams. A new No-route overlap in the detailed diagram was corrected without moving existing boxes or connectors. Browser preview was unavailable because the access host was unavailable; HTML interaction is not claimed as runtime-tested. The README's pre-existing optional sibling-project reference is unavailable locally and remains labeled as an optional historical reference. No application implementation, model evaluation, commit, push, or GitHub publication was performed as part of this update.
