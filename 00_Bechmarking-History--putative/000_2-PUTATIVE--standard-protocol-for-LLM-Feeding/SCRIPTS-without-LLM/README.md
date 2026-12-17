# SCRIPTS-without-LLM

Scripts that check or complete a converted Markdown file against its source PDF. They use Poppler (`pdftotext`, `pdfinfo`, `pdftoppm`) and the Python standard library. No model is called.

- Protocol: [`v0.1.6`](../PROTOCOLS/v0.1-draft/Protocol-for-LLM-Feed-v0.1.6.md), decisions D15, D17–D19, D21–D24 and C13 in [`protocol-decisions.md`](../PROTOCOLS/v0.1-draft/protocol-decisions.md).
- Issue: [#33](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/33) (published 2026-12-17).
- Status: first version, 2026-12-17. Tested only on the local prompt-loop outputs of p009 (6 papers, Codex and agy). Those outputs follow v0.1.5, so they have no section 10.

## Scripts

| Script | Purpose | Rule |
|---|---|---|
| [`crop_figure_and_table_images_from_pdf_with_pdftoppm.py`](crop_figure_and_table_images_from_pdf_with_pdftoppm.py) | Crops `figures/<id>.png` from `page` and `bbox`, for figures, tables, and display equations (D24). With `--check-only`, it reports `bbox: null`, invalid boxes, and image links without a usable box. | D15, D21–D24, C13 |
| [`check_converted_markdown_against_pdf_without_llm.py`](check_converted_markdown_against_pdf_without_llm.py) | Reports baseline citations written as `<sup>`, version numbers and DOIs that differ from the text layer, and text at the page edges with the section where it appears. `--text-only-counts` leaves quoted text out. | D19, D17, D18, verbatim rule |

```sh
python3 crop_figure_and_table_images_from_pdf_with_pdftoppm.py paper.pdf paper.md            # writes figures/
python3 crop_figure_and_table_images_from_pdf_with_pdftoppm.py paper.pdf paper.md --check-only
python3 check_converted_markdown_against_pdf_without_llm.py paper.pdf paper.md --text-only-counts
```

## Results on the p009 outputs (2026-12-17)

- **Crop.** Codex outputs: every entry cropped (for example 7 of 7 in biorxiv33, 4 of 4 in nar10). agy outputs: every entry has `bbox: null` and an image link without a box (7 of 7, 4 of 4). On the form B example, the crops differ from the published files by at most 1 pixel per side. The script rounds the box outward; the example used a different rounding.
- **Citations.** natgen-review14 has 2 baseline citations after `reference`. The script finds Codex 1 of 2 and agy 2 of 2 written as `<sup>`. This agrees with the prompt-loop report. natmeth24: 3 of 3 written correctly by both workers.
- **Identifiers.** After the line-break fix, mismatches remain in 3 of 6 papers. natmeth24: 11 version numbers and 1 DOI are not in the text layer; pages 22–24 have no text layer, and the tokens probably come from there (not verified). biorxiv33: 1 DOI is split in the text layer and its second part stands elsewhere in the reading order. nar10: 1 DOI from a page edge is not in the Markdown; v0.1.6 puts that text in section 10.
- **Page edges.** Repeated segments find running headers and footers, for example the journal line and the author running head. Under v0.1.5 the workers left most of them out or put them in 07 (nar10). Under v0.1.6 they belong in section 10.

## Remaining checks

The [p010 prompt](../PROMPT-LOOP/prompts/p010-base.md) is available. It has not been run. The p009 evidence cannot establish section 10 coverage or display-equation completeness. The crop script uses the supplied entries. Matching printed equation numbers against `eq-N` entries remains open in [#33](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/33). Unnumbered display equations and multi-line equations need separate consideration.

Keep confirmed false positives separate from unexplained mismatches. A DOI split out of reading order can trigger a false positive. A page without a text layer gives insufficient evidence. A line inside the edge band alone cannot establish that it is a footer.

## Limits

- **Citations:** only numbers directly after `ref.`, `refs.`, `reference`, or `references` on the same line. A height ratio of 0.90 or more counts as the baseline. Other baseline citations are not checked.
- **Identifiers:** version numbers need three or more numeric parts (`2.0.0`, `v0.1.29`); `2.0` is not checked. Pages without a text layer cannot be checked; the report lists them in `pages_without_text_layer`. A token that the text layer splits out of reading order is a false positive.
- **Page edges:** the band is the top and bottom 7% of the page. Single segments include body lines that reach the edge, so they are weak candidates. Repeated segments are reliable for running headers and footers. Short segments (under 12 characters), such as superscript citation numbers, are reported as `too_short` and not located.
- **Page box:** both scripts use the CropBox (`-cropbox`), as decision D23 requires. Before D23 the crop script rendered in the MediaBox frame; on the 240 local test pages both boxes are equal, so the results above do not change. Issue [#39](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/39).
- The scripts do not decide pass or fail. They give evidence for a review.
