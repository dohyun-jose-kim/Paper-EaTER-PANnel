# Protocol v0.1-draft

Status: **draft** (updated 2026-12-17). The survey in `../../REFERENCES-of-LLM-based-pdf-parser/` was run on 2026-12-14. The current text is [`Protocol-for-LLM-Feed-v0.1.6.md`](Protocol-for-LLM-Feed-v0.1.6.md). The decision record is [`protocol-decisions.md`](protocol-decisions.md); it takes precedence over this table.

## Protocol components

| Component | Current content | Status |
|---|---|---|
| Arms | Two arms per model: `native-only` and `tool-allowed`. | Provisionally accepted (user) |
| Arm enforcement | How to forbid and audit code-based extractors in each CLI. | Unresolved |
| Input set | Candidate: the 7 PDFs in `testdata/local/inbox` (221 pages), as used in `001`. | Proposed |
| Models | `002` Codex / gpt-6.1-terra, `003` Claude / claude-sonnet-5-5, `004` Antigravity / gemini-4-neon. Effort: Medium. | From the `000_1` folder plan. The prompt loop of 2026-12-15 used Codex `gpt-6.3-astra` (medium) and agy `gemini-4-neon-high`. |
| Prompt | Last evaluated prompt: [`FINAL-PROMPT-p009.md`](../../PROMPT-LOOP/FINAL-PROMPT-p009.md), based on v0.1.5. It passed 4 of 6 papers (Codex) and 3 of 6 (agy). For v0.1.6: [`prompts/p010-base.md`](../../PROMPT-LOOP/prompts/p010-base.md) (2026-12-17), not run. | Unresolved (M-4) |
| Output form | One Markdown file with a `figures/` folder (D16). Images are cropped with Poppler `pdftoppm -cropbox` (D22, D23). Replaces the earlier "output tar schema" item. | Confirmed (user) |
| Run log and cost record | — | Unresolved |

## Changes from the previous version

Each protocol file states its changes from the previous file (v0.1.2 to v0.1.6).
