# Prompt loop report (draft, 2026-12-15)

Status: updated after the p007 hold-out (2026-12-15). Both hold-outs (G3) failed on 1 of 2 papers: p004 on biorxiv33, p007 on natcomm19. The loop stops (GOAL stop condition 5). §3 "Round 6" corrects earlier statements about C-A and C-J. The loop paused at 06:22 KST on the quota condition. It resumed at 10:15 KST with a Codex judge (user option b) and one Gemini floor override for p003.

## 1. Summary

- Goal: an LLM converts a scientific paper PDF into Markdown that conforms to protocol v0.1.4 and is faithful to the PDF (`GOAL.md`).
- Result: the Codex track is a **confirmed GO on dev** with p004: 0 verified critical issues on both papers in two runs (REP=1, REP=2), gate ok. The cross-family cross-check (agy `gemini-4-neon-high`, replacing Carbon by user decision) finished for REP=1 only (0 verified critical) and failed for REP=2 on quota.
- **Hold-out (G3): FAIL.** nar10 passed (0 verified critical). biorxiv33 failed (1 verified critical, protocol violation in section 01). The loop did not meet its success criterion (G1–G3).
- The agy track is NO-GO with p005: 1 verified critical issue (C-A).
- Verified critical issues on dev, both tracks: p002 11 (r003) → p003 4 → p004 2.
- Round 3: verified critical issues on dev fell from 11 (p002, re-judged with r003) to 4 (p003). natgen-review14 has 0 in both tracks. natcomm12 has 2 in both tracks.
- What made the difference: the user decided two protocol gaps (P-2 for 06, P-3 for 09). The LLM added two applications of existing rules (P-1, P-4). Six issue classes did not recur.
- Remaining: one old class (C-A, agy only) and two classes that p003 rules created (C-H, C-I). C-H also depends on an open protocol question (§5).
- Protocol v0.1.5 was written from the loop findings (`PROTOCOLS/v0.1-draft/Protocol-for-LLM-Feed-v0.1.5.md`).
- REP=2 was re-judged by Codex at `high` (0 critical). A cross-family check of REP=2 is still missing.
- p007 (one prompt for both tracks, protocol v0.1.5): Codex is a confirmed GO on dev, with a clean neon cross-check. agy is not confirmed: the judge missed C-A in one run (§3, Round 6).
- **The judge is noisy.** It missed a known error, and it rated one identical string critical, minor, or not at all. A GO from one judge call per run is weak evidence. The p004 hold-out has run (28 of 40 Codex judge calls used; the user raised the cap from 28).

## 2. Setup

| Item | Value |
|---|---|
| Protocol | v0.1.4 (`PROTOCOLS/v0.1-draft/`) |
| Workers | Codex CLI `gpt-6.3-astra` (medium; page images + text layer); agy `gemini-4-neon-high` (native PDF read) |
| Judge | p001–p002: agy `gemini-4-carbon-high`, rubric `r002`. From p003: Codex `gpt-6.3-astra` medium, rubric `r003` (protocol + P-1 to P-4), cap 28 calls. Stateless, 1 call per run. |
| Evidence check | `loop/verify_judge.py`: quotes must be found in the PDF text layer / output (≥ 80% of 8-grams) |
| Protocol gate | `loop/check.py` + `inputs/<paper>/expect.json` |
| Dev papers | natcomm12 (12 p), natgen-review14 (14 p) |
| Hold-out papers | nar10 (10 p), biorxiv33 (33 p); run once with Codex p004 |
| Optimizer | Claude (this session); read only `scores/` summaries, never `output.md` |

## 3. Rounds

### Round 1 (p001-base)

Verified critical issues, Carbon judge (Opus in brackets where it differs):

| Track | natcomm12 | natgen-review14 | Gate | Decision |
|---|---|---|---|---|
| Codex | not re-judged [Opus: 0] | 1 (×5 occurrences) [Opus: 0] | fail: 09 empty on natcomm12 | NO-GO |
| agy | 2 [Opus: 1] | 1 | ok | NO-GO |

Verified critical issue classes (general, not paper-specific):

- C-A alteration: a version identifier in a table footnote was shortened (agy).
- C-B omission: an author footnote (equal contribution) was dropped (agy).
- C-C misplacement: a "Conclusions" subsection printed inside Results was lifted into 05 (agy; Codex not judged).
- C-D misplacement: URLs from reference entries were copied into 06, although the paper has no availability statement (Codex, ×5).
- Gate: 09 empty when the supplementary file name is not printed (Codex).

