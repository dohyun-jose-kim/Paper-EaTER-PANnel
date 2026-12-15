# Protocol decisions

This file is the cumulative decision record for the LLM-feed protocol. Each protocol version appends rows. Do not delete or rewrite old rows. Mark a superseded row as "Superseded by #N" instead.

- Human-authored base specification: [`protocol--FULL-HUMAN-v0.1.1.md`](protocol--FULL-HUMAN-v0.1.1.md). The agent does not edit this file.
- Current protocol version: [`Protocol-for-LLM-Feed-v0.1.5.md`](Protocol-for-LLM-Feed-v0.1.5.md). Previous: [`v0.1.4`](Protocol-for-LLM-Feed-v0.1.4.md), [`v0.1.3`](Protocol-for-LLM-Feed-v0.1.3.md), [`v0.1.2`](Protocol-for-LLM-Feed-v0.1.2.md).

## Status categories

| Status | Meaning |
|---|---|
| Confirmed (user) | The user selected this option explicitly. |
| Tentative | The user accepted the content. A detail, such as a name, may change. |
| LLM-Confirmed | A scoped engineering selection by the agent that applies an existing decision. Not a user decision and not experimentally verified. |
| LLM-Proposed | Proposed by the agent. Not accepted. |
| Open | Not decided. Listed under "Open items". |

## Decision table

All decisions below were made in a structured dialogue on 2026-12-14 and 2026-12-15. The agent presented the alternatives side by side with the same example data, and the user chose one. Each decision applies to the output structure, not to the method.

| # | Date | Topic | Decision | Alternatives considered | Status | Version |
|---|---|---|---|---|---|---|
| 1 | 2026-12-15 | Syntax for semantic information on figures and tables (ID, page, bbox, panels) | A fenced `json` block under each figure or table heading. The body stays standard Markdown. This matches the JSON metadata rule (v0.1.1 §3.1). | HTML comments (`<!-- id=… -->`); Pandoc/MyST attributes (`{#id key=value}`, `:::` divs) | Confirmed (user) | v0.1.2 |
| 2 | 2026-12-15 | Source location of Main Text paragraphs | None in this version. Page information exists only in the figure and table JSON blocks. Revisit with the verification UI (v0.1.1 §8). | Section-level page range in JSON; paragraph-level page and join markers | Confirmed (user), deferred | v0.1.2 |
| 3 | 2026-12-15 | Heading levels | The paper title is the only `#`. Fixed sections are `##`. Original headings start at `###`, so four original levels fit (`###`–`######`). Figure and table entries in section 03 are `###`. | Fixed sections as `#`, with original headings from `##` and the title in metadata only | Confirmed (user) | v0.1.2 |
| 4 | 2026-12-15 | Table representation | Image-first and caption-reliant. Each table keeps its original image link, the verbatim caption, its footnotes, and the JSON block. Cell-level conversion is not required. Values are read from the image when needed. | HTML table with rowspan/colspan plus image; GFM first, HTML when complex; flattened GFM with full header paths plus image | Confirmed (user, "for now") | v0.1.2 |
| 5 | 2026-12-15 | In-text references (for example "Fig. 2a", "Table 1", "[12]") | Verbatim, with no links. Readers locate the target heading themselves. | Verbatim text with links added later by code; links written by the LLM | Confirmed (user) | v0.1.2 |
| 6 | 2026-12-15 | Back matter and the number of top-level sections | Nine sections. Two are added to the seven in v0.1.1: 06 Resources (Data and Code availability, repositories, accession IDs) and 07 Declarations (Acknowledgements, Funding, Author contributions, Competing interests). Methods stays in 04. | All back matter in 05; resources in 05 with declarations in the 01 JSON; back matter left in 04 in original order | Confirmed (user). The name "Declarations" is tentative. | v0.1.2 |
| 7 | 2026-12-15 | Figure panels | A label list only (`"panels": ["a", "b", "c"]`). Keep the whole figure image and the verbatim caption. No panel crops and no caption splitting. The caption carries the panel-to-description mapping. | Panel crops with bbox values; panel crops plus caption split per panel | Confirmed (user) | v0.1.2 |
| 8 | 2026-12-15 | Abstract heading | The original heading is `###` under `## 02. Abstract`, for example `### Summary`. Structured-abstract parts are `####`. If the paper has no abstract heading, the text follows `##` directly. | The original heading recorded only in a JSON block | Confirmed (user) | v0.1.2 |
| 9 | 2026-12-15 | Keywords, Glossary, Key points, and Box sidebars (v0.1.1 §3.2.1) | At the end of 02 Abstract, after the abstract text. Each item keeps its original heading as `###`. | Keywords in 01 and the rest in 02; Box items in 03 as display items; original positions in 04 | Confirmed (user) | v0.1.2 |
| 10 | 2026-12-15 | Reference entry format | One verbatim entry per line, with the original label (`1.`, `[12]`, or author-year). The label is the ID. No field parsing. | Verbatim entry plus a JSON block per entry | Confirmed (user) | v0.1.2 |
| 11 | 2026-12-15 | Separate supplementary PDFs | Listed only, by file name, in 09. Not converted in this version. Supplementary content inside the main PDF is converted under 09. | Merged into the main Markdown under 09; converted into a separate Markdown file | Confirmed (user) | v0.1.2 |
| 12 | 2026-12-15 | Scope of 06 Resources (prompt loop P-2) | Only the paper's own availability statements, verbatim. No URLs or identifiers from 08 References or other sections. Placeholder `_No resources section in the source._` when there is no statement. | v0.1.4 wording "printed links or identifiers", which two judges read in opposite ways (copy reference URLs into 06; or not) | Confirmed (user) | v0.1.5 |
| 13 | 2026-12-15 | 09 for a separate supplementary file with no printed name (prompt loop P-3; refines 11) | One line `Separate supplementary file (not converted in this version): <printed URL or DOI>`. The original statement stays in its block (for example 07); the line is a pointer, not a duplicate. Fallback when neither URL nor DOI is printed: `not named in the source` (LLM-Proposed). | 09 empty; 09 holds the statement and 07 drops it | Confirmed (user); fallback LLM-Proposed | v0.1.5 |
| 14 | 2026-12-15 | Corresponding-author e-mail (prompt loop P-5) | Kept in `corresponding_authors` after the name, verbatim: `"B. Author (b.author@example.org)"`. Name only when no address is printed. | Not kept (the address is dropped) | Confirmed (user) | v0.1.5 |
| 15 | 2026-12-15 | Position of figures and tables in the final Markdown | Every figure and table entry has `page` and `bbox`, whether or not image files are made. `null` is not allowed in the final Markdown. | v0.1.5 rule: `bbox` may be `null` if unknown | Confirmed (user) | v0.1.6 (not written yet) |

