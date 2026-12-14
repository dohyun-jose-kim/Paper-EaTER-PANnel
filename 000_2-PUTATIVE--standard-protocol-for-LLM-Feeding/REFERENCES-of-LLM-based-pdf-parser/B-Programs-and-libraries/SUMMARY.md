## Answers to the survey questions

**Q1. Which programs use LLMs or VLMs for scientific PDFs?** [olmocr](entries/olmocr.md) processes whole documents into reading-order Markdown. [chandra](entries/chandra.md) adds layout blocks and images. [mineru](entries/mineru.md) describes a two-stage VLM that reads selected high-resolution regions after locating them on a reduced page. [docling](entries/docling.md) offers GraniteDocling alongside a modular pipeline. [marker](entries/marker.md) offers full-page VLM recognition, hybrid processing and optional LLM refinement. [nougat](entries/nougat.md) is an earlier scientific visual transformer OCR baseline. The reviewed API pages for [mistral-ocr](entries/mistral-ocr.md) and [adobe-pdf-extract](entries/adobe-pdf-extract.md) do not establish a particular underlying LLM architecture.

**Q2. Which schemas fit the package?** [grobid](entries/grobid.md) and [cermine](entries/cermine.md) expose scholarly records in TEI and JATS. [pdffigures2](entries/pdffigures2.md) supplies the clearest explicit link between a caption and a page region. Docling's parent and child pointers support section nesting. A single Markdown file can lose those relationships. The table below distinguishes a table region from cells and a heading from its depth.

**Q3. What can be measured?**

- [olmocr](entries/olmocr.md) reports olmOCR-Bench results across more than 7,000 cases, with separate columns for mathematical material, tables, scans, multi-column content and other tasks. Its v0.4.0 score of 82.4 ± 1.1 includes 47.7 on old scans.
- [marker](entries/marker.md) describes OmniParseBench's 16,288 binary checks for text and order, table cells and layout. Its balanced mode scores below vllm on that suite and above it on the reported olmOCR suites.
- [OmniDocBench v1.5](https://github.com/opendatalab/OmniDocBench), discussed in [mineru](entries/mineru.md), averages 100 × (1 − text edit distance), table tree-edit-distance similarity (TEDS) and formula CDM. The three components isolate different errors.
- [opendataloader-pdf](entries/opendataloader-pdf.md) reports normalized reading-order, table and heading scores plus seconds per page across 200 PDFs. [grobid](entries/grobid.md) reports reference extraction and parsing F1 near 0.87 on PMC and 0.90 on bioRxiv with its deep learning citation model. [pdffigures2](entries/pdffigures2.md) points to annotated figure sets and evaluation scripts.

**Q4. Which baselines add distinct information?** Start with local [opendataloader-pdf](entries/opendataloader-pdf.md), a fixed [olmocr](entries/olmocr.md) checkpoint and the standard [docling](entries/docling.md) pipeline. These separate deterministic parsing, visual transcription and modular document analysis. Add [grobid](entries/grobid.md) for bibliographic fields and [pdffigures2](entries/pdffigures2.md) for figure pairs. [pymupdf4llm](entries/pymupdf4llm.md) and [markitdown](entries/markitdown.md) provide focused comparisons for headings and simple tables. Adobe and Mistral provide hosted comparisons where upload is allowed.

## Output schemas observed

A dash means the reviewed material did not establish that field. Features can depend on the selected mode. A heading label alone leaves depth uncertain.

| Entry | Main output | Bibliography | Figures and captions | Tables | Equations | Headings and order |
|---|---|---|---|---|---|---|
| chandra | Markdown, HTML, block JSON | — | Images and captions, source of wording unclear | Recognized | Math supported | Labeled boxes |
| olmocr | Markdown | — | — | Recognized | Recognized | Linear reading order |
| docling | Document tree, JSON, Markdown, HTML | Title, authors, references | Picture items | Structured | Formula recognition | Section tree and order |
| mineru | Markdown, JSON | — | — | Cell recovery | Delimiter repair | Page and block locators |
| nougat | .mmd | — | — | LaTeX | LaTeX | — |
| pdffigures2 | JSON and images | — | Separate caption and figure boxes, label, text | Captioned region | — | Experimental titles |
| cermine | JATS, TrueViz | Article fields, BibTeX references | Image export | — | — | Labeled zones |
| grobid | TEI XML | Header, references, citation links | Caption labels | Table labels | — | Section titles, paragraphs |
| adobe-pdf-extract | JSON or Markdown | — | PNG or Base64 | Cells, spans, CSV/XLSX or Markdown | — | Headings and order |
| marker | Markdown, JSON, HTML | Reference formatting | Saved images | Formatted | Inline and display math | — |
| opendataloader-pdf | Markdown, JSON, HTML | — | Images with positions | Simple locally, complex in hybrid | Hybrid LaTeX | Levels and XY-Cut++ order |
| markitdown | Markdown | — | — | Markdown | — | — |
| mistral-ocr | Page JSON with Markdown | — | Image records | Optional HTML | — | Page index and Markdown headings |
| pymupdf4llm | Markdown, JSON, text | — | — | — | — | Font or outline levels with layout disabled |

## Implications for the benchmark protocol

1. **Proposal 1 — Separate access conditions.** Give the native agent the PDF or page images only. Record which representation it received. Log every tool call, fallback, model and external lookup in the unrestricted arm. Keep each fixed converter independent. Disable external bibliographic enrichment in PDF-only runs.
2. **Proposal 2 — Preserve native output and a common package.** Retain the raw response beside Markdown, article JSON, references and a figure directory. Assign IDs to sections, captions and assets. Store parent IDs, page indexes, coordinate origin, units and boxes. Separate printed captions from generated descriptions and mark absent fields explicitly.
3. **Proposal 3 — Sample difficult layouts deliberately.** Include born-digital and scanned papers, two-column text interrupted by figures, composite panels, uncaptioned graphics, merged table cells, inline and display math, and papers over ten pages. Check first and last page coverage. Keep pages from one paper in the same split.
4. **Proposal 4 — Score each deliverable.** Measure normalized text edit distance, pairwise reading order, heading parent accuracy, table TEDS, formula CDM and field-level F1 for authors, DOI and references. Match figure regions by page and overlap, then measure caption transcription and pairing F1 separately. Report missing files and unmatched objects. Give native agents a separate localization score if they cannot emit image files.
5. **Proposal 5 — Make comparisons reproducible.** Freeze versions, prompts, page limits, OCR settings and model IDs. Report per-paper averages, paired uncertainty intervals, completion rate, time and cost. Keep retry costs and failed pages in the totals.

## Gaps and uncertainties

All entries are unverified source reports as of 2026-12-14. Publication years refer to the cited program paper or a named release where stated. Undated sources sort last within a relevance level. Approach labels describe the reviewed configuration. Hybrid includes classical systems that combine learned labeling with other processing.

External leaderboard rows often omit versions and settings. Their scores cannot establish a common ranking across corpora. No reviewed result measures the complete package, including correct article metadata, faithful figure crops and caption links, under both agent access conditions. Caption provenance, multi-page tables, nested headings and OCR failures need manual reference annotations. The survey did not establish API version stability or comparable per-paper costs.