p002 added six general rules: identifiers character for character; bold run-in labels are not headings; back-matter blocks stay whole; 09 pointer rule; author footnotes at the start of 07; Box heading format.

### Round 2 (p002-base)

| Track | natcomm12 | natgen-review14 | Gate | Decision |
|---|---|---|---|---|
| Codex | 2 (+1 unverified) | 2 (×4 occurrences) | ok (2/2) | NO-GO |
| agy | 3 | 2 (+1 unverified) | ok (2/2) | NO-GO |

- G1: fixed. All 4 runs pass the protocol gate (Codex 09 is now filled).
- G2: not improved. Total verified critical issues on dev: p001 4 (3 cells judged by Carbon) → p002 9 (4 cells). On the 3 comparable cells: Codex natgen 1 → 2, agy natcomm 2 → 3, agy natgen 1 → 2.
- R/P regression alarm: none. R 0.867–0.914, P 0.940–0.966, same as p001.

Verified critical issue classes in p002:

| Class | p001 | p002 | Note |
|---|---|---|---|
| C-A identifier shortened | agy | agy (same issue) | The p002 rule did not change the agy output. |
| C-C nested "Conclusions" lifted into 05 | agy | agy, Codex | Protocol ambiguity, see §5. |
| C-D reference URLs copied into 06 | Codex ×5 | Codex ×3 | No rule for 06 when the paper has no availability statement. |
| C-E "Supplementary information" statement duplicated (07 and 09) | — | agy, Codex | New. Introduced by the p002 09 pointer rule. |
| C-F 09 holds only a bare article DOI | — | Codex | New. Introduced by the p002 09 pointer rule. |
| C-B author footnote omitted | agy | fixed | The p002 rule works for this class. |
| C-G corresponding-author contact footnote moved into 07 | — | agy | New. Introduced by the p002 author-footnote rule (applied to all footnotes, not only declarations). |

### Codex judge calibration (10:15–10:44 KST)

- On the 4 p002 runs, Codex recovered 7 of 9 Carbon-verified issues at `high` and 6 of 9 at `medium`. Both missed C-G; `medium` also missed C-F.
- Both Codex settings read 06 the opposite way from Carbon. This disagreement showed that 06 and 09 needed a protocol decision before the next round.
- Judge for the loop: Codex `medium` (user decision on reasoning effort). p002 was re-judged with r003 as the p003 baseline (`scores/p002-dev-r003.tsv`).

### Round 3 (p003-base)

p003 narrows the author-footnote rule to declaration footnotes, adds a Markdown escape rule, adds a final recheck of identifiers, and follows P-1 to P-4 (`protocol-clarifications.md`). The agy workers ran under a one-time override of the 5% Gemini floor (user decision).

| Track | natcomm12 (p002 → p003) | natgen-review14 (p002 → p003) | Gate | Decision |
|---|---|---|---|---|
| Codex | 2 → 2 | 3 → 0 | ok (2/2) | NO-GO |
| agy | 4 → 2 (+1 unverified) | 2 → 0 | ok (2/2) | NO-GO |

R/P regression alarm: none (R 0.867–0.914, P 0.939–0.966).

Verified critical issue classes in p003:

| Class | p002 | p003 | Note |
|---|---|---|---|
| C-A identifier shortened | agy | agy (same issue) | Third round. Two named rules have not changed the agy output. |
| C-C, C-D, C-E, C-F, C-G | present | not found | Fixed after P-1 to P-3 and the narrowed footnote rule. |
| Markdown emphasis in references | Codex (×55) | not found | Fixed after P-4. |
| C-H corresponding-author e-mail missing from 01 | — | agy, Codex | New. Induced by the p003 rule "contact details do not go into 07". The workers then dropped the e-mail. The protocol does not say whether `corresponding_authors` holds the e-mail. |
| C-I backslash added before `_` in reference entries | — | Codex ×4 | New. Induced by the p003 escape rule. It conflicts with D10 (references verbatim). |

### Round 4 (p004-base)

p004 adds P-5 (corresponding-author e-mail stays in 01 with the name; user decision) and limits the escape rule (no backslashes in 08; no escape of `_` inside words, URLs, or identifiers). The agy workers ran under a second one-time floor override (user decision).

| Track | natcomm12 (p003 → p004) | natgen-review14 (p003 → p004) | Gate | Decision |
|---|---|---|---|---|
| Codex | 2 → 0 (+1 unverified) | 0 → 0 | ok (2/2) | **GO** (not yet confirmed) |
| agy | 2 → 1 | 0 → 1 | ok (2/2) | NO-GO |

