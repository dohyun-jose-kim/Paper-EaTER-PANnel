# REFERENCES of LLM-based PDF parsers

This folder holds the prior research and program survey. The survey is a prerequisite for `PROTOCOLS/v0.1`.

Status: **surveyed, not verified** (updated 2026-12-17). The survey ran on 2026-12-14 in five categories (A–E, 87 entries in `*/entries/`, with a `SUMMARY.md` per category). Every entry has `verification: not-verified`.

## Purpose

The survey answers these questions before the protocol is fixed:

1. Which published methods and programs convert scientific PDFs to structured text with an LLM or VLM?
2. Which output schemas do they use for bibliographic data, figure captions, tables, equations, and heading hierarchy?
3. Which benchmarks and metrics exist for PDF-to-Markdown or document-structure quality?
4. Which of these can serve as additional baselines next to `001`?

## Planned scope (Proposed, not confirmed)

| Category | Examples of what to record |
|---|---|
| A. Papers and preprints | VLM/LLM document parsing methods, scientific-PDF conversion, OCR-free models |
| B. Programs and libraries | Open-source and commercial parsers, with their model dependency |
| C. Benchmarks and metrics | Datasets and scores for layout, reading order, headings, tables, and formulas |
| D. Practitioner pipelines | Published workflows that feed PDFs to general-purpose LLMs |
| E. Unconstrained general search | Anything relevant to the survey questions that A–D do not cover. No category constraint. (Added by the user, 2026-12-14.) |

Each category has its own directory:

```
REFERENCES-of-LLM-based-pdf-parser/
├── A-Papers-and-preprints/
├── B-Programs-and-libraries/
├── C-Benchmarks-and-metrics/
├── D-Practitioner-pipelines/
└── E-Unconstrained-general-search/
```

## Survey execution rules (Confirmed by the user, 2026-12-14)

- Each category is surveyed independently. Each run uses its category directory as its own workspace and writes only there.
- A run does not read or depend on the other category directories.
- Overlap between categories is allowed. Category E may repeat entries from A–D. Do not deduplicate during the survey. Reconcile overlaps after all runs finish.

## Isolation (LLM-Confirmed, 2026-12-14)

The user requested that a run cannot read outside its workspace. `_runner/survey.sb` enforces this with macOS Seatbelt (`sandbox-exec`) around the whole Codex process:

- Under `$HOME`, a run can read and write only its category directory and `~/.codex`. File metadata (`stat`) stays available for path resolution; file contents and directory listings do not.
- `SURVEY-INSTRUCTIONS.md` and `ENTRY-TEMPLATE.md` are read-only inside the run.
- Network access is open, because web search needs it.
- Codex's own sandbox is bypassed, because the outer sandbox confines the process.

Verified on 2026-12-14 with shell tests (16/16 as expected) and one `codex exec` smoke test (own file readable; parent, sibling, `~/.zshrc` unreadable; instruction file not writable). Web search inside the sandbox was not tested before the first run.

## Output format (LLM-Confirmed, 2026-12-14)

The user delegated the output format. The single source is `_runner/`:

| File | Role |
|---|---|
| `_runner/instructions.template.md` | Rules and required output; rendered to `<category>/SURVEY-INSTRUCTIONS.md` |
| `_runner/entry.template.md` | Entry frontmatter and sections; rendered to `<category>/ENTRY-TEMPLATE.md` |
| `_runner/categories.tsv` | Category ID, directory, name, and scope text |

Each category directory receives this output from its run:

```
<category>/
├── SURVEY-INSTRUCTIONS.md   (read-only, generated)
├── ENTRY-TEMPLATE.md        (read-only, generated)
├── entries/<slug>.md        one file per item
├── INDEX.md                 one table row per entry
├── SUMMARY.md               answers to Q1–Q4, schema comparison, protocol proposals, gaps
└── RUN-NOTES.md             search queries, failed sources, exclusions
```

Every entry has `verification: not-verified`. Reported claims and independent verification stay separate.

## Running

```sh
python3 _runner/setup_workspaces.py        # render instructions (use --force to overwrite)
_runner/run_survey.sh A                    # one category
_runner/run_all.sh                         # A–E in parallel
```

Defaults: `MODEL=gpt-6.3-astra`, `EFFORT=medium`, live web search on. Each run writes `_runs/<ID>-<timestamp>.{jsonl,stderr,meta}`. The runner shell writes these files, not Codex.
