# Prompt version p007

> Historical record of 2026-12-15. It does not describe the current prompt. The latest prompt is [p011](prompts/p011-base.md). Current state: [history of decisions and experiments](../../LLM-parser-decisions-and-experiments-history.md).

Date: 2026-12-15. Status: run on dev (14:23–14:59 KST). Codex: confirmed GO. agy: not confirmed. Hold-out 2: failed (natmeth24 pass, natcomm19 fail). Results: `REPORT.md` §3, Round 6 and Hold-out 2. Sections 1–6 are the plan as written before the run, except the notes marked "After the run".

- Prompt: [`prompts/p007-base.md`](prompts/p007-base.md)
- Judge rubric: `rubric/r005.md` with `rubric/protocol-r005.md`. Both embed protocol v0.1.5.
- Base prompts:
  - p004 is the confirmed Codex prompt on dev.
  - p005 and p006 added rules for the agy track.

## 1. Goal

p007 merges the two tracks into one prompt. It moves the protocol text from "v0.1.4 + P-1 to P-5" to the written protocol v0.1.5. It also adds rules for the minor issue classes that recur in both tracks.

## 2. Changes from p004 (the confirmed Codex prompt)

| # | Change | Source | Evidence | Tested |
|---|---|---|---|---|
| 1 | The protocol body is v0.1.5. Rule references are D12–D14 and C11–C12 instead of P-1 to P-5. | `PROTOCOLS/v0.1-draft/Protocol-for-LLM-Feed-v0.1.5.md` | Same rule content as r004. Some wording changed. | No |
| 2 | Line-break hyphens: join a word that was split only by a line break. Keep a hyphen that is part of the word. | p005 | C-J: agy p004 critical, Codex p004 minor. Not found in agy p005. After the run: C-J is not a provable error, and the rule did not change the output. | Yes, no effect |
| 3 | Rotated tables and pages: read them in the rotated orientation. Recheck identifiers in their footnotes. | p006 | C-A: agy, 5 rounds. Probably a Gemini reading limit (REPORT §3). After the run: 1 of 2 agy runs is correct. | Yes, unclear |
| 4 | Keep the printed characters. Do not use look-alike Unicode, for example U+02D2 instead of a comma in citation groups. | new | Codex p004 r2: minor, 18 to 23 occurrences, found by 2 judges. | No |
| 5 | Keep the printed spaces around citation numbers and parentheses. Do not change baseline citations to superscript or back. | new | Minor issues in both tracks in p003, p004 and p005: space before baseline citations 15/67 removed, and a space missing before a parenthesis. | No |

All other p004 rules are unchanged. The output rules, the identifier rule, run-in labels, back-matter blocks, author footnotes, Box headings and the escape rule all stay as they are.

## 3. Design rules used

Rounds 2 and 3 taught two lessons about new rules:

- A rule that keeps content out of one place must say where the content goes. Example: C-H. The rule kept the e-mail out of 07 but did not say where it belonged, so workers dropped it.
- A rule that adds characters must name where it does not apply. Example: C-I. The escape rule added backslashes inside 08 References.

Rules 4 and 5 only forbid changes to printed text. They move nothing and add nothing, so the risk of over-application is low. After the run: this was wrong. Codex inserted a space before superscript citations (70 of 70 on natcomm12, 0 of 70 in p004 REP=1). Both rules need a rewrite.

## 4. Not changed, needs a decision

- **Figure panels with word labels (O-6 candidate).**
  - What happened: Codex and agy judges flagged an empty `panels` array several times. The figure marks its panels with words, for example workflow stages, not with letters.
  - Verification: all such issues were unverified, because the judge quotes a figure image and not the text layer.
  - The gap: D7 says "printed panel labels". It does not say whether word labels count.
  - What is needed: a protocol decision by the user before any prompt rule.
- **C-A on the agy track.** A prompt rule probably cannot fix a reading error. A method change could: give the agy worker the text layer as well (M-2, arms). That is not a prompt change.

## 5. Test plan

1. **Dev.** Run p007 on both tracks in lockstep, with the r005 judge.
   - Codex track: p007 must stay GO. A loss of GO means a regression against p004.
   - agy track: C-A is expected to remain.
2. **Confirmation.** A GO track reruns once (REP=2). Then it gets a cross-family cross-check.
3. **Hold-out.** A confirmed GO track runs the hold-out once, with the prompt frozen.
   - The p004 hold-out ran on 2026-12-15 and failed (nar10 pass, biorxiv33 fail). p007 was written before that result and does not use it.
   - nar10 and biorxiv33 are used. p007 needs new hold-out papers.

## 6. Budget estimate

| Item | Calls |
|---|---|
| Dev round | 4 workers (2 Codex, 2 agy), 4 Codex judges |
| Confirmation | 2 Codex workers, 2 Codex judges, 2 cross-check calls |
| Hold-out | 2 workers, 2 Codex judges |

- Codex judge: 36 of 40 calls are used after steps 1 and 2. The hold-out needs 2 calls per track.
- Gemini: about 1% weekly per agy worker and about 2.5% per judge call (estimate; one Carbon call used about 6%).

## After p008 (2026-12-15)

Candidates for a p009. Not written; p008 is the last version under the current cap.

- Citations: the P-7 rule is in the prompt, but two baseline citations in a paper with about 230 superscript citations were missed. Ask for a check of each citation that follows the word "reference" or "ref.".
- Order in 03: say explicitly that tables and figures are one mixed sequence. "First appearance" needs a definition (first citation or caption position); the two differ for Table 1 in biorxiv33. User decision.
- Symbols: keep script and case of mathematical letters (for example `\mathcal{C}`).
- Back matter: a notice printed before another block stays before it, even if a page break is between them.

## After p009 (2026-12-15)

Not written; the version cap and the judge cap are reached.

- Page footers with dates, copyright, and license text: the protocol needs a rule (leave out, or 07). User decision. **Decided 2026-12-17:** neither; they go to a new section `## 10. VERBATIM-NOISE` (D17, D18, protocol v0.1.6).
- Baseline citations: two prompt versions did not fix them reliably. A script can find them from the word height and position in `pdftotext -bbox`.
- Formulas: copy signs and operators as printed, also when the formula looks wrong.
