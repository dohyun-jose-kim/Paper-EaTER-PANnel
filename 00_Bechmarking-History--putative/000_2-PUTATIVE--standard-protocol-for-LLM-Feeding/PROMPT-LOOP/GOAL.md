# Prompt loop goal (frozen 2026-12-15)

Status: Confirmed by the user on 2026-12-15 (structure, hold-out of 2, judge-based fidelity, autonomous mode). Change only by a new user decision.

## Convergence target

The output Markdown conforms to protocol v0.1.4 and is faithful to the source PDF. The source PDF is the reference. The pdftotext text layer is not a target.

## Go criteria (per track, per prompt version)

| # | Criterion | Who decides | Pass |
|---|---|---|---|
| G1 | Protocol gate: nine sections in order, one `#`, all JSON blocks parse, all metadata keys present, every printed figure/table label in 03, every section in `inputs/<paper>/expect.json` non-empty | `loop/check.py` (binary) | no failure |
| G2 | Fidelity: errors found by a stateless judge (Codex `gpt-6.3-astra` medium, rubric `r003`, from p003; p001–p002: agy `gemini-4-carbon-high`, rubric `r002`) against the PDF; each issue needs verbatim evidence, checked by `loop/verify_judge.py` | judge + code verification | 0 verified critical issues |
| G3 | Generalization: the final prompt, unchanged, on the 2 hold-out papers | same as G1 + G2 | G1 and G2 pass on both |

A track is GO for a round when G1 and G2 pass on both dev papers. The loop is successful when G3 also passes.

8-gram recall/precision against the text layer is not a criterion. It is a regression alarm only: a drop of more than 0.05 against the previous prompt version on the same track and paper is reported.

## Papers

