## Answers to the survey questions

**Q1. Which methods use an LLM or VLM?** `mineru-2-5` reads selected regions after a layout pass. `granite-docling-v2-2b` generates positioned markup from a page. `olmocr` can add extracted text to the page image, while `olmocr-2` uses test-based training rewards. `docling` offers a VLM path and `marker` can route selected content to a VLM. In `paper-to-md`, Claude can revise a Docling conversion. `pdf-to-markdown-agent` explicitly uses external utilities. `nougat` provides an earlier scientific visual OCR comparison.

**Q2. Which schemas cover the package?** `grobid` distinguishes the article header from cited works in TEI XML. `paperflow` illustrates YAML frontmatter, which may be supplied by the caller. `paper-to-md` couples Markdown to image files and JSON enrichment records. `pdffigures2` adds separate spatial evidence for a visual and its caption. The table below distinguishes representations from demonstrated extraction quality.

**Q3. How can quality be measured?** `readoc` compares Markdown units and heading trees. `comp-hrdoc` uses Semantic-TEDS for contents and hierarchy. Its authors report macro scores of 0.8788 and 0.8365 respectively. `omnidocbench` combines text similarity, table tree similarity (TEDS) and formula CDM, with order scored separately. `olmocr-bench` tests specific facts. `academic-pdf-benchmark` illustrates why field scores matter, with reported GROBID F1 of 0.91 for titles and 0.52 for authors. `puredocbench` measures degradation using matched pages.

**Q4. Which baselines add useful comparisons?** Prioritize `granite-docling-v2-2b` for direct page transcription, `marker` for hybrid routing and `paper-to-md` for a complete workflow with optional review. Add `grobid` and `pdffigures2` for individual components. `mathpix-ocr` and `mistral-ocr` offer hosted controls if uploads are allowed. These choices reflect coverage of the task. Published scores use different corpora and scoring methods.

## Output schemas observed

A dash means the inspected material did not establish the feature for that output. A named element does not guarantee correct extraction.

| Entry and format | Bibliographic data | Figures and captions | Tables | Equations | Headings and hierarchy |
|---|---|---|---|---|---|
| `grobid` TEI XML | Article header, identifiers, bibliography | Caption labels | Table regions | — | Section titles |
| `paperflow` Markdown | YAML title, authors, date, tags | Internal figure links | — | Delimiter normalization | — |
| `paper-to-md` Markdown + JSON | Linked bibliography | PNG plus caption, page and class in figures.json | Formatted tables | LaTeX and context in equations.json | Headings, nesting unspecified |
| `pdffigures2` object list | — | Page, label, image and two boxes | Captioned regions | — | Experimental section titles |
| `granite-docling-v2-2b` DocLang | — | Caption, picture text, optional description | Merged and header cells | LaTeX | Positioned headings in sequence |
| `nougat` .mmd | — | — | LaTeX | LaTeX | — |
| `pdf-to-markdown-agent` Markdown | One reference per line | Assets with printed captions | GitHub-flavored Markdown | LaTeX | — |
| `mathpix-ocr` API formats | — | Structured captions | HTML, Markdown, TSV or XLSX | LaTeX, MathML or AsciiMath | Section numbering option |
| `mistral-ocr` JSON | — | Optional image data | Optional table output | — | Page Markdown |
| `comp-hrdoc` reference JSON | — | — | — | — | Separate contents and document trees |

## Implications for the benchmark protocol

- **Proposal 1 — Control access to evidence.** Give all arms the same source papers and output contract. In the native arm allow PDF or vision input alone. Record page batching, rendering and context limits. Log extracted text, crops, model calls and external lookups in the unrestricted arm. Keep the code baseline version fixed. The anchored comparison in `olmocr` motivates tracking auxiliary text.
- **Proposal 2 — Separate recognition from file creation.** Request page, label, caption and normalized bounding box from every arm. Use a common downstream renderer to score proposed crops without giving the native reader extraction tools. Separately report whether each workflow delivered usable files unaided. Follow `pdffigures2` in grouping panels under a shared caption.
- **Proposal 3 — Define a portable package.** Require body.md, metadata.json, figures.json and a figures directory. Store ordered authors, title, venue, year and DOI apart from reference entries. Give figures stable IDs, paths and caption spans. Preserve original equations, table spans and heading parent IDs. Distinguish printed, inferred and externally supplied values, following the provenance issues in `paperflow` and `grobid`.
- **Proposal 4 — Score components before aggregation.** Report field precision, recall and F1, author order, text and reading-order edit distances, heading parent accuracy, table TEDS and formula CDM. Match figures one-to-one by page and region overlap, then measure caption text error and correct pairing. Count missing outputs, broken links and invented captions. Add `olmocr-bench` checks for signs and subscripts.
- **Proposal 5 — Pair inputs and compute costs.** Stratify by columns, math density, merged tables, shared captions and scan quality. Pair clean and degraded copies as in `puredocbench`. Keep variants together when splitting papers. Report paired differences by paper, completion rate, time, retries and cost per completed paper.

## Gaps and uncertainties

No single inspected evaluation scores the full package, including working local links and correct caption-to-image associations. A native reader may identify the right figure yet lack a way to emit image bytes. The proposed common renderer needs a declared coordinate convention and a policy for page rotation.

Repository snapshots and API aliases can change. The IBM model card uses converted references and a custom scorer. Its content percentage cannot be ranked directly against the OmniDocBench aggregate. Revised preprints may report newer results than their first submission dates suggest. All claims remain unverified, including price, license descriptions and performance.