## Notes on individual decisions

- **Decision 4.** The options were compared against the LLM-Wiki method of JoonAn30 (gist `joonan30/cbce305684d079dbe9a3fbaefe4e3959`). That gist states that "tables that are images" are invisible to text search, and that table columns can be reordered or merged. With decision 4, a table's numbers are not searchable as text. Only its caption is. The user accepted this trade-off for this version.
- **Decision 9.** Agent interpretation: Keywords also go at the end of 02. Whether the 01 JSON also keeps a `keywords` field is open (O-3).

## Corrections and clarifications

A correction fixes an author error in the protocol text, so that the text agrees with the decisions above. A clarification states in the text a consequence that already follows from a decision or from v0.1.1. Neither is a decision. Neither adds a new design choice. The user asked for C1–C5 on 2026-12-15, and for C6–C10 ("clear items only") on the same day.

| # | Date | Source | Error in the earlier version | Correction | Version |
|---|---|---|---|---|---|
| C1 | 2026-12-15 | AGY review, K1 | The v0.1.2 mini-example filled `"language": "en"`, but the 01 rule forbids inferred values. | The mini-example sets `"language": null`. | v0.1.3 |
| C2 | 2026-12-15 | AGY review, K2 | The rule asked for the printed label, but the example heading was `### Figure 1` while the caption printed `Fig. 1`. | The heading uses the label exactly as the caption prints it. The example heading is `### Fig. 1`. | v0.1.3 |
| C3 | 2026-12-15 | AGY review, K3 | Section 03 said that generated descriptions are not part of the version, and then gave a rule for generated text. | Generated descriptions must not be added. The second sentence is removed. | v0.1.3 |
| C4 | 2026-12-15 | AGY review, K4 | Sections 05, 06, and 07 applied the `###` original-heading rule, although O-4 was open. | The rule stays, so the protocol remains executable, but it is marked as provisional until O-4 is decided. | v0.1.3 |
| C5 | 2026-12-15 | AGY review, K5 | The mini-example gave different keywords in 01 (`["example"]`) and 02 (`example; placeholder`). | Both give the same keywords. O-3 stays open. | v0.1.3 |
| C6 | 2026-12-15 | AGY review, K8 | The 04 rule "keep the original section order" did not name the exception of D9. | The 04 rule names it: Box sidebars and Glossary items move to 02. D9 is unchanged. | v0.1.4 |
| C7 | 2026-12-15 | AGY review, K9 | The text did not say where Methods goes when the paper prints it after the References. | Methods is still the last part of 04 (D6). | v0.1.4 |
| C8 | 2026-12-15 | AGY review, K10 | The text named the deferral of "Source Traceability" (D2) but not the deferrals that D7 and D5 make. | The subfigure part of "Object Integrity" (D7) and the linking part of "Referential Integrity" (D5) are named as deferred. | v0.1.4 |
| C9 | 2026-12-15 | AGY review, E11 | A combined heading such as "Discussion and Conclusions" had no stated placement. | It stays in 04, because v0.1.1 §3.5.2 takes only a conclusion outside the Discussion. | v0.1.4 |
| C10 | 2026-12-15 | AGY review, E9 | Reference entries on consecutive lines render as one Markdown paragraph, which breaks "one entry per line" (D10). | Entries are separated by one blank line. No characters are added to an entry. | v0.1.4 |
| C11 | 2026-12-15 | Prompt loop, P-1 (LLM-Confirmed) | The text did not say where a conclusion printed as a subsection inside Results goes. Workers moved it to 05. | It stays in 04 at its original position and level. This applies C9 ("outside the Discussion"). | v0.1.5 |
| C12 | 2026-12-15 | Prompt loop, P-4 (LLM-Confirmed) | "No other characters" in 08 did not name Markdown emphasis or escape backslashes. Workers added both. | Both are named as added characters. This applies D10. | v0.1.5 |

