# User choices and remaining design decisions

Status: Confirmed requirements incorporated; remaining design work tracked.

Updated: 2026-12-22.

Project version: `v1.2` (2026-12-13).

## Current handoff

The 2026-12-15 plan supersedes the branch and task order in older handoffs. All three branches started from `dev`. Keep the merged `output-spec` branch. Check Git for current publication state.

| Branch | Working scope and next checks |
|---|---|
| `llm-centric-parser` | Read the [protocol decisions](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/blob/6fc5cb636bfc2ae351f8c06fae3ade16692f5b41/00_Bechmarking-History--putative/000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROTOCOLS/v0.1-draft/protocol-decisions.md). The v0.1.6 [p010 prompt](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/blob/6fc5cb636bfc2ae351f8c06fae3ade16692f5b41/00_Bechmarking-History--putative/000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/prompts/p010-base.md) and p011 were run on one and two papers. p009 is the latest prompt evaluated on all six papers. The loop stays paused. The whole-paper default for Codex is [decided](design-status.md#whole-paper-call-default-for-codex--2026-12-20) but not implemented. The [standard parser pipeline](design-status.md#standard-parser-pipeline--2026-12-20) is decided; the open questions on its use in the app are listed there. A completeness check and the default per call kind remain open in [#44](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/44). Read the [history of decisions and experiments](../00_Bechmarking-History--putative/LLM-parser-decisions-and-experiments-history.md) first. New runs require separate authorization and new limits. Track section 10 coverage, false positives and printed equation numbers in [#33](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/33). On 2026-12-21 the local branch had 9 commits that were not pushed. Next: add and check test papers with numbered display equations ([#43](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/43)). **2026-12-22:** the user chose three papers; P1–P3 are done (`916c844`, [results](design-status.md#results-of-the-combined-run--2026-12-22)). Next: decide whether `COL_GAP` should catch the one missed equation number. |
| `front-n-back` | **Current (2026-12-22):** the [backend reinforcement plan](design-status.md#backend-reinforcement-plan--2026-12-22-front-n-back) is implemented, checked and committed as `cd5b61c` (2026-12-22): plan read-back, list summaries in memory with pages, one-row event updates, adding PDFs to an open batch, and Go tests for the removed browser checks. `ui-design` was fast-forwarded to it. On 2026-12-22 every branch except `main` was synced to the record commit after it and pushed. F1–F5 of the [next-round goals](design-status.md#next-round-decisions-and-goals--2026-12-22-all-branches) are done (2026-12-22, [results](design-status.md#results-of-the-combined-run--2026-12-22)). Next: the user's macOS check of the four alerts (#41) and of the native window with the #38 matrix. All branches except `main` were at `ae78965` when the run started. Before: the backend of the [lifecycle redefinition](design-status.md#paper-lifecycle-redefinition--2026-12-21) is [implemented](design-status.md#backend-implementation--2026-12-22-front-n-back): stage summary, Finalize steps, custom and named prompts, prompt provenance, removal of three endpoints. Merged into `ui-design` on 2026-12-22. Earlier state: the result layout and the read-only Markdown are [decided](design-status.md#result-decisions). The result files, names, export, trash, app settings and notifications are [implemented](design-status.md#backend-implementation-record--2026-12-20). The [first real run](design-status.md#first-real-run--2026-12-21) passed with one paper. The [identifier review](design-status.md#identifier-review--2026-12-21) changes are in. Next (2026-12-21): the trash retention period in Settings ([#22](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/22)); optional progress notifications and their setting ([#41](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/41)); the native Dashboard window ([#38](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/38)); a test for a cancelled file picker ([#34](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/34)); fixture PDFs with a CropBox offset and `/Rotate 90` ([#39](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/39)). The browser check of the Review outline waits for the screen design ([#39](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/39), [#36](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/36)). Track profile acceptance separately ([#24](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/24)). |
| `ui-design` | **Current (2026-12-22):** `front-n-back` is merged. The screens of the [lifecycle redefinition](design-status.md#paper-lifecycle-redefinition--2026-12-21) are [implemented](design-status.md#screen-implementation--2026-12-22-ui-design). The user reviewed them in two screenshot rounds; the [screen revision U2](design-status.md#screen-revision-u2--2026-12-22-ui-design) is implemented and checked with the fake CLI. The [scripts “dev” and “test”](design-status.md#scripts-dev-and-test-phase-t--2026-12-22-ui-design) are implemented; `scripts/test` passes. The old browser tests in `internal/api/` are removed (2026-12-22). The [backend reinforcement](design-status.md#backend-reinforcement-plan--2026-12-22-front-n-back) from `front-n-back` is merged (`cd5b61c`, 2026-12-22): Run keeps its plan after a reload, the side list updates one row without a flicker, and Import adds PDFs to an open batch. Batch runs are deferred (Plan blocks two or more papers). All branches except `main` were synced and pushed (2026-12-22). The [layout backlog](#layout-backlog-for-ui-design) was reconciled with the code (U1, 2026-12-22). U2 (O1–O4) and U3 are done and `front-n-back` (F1–F5) is merged (2026-12-22, [results](design-status.md#results-of-the-combined-run--2026-12-22)). Next: user visual review of O1–O4 in Chrome. Earlier state: Work list: [layout backlog](#layout-backlog-for-ui-design). Baseline tagged `pre-UI` at `62ba9b3` (2026-12-21). Delegated UI pass implemented locally (LLM-Confirmed in [design-status.md](design-status.md#ui-design-baseline-and-scope--2026-12-21)): shared responsive frame ([#36](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/36)), persistent 7-stage `PipelineBar` and linked `Dashboard` ([#35](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/35)), `Profile cover` ([#37](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/37)), aligned CLI limit rows ([#25](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/25)), container-responsive `Plan` preview ([#26](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/26)), legacy queue wrap ([#27](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/27)), `Confirm` single journal source, `Library` client-side pagination, separated `#/settings` and `#/trash`, and replaceable Peter Pan icons ([#42](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/42)). Next: user visual review in Chrome across widths (including [#39](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/39) source outline check) and macOS bundle/menu bar icon check, then commit/push on approval. Server-side pagination or stored summary for thousands of papers remains `front-n-back` work. |

**Still open.** Decide whether the Dashboard should display connected tab counts. Investigate activating an existing Chrome tab. The optional notification milestones are dropped: the alert set is decided (2026-12-22, #41). Verify the temporary batch restriction before reporting it as active. Mascot usage terms remain open ([#20](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/20)). The project name spelling changes from “PANnel” to “PANel” at the next version update, after the three branches are merged ([#45](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/45), 2026-12-22).

**Issue cleanup (2026-12-22).** The user approved closing 13 issues; 21 stay open. The links go to the closing comments. This record supersedes the older next steps for these issues in this file.

- Completed: [#39](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/39#issuecomment-7952734175).
- Obsolete, closed as not planned: [#3](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/3#issuecomment-7952738142), [#5](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/5#issuecomment-7952739580), [#17](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/17#issuecomment-7952736958), [#26](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/26#issuecomment-7952735613), [#34](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/34#issuecomment-7952741212). The treatment of omissions and uncertainty in a single run (#5) and the cause of the batch instability (#34) are not resolved.
- Completed on the user's qualitative judgement: [#25](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/25#issuecomment-7952742665), [#35](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/35#issuecomment-7952744078), [#36](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/36#issuecomment-7952745353), [#37](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/37#issuecomment-7952746804), [#38](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/38#issuecomment-7952748149), [#41](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/41#issuecomment-7952749516), [#42](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/42#issuecomment-7952750869). Their acceptance criteria were not all checked one by one.
- [#40](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/40) stays open: the single working Dashboard is still in use. Whether to close it waits on the user.

**Under consideration (2026-12-22).** Runs with several papers. Read the [timing and code findings](#multi-paper-runs-timing-and-code-findings--2026-12-22) before work on this feature. Tracked in [#49](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/49), which continues the open part of #34.

**Needs separate authorization (2026-12-21).** Real runs with `claude` and `agy`, other papers, and parallel, failed and long calls ([#23](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/23)). macOS checks of signing, restart and restore ([#23](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/23)). The user's profile acceptance ([#24](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/24)).

**Waiting on the user (2026-12-21).** The source-aware reading mode, the combined mode and the default mode ([#1](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/1), [#8](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/8), [#18](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/18)). The supported concurrency maximum; 8 is LLM-Proposed ([#4](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/4)). Mascot usage terms ([#20](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/20)). Whether to close [#6](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/6), [#7](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/7) and [#8](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/8) as an exception to the completion rule.

**Earlier records.** The profile implementation and launcher commits are in `dev`. Dates, branch names, session budgets, link counts and publication plans below describe their original checkpoints. They do not set the current work order. Retain the [profile evidence](#implementation-verification).

## Multi-paper runs: timing and code findings — 2026-12-22

Status: the user is considering multi-paper runs. No implementation, default change or test run is authorized. The findings come from reading the code; none was reproduced. The fixes and their order are LLM-Proposed.

### Where the time goes

Source: the `call_timings` table of the app, four whole-paper runs on 2026-12-22, concurrency 1, effort `medium`. All four ended `usable`. Output quality was not compared.

| Input | Model | Wait before the call | LLM call | Output tokens | Tokens/s |
|---|---|---|---|---|---|
| 14 pages | `gpt-6.3-astra` | 0 s | 414 s | 20,085 | 48.6 |
| 18 pages | `gpt-6.3-astra` | 339 s | 279 s | 13,592 | 48.6 |
| 10 pages | `claude-sonnet-5-5` | 0 s | 122 s | 23,597 | 193 |
| 10 pages, supplement | `claude-sonnet-5-5` | 108 s | 49 s | 8,764 | 178 |

- **Observation.** The LLM call takes most of the processing time. Page rendering took about 7 s for the 14-page paper, CLI start about 0.2 s, and Apply 1–2 s.
- **Observation.** The second paper of each pair waited for the first call, because the default concurrency is 1.
- **Interpretation.** Call time follows output length. At concurrency 2 and unchanged speed, the pairs would take about 414 s instead of 693 s, and 122 s instead of 172 s. Provider limits can reduce this gain.
- **Limit of concurrency.** It does not shorten one paper: the app makes [one whole-paper call per paper](design-status.md#standard-parser-pipeline--2026-12-20).
- **Hypothesis, not tested.** The app starts Codex with `--ignore-user-config` (`internal/cli/run.go`), so `service_tier = "fast"` in the user's Codex configuration does not apply. The protocol runner does not use this flag. It processed the 14-page paper at about 69 tokens/s on 2026-12-20. Passing the tier explicitly may shorten a single run and may use more quota.

### Code findings

The scheduler already runs calls of different papers in parallel, up to the concurrency setting (1–8). A fake-CLI test covers this. The code reading found no lock-order problem. The findings concern the parts around it.

| # | Priority | Finding | Location | Proposed direction |
|---|---|---|---|---|
| M1 | High; also at concurrency 1 | A real Codex usage limit is not detected. The check expects one JSON object with the code `quota_exhausted`, which the fake CLI prints. The failed run of 2026-12-18 returned several JSONL lines and a message without a code. The queue would continue, and the remaining papers could fail one after another. | `quotaExhausted`, `internal/scheduler/allowance.go` | Read the JSONL error events of the real CLI. Test with the recorded format. Check the `claude` and `agy` formats separately. |
| M2 | High | The backend reports only the oldest running call. The Run tab of a second running paper shows no time and cannot cancel its call until the first call ends. | `Snapshot` and `CurrentFor`, `internal/scheduler/scheduler.go`; `web/src/screens/RunTab.tsx` | Report the running call per run. |
| M3 | Medium | An internal error of one paper, such as a failed result save or database write, stops dispatch for all papers until a restart. An ordinary failed LLM call does not. | `s.failure`, `internal/scheduler/scheduler.go` | Limit paper-specific errors to their run. Keep the global stop for database errors. |
| M4 | Medium | A CLI update while papers wait pauses each run separately. The user must decide once per paper. | `pauseForChange`, `internal/scheduler/change.go` | Offer one decision for all runs with the same CLI change. |
| M5 | Medium | No limit per CLI is set, although the scheduler supports it (`PerCLI`). At concurrency 8, all calls can use one account. | `cmd/paper-eater-pannel/main.go` | Set a limit per CLI after a measurement. |

### Decisions and next steps

- **Open product decision: batch approval.** Import accepts several PDFs, but the user builds and approves each plan separately. Decide whether one approval can cover several papers.
- **Open: default concurrency.** Changing it from 1 to 2 needs a user decision. First measure tokens/s and rate-limit errors with two papers in parallel. That run needs separate authorization ([#23](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/23)), and the user chooses the papers. The maximum of 8 stays open in [#4](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/4).
- **Proposed order:** M1, M2, batch approval, then M3–M5. Branch: `front-n-back`; the layout part of M2 belongs to `ui-design`.

## Layout backlog for `ui-design`

Collected on 2026-12-20 so that no layout work is lost. The issues keep the details and criteria.

**Before the work starts:** merge `dev` into `ui-design`. Then read the [screen consequences](design-status.md#screen-consequences) and the [design language](design-language.md).

| Issue | Screen | Work | Status (U1, 2026-12-22) |
|---|---|---|---|
| [#25](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/25) | Profile setup | Align the fields and daily limits | Implemented 2026-12-21; waits for user visual review |
| [#26](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/26) | Plan | Keep the benchmark table inside the preview | Obsolete: Plan no longer shows benchmark records (U2) |
| [#27](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/27) | Review | The queue text overlaps the PDF. Recheck after the new Review: it has no queue for new runs | Implemented for earlier voted runs; new runs have no queue |
| [#35](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/35) | All, Dashboard | Persistent pipeline diagram and linked Dashboard. Show progress per paper, not per vote | Implemented, revised in U2; waits for user visual review |
| [#36](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/36) | All | One shared responsive layout | Implemented; waits for user visual review |
| [#37](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/37) | Profile cover | Cover page before the Dashboard | Implemented as Home; waits for user visual review |
| [#39](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/39) | Review | Browser check of the source outline at two widths, after #36 | Done in U3 (`27eeaec`): `scripts/test-outline`, 36 passed; the outline is clamped to the page |
| [#42](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/42) | App, Dock, menu bar, favicon | Replaceable icons | Implemented; macOS icon check stays with the user |
| No issue yet | Review | Final layout of the PDF and Markdown panes: widths, scrolling, narrow windows. The first version comes from `front-n-back` with existing styles | O1 done (`0189d27`): one select above the panes below 960 px; waits for user visual review |
| No issue yet | Confirm, Result, Trash, Settings | Layout of the name editor, the export, the trash and the app settings. The first versions use existing styles | Name editor merged into Review (U2). Settings done in O2 (`9c822b2`). Done, Finalize, Trash keep the design-language mapping |
| No issue yet | Plan | Layout after the removal of the call-kind, page and repeat controls | Done in U2 |
| No issue yet | Confirm | One source for the journal ([2026-12-21](design-status.md#first-real-run--2026-12-21)) | Done 2026-12-21 |
| No issue yet | Import, Confirm | Layout of the hint for a possible same paper. The first version uses existing styles | O3 done (`0189d27`): one-line notice under the row |
| No issue yet | Library | Pages or a stored summary for thousands of papers ([measurement](design-status.md#identifier-review--2026-12-21)). Server pages and an in-memory summary are implemented (`cd5b61c`, 2026-12-22). Not measured with many papers | Implemented; measurement open |
| No issue yet | TopBar, Paper, Library | Remove the remaining call-count text from `TopBar`, keep paper management controls (`Unlink`, `Delete`, `Runs`, `Bibliographic information`) from shifting the `Paper` tab bar, and separate `Catalog`, `Settings` and `Trash` from the bottom of `Library` | Call count and tab shift done (tab row removed in U2). Library bottom done in O4 (`0189d27`) |

## Next-session handoff — 2026-12-13

Historical snapshot. Use the [current handoff](#current-handoff) above for new work.

Begin by showing these two links, then continue from here:

- [Application data flow and wireframe V2.3](diagrams/app-data-flow-v2.3.html)
- [Detailed review, override, and termination flow](diagrams/review-workflow.html)

- **State:**
  - branch `implementation-v-1-2` includes Phase C through `9d55385`, the profile implementation `4cb8be8`, the layer diagram `a67d8d3` and the docs alignment `0b9c611`; HEAD is 16 commits ahead of `origin/implementation-v-1-2`, all local and unpushed
  - the one-loop UI (backend routes and React frontend) is merged; see the [implementation record](design-status.md#one-loop-ui-implementation--2026-12-13)
  - `ui-backend`, `ui-frontend` and `big-pic-design` were merged and deleted on 2026-12-13. The local `design` branch (from `dev`) holds the Peter Pan mascot v1.1 and the screen prototypes; it was merged into `dev` and published on 2026-12-15, with the mascot usage terms still undecided (#20); `screens-draft` and the mascot backup were deleted after a byte check. See [mascot and design branch](design-status.md#user-profile-account--2026-12-13). `dev` receives the final PR later; `main` stays unchanged
- **Phase C progress against the approved plan**
  1. ~~commit the bbox control-character fix~~ done (`c276522`)
  2. ~~fix F1 by calling `vote.ResolveOverride`~~ done (`33f9ec0`)
  3. ~~F2: remove the identity-confirmation hold and make change detection pause and ask~~ done (`28a910f`, `61dc89a`; [decision A](design-status.md#user-profile-account--2026-12-13))
  4. ~~F3–F5~~ done (`79dcce9`)
  5. ~~make `/ui/` the entry and retire the temporary shell (`internal/api/web/`, `/app/`, `/api/doc`)~~ done (`965a834`)
  6. ~~Chrome e2e tests~~ done (`f9330de`, `TestUILoop`)
  7. **C4 committed locally** (`9d55385`). The December 13 implementation handoff reports that the revised launcher check passed on the dev bundle outside the sandbox.
  8. **C5 done.** The [Phase C record](design-status.md#one-loop-ui-implementation--2026-12-13) records both build checks. The release bundle omitted `Contents/Resources/fakecli` and `PEPDevFakeCLI`. Its manifest recorded `"dev": false`. The checker refused it with `not a dev build`.
  9. **C6 walk-through complete with a one-page extract and the fake Codex route.** The user observed both confirmation outcomes. See the [evidence and limits](design-status.md#c6-user-walk-through).
- **Native launcher** — The user confirmed [two independently clickable notices](design-status.md#native-launcher-notices). The dev launcher now exposes both links. Native click-through remains a user acceptance check.
- **Current checkpoint:** the user approved the [step 6 implementation package](#profile-implementation-approval). Steps 7–9 are implemented and committed locally (`4cb8be8`). Step 10 has automated evidence below. An isolated Chrome acceptance run found two defects; both are fixed (stale bibliography draft and Freeze creation, see [step 10 fixes](design-status.md#user-profile-account--2026-12-13)). Restart checks, AC-01-6 and the grouped user walk-through remain.
- **Status overview:** [PDF path by layer](diagrams/pdf-path-by-layer.html). Built and fake-CLI verified: launch through Yes/No confirmation. Not built: Apply writes, renames and export.
- **Issues published 2026-12-13:** [#18 final output spec](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/18) comes first, then [#19 CLI prompts and response schemas](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/19). Both block Apply writes. [#20 mascot and design branch](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/20) tracks publication with the UI design. The prompt text and schemas exist only in `internal/pipeline/transcript/ev02.go` and have no recorded status.
- **Issue cleanup 2026-12-13:** revised bodies of #2, #3, #5, #8, #9, #10, #12, #15, #18 and #19 (obsolete items moved to a "Removed as obsolete" section); posted status comments on #1, #3, #4, #5, #11, #12, #13, #15 and #17; closed [#16](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/16) as implemented. New issues: [#21 Apply, names and export](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/21), [#22 H-02 trash, retention, rollback and recovery](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/22), [#23 real-CLI and macOS release evidence](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/23) (tracking only; runs need authorization), [#24 profile restart and legacy migration acceptance](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/24). Not yet reconciled in `docs/design-status.md`: the earlier `source/runs/current/review` layout and "keep results until manual deletion" lines are still recorded as accepted; #18 owns the layout decision.
- **Broken issue links:** the remote `big-pic-design` branch was deleted after its merge. 35 links in issue bodies and comments still point to `blob/big-pic-design/…` and return 404. Repair plan: repoint 26 links to `implementation-v-1-2` together with its push; replace the 9 links to `putative-gh-issues/00-index.md` with the issue list URL. Editing the issues is a publication step and needs approval.
- **Next work order:** [#18](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/18) output spec → [#19](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/19) prompt and schema spec → [#21](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/21) Apply implementation. [#22](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/22) can proceed after #18. [#24](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/24) is the user acceptance of step 10. [#23](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/23) only tracks evidence; real runs need authorization.
- **Waiting on the user:** whether to close #6, #7 and #8 after their criteria move to other issues (needs an explicit override of the completion rule); the mascot terms (#20); whether the 2026-12-13 issue-review runs (agy `gemini-4-neon-high`, codex `gpt-6.2-astra`) count against the Codex budget below.
- **Step 10 local data:** the isolated dev bundle and its data root are under `.tmp/profile-acceptance/` (`dev/`, `release/`, `manual-data/`). Keep this directory until #24 is accepted. The handoff and review reports in `.tmp/` are the local sources of the December 13 records; keep them until the branch is pushed. Caches and `TemporaryDirectory.*` entries are disposable.
- **Constraints:**
  - provider calls and benchmark runs need new authorization
  - pushing needs approval per batch
  - Codex has 3 sessions left of the 15 budgeted

### Post-commit plan

Steps 1–4 of this post-commit sequence are complete through the launcher design decision. In the ten-step plan, the user grouped the remaining design reviews at step 6. The user approved the [implementation package](#profile-implementation-approval). The remaining user action is the [dev acceptance walk-through](#implementation-verification).

**2. C6 user walk-through — verify one paper in the packaged dev app.**

- Completed in the existing dev bundle. The user ran three fake Codex page calls on an extract of the original first page. The [C6 record](design-status.md#c6-user-walk-through) identifies the tested build, input, route and observed transitions.

**3. C6 observation record — make the user's findings reproducible.**

- Completed in the [C6 record](design-status.md#c6-user-walk-through). It distinguishes the user's reports, the Confirm screenshot, earlier automated checks and unobserved behavior.

**4. Native launcher notices.** The user confirmed independent conditions, wording and click destinations. The [comparison and acceptance cases](#c6-follow-up-and-launcher-wording) cover both messages.

**5. User profiles — prepare a separate implementation plan after Phase C.**

- Start from the [confirmed profile scope](design-status.md#user-profile-account--2026-12-13) and the [open decisions](#user-profiles--2026-12-13). Map shared CLI logins and paper storage against profile-owned presets, usage, limits, benchmark records and processing history.
- Walk through two profiles using the same paper. Compare storage choices, switching during an active run, and first-run versus later setup. Resolve one user decision at a time. Specify migration from the single data root with the #15 layout.
- Deliver a plan ordered by dependencies, with acceptance cases for migrating existing history, preserving profile ownership across a switch, applying optional daily limits, holding on quota exhaustion, and handling CLI changes. Use fake CLI scenarios for the proposed checks.
- Finish when the plan identifies the chosen policies, remaining decisions, migration checks and testable outcomes. Submit it for separate approval before implementing profiles.

### C6 follow-up and launcher wording

- **C6 findings addressed in the profile build.** The Plan tab accepts individual page numbers. The Chrome profile loop selected page 1 from the full fixture. The paper header uses “1 page” for one-page inputs.
- **Pre-implementation replay.** The older Swift snapshot decoded only the review count. Its waiting title and detail produced the old display in the table. The profile build decodes both counts and links each applicable notice to its dashboard target.
- **Confirmed design.** Each applicable notice opens its corresponding work. The three `waiting` snapshots below compare the pre-profile panel with the [confirmed messages](design-status.md#native-launcher-notices).

| Paused calls | Review items | Pre-profile title / review detail (replayed) | Confirmed clickable messages, as built |
|---:|---:|---|---|
| 3 | 0 | Waiting for your review / 0 review items waiting | 3 calls paused after a CLI change |
| 0 | 1 | Waiting for your review / 1 review items waiting | 1 item waiting for your review |
| 1 | 1 | Waiting for your review / 1 review items waiting | 1 call paused after a CLI change · 1 item waiting for your review |

**Verification.** The Chrome test follows each notice with both types present. The packaged native quit test runs against an isolated dev bundle. Manually click both applicable notices in the native panel during user acceptance. The waiting-phase status item displays “Waiting”. The panel shows the independent counts.

## One-loop UI known defects — 2026-12-13

Found in the live walk-through with fake CLIs and in a re-read of the Confirmed rules. Phase C fixes them before it writes e2e tests.

| # | Severity | Defect |
|---|---|---|
| F1 | Critical: violates a Confirmed rule | The change-set preview applies the query-1 or first-usable fallback under override to a **failed** cohort (usable outputs at most half of planned calls) and to an **undetermined** cohort (calls still running). The [failure boundary](design-status.md#failure-boundary-for-the-override-route--2026-12-12) and SR-17 require a user decision in both cases. Cause: `internal/api/preview_content.go` re-implements the precedence instead of calling `vote.ResolveOverride`. Earlier review rounds missed it. |
| F2 | High: design mismatch | The agent-added identity rule holds every call of an identity-unverifiable CLI (`codex`, `agy`) unless a per-route checkbox, which shows no account information, is ticked. A hold is terminal and counts as a missing output. In the live run, 36 of 54 calls were held and every page cohort failed. Superseded by the [user profile clarification](design-status.md#user-profile-account--2026-12-13). |
| F3 | Medium | Count units disagree: the top bar shows pages waiting, while the paper header and Review tab show calls or items. |
| F4 | Low | Narrow table columns wrap single words (Plan preview, Candidates). |
| F5 | Low | The elapsed timer may keep counting after a run ends (to verify). |

Status: all five are fixed in Phase C. F1 `33f9ec0`; F2 `28a910f` and `61dc89a`; F3–F5 `79dcce9`. Commits are local until a push is approved.

## User profiles — 2026-12-13

Steps 3–5 specify [ownership and acceptance](system-design/contracts.md#user-profile-ownership), [Batch Review and atomic registration](system-design/contracts.md#batch-review-and-registration), and [profile dispatch and usage](system-design/local-runtime-spec.md#profile-dispatch-and-usage). Step 6 specifies [legacy migration and recovery](system-design/local-runtime-spec.md#user-profile-migration). These specifications precede the [implementation checks](#implementation-verification).

### Profile implementation approval

**Step 6 approved on December 13.** The user authorized implementation and the six scoped independent reviews. The table records the approved choices.

| Choice | Recommendation for this implementation |
|---|---|
| Original after final unlink | Keep a committed original and catalog entry discoverable with zero memberships. Recheck live dependencies under the same guard as relinks before an authorized H-02 purge. Profile-specific Trash and Ignore bins remain deferred. |
| Bibliographic revisions | Order edits per paper and field at commit. A later Global edit supersedes an older local edit of that field. A subsequent deliberate local correction can override it. Freeze the effective value, source and revision in approvals. Require a fresh preview if an effective field changed before confirmation. Mark missing legacy evidence unknown. Preserve revisions referenced by surviving approvals. |
| Setup and limits | Use the [setup and counting rules](system-design/local-runtime-spec.md#profile-dispatch-and-usage). Offer Global defaults or complete settings-and-presets copy and per-CLI limit setup without a preset number. The final dispatch grant sets the allowance period. An observed start counts once. Report possible starts separately and bound their effect on capacity. |
| Provider quota | Hold the affected shared CLI account across profiles on confirmed exhaustion. Require current, matching recovery evidence or one owner-authorized pending call per shared hold at a time. Keep the hold on an inconclusive attempt and consume that attempt's authorization. Verify with fake signals. |
| Migration and ownership | Use the [staged migration](system-design/local-runtime-spec.md#user-profile-migration) and preserve legacy identifiers and digests. The user chooses the real destination profile at migration time. Rehearse interruption, legacy-writer exclusion and empty-profile reads on a copy before any real cutover. |
| Implementation and review scope | Astra implements steps 7–10 using fake CLIs and reviews findings against the contracts. The requested reviewer allowance is six AGY calls on sanitized specifications, minimal relevant diff excerpts and synthetic test cases. Opus Medium reviews steps 7, 8 and 10. Neon High reviews steps 8, 9 and 10. Exclude real PDFs, profile or run data, credentials, user identifiers and local paths from review inputs. Product-provider calls and benchmarks require separate authorization. |

| Step | Work and evidence required to exit |
|---|---|
| 7 · Profiles and migration | Implement ownership from the profile picker through library, service and storage reads. Exercise two independent histories, settings copy and legacy migration on a copy. Verify counts, byte digests, interruption, retry and rollback. Opus reviews the ownership and retention diff. |
| 8 · Batch and bibliography | Implement catalog search and direct import, same-batch parent selection, explicit field scope, revision display and atomic submission. Verify abandoned review, concurrent requests, lost response and intentional relink on the filesystem and SQLite. Opus reviews isolation. Neon tests dependency and failure cases. |
| 9 · Scheduler and UI | Implement the owner-bound execution contract, usage reservations, limit choices, quota holds, cross-profile pause navigation and independently clickable launcher notices. Exercise two profiles and fake routes across concurrent dispatch, midnight, switching and the batch lock. Neon reviews state transitions. |
| 10 · Integration and acceptance | Run Go vet and the race suite, TypeScript checks, the frontend build, Chrome loop and isolated macOS dev/release packaging checks. Opus compares the diff with approved policy. Neon checks remaining coverage. Fix material failures, repeat affected checks, then ask the user to exercise two profiles, independent judgments on one PDF, batch abandonment and a run switch in the dev app. |

Record each review finding, evidence and disposition. Report a missing reviewer or blocked test explicitly. The approved plan covers only the agreed Dashboard and native controls. Broad redesign, profile bins, real provider tests and production migration remain separate. Consult the user before commit or push.

#### Implementation verification

Steps 7–9 are implemented in the working tree. Step 10 includes these checks on isolated data.

| Path | Evidence |
|---|---|
| Migration | A backend built from the pre-profile commit created a disposable library. After migration, the old executable failed to start against both roots, with the new app running and after it exited. The retired and active files retained their post-shutdown hashes. A second profile could search the catalog and had an empty library. SQLite fixtures exercise cutover retry, rollback, changed approvals and post-cutover writes. |
| Library and batch | Workspace tests cover separate row identities for identical bytes, a link preceding its same-batch parent, concurrent replay, conflicting decisions, private filename aliases, field-specific Global precedence and last unlink. The Chrome test discards an open batch, registers a PDF, switches during its run, links its original and verifies that the second profile cannot open the first profile's review. |
| Dispatch | Race tests exercise concurrent final grants, hard-limit changes, local midnight and owner-bound quota trials. The fake CLI emits an explicit quota error in a Chrome test. Two pending calls resume under the original approval after one authorized recovery succeeds. |
| UI and packaging | The Chrome loop exercises both attention links with pending CLI changes and review items. The isolated dev bundle ran three fake calls and reached a no-majority item. The native quit check covered cancel, background and stop. The release manifest and bundle exclude the fake route. Both ad-hoc signatures passed verification. |

**Independent reviews.** Six separate AGY calls used sanitized excerpts and synthetic cases.

| Stage and reviewer | Disposition |
|---|---|
| 7 · Claude Opus 5.5 Medium | Accepted checks for invalid identifiers and interruption at the legacy fence. The active and retired databases are separate. The trigger applies to the retired database. The rollback manifest covers files and the database, including later judgments. |
| 8 · Claude Opus 5.5 Medium | Bound filename aliases to their profile, and read effective title and journal in a single SQLite snapshot. Replay tests confirm that changed payloads cannot reuse a receipt. |
| 8 · Gemini 4 Neon High | Added a consumed-batch check and conflicting-role validation. Registration already resolves new parents before links. Distinct logical registrations can refer to one retained source only after explicit user choices. |
| 9 · Gemini 4 Neon High | Checked the effective CLI and immutable owner at dispatch. A proven spawn failure releases capacity. An ambiguous start holds capacity for its assigned period. A second exhaustion invalidates earlier recovery authority. |
| 10 · Claude Opus 5.5 Medium | Verified the legacy owner mapping and scoped command checks, and moved the preview identity check ahead of confirmation replay. Filename fallback is used for the title. Journal uses an explicit unknown value. |
| 10 · Gemini 4 Neon High | Added joined fake quota, both-link Chrome and old executable checks. Native pointer clicks and real provider recovery still have separate evidence requirements. |

**User acceptance.** In the dev build, use two user-named profiles. Register and link the same original, compare independent judgments, abandon a batch and switch profiles while a run continues. Click the applicable notices in the native panel. Record user acceptance separately from automated results.

#### Step 6 adversarial review

Five independent Claude Opus 5.5 Medium calls reviewed the five policy rows on December 13. Each reviewer response recommended amendment. The calls used written briefs. The maintainer compared the responses against the implementation and existing contracts. The five design calls precede the six implementation reviews.

| Review | Maintainer disposition |
|---|---|
| Last unlink | Adopted the purge/relink race case and committed-entry distinction. Owner-filtered reads were already specified. Kept durable file publication before the SQLite visibility transaction. A SQLite rollback alone cannot undo a filesystem rename. |
| Revisions | Adopted commit order and freshness checks for the effective fields in the preview. A paper-and-field order suffices for the suggested commit sequencing. Keep internal order private and retain the existing explicit deletion policy for older revisions. |
| Settings and usage | Adopted an explicit period boundary and bounded uncertain reservations. Applied the current allowance at the final dispatch grant so an early queue reservation cannot spend yesterday's capacity after midnight. Process identity alone does not establish provider consumption. |
| Provider quota | Adopted one durable, owner-bound attempt per shared hold generation and a defined inconclusive outcome. A stale signal, an estimated reset time or an app restart cannot authorize another dispatch. Live provider capabilities remain unverified. |
| Migration | Adopted a legacy-writer test and owner-scoped checks on normal and legacy read paths. A synthetic fixture demonstrated that a higher migration row alone does not stop this v4 scheduler writing. Keep lease evidence and reconcile uncertain attempts under the existing recovery contract. |

## User decisions — 2026-12-12

This checkpoint supersedes earlier proposals within the scope below.

| Area | Current decision and remaining scope |
|---|---|
| H-01 · Voting | When the approved override reaches the query-1 fallback and query 1 has no usable candidate, automatically select the first usable candidate in original call order. Preserve the fallback warning, provenance, failure disclosure, explicit human choice, and the no-candidate path. [Failure boundary](design-status.md#failure-boundary-for-the-override-route--2026-12-12): usable candidates at most half of the planned calls is an overall failed outcome; the override route then requires a user decision. [Equivalence](design-status.md#candidate-equivalence-near-match-review-and-judgment-log--2026-12-12): exact matches count automatically; a near-match at or above the review threshold (initially 99.80%) needs a user `same` judgment every time, logged for threshold calibration. The December 13 decision excludes earlier runs from later votes. |
| H-02 · Recovery and deletion | Decided 2026-12-13: offered continuation, pointer rollback, trash then permanent deletion, Time Machine backup. See [design status](design-status.md#user-decisions-on-open-items--2026-12-13). |
| H-03 · Platform | Target and test the user's current Mac: macOS 27.2.1, Apple M5 Pro (arm64). Other OS and CPU configurations are outside the current test scope. Supported browser: Chrome. A terminal command starts the app and opens Chrome during development; add a `.app` launcher for distribution. When processing runs, quit always asks with no preselected choice: Stop and quit (orderly, with Force quit now if it takes long), Keep running in background, or Don't quit, on every path; logout, restart and shutdown stop in order without asking. A small native launcher adds a menu bar and Dock spine panel; the original implementation opens the Dashboard in Chrome. The December 17 target also includes a full native window ([quit route](design-status.md#quit-route-and-spine-panel--2026-12-12)). The update method remains open. See the [decision record](design-status.md#platform-and-execution-defaults--2026-12-12). |
| H-04 · Screens | Follow the [frontend decisions](design-status.md#frontend-and-launcher-decisions) and [design language](design-language.md) within V2.3. |
| H-05 · Execution | Use local Bash terminal commands `claude`, `codex` and `agy`. Exclude direct model-provider API integration from the current design. Apply the [account and quota policy](system-design/local-runtime-spec.md#h-05-account-and-quota-policy): CLI-owned credentials, change detection before dispatch, per-CLI call limits within a user profile, and a hold on new calls after quota exhaustion. Since 2026-12-13, "account" means a [user profile](design-status.md#user-profile-account--2026-12-13), identity confirmation for CLIs that cannot expose identity was removed, and a detected CLI change pauses the affected calls until the user continues or cancels (decision A). Defaults: CLI `codex`; pinned per-CLI models `gpt-6.3-astra` (`codex`, effort `medium`), `claude-sonnet-5-5` (`claude`, effort `medium`) and `gemini-4-neon-medium` (`agy`) (`codex` [changed on 2026-12-20](design-status.md#whole-paper-call-default-for-codex--2026-12-20)); concurrency 1, no automatic wait limit with repeated notifications, and daily per-account accounting reset at local midnight ([decision record](design-status.md#platform-and-execution-defaults--2026-12-12)). Notification timing and the per-account call-limit value wait for the user's choice among EV-07 candidates; wall time is recorded as `call-timing/v1`. CLI capabilities require verification. See [issue #16](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/16). |
| H-06 · Encryption | The December 13 [OS protection decision](design-status.md#user-decisions-on-open-items--2026-12-13) supersedes the earlier deferral. |

### Implementation progress — 2026-12-12

Implementation work runs on branch `implementation-v-1-2`; `big-pic-design` stays the design baseline. The first feature is the [override vote resolution package](design-status.md#first-implementation-override-vote-resolution--2026-12-12) `internal/review/vote`. The approved [evidence run](design-status.md#evidence-run-ev-01ev-07--2026-12-12) used 52 of 60 provider calls; every EV gate is now Partially observed, not closed. Further provider calls need new authorization.

Open after the evidence run:

- **Quit route (H-03):** decided on 2026-12-12 after a decision prototype (commit `d8777a9`; removed on 2026-12-12, recover it from Git history); see the [decision record](design-status.md#quit-route-and-spine-panel--2026-12-12). Open: logout-path and notification verification, signing effects, and product integration.
- **H-05 values:** the first long-call notice is Confirmed at 120 s (2026-12-12). The per-account daily limit is still open; EV-07 showed no quota signal at 18 calls per CLI.
- **Toolchain:** done. The user upgraded Go to 1.27.5; `govulncheck ./...` then found no vulnerabilities and `go test ./... -race` passed.
- **Evidence gaps:** power loss, signing and notarization, accessibility, more papers, spot-check of agent-annotated ground truth, H-01 cross-run eligibility.

## Next-session handoff — 2026-12-12

Historical snapshot. The [current handoff](#current-handoff) supersedes the following dated work sequences.

Superseded by the [2026-12-13 handoff](#next-session-handoff--2026-12-13); kept as a record.

- **State:** branch `implementation-v-1-2`, local commits only, not pushed. The evidence run, the Go 1.27.5 upgrade, and the quit route decision are recorded in [design status](design-status.md#evidence-run-ev-01ev-07--2026-12-12).
- **Done:** [launcher integration](design-status.md#launcher-integration--2026-12-12) of the quit route. Next candidates (need authorization): a real scheduler behind `lifecycle.Work`, H-05 values, signing. Open: write the H-01 judgments to the judgment log once a write path exists.
- **Decided 2026-12-13:** [H-05 daily-limit modes, onboarding, H-01, naming direction, handoff direction](design-status.md#user-decisions-on-open-items--2026-12-13). **Waiting:** (H-02 and H-06 decided); #15 full naming rule (layout recorded); final handoff package.
- **Unverified:** logout path, notifications in a signed app, power loss, signing and notarization, accessibility, more papers.

## Next-session handoff — 2026-11-16

The dated November checkpoints below record decisions as of their respective dates. For current decision status, see the [December checkpoint](#user-decisions--2026-12-12).

At the user's request, begin the next project session by showing these two clickable links:

- [Application data flow and wireframe V2.3](diagrams/app-data-flow-v2.3.html)
- [Detailed review, override, and termination flow](diagrams/review-workflow.html)

V2.3 is the final frontend planning baseline for this stage. It includes the responsibilities and accepted transitions of Review workspace, Final confirmation, and Review summary. Detailed screen work remains paused. The user then delegated full system-design review and justified engineering refinement, now recorded as [draft 0.2](system-design/README.md). Continue with its five authority statuses, human decisions, and empirical gates. V2.2 was committed in `4e6e21c`, V2.3 frontend documents in `8689f8f`, and the first system-design draft in `1b725d3`. The current review revision is separate work; no push has been requested.

## System-design review — 2026-11-17

Status: the delegated [draft 0.2 review](system-design/README.md) adopts the eight core engineering decisions as LLM-Confirmed and supplies LLM-Proposed candidates for formerly unanswered runtime details. [R-01–R-22](system-design/review-improvements.md) records the improvement list and outcomes. [Shared contracts](system-design/contracts.md) specify data, approval, response, and notification boundaries. These statuses do not claim implementation or verification.

| Remaining human area | Current review target |
|---|---|
| H-01: voting/fallback | Review run-scoped eligibility, the LLM-Proposed conservative item-equivalence profile, and missing-query-1 automatic fallback. Equivalence acceptance remains a human boundary; its source fixtures remain EV-02. Preserve the accepted planned-call denominator and explicit human selection. |
| H-02: recovery/deletion | Review explicit continuation versus revised approval, dependent deletion, and backup/restore consequences. No silent cascade or rollback. |
| H-03: support and lifecycle preferences | Browser, start method and quit behavior were decided on 2026-12-12. Review the update method after the distribution form is chosen. |
| H-04: screen detail | Review controls, modal choice, warning density and summary wording when actual screen design resumes. V2.3 remains the information baseline. |
| H-05: user/account defaults | Route, model, effort, concurrency, wait behavior and accounting period were decided on 2026-12-12. Review the notification timing and per-account call-limit value after EV-07 measurement. |
| H-06: encryption | Define the protected threat and key-recovery expectations before choosing app-managed encryption. |

Empirical gates remain Unresolved: EV-01 CLI profiles/isolation/delivery/cancellation; EV-02 extraction/coordinates/fidelity; EV-03 DB/driver/build/migration; EV-04 files/crash/backup/deletion; EV-05 browser auth/rendering/multi-tab/SSE; EV-06 packaging/support; EV-07 measured resources/account usage. The [index](system-design/README.md) owns the full gate definitions. Do not reopen selected engineering contracts merely because their tests have not been implemented. Do not claim a gate passed merely because its design is LLM-Confirmed.

The next design review should address H-01 with concrete scenarios, then H-02 and H-06 where user consequences affect the storage/recovery design. Technical implementation experiments and model evaluations remain separate authorized work. The user's Go preference is tentative; the selected Go engineering baseline is LLM-Confirmed rather than final user confirmation.

<a id="system-design-draft-01--2026-11-16"></a>
<a id="system-design-preparation--2026-11-16"></a>
The former preparation and draft 0.1 sections are superseded by this review. Their record is retained in Git history and the decision record. No previous product approval is widened by this reorganization.

## Current follow-up — 2026-11-16

Read the [accepted review decisions](design-status.md#follow-up-figure-override-decision-time-metadata-and-provenance--2026-11-16). Explicit override after warning may proceed even with unreviewed figures; preserve their unreviewed status. Record time and contemporaneous settings, and initially retain comprehensive relevant process provenance. The user selected the initial placement: a provenance summary and references in the result document, with full history in separate files within the paper workspace. Item-by-item inspection accumulates responses. Yes proceeds to Apply; No returns to the Review workspace with prior selections still selected. The metadata/reference, freeze, write-protection and transaction details were open at this checkpoint. Draft 0.2 now specifies them as LLM-Confirmed contracts with separate empirical gates.

The [review-policy answers](design-status.md#review-policy-clarifications--2026-11-16) establish that rejection leaves the affected item unresolved. Users can approve an unchanged result at the relevant review stage. The completion view must expose review information, including human review, override, and unresolved items. When no candidate exists, the user decides whether to proceed with disclosed missing content, provide input, or request an approved rerun. Exact controls and aggregate completion remain design work.

Strict majority must exceed one half of the planned calls in the compared run; missing outputs stay in that denominator. A / A / missing / missing / missing is 2/5, not 2/2. Treat this scenario as an overall failed outcome and disclose the two available and three missing outputs. Preserve the available candidates and let the user inspect the original screenshot and select A despite its 2/5 agreement. Record human selection separately from agreement and the failed outcome. The user may instead provide input or request an approved rerun. Cross-run voting scope and the unavailable-query-1 fallback remain open. No model execution is authorized.

These requirements are consolidated in the V2.3 frontend baseline. Detailed screen design is paused. Draft 0.2 now selects scoped freeze/write-protection and recovery contracts as LLM-Confirmed engineering decisions, with empirical gates retained. Cross-run voting policy and aggregate UI wording still need human review.

### What needs a decision, a design draft, or a visual review

The distinctions below remain valid, but their frontend tasks are deferred beyond the V2.3 baseline until actual screen design. They are not the immediate next-work order.

| Work type | Next work |
|---|---|
| User policy decision still needed | Review a concrete unavailable-query-1 fallback proposal and cross-run voting scope. Review user-visible recovery consequences once concrete failure scenarios are drafted. Do not reopen the accepted denominator, explicit selection despite 2/5 agreement, rejection, unchanged-result approval, or missing-candidate decision authority. |
| Design work that can proceed | Specify item responses, retained selections, the final Yes/No gate, failure disclosure with source-screenshot comparison and candidate choice, missing-content controls, and the review-summary draft. Propose IDs/revisions, approval snapshots, provenance references, write protection, and recovery behavior within the accepted requirements. These are design artifacts, not product implementation. |
| Review after an artifact exists | Inspect navigation, source/candidate comparison, selection continuity, partial-selection/reject controls, summary detail, and warning clarity in wireframes. Review the effects of technical recovery proposals using concrete interruption and partial-write scenarios. |

## Resume checkpoint on 2026-11-15

Start with the [current visual checkpoint](#current-visual-checkpoint--2026-11-15) and review-to-final-confirmation wireframes. Read [the conversation handoff](design-status.md#resume-here-conversation-handoff-on-2026-11-15) before continuing. It consolidates the accepted requirements and distinguishes them from unapproved proposals. The last six-stage workflow explanation was NOT finally approved by the user. Earlier individual decisions remain valid.

The [preserved six-stage proposal](design-status.md#preserved-six-stage-workflow-proposal-for-the-next-review) includes the step-by-step behavior, proposed state sketch, unapproved branches, and an opening review question for the next conversation. It was retained at the user's request without promoting it to an approved design.

The 2026-11-16 clarification accepts Yes at final confirmation as the route to Apply, and No as a return to the Review workspace with selections retained. Users can also approve an unchanged result at the relevant review stage. A separate `Finish review` control, change-set freeze timing, aggregate no-change completion, and exact write-protection/failure mechanisms remain proposals. Proceeding with pending items is now permitted as an explicit, non-recommended override; resolving all pending items before finalization remains the default. See the [follow-up decision](design-status.md#follow-up-decision-pending-override-and-deferred-workflow-approval). Rerun during review is already supported by the accepted requirements; it does not unlock the document or automatically apply new candidates. Do not treat the six-stage explanation as an accepted state machine.

This tracker and design-status.md are the current local record. Issue comments #1–13 were published and #15 was created; obsolete local drafts have since been removed. Issue bodies #3/#5/#8/#9 were also updated and verified during cleanup; all remain open. Historical comments are retained as history, not competing task lists. Documentation only; implementation and model evaluation remain outside the authorized scope.

## Purpose and use

This document separates user choices and intended product behavior from remaining design decisions for `Paper-EaTER-PANnel`. Read it with [Design status](design-status.md) and the [development README](../readme-dev-v0.1.md).

The product must provide defaults and let users change supported settings. Model selection and combinations, execution count, concurrency, conflict-resolution policy, and all three deliverable modes are established user choices. The 1/3/5 total-call choices and per-call CLI/model controls are established. Initial defaults, other limits, compatibility constraints, and implementation mechanisms still need design. A user's choice for a task is not an unresolved product design decision.

A GUI is required to help users understand these variables, available choices, and the effects of combinations. It must support informed, active use of defaults and settings. Screen implementation is not limited to static HTML or a specific language or framework. React, TypeScript, and other suitable technologies may be used. Frontend technology and execution-layer technology can be selected separately.

The table does not define an implementation schedule, schema, interface, or evaluation protocol. Intended behavior is not a claim of completed implementation. Internal architecture, security policies, and acceptance criteria are not automatically user settings. The user can change the order and priority of the remaining design discussions. No previous project's architecture or evaluation boundary is a requirement here.

## User choices and design work

The [confirmed decisions](design-status.md#decisions-confirmed-on-2026-11-14) are the decision record for the current discussion. Do not reopen the local macOS browser app, English UI, both CLI routes, equal human/LLM consumer priority, manual downstream handoff, source-preserving documentation, user-confirmed review changes, or local storage with permitted selected-model input transmission as unanswered questions.

The [follow-up clarifications](design-status.md#follow-up-clarifications-on-the-eleven-design-topics) record the latest answers and supersede earlier assumptions about first-version web retrieval and unrestricted layout reflow.

The full product retains three deliverable modes. The first version focuses on PDF documentation and optional in-app review conversation, not a complete specification of every future reading task. Existing PDF text must be reused; OCR need and implementation remain to be investigated. LibreChat and assistant-ui are the only current UI comparison candidates. Multilingual UI is deferred; RAG search remains a possible later extension.

## Pending rerun controls

**Superseded on 2026-12-20.** Partial reruns are removed and the 3 and 5 votes are suspended. See the [standard parser pipeline](design-status.md#standard-parser-pipeline--2026-12-20). The text below records the earlier design.

Confirmed: pending review offers partial rerun and whole-paper rerun, a fresh 1/3/5 total-call selection, and per-call CLI/model configuration. An app-proposed scope and CLI/model configuration, reviewed and approved by the user before execution, is another optional route. Users can also configure reruns directly. Scope, call count, and configuration route are separate choices, not mutually exclusive actions. See the [decision record](design-status.md#pending-rerun-options-clarified-on-2026-11-14).

Confirmed scope selection: offer page-range and document-element selection. Use a pending item to propose an appropriate scope; it is not a competing scope unit. Users can accept or modify the proposal, or select a scope directly without requesting a proposal. The UI must support visual comparison of candidate scopes and the source content each includes, for both recommended and directly selected scopes.

Confirmed handling of user edits: when the rerun scope overlaps user-edited content, show that overlap and offer a per-execution choice to include the edited portions for comparison or exclude them from processing. Default to inclusion while preserving the current edited document and retaining new outputs separately. Only selected changes confirmed with Apply update the document. If portions are excluded, show the effective processing scope, including exclusions from a whole-paper selection.

Remaining design: additional scope units, recommendation rules, source mapping, detailed visual comparison and partial-selection interaction, additional pending actions, other defaults, and detailed alignment and change proposals for rerun outputs. Confirmed retention policy: preserve previous execution results until the user manually deletes them; no automatic cleanup by age, execution count, or storage usage. Detailed deletion controls and handling of linked assets remain open. Execution approval is separate from Apply for document changes. Automatic extra calls without approval are not authorized by this decision; any future allowance remains open.

## Internal representation baseline

The [common internal representation](design-status.md#accepted-internal-representation) is accepted: section hierarchy and paragraph-level viewing, content elements, source mapping, relationships, uncertainty, and provenance. Body text retains section and paragraph structure. Source-region correspondence supports output alignment; uncertain correspondence is pending. Future conceptual changes require a design update. Draft 0.2 selects minimum entity fields, identities, references, and serialization contracts as LLM-Confirmed in [shared contracts](system-design/contracts.md). The coordinate profile remains LLM-Proposed; full schema implementation, alignment algorithms, and source-fidelity evidence remain EV-02/EV-03/EV-05. Export packaging remains deferred.

## Comparison and mandatory figure review

Confirmed: compare structure first, then content within aligned elements, including sentences and characters within paragraphs. Provenance describes generation metadata; CLI/model differences alone are not content disagreements. Normal review requires human inspection of every figure's identity, completeness, and caption association, regardless of automated agreement. The 2026-11-16 decision permits proceeding after explicit override and warning while retaining unreviewed status. Awaiting figure review is pending and must not block processing; distinguish it from a detected discrepancy in the UI.

Confirmed: users may approve an unchanged result at the relevant review stage. Rejection leaves the affected item unresolved. Remaining design: alignment and comparison rules, visual figure/source comparison, exact approval controls, and aggregation of review status. Corrections retain the Apply requirement. Mandatory human review of every table or equation has not been established.

## Structured result approval interface

Confirmed: users select a result and inspect its internal structured output and all items subject to approval. The scope includes extracted paper title, content and structure, source mapping, relationships, uncertainty, execution provenance, citation information, and proposed output file/folder names or renames where present. Make approval scope and changes inspectable; do not limit the interface to figure/caption previews. Distinguish bibliographic metadata, execution metadata, and filesystem proposals. Normal review requires figure inspection; explicit override after warning may proceed while preserving unreviewed status.

Remaining design: navigation of the structured result, citation formats, detailed naming validation, and controls for approval granularity. Content changes and file/folder renames require joint approval. The [snapshot-bound Apply phases](system-design/architecture.md#apply-phases-and-protection-release) are LLM-Confirmed; destructive repair/rollback choices remain H-02 and crash behavior remains unverified under EV-04. Raw JSON display and a particular screen layout remain H-04. Visibility of all approval targets does not imply a separate mandatory approval for every element.

## Naming and workspace layout

Confirmed filename stem: `<년도>__<저널>__<약칭>__<타이틀>__<기타 사항>`. The title is the first section in result inspection; bibliographic information also supplies naming fields. Confirmed abbreviation precedence: use the paper-stated method/tool/database or similar resource name, preserving original spelling; if absent, use the user-defined short identifier; if neither exists, the app proposes an identifier for user review. Distinguish app proposals from source-derived names. Remaining details include selection among multiple eligible resource names, missing/optional values, filename validation, and collision-counter allocation/application-time checks. The collision suffix and reviewed shortening policy are accepted. The user requested a concrete local directory and extension proposal, including proposed/approved-change metadata that people can understand. See the [proposal and decision record](design-status.md#naming-convention-and-proposed-workspace-structure). Local layout and file formats are accepted below; their detailed fields remain open, and downstream export packaging remains deferred. The user accepted the source/runs/current/review layout and proposed file formats as the current baseline. This includes section Markdown files with addressable paragraphs, separate figure/table/equation assets, structured document and bibliographic metadata, BibTeX generated from confirmed metadata, and machine-readable approval events with a human-readable summary. Approval and successful application are distinct records. Remaining work concerns precise fields and implementation mechanisms, not whether to adopt this baseline.

## Publication year and DOI

Confirmed: the filename year is the publication year in the official citation information for the input version; for a preprint, use that input version's release year. If unavailable, use unknown-year and request user confirmation. The approval interface shows the year and its source evidence and permits correction. PDF creation/download dates are not substitutes. DOI belongs in bibliographic metadata when available, with source evidence; it does not add a filename field. Detailed DOI validation and handling of identifiers for related versions remain design work.

## Journal filename field and mapping table

Confirmed: use a mapped journal abbreviation only if config/journal-abbreviations.json contains a matching entry; otherwise use the full journal name. The mapping file exists as an empty JSON object, so no abbreviations currently match. Replace spaces in the filename journal field with hyphens; preserve the original full name in bibliographic metadata. Use the input repository name for preprints, or unknown-journal with user confirmation if unidentified. The method/tool/database abbreviation field remains distinct. Detailed matching normalization and future mapping-table maintenance remain to be designed. No automatic abbreviation generation is selected.

## Full-title conversion and documentation upkeep

Confirmed: full input-version title, original case/numbers/notation, spaces replaced with hyphens, and the original title preserved in metadata. No automatic truncation or summarization. Conversions require user confirmation of the original and proposed name; unsupported notation and length-limit cases require reviewed fallback proposals. Preserve Greek letters and subscripts/superscripts where representable; no silent transliteration, flattening, or compatibility normalization. Source-rendered notation must remain inspectable when plain Unicode cannot express it faithfully. See the [decision record](design-status.md#full-title-filename-conversion) and config/filename-title-mapping.json. Candidate character replacements are explicitly proposals, not yet approved conversion rules.

Remaining naming design: replacement vocabulary, target-filesystem validation, collision-counter allocation/application-time checks, detailed topic-suffix vocabulary and unavailable-topic handling, multiple abbreviation candidates, and mapping-table versioning. The -v<n> collision suffix and terminal shortend-file marker are accepted. Maintain the existing design documents against conversation decisions; no separate feature-list document is requested.

## Technical refinement draft now available

The [technical refinement draft](design-status.md#technical-refinement-draft-naming-revisions-comparison-and-review) supplies concrete proposals for Unicode/filename handling, mapping versions, collision/length validation, stable IDs and immutable revisions, approval scope and stale-result checks, structural alignment, content comparison, figure coverage, and UI/state separation. It also defines the investigation boundaries for CLI adapters, security, and acceptance examples.

That earlier draft records proposals at its dated checkpoint. Draft 0.2 now selects identities, revision-bound approval, source/proposed/approved/actual naming records, and scoped publication mechanisms as LLM-Confirmed in [shared contracts](system-design/contracts.md) and [architecture](system-design/architecture.md). Naming conversion retains the accepted user-confirmation requirement. The mapping JSON carries proposed categories, ordering, approval fields, and design examples; it is not an executable converter. Remaining backlog includes detailed portability validation, name-token vocabulary (name-first/code-point-second precedence is Confirmed), topic-suffix rules, and screen-level approval controls. CLI and security enforcement remain EV-01/EV-05; destructive recovery choices remain H-02. Downstream export remains deferred.

## Confirmed fallback precedence

When filename conversion is required, use character-name notation first (for example `[solidus]`), and explicit Unicode code-point notation such as `[U+002F]` if a reliable name representation is unavailable. If neither name nor code point is identifiable, use a numbered placeholder such as `[unknown-symbol-01]`. The computer selects the appropriate fallback level and constructs the complete proposed filename automatically. The user reviews and confirms the final proposal before application, regardless of which fallback levels were used. Do not request separate approval at each fallback step or for each individual character. Show all conversions and their levels within the final proposal. Preserve the original title and link placeholders to source location/image metadata; approval of a filename does not resolve uncertainty about the scientific content. Numbering scope and revision stability remain to be designed. Preserve directly representable scientific notation; unknown glyphs must not receive invented code points. The mapping file records this accepted precedence with proposed labels and code-point alternatives. Exact vocabulary formatting and unavailable-name conditions remain detailed design; the conservative portability policy is selected. Include cross-environment filename risks as conversion triggers and validate the actual destination. Detailed platform coverage and validation rules remain open; no ASCII-only conversion or universal compatibility guarantee is implied.

## Concise subject suffix

Confirmed: the filename uses `__` before the other-details suffix. An LLM proposes a very short subject/category descriptor at the specificity of the paper's provided keywords, grounded in the source. For general papers, use the subject alone; append preprint/review information after it only where applicable. Treat preprint status and review article type separately. Users can enter/edit identifying information, and the app can propose version/collision disambiguation when needed. Review and approve the complete filename; do not insert runtime or approval metadata automatically. An empty entry should receive a subject proposal, not automatic omission. No universal `v` fallback is established. Remaining design: exact vocabulary, missing-keyword handling, unavailable-subject representation, and justified length constraints. Preserve source keywords separately from the generated label.

## Collision suffix

Confirmed: use `-v<n>` at the end of the other-details field to disambiguate colliding filenames, without shortening the full title or overwriting an existing result. The computer proposes a candidate and the user confirms the complete final filename. Treat the collision counter separately from the input paper's publication/preprint version and execution revisions. Starting number, allocation scope, existing-version-token handling, and application-time collision checks remain detailed design.

## Shortening exception

Confirmed: when length constraints require shortening, propose a sufficiently shortened name and put the exact literal `shortend-file` last within the existing other-details field (not a separate field), before the extension and after any collision suffix (for example `...__topic-v2-shortend-file.pdf`). Include the marker, extension, collision suffix, and actual directory path in validation. The user reviews and approves the complete proposed result; no silent truncation. Preserve the original full title and record the approved name and exception reason in metadata. Detailed shortening strategy and numeric headroom remain open; do not invent a universal limit.

## Change-set approval

Confirmed: select candidates per paragraph, figure, table, and bibliographic field, including selections from different calls. Assemble them into a visible change set for final approval and Apply. Show related elements such as figure/caption together for review. Selection alone neither approves nor applies changes. Inspect items one at a time and accumulate responses. Yes at final confirmation approves the displayed set for Apply; No returns to review with selections retained. Rejection leaves the affected item unresolved; No is not rejection. Draft 0.2 selects immutable approval, freshness checks, and scoped publication/protection phases as LLM-Confirmed. Dependency detection and enforcement need EV-02/EV-04; necessary linked-change grouping retains its provisional qualification. Subset/reject-all controls remain H-04, and destructive recovery choices remain H-02.

## Single instance and active-review protection

Confirmed: only one application instance runs at a time; it may execute parallel papers/calls and CLI subprocesses internally. While a document is being reviewed, proposals can still be generated and shown, but Apply to that document is blocked. Preserve the current document and keep candidate outputs separate; other work continues. Application write paths must enforce the block, including app-mediated agent writes, rather than relying on a disabled UI button alone.

The [architecture](system-design/architecture.md#review-concurrency-and-approval-freshness) selects single-backend ownership, per-paper mutation gates, multi-tab version conflicts, and external-fingerprint checks as LLM-Confirmed. The Yes/No approval route and retention of selections on No remain Confirmed. Enforcement under external edits, crashes, and multiple tabs remains EV-04/EV-05. A stale-revision check does not authorize an update during review; only the approved scope gains the Apply write capability. Destructive recovery and user-facing conflict controls remain H-02/H-04.

## Pending override: confirmed behavior and remaining detail

Default: resolve every pending item before finalization. Users may explicitly override this default after confirmation that pending regions remain. For an unselected pending item, choose a strict-majority result (more than half; e.g. 2/3 or 3/5) and show which result is selected and why in a popup-style notification. Without a strict majority, choose query 1 by original query order and warn that the choice is arbitrary. This does not replace explicit user selections or authorize automatic finalization during ordinary processing.

The [decision record](design-status.md#follow-up-decision-pending-override-and-deferred-workflow-approval) preserves the accepted override rules. If the approved override reaches the query-1 fallback and query 1 is unavailable, select the first usable candidate in original call order. Candidate equivalence and cross-run voting remain open under H-01; notification/confirmation layout and aggregate wording remain H-04. Draft 0.2 selects independent override facts and provenance references as LLM-Confirmed contracts. Missing outputs remain in the planned-call denominator. In A / A / missing / missing / missing, disclose the overall failed outcome and let the user choose after inspecting the original screenshot; explicit selection of A is valid at 2/5 agreement. Do not substitute a silent fallback. Override may also bypass figure inspection after warning, without representing it as completed human review. The Yes/No gate is Confirmed; scoped freeze/write-protection mechanisms are LLM-Confirmed with EV-04/EV-05 evidence outstanding. When screen design resumes, H-04 must distinguish partial application and finalization with fallback-selected content.

## Joint approval, completion, and clarification checkpoint

Confirmed: content changes and file/folder renames are approved together, with both visible in final approval. Processing, review, and Apply each have their own completion state; normal final completion requires all three. Users may approve an unchanged result at the relevant review stage. Record the time and settings in effect for decisions/outcomes. Explicit override can proceed with unreviewed figures. Show human-reviewed, overridden, unreviewed, and unresolved scope without implying inspection where none occurred. Initially retain comprehensive relevant provenance, with a document summary and references to separate full-history files. Draft 0.2 selects independent review facts, durable no-change outcomes, and event/payload references as LLM-Confirmed in [shared contracts](system-design/contracts.md#independent-review-facts-and-eligibility). Processing completion is not processing success; retain the accepted 2/5 failure after human selection. Summary wording/layout remain H-04; exact implementation and recovery evidence remain EV-03/EV-04/EV-05.

The user originally requested concrete interruption/resumption scenarios before choosing selection-persistence and document-protection behavior. Selections remain retained on No returning from final confirmation to the Review workspace. The later delegation permits the LLM-Confirmed durable-response and protected-recovery contracts in [architecture](system-design/architecture.md); restart behavior remains unverified under EV-04. Destructive repair and continuation choices remain H-02, and default close/quit behavior remains H-03. The termination decision below supplies the accepted close/exit options. Linked changes remain provisionally grouped only when separate application would make content or relationships inconsistent, with visible reasons and user confirmation; this is not a universal bundling rule. See the [decision record](design-status.md#follow-up-decision-joint-approval-and-completion-levels).

## Help and termination requirements

Confirmed: add a `<?>` help icon beside pending-override notification/confirmation, with a concise explanation and compact diagram of the whole override process. Keep the required selection notification and arbitrary-fallback warning.

Confirmed: provide one-stop termination choices, informing users that closing the interface does not necessarily stop processing: continue in background; force termination without background processing; or wait for recoverable-state preparation and orderly exit. Draft 0.2 selects dispatch fencing, observed shutdown outcomes, durable checkpoints, and protected recovery as LLM-Confirmed mechanisms. Exact signal/timing profiles are LLM-Proposed and need EV-01/EV-04/EV-07. Defaults and close/quit triggers remain H-03/H-05; destructive recovery choices remain H-02. The choice model alone does not establish a recovery guarantee.

Provisionally accepted: group necessary linked changes when separate application would break content/relationship consistency; show grouping reasons and included items for user confirmation. See the [2026-11-15 decision record](design-status.md#follow-up-decision-override-help-termination-choices-and-provisional-dependencies).

The V2.3 frontend baseline includes the accepted Yes/No gate, override/help, joint content/rename approval, separate completion levels, and termination choices. Detailed screen work is deferred until actual screen design. The system-design draft now marks scoped freeze/write-protection and Apply mechanisms LLM-Confirmed, with recovery evidence still incomplete. The termination choices alone do not settle these mechanisms.

## Current checkpoint

The user delegated system-design refinement. Draft 0.2 selects scoped engineering contracts as LLM-Confirmed and keeps concrete candidates, human decisions, and empirical gates separate under the [five-state contract](system-design/README.md#five-statuses-and-separate-evidence). Documentation is authorized; product implementation and model evaluation remain excluded.

- **Deferred product/screen work:** direct PDF region drawing, output packaging/source-navigation precision, multilingual UI, and detailed screen controls. Web retrieval and RAG remain later possibilities. Earlier cancellation/recovery deferral does not erase the delegated engineering protocols; unresolved user consequences remain H-02/H-03/H-05.
- **Updated decision status.** The [system design overview](system-design/README.md) distinguishes the December decisions from remaining implementation and evidence gaps.
- **Engineering follow-up:** refine LLM-Proposed extraction, coordinate, driver, CLI-profile, packaging, and resource candidates. Specify remaining element-schema and alignment details, then obtain EV-01–EV-07 evidence in separately authorized implementation/verification work. Existing contracts do not require renewed approval merely because their implementation is unverified.
- **Selection requirements now confirmed:** page-range and document-element selection, app recommendations based on pending items, independent direct selection, and visual comparison of candidate scopes. Direct PDF region drawing remains deferred. Recommendation rules and detailed controls still need design; recommendations must not silently become approved execution scope.

## Remaining design sequence

Historical planning table. For current branch priorities, see [current handoff](#current-handoff).

These numbers identify discussion topics, not GitHub issue numbers or a mandatory implementation order. Topics 1–11 retain their product scope. Draft 0.2 supplies LLM-Confirmed engineering contracts; the table tracks residual choices and evidence. Export packaging and detailed source navigation in topic 4 remain deferred. Topic 6 separates selected recovery mechanisms from H-02/H-03/H-05 policy choices and unverified behavior. Local directory layout and file formats from topic 4 are Confirmed. Ask one focused question at a time and preserve the user's delegation without treating it as blanket product approval.

| No. | Topic and related GitHub issues | User intent or constraints still needed | Agent investigation and design work |
|---|---|---|---|
| 1 | Execution counts and model roles — [#3](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/3), [#2](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/2) | Established: whole-paper/partial scope, 1/3/5 vote configurations, and independent pending reruns with fresh model/CLI selection. Vote count means total independent calls for the selected scope: 3 votes is three calls, not three turns in one conversation or three calls per model. Established: users assign a CLI and model to each call; initially all calls share the same setting and individual calls can be changed. Reusing one model for every call is allowed. Direct PDF region drawing is deferred. Page-range/document-element selection, app scope recommendations, direct selection, and visual scope comparison are established. Initial CLI/model defaults and detailed selection controls need design. | Propose partial work units, cross-unit context, and justified defaults with examples preserving total-call semantics and user-controlled per-call assignment. Each call uses its assigned CLI. |
| 2 | Comparison, integration, and pending decisions — [#5](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/5) | Disclose minority candidates under a strict majority. Minority status alone creates no review item. Every near-match still requires user judgment. The additional safeguard in [#17](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/17) remains unselected. Keep mandatory figure inspection separate from disagreement detection. | Verify structure-first alignment, uncertainty reasons, source evidence, near-match review and approval. Agreement does not establish fidelity. |
| 3 | Input coverage and workload — [#6](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/6), [#7](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/7) | Established: English online academic PDFs, including reviews; normally not physical-print scans; expected batches up to ten using local computing. Still needed: representative lengths/layouts and exceptional input support. Ten is not a hard cap. | Investigate text/image delivery, OCR, preprocessing, image scaling, context limits, and evidence of received versus inspected content. Treat web retrieval as a possible later extension; preserve links in local inputs. |
| 4 | Output and source navigation — [#8](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/8), [#7](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/7) | Export formats, packaging, and source-navigation precision remain deferred. The conceptual representation, section hierarchy, and paragraph-level viewing are Confirmed. Minimum entity, identity, reference, and serialization contracts are LLM-Confirmed. | Refine exact element schemas and alignment within those contracts. Evaluate the LLM-Proposed coordinate/extraction profile under EV-02. Revisit output packages and page/region navigation when deferred work resumes. Manual transfer is settled; downstream packaging is not. |
| 5 | Workspace, retention, and reuse — [#9](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/9) | Confirmed: one user-designated configurable storage root; one paper or its selected portion per processing call; separate batch contexts; manual-only output deletion. Later cross-paper integration remains the user's work. Initial fallback/root-change experience, reuse, and deletion consequences remain H-02/H-03/H-04. | LLM-Confirmed contracts cover backend-owned edits/renames, approved publication, history references, and deletion bookkeeping. Verify isolation, migrations, and recovery under EV-01/EV-03/EV-04. Do not infer automatic cleanup, cross-paper processor context, or an integrated multi-paper workflow. RAG remains optional. |
| 6 | Queue and recovery — [#4](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/4), [#9](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/9) | Confirmed: pending review does not stop ongoing work, other portions, or other papers. Review and independent reruns may occur during processing. Processing, review, and Apply completion remain distinct. Destructive recovery/continuation choices remain H-02, lifecycle defaults H-03/H-05, and labels H-04. | LLM-Confirmed dispatch, execution-unknown, durable response, and phased Apply contracts now exist. Exact CLI cancellation/timing profiles remain LLM-Proposed; obtain EV-01/EV-04/EV-07 evidence. Preserve completion versus success and never infer automatic replacement-call permission from a retry or restore. |
| 7 | Usage and automatic-call limits — [#12](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/12), [#2](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/2) | Direct provider API integration is outside the current design. Per-account call limits use daily accounting reset at local midnight ([decision](design-status.md#platform-and-execution-defaults--2026-12-12)); the limit value waits for EV-07. Topics 8–9 cover credential handling, encryption and setup. | Verify route-specific capabilities/limits and propose measured, estimated, and unknown usage displays. Do not assume paid fallback or invent budgets. Model and call-multiplier settings are required context, not verified cost estimates. |
| 8 | Transmission and deletion — [#10](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/10) | Confirmed: local storage; necessary input transmission to the selected model service; manual-only result deletion. Web retrieval remains a possible later feature. Input sensitivity and encryption expectations remain H-06; dependent deletion/disposition remains H-02 and detailed controls H-04. | Data-flow, loopback authentication, rooted paths, redaction, safe rendering, and deletion bookkeeping are LLM-Confirmed contracts. Verify enforcement under EV-01/EV-04/EV-05. Local execution does not imply local model processing or a verified confidentiality guarantee. |
| 9 | Installation and onboarding — [#11](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/11), [#10](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/10) | Established: an ABOUT page for guidance, setup/security planning, and manual input steps where needed. A terminal command that opens Chrome is the development start method; a `.app` launcher follows for distribution ([decision](design-status.md#platform-and-execution-defaults--2026-12-12)). Login guidance and the update method remain open. | Propose macOS installation, login guidance, launch, update, and missing/unavailable CLI behavior for nontechnical users. Verify integration separately for the selected Bash routes `claude`, `codex` and `agy`. |
| 10 | Screens and implementation technology — [#11](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/11) | Confirmed: application-specific screens and optional review chat. V2.3 is the frontend planning baseline; detailed source/result/chat controls remain deferred under H-04. LibreChat and assistant-ui remain comparison candidates, not selected dependencies. | TypeScript/React/Vite and Go are LLM-Confirmed engineering selections; the user's Go preference remains tentative. Verify browser/packaging behavior under EV-05/EV-06. Compare chat components when actual screen work resumes, preserving source images, questions/forms, and Dashboard integration without assuming full-platform adoption. |
| 11 | First-version acceptance — [#13](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/13), [#1](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/1) | Established: preserve human-readable characters, entire figures, captions, line breaks, and paragraph boundaries. Still needed: meaningful versus visual line-break rules, reference cases, reviewers, and assessment method. | Propose representative cases, references, review procedures, omission/distortion categories, and justified thresholds. Distinguish fidelity, reproducibility, and traceability. Evaluation design does not authorize model runs. |

## Decision records and next review

When a design question is resolved, record the decision and its basis in [Design status](design-status.md). Update the numbered sequence to show remaining design work without renumbering established discussion references. Keep supported choices and defaults distinct from the values a user selects for a task. Selecting a default does not remove user choice. Selecting one variable does not resolve related variables.

Fidelity means preserving the intended source information. Reproducibility concerns consistency under stated conditions. Traceability concerns the ability to connect a result to its source and processing history. Agreement between repeated outputs does not establish fidelity. Observing no errors in a sample does not guarantee error-free delivery.

The next review should identify missing topics, incorrect status assignments, and any confusion between user controls and internal design. The user does not need to resolve every remaining detail before accepting these documents as an accurate record of the current design discussion.

The user requested decision comments on related GitHub issues as well as these local documents. Posting a decision summary does not complete a design issue; publication references are recorded in design-status.md. The temporary discussion memo was subsequently reconciled and removed; see the historical memo reconciliation below. Subsequent answers should update the decision record and the corresponding remaining question together.

## Pre-implementation issue audit and agreed work order — 2026-11-15

The user selected the next work order: (1) inspect user scenarios through an integrated flowchart and wireframes, then (2) decide result acceptance boundaries, including mandatory inspection, permitted override scope, and distinct completion labels. This is design work, not authorization to implement or run model evaluations. Preserve unsettled transitions as proposals in the visual artifacts.

Historical read-only audit (before comment publication, #15 creation and body cleanup): #1–13 remain open; #14 is closed. No additional design issue currently satisfies all its existing completion criteria. Partial design progress is not implementation completion. No GitHub issue was edited or created during this audit.

| Issues | Suggested update classification | Remaining boundary |
|---|---|---|
| #1, #3, #5, #7, #8, #9, #11 | Partial design completion; update accepted requirements and outstanding work | Full flows/defaults, comparison/alignment, source navigation, schema/handoff, lifecycle and reviewed wireframes remain incomplete as applicable |
| #2, #4, #10, #12 | Requirements clarified; technical investigation/design remains | Capability evidence/defaults, scheduling/limits, authentication/security, usage reporting and limits |
| #6 | Input scope clarified; delivery investigation remains | Receipt/inspection evidence, preprocessing and input-path feasibility |
| #13 | Definitions and assessment principles established; acceptance design remains | Mode-specific criteria, reference cases, error classification and justified evaluation method |
| #14 | Complete; retain closed state | Repository setup only |

Historical body findings, addressed in the later cleanup: #3 said no unit/count range is selected; #5 said voting and comparison units are unselected; #8 must distinguish the accepted conceptual internal representation/local formats from unresolved detailed schema and deferred export packaging; #9 must record manual-only retention and the accepted completion levels/termination choices without claiming a complete state machine. Earlier decision comments do not remove obsolete statements in issue bodies. #1/#8/#11/#13 span all three product modes: preserve that scope while distinguishing first-version work from deferred modes; do not close them merely because first-version requirements are recorded.

Historical proposal, subsequently authorized and issued as #15: `[Design] Define bibliographic naming, workspace layout, and approved rename behavior`. Existing #8 addresses representation/handoff, #9 lifecycle/provenance, and #11 GUI; none explicitly owns completion criteria for the complete naming/workspace policy. Track original bibliographic metadata and evidence, field precedence, journal mapping, Unicode/fallback confirmation, collision/shortening, accepted directory/file layout, and joint content/rename approval with failure behavior. Cross-link existing issues and give each requirement one primary owner. New issuance is not logically mandatory if an existing issue is explicitly expanded to own these criteria; explicit coverage is necessary.

Do not create duplicate issues solely for override (#5), termination (#9), flowcharts/wireframes (#1/#11), or acceptance criteria (#13). These can be updated in place. Optional future splits must preserve parent completion criteria and traceability. Local commits are not yet pushed, so GitHub updates must not present unpushed branch links as already published evidence.

### Audit publication follow-up

The user subsequently authorized publication: comments were posted on #1–13 and the naming/workspace candidate was issued as [#15](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/15). The read-only audit statements above describe the earlier audit, not the current publication state. See the [publication record](design-status.md#issue-publication-and-vector-flowchart--2026-11-15). The first [HTML/SVG flowchart](diagrams/review-workflow.html) is now available for review; detailed wireframes and acceptance decisions remain next.

## Current visual checkpoint — 2026-11-15

The user accepted V2.1 and its connector cleanup as the visual baseline on 2026-11-15. The current [V2.3 responsibility diagram](diagrams/app-data-flow-v2.3.html) / [standalone SVG](diagrams/app-data-flow-v2.3.svg) preserve that layout and geometry, update decision annotations, and use the fourth palette from the supplied reference image. V2.3 replaces the active V2.2 files; earlier versions remain in Git history. The requested V2.1 label followed V3 chronologically. The later Yes/No interaction is separately user-confirmed. Layout acceptance does not settle freeze, write-protection, or recovery mechanisms.

That earlier wireframe-first sequence is superseded by the V2.3 frontend baseline and the system-design draft review above. The 2026-11-16 decision permits figure-review bypass through explicit override after warning. The planned-call denominator and explicit selection at 2/5 agreement are accepted. Remaining decisions include unavailable-query-1 handling, cross-run voting scope, overridden completion status, provenance summary/history fields and reference mechanisms, selection persistence and protection across shutdown/resume, and partial content/rename application failure. Include time and contemporaneous settings metadata, with comprehensive initial process history. Detailed schema/alignment and CLI/authentication feasibility remain technical design work. No product implementation is authorized by the diagrams.

## Historical memo reconciliation — 2026-11-15

Reviewed the entire untracked `tmp-2026-11-13_0.1.md` before removal at the user’s request. It contained an early question inventory for issues #1–13, not additional accepted decisions. Established requirements and resolved questions are already represented in the current design record; its undetermined voting/count and publication status are superseded. Existing open topics retain input coverage, source navigation, recovery, security, usage and acceptance work.

Retain these concrete elicitation prompts within those existing topics: representative field/layout/paper length, practical machine resources and acceptable waiting time (topics 1/3/6); permitted alternatives when a model or subscription route becomes unavailable (topics 7/9); sensitivity of inputs, including whether unpublished manuscripts must be supported (topic 8); and budget/retry/limit-reached expectations (topic 7). These are unanswered questions, not new requirements or numerical limits. Technical capabilities, concurrency limits, and evaluation thresholds still require agent investigation rather than arbitrary user answers.

No unique confirmed requirement was found. The obsolete memo was removed; this reconciliation records its remaining useful questions without preserving a competing task list.