- C-H and C-I did not recur in either track.
- C-A recurs in agy for the fourth round. Rules have not changed it. It is recorded as a probable reading limit of the agy worker for small table-footnote text.
- C-J (new, agy): a hyphen from a line break was kept inside a word in 04. p005 adds a general line-break-hyphen rule for the agy track.
- The Codex GO rests on one run and one judge call per paper, and one unverified critical omission remains on natcomm12. It is weak evidence until the confirmation rerun and the Carbon cross-check.

### Round 4 confirmation and round 5 (agy p005)

| Run | natcomm12 | natgen-review14 | Decision |
|---|---|---|---|
| Codex p004 REP=2 | 0 | 0 | GO → Codex p004 confirmed GO on dev |
| agy p005 | 1 (C-A) | 0 | NO-GO |
| neon cross-check, Codex p004 REP=1 | 0 (+1 unverified) | 0 | no new verified issue |
| neon cross-check, Codex p004 REP=2 | quota error (429) | quota error (429) | not completed |
| Codex `high` re-judge, Codex p004 REP=2 (user decision, replaces the failed neon calls) | 0 (+1 minor) | 0 (+1 minor) | GO; same model family, so not a self-preference check |

- The judge did not report C-J for p005. A later check shows that the output did not change (Round 6).
- The unverified neon issue reads the Table 2 footnote the opposite way from the Codex and Carbon judges: neon says the PDF prints "2.0". The PDF text layer has "2.0.0". Gemini models (the agy worker in five rounds, and the neon judge) read "2.0" at this place. This supports C-A as a Gemini reading limit, not a prompt defect.
- p006 (adds a rule for rotated tables and pages) was written but not run.

### Hold-out (G3), Codex p004

| Paper | Gate | R / P | Verified critical | Result |
|---|---|---|---|---|
| nar10 (10 p) | ok | 0.905 / 0.951 | 0 | pass |
| biorxiv33 (33 p, preprint) | ok | 0.454 / 0.511 | 1 (protocol, section 01) | fail |

- The optimizer read only the type and section of the failed issue. The text is in `scores/p004-holdout-fixes.md` for the user.
- The low R/P on biorxiv33 is a measurement artifact. The text layer holds 572 digit-only lines (line numbers), which break the 8-grams. A recomputation with a simplified tokenizer gives 0.446 / 0.483 with these lines and 0.915 / 0.919 without them. `check.py` is not changed.
- The nar10 pass is weak evidence: 1 run and 1 judge call, with 17 reasoning tokens. No cross-family judge checked either hold-out run.
- These 2 papers are now used. A later prompt needs new hold-out papers for a clean G3.

### Round 6 (p007-base, rubric r005)

| Run | natcomm12 | natgen-review14 | Judge decision | After direct check |
|---|---|---|---|---|
| Codex REP=1 / REP=2 | 0 / 0 (+1 unverified each) | 0 / 0 | GO / GO | confirmed GO |
| neon cross-check of both | 0 / 0 (+1 unverified in REP=2) | 0 / 0 | no verified critical | the unverified issue is false |
| agy REP=1 / REP=2 | 0 / 0 | 0 / 0 | GO / GO | REP=1 is NO-GO (C-A missed by the judge) |

Corrections from a direct check of two strings against the PDF:

- **C-A.** The page prints `2.0.0`. agy wrote `2.0` in 6 of 7 runs (p001–p005, p007 REP=1) and `2.0.0` in p007 REP=2. Codex wrote `2.0.0` in all runs. Gemini often misreads this string, but it is not a fixed limit. One correct run does not show that the p007 rule works.
- **C-J.** The PDF prints `ultra-` and `long` across a line break, and the word occurs once. The text layer form `ultralong` comes from pdftotext, which joins such words. The PDF does not decide the spelling, so C-J is not a provable error. The p005 rule did not change the output. The agy p004 critical issue on natgen-review14 is therefore not valid.
- A deterministic comparison of version strings between the text layer and the output would find C-A without a judge. It is proposed, not built.

### Hold-out 2 (G3), Codex p007, rubric r006

| Paper | Gate | R / P | Verified critical | Minor | Result |
|---|---|---|---|---|---|
| natcomm19 (19 p) | ok | 0.877 / 0.952 | 2 (protocol in 04, ×4; misplacement in 07, ×1) | 1 | fail |
| natmeth24 (24 p) | ok | 0.805 / 0.843 | 0 | 3 | pass |

