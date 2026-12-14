# AGY independent review of protocol v0.1.2

Date: 2026-12-15.
Target: [`Protocol-for-LLM-Feed-v0.1.2.md`](../../Protocol-for-LLM-Feed-v0.1.2.md).

## Status

These findings are review input, not decisions. Each one still needs a user decision before it changes the protocol. Accepted changes go into [`protocol-decisions.md`](../../protocol-decisions.md) with the source "AGY review 2026-12-15". The agent made the triage below, and the user has not checked it.

Follow-up:

- K1–K5 are corrected in [`Protocol-for-LLM-Feed-v0.1.3.md`](../../Protocol-for-LLM-Feed-v0.1.3.md) (C1–C5 in the decision record).
- K8, K9, K10, E11, and E9 are clarified in [`Protocol-for-LLM-Feed-v0.1.4.md`](../../Protocol-for-LLM-Feed-v0.1.4.md) (C6–C10).
- The other clusters are not yet addressed. Most of them need a user decision.

## Purpose

An agent (Claude) wrote v0.1.2. A reviewer from a different model family checks it, so that the author model's self-preference does not hide defects.

## Setup

| Item | Value |
|---|---|
| Reviewer | `agy` 1.5.30, model `gemini-4-neon-high` (the user's agy default) |
| Mode | `-p`, one turn, no tool use, `--output-format json`, `--json-schema setup/schema.json` |
| Brief | [`setup/brief-common.md`](setup/brief-common.md). It does not include the author's analysis, so the reviewer is not anchored to it. |
| Input | The documents are embedded in the prompt after the brief, between `BEGIN/END DOCUMENT` markers. |
| Sandbox | [`setup/review.sb`](setup/review.sb) (macOS Seatbelt) and [`setup/run.sh`](setup/run.sh). Reads under `$HOME` are denied, except the agy binary, agy state, and the keychain. agy memory (`brain/`, `implicit/`) is denied. The arm folder is readable and not writable. |
| Isolation test | Done before the runs. A repo read failed, an arm-folder read succeeded, and an arm-folder write failed. |

`run.sh` holds the session scratchpad path. Change `SP` before you run it again.

### Arms

| Arm | Documents given | Question it answers |
|---|---|---|
| A | v0.1.2 only | Can an executing LLM, which receives only v0.1.2, follow it? |
| B | v0.1.2 + `protocol--FULL-HUMAN-v0.1.1.md` | Does v0.1.2 keep the intent of the human spec? |
| C | B + `protocol-decisions.md` | Is v0.1.2 consistent with the decision record? |

Each arm ran once, in parallel, in a separate folder. No arm saw the output of another arm.

## Results

| Arm | Findings | High | Medium | Low | Run time |
|---|---|---|---|---|---|
| A | 24 | 14 | 10 | 0 | 224 s |
| B | 25 | 11 | 13 | 1 | 221 s |
| C | 23 | 12 | 11 | 0 | 242 s |

Raw output: [`raw/review-A.json`](raw/review-A.json), [`raw/review-B.json`](raw/review-B.json), [`raw/review-C.json`](raw/review-C.json). The `structured_output` field holds the findings.

**Check.** A script compared every `evidence` quote with the input documents, after whitespace normalization. All 72 quotes were found verbatim. This shows that the quotes are real. It does not show that the findings are correct.

## Triage

The agent grouped the 72 findings into 30 clusters. A cell gives the finding IDs of that arm.

Cluster prefixes: K = consistency, E = executability, V = coverage.

| # | Cluster | A | B | C | Note |
|---|---|---|---|---|---|
| K1 | The example fills `"language": "en"`, but the no-inference rule forbids it | F01 | F01 | F03 | Author error in v0.1.2 |
| K2 | The heading `### Figure 1` does not match the printed label `Fig. 1` | F03 | F02 | F04 | Author error in v0.1.2 |
| K3 | "Generated descriptions are not part of this version" conflicts with "if generated, label it" | F04 | F03 | F06 | Author error in v0.1.2 |
| K4 | O-4 is open, but 05/06/07 already apply the `###` original-heading rule | | | F01 | Author error in v0.1.2. Found only with the decision record. |
| K5 | The example's `keywords` values differ between 01 and 02 (O-3) | | | F05 | Author error in v0.1.2 |
| K6 | A structured abstract without a printed "Abstract" heading puts `####` directly under `##` | F02 | | F02 | Gap in D8 |
| K7 | Section 09 reuses the 03/04 rules, which causes ID, path, and heading collisions | F06 | F07 | F07 | |
| K8 | Moving Box sidebars to 02 (D9) breaks the original order in 04 | F05 | F06 | | |
| K9 | Methods printed after References conflicts with the fixed skeleton | F07 | | | |
| K10 | Referential and Object Integrity in v0.1.1 §4 are not resolved | | F05 | | Found only with v0.1.1 |
| E1 | The rules defer to files that the executing LLM does not receive | F08 | F08 | | The executing LLM receives v0.1.2 only |
| E2 | Types and formats of the 01 JSON fields are not defined (`null` vs `[]`, dates) | F09 | F09 | F08 | |
| E3 | The `bbox` origin and extent are not defined. An LLM cannot measure them. It is not stated who produces the images (M-3). | F11 | F10, F11 | F09 | |
| E4 | "Order of first appearance" can mean layout order or first citation | F12 | F12 | F10 | |
| E5 | No marker syntax for unreadable gaps | F13 | F14 | F11 | |
| E6 | Only 05 states what to write when a section is empty | F16 | F15 | F16 | |
| E7 | No fallback for headings deeper than `######`. "Record an open issue" is not a task for the executing LLM. | F10 | F13 | F12 | |
| E8 | Body URLs and accession IDs vs 06 Resources | F15 | F04 | F13 | |
| E9 | Labels for author-year references. Consecutive lines merge into one Markdown paragraph. | F17 | F16 | F14 | |
| E10 | The main PDF does not give the supplementary file name | F18 | F17 | F15 | |
| E11 | Combined headings such as "Discussion and Conclusions" | | F18 | | |
| V1 | Equations (O-1) | F19 | F19 | F17 | |
| V2 | Multi-page and rotated tables and figures | F20 | F21 | F18 | |
| V3 | Appendix and Extended Data inside the main PDF | F21 | F22 | F21, F22 | |
| V4 | Main-text footnotes and author notes (O-2) | F22 | F20 | F17, F23 | |
| V5 | Algorithm, Scheme, Theorem, and Listing floats | F23 | F23 | F21 | |
| V6 | More than one reference list (for example, Methods references) | F24 | | F22 | |
| V7 | Hyphenation, subscript and superscript, italics | F14 | F24 | F20 | |
| V8 | Page furniture (running headers, footers, line numbers) | | F20 | F19 | |
| V9 | Extra front matter (Significance, Graphical abstract, Highlights) | | F25 | F23 | |

## Observations

- All three arms found 20 of the 30 clusters.
- Each arm also found clusters that only its input made visible:
  - A stressed self-containment (E1).
  - B found unresolved principles of v0.1.1 (K10).
  - C found the mismatch between the protocol and the decision record (K4, K5).
- K1–K5 are errors that the author made while writing v0.1.2. They do not need new design work.

## Limitations

- Each arm used one model and ran once. Variance between runs was not measured.
- The findings are the reviewer's judgments. Their validity was not checked against real papers.
- The prompt told the reviewer not to use tools, and all runs completed in one turn. The sandbox blocked reads of agy memory, but it did not block agy's conversation history directory.