| Role | Paper | Source |
|---|---|---|
| dev | natcomm12 | Nature Communications, 12 p |
| dev | natgen-review14 | Nature Genetics review, 14 p |
| hold-out | nar10 | Nucleic Acids Research, 10 p (+ separate supplementary PDF) |
| hold-out | biorxiv33 | bioRxiv preprint, 33 p |
| hold-out 2 (p007; user, 2026-12-15) | natcomm19 | Nature Communications, 19 p |
| hold-out 2 (p007; user, 2026-12-15) | natmeth24 | Nature Methods, 24 p; Extended Data placement not scored |
| dev from p008 (user, 2026-12-15) | nar10, biorxiv33, natcomm19, natmeth24 | The four used hold-out papers. They no longer test generalization; G3 for p008 or later needs unseen papers. Earlier split: `inputs/split-until-p007.tsv` |
| unseen, role `holdout` (2026-12-22, LLM-Confirmed) | arxiv18 | arXiv preprint, 18 p, single column, 6 numbered display equations (#43) |
| reserve | s41592-025-02816-x, cr4c00567 | Nature Methods 24 p; Chemical Reviews 118 p |

Hold-out outputs are evaluated once, with the final prompt. The optimizer reads only their pass/fail summary.

## Stop conditions (any one)

1. Success: G1–G3 pass.
2. Cap: 11 prompt versions (p001–p011; raised from 8 by the user on 2026-12-15, to 10 on 2026-12-18 for p010, and to 11 on 2026-12-18 for p011 only: no p012 without a new decision). The earlier cap of 2 rounds was replaced by the autonomous-mode decision below.
3. Stall: the number of verified critical issues on dev (both tracks, both papers) does not decrease for 2 consecutive rounds.
4. Quota: an agy pool at or below 5% remaining (`loop/quota.sh`). Either pool at the floor stops the loop. Codex runs in lockstep with agy (same runs per round) and stops when agy stops (user decision, 2026-12-15).
5. G3 failure: the hold-out is not used for further tuning. The loop stops and reports.

## Autonomous mode (user decision, 2026-12-15)

The user is away and asked the loop to continue without input until it converges. agy tokens may be used down to 5% in each pool.

- After each round, the optimizer reads only the round summary and the verified-issue list, writes the next prompt version, and starts the next round.
- Confirmation: a track that is GO on dev is rerun once with the same prompt (`REP=2`). It is confirmed GO only if both runs are GO.
- A confirmed GO track goes to the hold-out once (G3). The other track continues on dev.
- Prompt fixes must be general rules. They must not name content of a specific paper.
- Each round decision is appended to `scores/LOG.md`.
- No commits. Writes only inside `PROMPT-LOOP/`.

## Codex judge (user decision, 2026-12-15 10:1x KST)

Option (b): Codex worker runs stay in lockstep with agy (same runs per round; stop when agy stops). The Codex judge is outside lockstep, with its own cap.

- Judge: codex CLI `gpt-6.3-astra`, reasoning `medium` (user decision, 10:16 KST; the first calibration pass used `high`) (`JUDGE_MODEL=codex`). Input: page images + text layer + output inline. Same rubric `r002`, same evidence check.
- Cap: 100 Codex judge calls in total (raised from 28 to 40 by the user on 2026-12-15, 13:26 KST, to run the p004 hold-out; raised to 60 by the user on 2026-12-15 for the 18 p008 runs; raised to 63 by the user on 2026-12-15 for the 12 p009 runs; `rubric/codex-judge-cap.txt`; count in `scores/codex-judge.count`). Derivation (LLM): 4 calibration calls + 6 remaining rounds (p003–p008) x 4 runs. The cap is a call count because the Codex quota cannot be read from the loop. Raised to 100 by the user on 2026-12-18 for the p010 runs (63 used).
- Calibration first: the 4 p002 runs are judged by Codex and compared with the Carbon results. The judge switch takes effect only if Codex recovers the Carbon-verified classes.
- Self-preference: the Codex judge may miss errors of the Codex worker (same family). A track that reaches GO is cross-checked by Carbon once before the hold-out.

## Protocol clarifications (2026-12-15)

From p003, workers and judge use protocol v0.1.4 with clarifications P-1 to P-4 (`protocol-clarifications.md`, `rubric/protocol-r003.md`). P-2 (06) and P-3 (09) are user decisions. The p002 baseline is re-judged with `r003` (`scores/p002-dev-r003.tsv`) so that p003 is compared under the same rules.

## Roles and token budget

- Workers: Codex (`gpt-6.3-astra`, medium, standalone codex CLI) and agy (`gemini-4-neon-high`). They carry the bulk of the tokens. agy offers no GPT model (checked with `agy models`, 2026-12-15), so GPT runs only through the codex CLI. An optional third track, `agysonnet` (agy + `claude-sonnet-5-5-high`), exists in `run_worker.sh` but is not in the default track list. User decision for p008 (2026-12-15): run it on the 6 dev papers, one at a time, down to 5% of the weekly Claude/GPT pool; if it stops, Codex and neon still finish.
- Judge: agy (`gemini-4-carbon-high`, set in `rubric/judge-model.txt`), stateless, one call per run. Changed from `claude-opus-5-5-high` on 2026-12-15 (LLM decision, quota): one Opus call cost about 12% of the weekly Claude/GPT limit. Carbon recovered all Opus-verified critical issues on the calibration runs (`scores/LOG.md`).
- Optimizer: Claude (this session). It reads only `scores/<pver>-<role>.tsv` and `scores/<pver>-<role>-fixes.md`, not `output.md`, and writes the next prompt version.

## Known limitations

- One judge model, one call per run. The judge (Gemini) shares a model family with the agy worker (Gemini); self-preference may hide some agy errors. Missed errors are not detected; unverified issues are reported but not counted.
- One run per track, paper, and prompt version. Run-to-run variance is not measured.
- The protocol gate expectations (`expect.json`) were set by the optimizer from section headings in the text layer.

## p010 runs (2026-12-18, user decisions)

- Prompt: p010 (protocol v0.1.6). Only p010 may run (prompt cap above).
- Workers: the app default models (`docs/design-status.md`, platform defaults), not the p009 models. Codex `gpt-6.1-terra`, effort `medium`; agy `gemini-4-neon-medium`. Set by `CODEX_MODEL`, `CODEX_EFFORT` and `AGY_MODEL` in `loop/run_worker.sh`. A change from p009 can come from the prompt or from the model; one run cannot separate them.
- Judge: Codex `gpt-6.3-astra`, medium, as for p009 (recommended value, accepted by the user). Rubric `r009` with `protocol-r008.md` (= the protocol part of p010). r009 differs from r008 in three places: sections 01 to 10, page furniture in section 10 is not an addition, and coordinates are left to the scripts (LLM-Proposed).
- Checks without a model: `loop/check.py` expects section 10 for p010 and later; `SCRIPTS-without-LLM/` checks citations, identifiers, page edges, equation numbers and crops.
- Papers: the six dev papers. More papers with display equations: issue #43.
- Order: one run (natmeth24, Codex track) with review, then the full run (6 papers x 2 tracks), each judged once. Branch: `dev`.

## p011 (2026-12-18, user decision)

- The first p010 run (natmeth24, Codex `gpt-6.1-terra` medium) wrote `[Text omitted.]` in 5 places instead of paper text, including all of 08 and most of 09. The output was complete in structure and ended normally, so an output limit is unlikely (not proven).
- p011 = p010 plus one output rule, "Completeness" (no placeholders; transcribe the whole paper; check 08 against the last reference number). The protocol part is unchanged.
- Runs: Codex track only, app defaults (`gpt-6.1-terra`, medium), natmeth24 and natgen-review14. Judge rubric `r010` = `r009` plus one sentence: back matter printed in the text column belongs in 07, not 10. r009 judged two such blocks as misplaced in the first p010 run.
- Results (2026-12-18, counts only): p011 removed the placeholders but not the omissions. natmeth24: 3 of 69 references, recall 0.27. natgen-review14: 1 of 165 references, recall 0.10; 04 and 08 each say the text "could not be transcribed within this response". Not judged (judge count stays 64). Reported in issue [#44](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/44). The full p010/p011 run is stopped until #44 is decided.

## Single runs outside the loop (2026-12-20, user decision)

- Purpose: separate the effect of the model from the effect of the prompt. p009 to p010 changed both.
- Runs: p011 on natgen-review14, Codex track: `gpt-6.3-astra` `medium`, `gpt-6.1-terra` `high`, `gpt-6.3-astra` `low`. One run each. Then p011 on natmeth24 with `gpt-6.3-astra` `low` and `medium`, one run each. No judge, no new prompt version, no repetition.
- Result: astra transcribed the whole paper at both efforts, on both papers. terra at `high` refused. Values and limits: [history, section 5](../../LLM-parser-decisions-and-experiments-history.md#5-model-and-effort-comparison-2026-12-18-to-2026-12-20).
- The caps do not change: prompt version p011, judge 64 of 100.
