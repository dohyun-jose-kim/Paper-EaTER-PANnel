# OUTPUT-FORMAT

This folder compares two forms of the final output for one paper. On 2026-12-17 the user chose **form B, Markdown with figures** (decision 16 in [`protocol-decisions.md`](../PROTOCOLS/v0.1-draft/protocol-decisions.md#decision-table); this closes O-6). The comparison below is kept as the basis of that choice. Related issue: [#18](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/18).

Both forms use the Markdown structure of [protocol v0.1.5](../PROTOCOLS/v0.1-draft/Protocol-for-LLM-Feed-v0.1.5.md). The examples are not updated to [v0.1.6](../PROTOCOLS/v0.1-draft/Protocol-for-LLM-Feed-v0.1.6.md), which adds section 10 and display-equation entries. Metadata and captions are inside the Markdown file. Every figure and table entry also has its position (`page` and `bbox`) there, whether or not image files are made (D15, Confirmed by the user). An image can therefore always be cropped from the PDF later.

| | [A. Markdown only](A-md-only/paper.md) | [B. Markdown with figures](B-md-with-figures/paper.md) |
|---|---|---|
| Files | `paper.md` | `paper.md` and `figures/*.png` |
| Figures | Caption, page, and `bbox` only. The reader needs the PDF to see the figure. | Visible through the image link. |
| Table values | Absent, unless the table is transcribed as text. This changes decision D4 and adds a risk of transcription errors. | Kept in the image. They are not searchable as text. |
| Handling | One file. | The folder must stay together, or the links break. |

## Examples

- **Paper:** the Nature Genetics pangenome review in `000_0-pdf_ingest_Comparison_Results/` at the repository root.
- **Text:** the Codex output of prompt p009 (`20261215T171834__codex-p009__natgen-review14__r1`), not edited. It has two known errors in section 04: citation 15 is written as a superscript, and "ultralong" is written as "ultra-long".
- **Difference:** A is B without the three image links. All other text is the same.
- **Images in B:** cropped from the PDF with Poppler `pdftoppm` at 200 dpi, from the `page` and `bbox` in the Markdown, with a margin of 4 points.
- **Limit:** this paper has no table entry, so the examples do not show the table question.

## Position check for p009

The sheets in `bbox-check-p009/` show PDF pages with the `bbox` values that Codex wrote (red boxes). They cover 44 figures and tables from six papers.

- [Sheet 1](bbox-check-p009/sheet1.png), [sheet 2](bbox-check-p009/sheet2.png), [sheet 3](bbox-check-p009/sheet3.png).
- **Codex:** all 44 boxes are on the correct figure or table. Some boxes are tight and can cut labels at the edge. This was a visual check at low resolution.
- **agy:** all 44 `bbox` values are `null`, so its output cannot be cropped and does not meet D15. See the next section.
- The p009 runs produced no image files. Since decision D22 (2026-12-17), Poppler `pdftoppm -cropbox` crops them from `page` and `bbox`; see [`SCRIPTS-without-LLM/`](../SCRIPTS-without-LLM/README.md).
- Sheet 1 cuts the lower part of `biorxiv33 fig-1`.

The pages and figures belong to the authors or publishers of the papers.

## Codex gives positions, agy does not

Count of the `bbox` values in all completed prompt-loop runs of 2026-12-15 (p001 to p009):

| Worker | Model | Runs | Entries with `bbox` | Entries with `null` |
|---|---|---:|---:|---:|
| Codex | `gpt-6.3-astra`, medium | 30 | 180 | 0 |
| agy | `gemini-4-neon-high` | 26 | 0 | 144 |
| agy | `claude-sonnet-5-5-high` | 1 | 0 | 5 |

- **Input difference:** Codex received page images at 130 dpi, the text layer, and a rule to convert pixels to PDF points. agy received only the PDF file and no conversion rule.
- **Limit of this result:** it describes this setup. It does not show that agy or its models cannot give positions. The input difference is a likely cause, but no run tested it.
- **Accuracy:** the Codex boxes were checked by eye for p009 only (44 entries).