- The optimizer read only type, section, and count of the issues. The text is in `scores/p007-holdout2-fixes.md`.
- Diagnosis of natcomm19 (read after the result, at the user's request):
  - 04 ×4: bold run-in labels in Methods stay inline, as the p007 prompt demands. The protocol does not state this rule, so the judge counted lost headings. This is a prompt/protocol conflict.
  - 07 ×1: a consortium byline footnote was treated as a declaration. The author-footnote rule was applied too widely.
  - 04 ×83 (minor): a space before superscript citations. The new p007 rules on printed spaces and plain digits caused it.
- Count checks: all figures, tables, Extended Data entries, and reference numbers are present in both papers.
- Extended Data placement was not scored. Codex put all 10 entries in 09. The earlier gate accepted only 03 and would have failed this paper for a protocol gap.
- Pages 22–24 of natmeth24 (Reporting Summary) have no text layer. Codex transcribed them from the page images. This lowers P. Issues on such pages cannot be verified by `verify_judge.py`. The protocol also does not say whether a Reporting Summary form belongs in the output.
- Limits: 1 run and 1 judge call per paper, no cross-family check, and both papers are from the Nature portfolio.
- Codex p004 and p007 both passed dev twice and both failed one unseen paper. Two dev papers are too few to show generalization.

## 4. Interpretation

- The issues are mostly not random. 3 of 6 p002 classes repeat from p001 (C-A, C-C, C-D). The judge finds them again in a fresh, stateless call.
- 3 classes (C-E, C-F, C-G) were caused by p002 rules. C-E and C-F come from the rule for 09. The provisional rule for an unnamed supplementary file conflicts with the "printed once" placement rule. A prompt rule cannot fix this without a protocol decision (§5, D11).
- C-C is also a protocol question: the protocol does not say whether a "Conclusions" subsection nested inside Results goes to 05 or stays in 04.
- C-A shows that a named rule does not always change the agy output. One run per cell cannot separate rule failure from run-to-run variance.
- Net: the count did not fall because p002 fixed two classes (gate: 09 empty; C-B) and created three. The new classes are over-applications of the new rules. The remaining classes need either a protocol decision (C-C, C-E, C-F) or a stronger rule (C-A, C-D).
- The stall condition (no decrease for 2 consecutive rounds) would need one more round. Quota ended the loop first.
- Round 3 confirms the round-2 reading. Once the protocol gaps were decided, the classes that depended on them disappeared in both tracks. The judge and the workers now read the same rule.
- Each new rule again produced one over-application (C-H, C-I). A rule that removes content from one place must also say where the content goes. A rule that adds characters must name the sections where it does not apply.
- C-A occurs in agy only. It is a frequent Gemini misreading of one footnote, not a fixed limit (Round 6).

Suggested next round (p004, not decided):

1. Done: P-5 decided by the user (§5, item 1).
2. p004 limits the escape rule: no escape characters in 08 References; escape only where Markdown would render emphasis.
3. C-A: keep the recheck rule. If it persists in p004, record it as a model limit for agy, not a prompt defect.

## 5. Open questions for the user

Items 1–3 of the round-2 list were resolved on 2026-12-15 (P-1 LLM-Confirmed; P-2 and P-3 Confirmed by the user). Open now:

1. Resolved at 11:05 KST: P-5 (Confirmed, user). A printed corresponding-author e-mail stays in `corresponding_authors`, after the name. p004 (scheduled 14:08 KST) applies it with rubric r004.

Resolved round-2 questions, kept for the record:

1. Protocol D11 gap: a supplementary file that is mentioned but whose file name is not printed. The p002 provisional rule (use the printed pointer) produced duplication (C-E) and a bare-DOI entry (C-F). A protocol decision is needed: 09 empty, or 09 holds the pointer and 07 drops it.
2. Protocol gap for 05: a "Conclusions" subsection printed inside Results. Options: 05 only for a top-level conclusion section; or 05 for any section titled as a conclusion.
3. Protocol gap for 06: whether 06 stays empty when the paper has no data/code availability statement (no URLs from references).
4. Judge model: Opus judge is too expensive for the loop (about 12% of the weekly Claude/GPT pool per call). Carbon matches it on calibration, but shares a model family with the agy worker (possible self-preference).
5. Convergence criterion: "0 verified critical issues" with 1 judge call may be too strict or too noisy. Options: 2 judge calls per run with union of issues; or a per-page error rate threshold.
6. Resolved: the hold-out ran with Codex p004 and failed on 1 of 2 papers (§3).

## 6. Budget

| Pool | Start of loop | End of loop |
|---|---|---|
| Gemini weekly | ~37% (before calibration) | 5% (floor) |
| Gemini 5 h | waited once for reset (02:21 → 05:48 KST) | 45% |
| Judge cost check | estimated 2.5% weekly per Carbon call | the last call used about 6% (11% → 5%); the per-call estimate was low |
| Claude/GPT weekly | ~75% | 25% (4 Opus judge calls) |
| Codex CLI | 6 worker runs (about 60k in / 19k out tokens each) | — |
| Gemini weekly (10:56) | 6% before p003 | 4% after 2 agy p003 workers (one-time override) |
| Codex judge | cap 28 calls | 16 used (8 calibration, 4 r003 baseline, 4 p003) |

## 7. Artifacts

All under `PROMPT-LOOP/`. Nothing is committed. `papers/`, `inputs/`, `runs/`, `.tmp/` are gitignored and hold local-only PDFs.

- `GOAL.md`: frozen goal and stop conditions.
- `prompts/p001-base.md` … `prompts/p006-base.md`: prompt versions. p004 is the confirmed Codex prompt. p005 was used by the agy track only; p006 is written, not run.
- `../PROTOCOLS/v0.1-draft/Protocol-for-LLM-Feed-v0.1.5.md` and `protocol-decisions.md` (D12–D14, C11–C12): protocol v0.1.5 from P-1 to P-5.
- `protocol-clarifications.md`: P-1 to P-4 (v0.1.5 candidates; the protocol files are not edited).
- `rubric/r003.md`, `rubric/r004.md`, `rubric/protocol-r00k.md`: judge rubric and protocol text with P-1 to P-4 (r003) and P-1 to P-5 (r004).
- `scores/LOG.md`, `scores/rounds.tsv`, `scores/p00k-dev.tsv`, `scores/p00k-dev-fixes.md`, `scores/usage.tsv`.
- `loop/`: worker, judge, verification, gate, and budget scripts.

## p008 on 6 papers (2026-12-15)

Planned: 6 papers x 3 models = 18 runs. Done: 13 runs. Claude Sonnet 5.5 high used 11% of the weekly Claude/GPT pool for one paper and stopped at the quota rule.

| Paper | Codex | neon | Sonnet |
|---|---|---|---|
| natcomm12 | pass | pass | pass |
| natgen-review14 | fail | fail | not run |
| nar10 | pass | pass | not run |
| biorxiv33 | fail | fail (direct check; the judge missed it) | not run |
| natcomm19 | pass | pass | not run |
| natmeth24 | pass | fail | not run |

Pass = gate ok and 0 verified critical issues, corrected by the direct check. Both complete tracks are NO-GO.

Critical issues, all confirmed against the PDF:

1. Baseline citations written as superscripts (natgen-review14, citations 15 and 67; both models).
2. Table 1 placed after all figures (biorxiv33; both models).
3. The symbol 𝒞 written as `c` (natmeth24; neon).
4. Publisher's note and Open Access block moved out of the printed order (natmeth24; neon).

Earlier hold-out failures (natcomm19, biorxiv33) do not recur. These papers are now dev papers, so this result does not show generalization. The version cap (p008) is reached.

## p009 on 6 papers (2026-12-15)

12 runs (Codex and neon), all pass the gate. Both tracks are NO-GO.

| Paper | Codex p008 | Codex p009 | neon p008 | neon p009 |
|---|---|---|---|---|
| natcomm12 | pass | pass | pass | pass |
| natgen-review14 | fail | fail | fail | fail |
| nar10 | pass | fail (new) | pass | fail (new) |
| biorxiv33 | fail | pass | fail | pass |
| natcomm19 | pass | pass | pass | pass |
| natmeth24 | pass | pass | fail | fail (different error) |

The number of passing papers did not change (Codex 4, neon 3). p009 fixed the caption order, the symbol 𝒞, and the order of the 07 notices. It did not reliably fix the baseline citations. It probably caused one new error: the page footer of nar10 in 07. neon also changed a plus sign to a minus sign in one formula of natmeth24.

One run per paper and model: a single pass or fail can be run-to-run variation.

## p010 and p011 (2026-12-18 to 2026-12-20)

These runs tested completeness, not a full round. They cover two papers and the Codex track only. `gpt-6.1-terra` omitted most of the text at `medium` and refused at `high`. `gpt-6.3-astra` transcribed the whole paper at `low` and `medium` with the same p011 prompt. Values, interpretation and limits: [history, section 5](../../LLM-parser-decisions-and-experiments-history.md#5-model-and-effort-comparison-2026-12-18-to-2026-12-20).