Review record: [`reviews/2026-12-15-agy-v0.1.2/`](reviews/2026-12-15-agy-v0.1.2/README.md). Prompt-loop record: `../../PROMPT-LOOP/protocol-clarifications.md` and `../../PROMPT-LOOP/REPORT.md` (C11, C12, D12–D14).

## Open items

### Output structure

| ID | Item |
|---|---|
| O-1 | Equation notation: LaTeX or verbatim text. |
| O-2 | Footnotes in the Main Text: position and format. |
| O-3 | Whether 01 Bibliographic Metadata also keeps a `keywords` field, which would duplicate decision 9. |
| O-4 | Whether the original-heading rule of decision 8 extends to other fixed sections, for example "Concluding remarks" under 05. v0.1.3 applies it provisionally in 05, 06, and 07 (C4). |
| O-5 | The final name of section 07 (now "Declarations"). |
| O-6 | The form of the final output: one Markdown file only, or a Markdown file with a `figures/` folder. Markdown only loses table values unless decision 4 changes. Both forms keep `page` and `bbox` (decision 15). Examples: [`OUTPUT-FORMAT/`](../../OUTPUT-FORMAT/README.md). |

### Method (not yet discussed)

| ID | Item |
|---|---|
| M-1 | Execution mode: end-to-end LLM conversion first, or the three-stage hybrid of v0.1.1 §5. |
| M-2 | Arm definitions and enforcement per CLI (Claude Code, Codex, Antigravity). `codex exec` attaches images only, not PDFs. The PDF input path of `agy` is unknown. |
| M-3 | Who produces figure image files when the model cannot write image bytes (native-only arm). |
| M-4 | The prompt. |
| M-5 | Pilot paper and evaluation method. |
| M-6 | How to fill a `bbox` that the model does not give (decision 15). In all prompt-loop runs (p001 to p009), Codex gave a `bbox` for 180 of 180 entries and agy for 0 of 149. Their inputs were different; see [`OUTPUT-FORMAT/`](../../OUTPUT-FORMAT/README.md#codex-gives-positions-agy-does-not). |
