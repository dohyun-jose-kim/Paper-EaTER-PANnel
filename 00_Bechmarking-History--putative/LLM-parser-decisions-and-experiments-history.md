# LLM parser: history of decisions and experiments

Period: 2026-12-14 to 2026-12-21. Updated: 2026-12-21.

This file is the entry point to the parser work. It records what the user decided, what was tested, and what the results support. Details stay in the linked records.

## 1. Scope and recording rules

**In scope:** user decisions and experiments for the LLM-based PDF-to-Markdown conversion, including the `001` code baseline.

**Out of scope:** the conversation itself, the November design stage, the app implementation, and paper text. Model outputs, papers and inputs stay local.

| Record type | Required content |
|---|---|
| Decision | Date, content, basis, scope, and status. The status separates a user decision from an agent proposal. |
| Experiment | Run ID, prompt and its hash, paper, model and effort, CLI version, measured results, wall time, and limits. |
| Interpretation | Kept apart from the observation. States what is confirmed and what is inferred. |
| Failed or invalid run | Kept, with its reason. |

Rules:

- Status terms are those of the [protocol decision record](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROTOCOLS/v0.1-draft/protocol-decisions.md#status-categories).
- Identifiers are the existing ones: decisions D1–D24, prompts p001–p011, run IDs, and issue numbers.
- Each fact has one owner. Other files link to it.

| Content | Owner |
|---|---|
| Sequence of decisions and experiments | This file |
| Product decisions | [`docs/design-status.md`](../docs/design-status.md) |
| Protocol decisions | [`protocol-decisions.md`](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROTOCOLS/v0.1-draft/protocol-decisions.md) |
| Run log of the prompt loop | [`scores/LOG.md`](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/scores/LOG.md) |
| Measured values | `*.tsv` files in [`scores/`](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/scores/) |

- Dated records are not rewritten. A later change is added with its date.

## 2. Timeline

| Date | Event | Commits and issues |
|---|---|---|
| 12-14 | Benchmark scope set. Aim note written. | `8cc2e0a` |
| 12-15 | Reference survey, protocol v0.1.1 to v0.1.4, independent review of v0.1.2. | `48d528c`, `af01955`, `06d7038`, `a767de1`, `8e4c781` |
| 12-15 | Prompt loop p001 to p009. Two tests on unseen papers failed. The user paused the loop after p009. | `7793990`, `8418090` |
| 12-15 | Comparison of code-based and LLM-based output for one review paper. Protocol v0.1.5. | `442b5e1`, `117d19b` |
| 12-17 | Protocol v0.1.6 with D16–D24. Prompt p010 and the first LLM-free scripts written. | `99d13c6`, `9d5c1b1`, `6fc5cb6`, [#33](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/33) |
| 12-18 | First runs with the app default model. Most of the paper text was missing. | `32b7a73`, `4df8b65`, [#44](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/44) |
| 12-20 | Three single runs compared model and effort. The user set the whole-paper default. Two more runs compared astra `low` and `medium` on a second paper. | Section 5 |
| 12-21 | First real model call with the app, one astra `medium` run. The text was complete. | Section 5 |
| 12-22 | Printed equation numbers counted in three user-chosen papers, without a model. | Section 6, [#43](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/43) |
| 12-22 | The detector compared with the printed numbers (P2). `arxiv18` added to the loop as an unseen paper (P3). | Section 6, follow-up |

## 3. User decisions

All entries are Confirmed (user) unless the status says otherwise.

### Benchmark and method

| Date | Decision | Record |
|---|---|---|
| 12-14 | The benchmark covers `000_1` to `004` only. | [Protocol folder README](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/README.md#decision-record) |
| 12-14 | The survey of prior research and programs comes before the protocol. | Same |
| 12-14 | Each LLM runs in two arms, native-only and tool-allowed. **Provisionally accepted**; the design is open. | Same |
| 12-14 | Each protocol version has its own directory. | Same |

### Output protocol

The user chose each option from alternatives that used the same example data. The [decision table](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROTOCOLS/v0.1-draft/protocol-decisions.md#decision-table) holds the alternatives and the exact status of each entry.

| Date | Topic | Decisions |
|---|---|---|
| 12-15 | Document structure, headings, abstract, back matter | D3, D6, D8, D9 |
| 12-15 | Figures, tables and their positions | D1, D4, D7, D15 |
| 12-15 | References, citations in text, supplementary files | D5, D10, D11, D13 |
| 12-15 | Source location of paragraphs (deferred), resources, author e-mail | D2, D12, D14 |
| 12-17 | One Markdown file with a `figures/` folder | D16 |
| 12-17 | Section `## 10. VERBATIM-NOISE` | D17, D18 |
| 12-17 | Citation format and the prompt-loop rules P-6, P-8, P-9 | D19, D20 |
| 12-17 | `page` and `bbox` from the model, Poppler crops, CropBox frame, display equations | D21–D24 |

### Experiments and defaults

| Date | Decision | Basis | Record |
|---|---|---|---|
| 12-15 | Use a Codex judge with its own call cap. | Quota of the earlier judge models | [`GOAL.md`](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/GOAL.md#codex-judge-user-decision-2026-12-15-101x-kst) |
| 12-15 | Pause the loop after p009. | The number of passing papers did not change from p008 to p009 | [Status](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/STATUS-2026-12-15.md) |
| 12-18 | Run p010, then p011, with the app default model. | p010 was untested | [`GOAL.md`](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/GOAL.md#p010-runs-2026-12-18-user-decisions) |
| 12-18 | Stop the full p010/p011 run until #44 is decided. | Omissions in all completed runs of that day | [`GOAL.md`](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/GOAL.md#p011-2026-12-18-user-decision) |
| 12-20 | Compare models and efforts with single runs, not with the loop. | p009 to p010 changed the model and the prompt together | Section 5 |
| 12-20 | Run astra `low` and `medium` again, and only these two. | `low` was not worse than `medium` on the first paper | Section 5 |
| 12-20 | **The Codex default for whole-paper calls is `gpt-6.3-astra`, effort `medium`.** | Section 5 | [`design-status.md`](../docs/design-status.md#whole-paper-call-default-for-codex--2026-12-20) |
| 12-20 | Model tags for whole-paper calls: `default`, `available` (astra `low`), `not-qualified` (terra), `not-tested` (all others). | Section 5 | Same |
| 12-20 | The whole-paper pipeline of the protocol is the standard parser pipeline: one call, one Markdown file, then check and judge. | Section 5 | [`design-status.md`](../docs/design-status.md#standard-parser-pipeline--2026-12-20) |
| 12-20 | No test of page calls on a full paper. | The standard pipeline uses one whole-paper call | Same |
| 12-20 | Remove the page call and the processing or rerun of selected pages from the app. | Same | Same |
| 12-20 | One run per paper. The 3 and 5 votes are suspended and not shown. | User decision | Same |
| 12-20 | The app uses the protocol prompt and its Markdown output. The judge and the loop stay development tools. | User decision | Same |
| 12-20 | Review shows the PDF and the result Markdown side by side, with a toggle between preview and raw text. | User decision | Same |
| 12-20 | The app checks the result for omitted text without an LLM and only warns. | The stored incomplete and complete results differ clearly | [`design-status.md`](../docs/design-status.md#check-for-omitted-text) |
| 12-20 | No restriction of CLI versions in the app. | The runs of 12-20 used a Codex version that the app rejected | Same |
| 12-22 | Test papers are always chosen by the user. The agent does not search for or download papers. | User decision | [#43](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/43) |
| 12-22 | For #43, use the three papers the user named: natgen-review14, natmeth24 and a new paper, `arxiv18`. Conditions that they do not meet stay open in #43. | Section 6 | Same |

## 4. Experiments up to 2026-12-15

### `001` code baseline

- **Setup:** `opendataloader-pdf` 2.6.0 on 7 PDFs, without an LLM.
- **Result:** extraction completed for 7 of 7 PDFs. `PASS` in that test means completed extraction, not quality.
- **Observation:** heading levels follow the layout, not the section hierarchy. Line numbers of one preprint became list items.
- **Record:** [session snapshot](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/README.md#session-snapshot--2026-12-14-korean-preserved-as-given). The output is local.

### Prompt loop p001 to p009

- **Setup:** one call per paper. Codex received page images and the text layer. agy read the PDF. All Codex runs used `gpt-6.3-astra`, `medium`.
- **Runs:** 57 completed: 30 Codex, 26 `gemini-4-neon-high`, 1 `claude-sonnet-5-5-high`. Two further p002 Codex runs were stopped and repeated. p006 was written but not run.
- **Pass:** the structure check is ok and no critical error is confirmed.

| Stage | Result |
|---|---|
| p004 on unseen papers (Codex) | 1 of 2 passed |
| p007 on unseen papers (Codex) | 1 of 2 passed |
| p008 on 6 papers | Codex 4, neon 3 |
| p009 on 6 papers | Codex 4, neon 3 |

- **Finding:** later prompt rules fixed some errors and probably caused others. Prompt changes alone reached a practical limit on this setup.
- **Completeness, checked again on 2026-12-20:** the last reference number is present in section 08 in all 57 outputs. No placeholder was found.
- **Records:** [report](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/REPORT.md), [status](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/STATUS-2026-12-15.md), [log](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/scores/LOG.md).

## 5. Model and effort comparison, 2026-12-18 to 2026-12-20

**Question.** Why did whole-paper outputs lose most of their text from p010 on?

**Setup.** Protocol v0.1.6, one call per paper, page images at 130 dpi and the text layer, Codex CLI 0.178.0. The LLM-free check script measured completeness.

All 9 runs, with hashes and token counts, are in [`p010-p011-codex-model-comparison.tsv`](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/scores/p010-p011-codex-model-comparison.tsv). Output checksums are in the [`.sha256` file](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/scores/p010-p011-codex-model-comparison-results.sha256).

### First signs, 2026-12-18 (`gpt-6.1-terra`, `medium`)

| Prompt, paper | References in 08 | Recall | Note |
|---|---|---|---|
| p010, natmeth24 | — | — | Failed after 5 s: Codex usage limit. No output. |
| p010, natmeth24 | 1 of 69 | 0.291 | 5 placeholders. The judge confirmed 14 critical issues, mostly omissions. |
| p011, natmeth24 | 3 of 69 | 0.265 | p011 forbids placeholders. The text was still missing. |
| p011, natgen-review14 | 1 of 165 | 0.103 | The output says that the text "could not be transcribed within this response". |

### Controlled comparison (p011, natgen-review14)

The prompt hash (`26f00d987201`), the paper and the CLI version are the same in all four runs.

| | astra, low | astra, medium | terra, medium | terra, high |
|---|---|---|---|---|
| Date | 12-20 | 12-20 | 12-18 | 12-20 |
| References in 08 | 165 of 165 | 165 of 165 | 1 of 165 | 0 of 165 |
| Recall | 0.870 | 0.871 | 0.103 | 0.0 |
| Structure check | ok | ok | ok | failed |
| Output tokens | 20,107 | 20,117 | 2,820 | 448 |
| Wall time | 293 s | 292 s | 25 s | 14 s |

**Observations**

- `gpt-6.1-terra` at `high` returned no Markdown. It stated that the full transcription with 165 references does not fit reliably into one response, and asked for several parts.
- The structure check passed for terra at `medium` although the text was missing. A structure check alone does not detect this failure.
- astra at `low` and at `medium` differ in a few `bbox` values by less than 1 point and in one word split at a line end (`ultralong`, `ultra-long`).
- Both astra runs wrote the 2 baseline citations as superscripts. This error was already present in p008 and p009.

### Second comparison of astra `low` and `medium` (p011, natmeth24)

The runs were sequential, on 12-20. The prompt hash is `01082a4476a5` in both.

| | astra, low | astra, medium |
|---|---|---|
| References in 08 | 69 of 69 | 69 of 69 |
| Recall | 0.775 | 0.775 |
| Printed equation numbers matched | 2 of 2 | 2 of 2 |
| Baseline citations as plain text | 3 of 3 | 3 of 3 |
| Output tokens | 17,258 | 17,607 |
| Reasoning tokens | 0 | 13 |
| Wall time | 258 s | 258 s |

An agent compared every wording difference with the PDF:

| Difference | Correct output |
|---|---|
| One word dropped, one word misspelled, one full stop dropped (pages 22–23, no text layer) | `low`, 3 of 3 |
| The box of Fig. 3 cuts the last axis label at the right edge | `medium`; `low` is about 7 points too narrow |
| Form of the publication date, heading level of four form labels, position of one copyright line, spacing in LaTeX | Not decided. The protocol does not settle them or the effect is formal. |

### Interpretation and limits

**Interpretation**

- The model explains the omission in this comparison. Neither the p011 prompt nor CLI 0.178.0 is sufficient to cause it.
- A higher effort did not correct it.
- Inferred: wall time follows the output length more than the effort. astra used 0 and 8 reasoning tokens. A lower effort gave no saving on either paper.
- `low` and `medium` are not separated by this evidence. Each was better in one respect on natmeth24. The differences can be run-to-run variation.

**Limits**

- The model comparison covers one paper. The `low` and `medium` comparison covers two papers. Each condition has one run per paper, so run-to-run variation is not measured.
- The astra `medium` and terra `high` runs overlapped in time, as did the two p011 runs of 12-18. Their wall times are indicative.
- No judge evaluated the five runs of 12-20. The measures cover completeness, not the accuracy of tables or equations.
- The runs used the protocol prompt. The app's own whole-paper prompt and JSON schema were not tested.

### First run with the app, 2026-12-21 (p011, natgen-review14)

**Question.** Does the app give the same result as the protocol runner?

**Setup.** One run, authorized by the user, with a release-style build of branch `front-n-back` and separate test data. `gpt-6.3-astra`, `medium`, Codex CLI 0.178.0, 14 page images at 130 dpi and the text layer. Values and the output checksum: [`p011-app-whole-paper-runs.tsv`](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/scores/p011-app-whole-paper-runs.tsv).

| | Protocol runner, 12-20 | App, 12-21 |
|---|---|---|
| References in 08 | 165 of 165 | 165 of 165 |
| Recall | 0.871 | 0.871 |
| Structure check | ok | ok, no warning |
| Baseline citations as plain text | 0 of 2 | 2 of 2 |
| Output tokens | 20,117 | 20,103 |
| Wall time | 292 s | 412 s |

**Observations**

- The two outputs differ at 18 places, compared word by word. Eleven are the form of one italic letter (`*k*` or a mathematical italic character). Two are the baseline citations. Three are `bbox` values, with differences of 1.1 points or less. The others are the publisher name and one footnote mark.
- The three figures cut from the `bbox` values are complete.

**Limits.** One paper and one run. No judge evaluated the output, and nobody compared the text with the PDF by hand. The cause of the longer wall time is unknown. The comparison cannot separate an effect of the app from run-to-run variation.

## 6. Test papers for display equations, 2026-12-22 (#43)

**Question.** Do the three papers the user named give the equation material that #43 needs?

**Setup.** `eq_number_words` of the [LLM-free check script](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/SCRIPTS-without-LLM/check_converted_markdown_against_pdf_without_llm.py) on each PDF. Poppler `pdftotext -bbox -cropbox`. No model call. Counts: [`equation-number-candidates-in-user-chosen-papers-2026-12-22.tsv`](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/scores/equation-number-candidates-in-user-chosen-papers-2026-12-22.tsv).

**Observations**

- natgen-review14: no printed equation number.
- `arxiv18` (new, 18 pages, single column): 5 candidates. Equation number 2 is printed at a line end but the detector does not report it.
- natmeth24: the 2 known numbers.
- No candidate is alone on its row. So the three papers have no number centred on a multi-line equation.

**Not covered.** Equations in a two-column layout, numbers centred on multi-line equations, and a numbered table cell or list item near an equation. These stay open in #43.

**Limits.** The detector finds candidates only. Its misses are not counted by hand.

**Follow-up, 2026-12-22 (P1–P3).**

- P1. `loop/prep_paper.sh` prepared `arxiv18` (`2606.11275v2.pdf`) in the local `inputs/`. Its `expect.json` requires sections 01–04 and 06–08. Section 09 is not required: whether its appendices belong in 09 is not settled (LLM-Proposed).
- P2. Observation. The detector was compared with the printed numbers. No model call. Counts: [`equation-number-check-against-printed-numbers-without-model-2026-12-22.tsv`](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/scores/equation-number-check-against-printed-numbers-without-model-2026-12-22.tsv).
  - natgen-review14: 0 printed, 0 found.
  - `arxiv18`: 6 printed, 5 found, 0 false positives, 1 miss. The miss is number 2. The equation ends with a period 7.6 pt left of the number. The detector needs a gap above `COL_GAP` (15 pt) on both sides.
  - natmeth24: 2 printed, 2 found, 0 false positives.
- P2. Interpretation. A sentence period next to the number can hide a printed number from the detector. This is one case in one paper; the detector is not changed.
- P2. Limits. The printed numbers come from a text search of the `pdftotext` output. Rendered pages were inspected only where a number was found or missed: `arxiv18` pages 3 and 17, natmeth24 page 10.
- P3. `arxiv18` is an unseen paper (LLM-Confirmed, delegated). The local `inputs/split.tsv` gives it the role `holdout`, the role name of `loop/round.sh`. Basis: [GOAL.md](000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/PROMPT-LOOP/GOAL.md) states that G3 for p008 or later needs unseen papers. The page inspection of P2 only counted numbers; no prompt was tuned on this paper.

## 7. Open items

| Item | Owner |
|---|---|
| Separate defaults for page and whole-paper calls in the app code. `DefaultProfiles` holds one model per CLI. | [#44](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/44) |
| Display of the model tags in the app, and the handling of a `not-qualified` model. | [#44](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/44) |
| A completeness check before review in the app. | [#44](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/44) |
| App use of the standard pipeline: editing and approval of the Markdown in Review, role of the LLM-free check, storage of the Markdown. | [`design-status.md`](../docs/design-status.md#standard-parser-pipeline--2026-12-20), [#18](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/18), [#19](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/19) |
| Test papers with numbered display equations. | [#43](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/43) |
| The go/no-go criterion of the benchmark. Runs `002` to `004` are not started. | [Benchmark status](000_1-BENCHMARKING-THE-FOUR/STATUS-2026-12-15.md) |
