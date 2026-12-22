# SCRIPTS-without-LLM

Scripts that check or complete a converted Markdown file against its source PDF. They use Poppler (`pdftotext`, `pdfinfo`, `pdftoppm`) and the Python standard library. No model is called.

- Protocol: [`v0.1.6`](../PROTOCOLS/v0.1-draft/Protocol-for-LLM-Feed-v0.1.6.md), decisions D15, D17–D19, D21–D24 and C13 in [`protocol-decisions.md`](../PROTOCOLS/v0.1-draft/protocol-decisions.md).
- Issues: [#33](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/33) (LLM-free checks) and [#39](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/39) (page box).
- Status: first version 2026-12-17. Equation-number check, fixtures and test added 2026-12-18. Tested on synthetic fixtures and on the local prompt-loop outputs of p009 (6 papers, Codex and agy). Those outputs follow v0.1.5, so they have no section 10 and no equation entries.

## Scripts

| Script | Purpose | Rule |
|---|---|---|
| [`crop_figure_and_table_images_from_pdf_with_pdftoppm.py`](crop_figure_and_table_images_from_pdf_with_pdftoppm.py) | Crops `figures/<id>.png` from `page` and `bbox`, for figures, tables, and display equations (D24). With `--check-only`, it reports `bbox: null`, invalid boxes, and image links without a usable box. | D15, D21–D24, C13 |
| [`check_converted_markdown_against_pdf_without_llm.py`](check_converted_markdown_against_pdf_without_llm.py) | Reports baseline citations written as `<sup>`, version numbers and DOIs that differ from the text layer, text at the page edges with the section where it appears, printed equation numbers without a matching `eq-N` entry, and signs of omitted text (completeness). `--text-only-counts` leaves quoted text out. | D19, D17, D18, D24, verbatim rule, completeness |
| [`test_scripts_on_synthetic_cropbox_and_rotation_fixtures.py`](test_scripts_on_synthetic_cropbox_and_rotation_fixtures.py) | Runs both scripts on the fixtures and compares the results with coordinates from the fixture geometry. | C13, D23 |
| [`fixtures/make_synthetic_pdfs_with_cropbox_offset_and_rotation.py`](fixtures/make_synthetic_pdfs_with_cropbox_offset_and_rotation.py) | Writes the four fixture PDFs and the expected coordinates. | C13, D23 |

```sh
python3 crop_figure_and_table_images_from_pdf_with_pdftoppm.py paper.pdf paper.md            # writes figures/
python3 crop_figure_and_table_images_from_pdf_with_pdftoppm.py paper.pdf paper.md --check-only
python3 check_converted_markdown_against_pdf_without_llm.py paper.pdf paper.md --text-only-counts
python3 test_scripts_on_synthetic_cropbox_and_rotation_fixtures.py -v
```

## Fixtures

[`fixtures/`](fixtures/) holds four one-page PDFs with no paper text. They share one layout in the displayed frame (CropBox after rotation, origin top-left). Only the page boxes and `/Rotate` differ: `media-equals-crop.pdf` (control), `cropbox-offset.pdf` (offsets of 30, 50, 52 and 42 points), `rotate-90.pdf`, and `cropbox-offset-and-rotate-90.pdf`. One Markdown file, [`converted-markdown-for-all-synthetic-fixtures.md`](fixtures/converted-markdown-for-all-synthetic-fixtures.md), applies to all four. It has the figure `fig-1` (a black square), the equation `eq-1` with its number `(1)`, an inline `(3)`, and a footer in section 10. It leaves out equation `(2)` on purpose.

The test checks, for each PDF: the displayed page size; the `pdftotext -bbox -cropbox` boxes of the marker and the equation numbers; that the crop of `fig-1` has the square in its centre and white margins; that `(1)` is matched inside `eq-1`, `(2)` is reported as missing, and `(3)` is ignored; and that the footer is found at the bottom edge in section 10.

Results on 2026-12-18 (Poppler 26.12.0): all four tests pass on all four PDFs. Two altered copies of the scripts fail the test, as intended: a crop without `-cropbox` fails on `cropbox-offset.pdf`; a page-edge band from the unrotated page height fails on both rotated PDFs.

Poppler detail: for `/Rotate 90`, `pdftotext -bbox -cropbox` gives word boxes after rotation but the `<page>` width and height before rotation. The check script swaps the page size for `/Rotate` 90 or 270. `pdftoppm -cropbox` renders after rotation.

## Results on the p009 outputs

Counts only; paper text stays local. Codex and agy give the same counts for identifiers and page edges.

- **Crop (2026-12-17, unchanged).** Codex: every entry cropped (44 entries). agy: every entry has `bbox: null` and an image link without a box (44 entries).
- **Citations (unchanged).** natgen-review14 has 2 baseline citations after `reference`. Codex wrote 1 of 2 as `<sup>`, agy 2 of 2. natmeth24: 3 of 3 written correctly by both workers.
- **Identifiers (unchanged).** Mismatches in 3 of 6 papers; see the false-positive list.
- **Page edges (2026-12-18).** Repeated segments: 28 in 6 papers. 26 are running headers or footers. Single segments: 131.
- **Equation numbers (2026-12-18).** 2 printed numbers found, both in natmeth24, both true equation numbers. No output has `eq-N` entries yet (v0.1.5), so both are reported as numbers without an entry.

## False positives and unexplained mismatches

"Confirmed" means an agent checked the case locally against the PDF (the rendered page or the text layer). "Likely" means not checked item by item.

| Check | Case | Count | Status |
|---|---|---|---|
| Identifiers | natmeth24: 11 version numbers and 1 DOI are on pages 22–23, which have no text layer | 12 | Confirmed false positive (pages rendered and read) |
| Identifiers | biorxiv33: 1 DOI split over two text-layer lines with other text between them | 1 | Confirmed false positive |
| Identifiers | nar10: 1 DOI inside a vertical download stamp at the side margin; the Markdown leaves it out | 1 | Not a false positive under v0.1.6 (section 10). The page-edge check misses it (side margin) |
| Page edges, repeated | Superscript citation lists such as `9,10` at the page edge | 5 (natcomm12, natgen-review14) | Confirmed; removed on 2026-12-18 (segments without a letter are dropped) |
| Page edges, repeated | Figure panel labels `a`, `b` at the page edge | 2 (natcomm19) | Confirmed false positive; reported as `too_short` |
| Page edges, single | Body lines, reference entries, captions, and table cells that reach the edge band | most of 131 | Likely false positives; weak by design |
| Equation numbers | A table cell with a compound label such as `(11)`, alone on its row | 1 (a local PDF outside the prompt-loop set) | Confirmed false positive; reported as `alone_on_row` |

## Remaining checks

p010 and p011 were run on one and two papers ([history](../../LLM-parser-decisions-and-experiments-history.md#5-model-and-effort-comparison-2026-12-18-to-2026-12-20)). Four p011 outputs are complete, two each for natgen-review14 and natmeth24. Both natmeth24 outputs have an `eq-N` entry for each of the 2 printed equation numbers, and each number is inside its `bbox`. Two numbers from one paper do not establish display-equation completeness. Section 10 coverage is not established.

## Limits

- **Citations:** only numbers directly after `ref.`, `refs.`, `reference`, or `references` on the same line. A height ratio of 0.90 or more counts as the baseline. Other baseline citations are not checked.
- **Identifiers:** version numbers need three or more numeric parts (`2.0.0`, `v0.1.29`); `2.0` is not checked. Pages without a text layer cannot be checked; the report lists them in `pages_without_text_layer`. A token that the text layer splits out of reading order is a false positive.
- **Page edges:** the band is the top and bottom 7% of the displayed page. Side margins are not checked. Single segments include body lines that reach the edge, so they are weak candidates. Repeated segments are reliable for running headers and footers. Segments without a letter are dropped. Short segments (under 12 characters) are reported as `too_short` and not located.
- **Completeness (2026-12-18):** placeholders such as `[Text omitted.]`, `[...]`, or "omitted for brevity" are counted per section. The last reference number of the PDF is the largest N such that at least 90% of the words `1.` to `N.` occur after the first `References` heading; on the six p009 papers it equals the number of 08 entries in every case. Recall is the share of the text layer's 8-word sequences that the Markdown contains. The check reports; it sets no threshold. Author-year reference lists give no number.
- **Equation numbers:** a printed number is an `(N)` token (`(1)`, `(2a)`, `(S1)`, `(3.1)`) set apart by more than 15 points from the words to its left and right on its row. A number in running text is not counted. `with_text_left`: the equation is on the same row. `alone_on_row`: a number centred on a multi-line equation, or a table cell. The Markdown number is the last `(N)` or `\tag{N}` in the paragraph before the `json` block, extended back to an opening `$$`. Unnumbered and multi-line equations are counted, not judged. Equation numbers drawn as images or without a text layer are not found. Numbers in other forms, such as `[1]` or `Eq. 1`, are not found.
- **Page box:** both scripts use the CropBox (`-cropbox`), as decision D23 requires. On the 240 local test pages both boxes are equal and no page is rotated, so the p009 results do not depend on the page box. The fixtures test the other cases.
- The scripts do not decide pass or fail. They give evidence for a review.
