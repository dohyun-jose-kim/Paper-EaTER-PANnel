# Protocol v0.1-draft

Status: **draft, blocked**. This version waits for the survey in `../../REFERENCES-of-LLM-based-pdf-parser/`.

## Protocol components

| Component | Current content | Status |
|---|---|---|
| Arms | Two arms per model: `native-only` and `tool-allowed`. | Provisionally accepted (user) |
| Arm enforcement | How to forbid and audit code-based extractors in each CLI. | Unresolved |
| Input set | Candidate: the 7 PDFs in `testdata/local/inbox` (221 pages), as used in `001`. | Proposed |
| Models | `002` Codex / gpt-6.1-terra, `003` Claude / claude-sonnet-5-5, `004` Antigravity / gemini-4-neon. Effort: Medium. | From the `000_1` folder plan |
| Prompt | — | Unresolved |
| Output tar schema | — | Unresolved |
| Run log and cost record | — | Unresolved |

## Changes from the previous version

None. This is the first version.
