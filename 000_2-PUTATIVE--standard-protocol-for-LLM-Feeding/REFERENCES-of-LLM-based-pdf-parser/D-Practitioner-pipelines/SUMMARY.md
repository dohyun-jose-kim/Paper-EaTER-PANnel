## Answers to the survey questions

### Q1. Which workflows convert scientific PDFs with general-purpose models?

The clearest distinction is what the model sees. The cloud route in [obsidian-llm-wiki-pdf](entries/obsidian-llm-wiki-pdf.md) sends the PDF itself and receives Markdown with figure descriptions. [gemmd](entries/gemmd.md) sends three-page PDFs to Gemini and [pdf2md-claude](entries/pdf2md-claude.md) sends ten-page segments with prior context. Both add external processing. [zyocum-pdf2md](entries/zyocum-pdf2md.md) processes independent page images while [chen-pdf2md](entries/chen-pdf2md.md) adds a visual review of each draft.

Other workflows start with parser output. [cernuda-paper-to-md](entries/cernuda-paper-to-md.md) gives an agent Docling output to repair. [gptpdf](entries/gptpdf.md) marks regions before transcription. [paper-notes](entries/paper-notes.md) shows why model input matters even when the finished note contains figures. The agent reads extracted text and a separate process collects images.

### Q2. How is structure represented?

[suho-pdf-to-markdown](entries/suho-pdf-to-markdown.md) most closely matches the requested combination of text, captioned assets and conversion diagnostics. For machine-readable annotations, [cernuda-paper-to-md](entries/cernuda-paper-to-md.md) separates captions from generated descriptions and records equation context. [obsidian-paper-summary](entries/obsidian-paper-summary.md) and [read-summarize-papers](entries/read-summarize-papers.md) offer complementary bibliographic fields. A note's fixed methods and results sections cannot establish that a converter recovered the paper's heading levels.

### Q3. What quality measures are reported?

- [vision-parse](entries/vision-parse.md) reports 92% for GPT-4o, 79% for Nougat and 67% for MarkItDown against Marker-generated Markdown on 100 arXiv machine learning papers. Its scoring code averages sentence BLEU and normalized Levenshtein similarity. This measures agreement with a generated reference. It cannot independently establish caption alignment or image fidelity.
- [marker-llm](entries/marker-llm.md) describes OmniParseBench with 8,499 text and reading-order checks, 5,386 table checks and 2,403 layout checks. It reports OmniParseBench and olmOCR-bench scores of 80.5 and 85.6 for balanced mode, and 85.9 and 83.7 for vllm mode. These mode comparisons do not isolate the optional general-purpose LLM step.
- [gemmd](entries/gemmd.md) checks page and outline coverage. [chen-pdf2md](entries/chen-pdf2md.md) audits formulas and omissions. [paperbridge](entries/paperbridge.md) matches supporting quotations. These diagnostics target different failures and have no common reported accuracy scale.

### Q4. Which additional baselines are useful?

Start with the cloud PDF prompt in `obsidian-llm-wiki-pdf`, independent page vision in `zyocum-pdf2md`, and full asset recovery in `suho-pdf-to-markdown`. Use the same model where supported. For a controlled estimate of agent cleanup, compare low and medium depth in `cernuda-paper-to-md`. For cross-page recovery, add `pdf2md-claude`. Keep selective notes in a separate evaluation. [angelotc-pdf2md](entries/angelotc-pdf2md.md) provides both full extracts and summaries for studying information lost between those stages.

## Output schemas observed

A dash means the reviewed source did not establish a representation for that field. Entries describe reported behavior across the indicated workflow, including intermediate files.

| Entry | Bibliographic data | Figures and captions | Tables | Equations | Headings or organization |
|---|---|---|---|---|---|
| cernuda-paper-to-md | Authors section with affiliations and email | PNG plus JSON page, class, caption and description | Formatted tables | JSON LaTeX and context | Repaired headings and paragraphs |
| suho-pdf-to-markdown | References, one per line | Source caption and asset | GFM | LaTeX | Full document with uncertainty markers |
| pdf2md-claude | — | Bounding-box crops and optional descriptions | HTML with spans and page joins | LaTeX | Hierarchy and page markers |
| chen-pdf2md | — | Crops and audited captions | Markdown or HTML | Reviewed LaTeX | Page batches with TOC navigation |
| gaik-multimodal-parser | — | — | Optional page joins | — | Raw labeled regions with boxes, then cleaned text |
| marker-llm | — | Image collection | HTML or positioned JSON blocks in table mode | Inline math and equations | Nested typed blocks |
| gemmd | — | — | — | LaTeX cleanup | Deduplicated headings and outline check |
| vision-parse | — | Image embedding options | Markdown extraction | LaTeX | Markdown hierarchy |
| obsidian-llm-wiki-pdf | — | One-line generated description | Markdown text | — | Cached Markdown |
| angelotc-pdf2md | Extracted title | Caption-matched PNG with interpretation | — | — | Full extract and summary per paper |
| obsidian-paper-summary | Authors, year, venue, URL | — | — | — | Frontmatter and fixed or custom sections |
| read-summarize-papers | Title, DOI, Zotero key | — | — | — | Evidence tier, questions and graph |
| paper-notes | Zotero import | Filtered embedded images | — | MathJax display | Section JSON alongside reading notes |

## Implications for the benchmark protocol

1. **Proposal 1 — Define the native input boundary.** Give the native agent only the original PDF or a fixed set of evaluator-supplied images. Record which it saw. Assign local text extraction, automatic routing, cropping and repair scripts to the tool-enabled arm. In [gemini-ocr-agent](entries/gemini-ocr-agent.md), a native request can include local text and automatic mode can switch to raster OCR.
2. **Proposal 2 — Freeze the transcription prompt and package.** Ask for complete source text in reading order, heading levels, original captions, table cells and LaTeX. Require Markdown, a bibliography record and a figure manifest with ID, page, caption, asset path and optional generated description in separate fields. Permit null paths for text-only channels. Report text fidelity and package completeness separately.
3. **Proposal 3 — Stress page boundaries.** Include multicolumn articles, scans, dense mathematics, split tables and captions separated from their images. Put test cases across pages 3–4 and 10–11. Include long appendices beyond the 48,000-character limit in [zotero-summarizer](entries/zotero-summarizer.md). Compare independent pages, context carryover and whole documents.
4. **Proposal 4 — Score against human-reviewed pages.** Report normalized text edit distance, ordered block-pair accuracy, heading parent accuracy, bibliographic field precision and recall, caption-to-figure link F1, crop overlap, table cell and span accuracy, and normalized LaTeX exact match. Check mathematically equivalent variants manually. Average per paper and report by layout class.
5. **Proposal 5 — Preserve failure evidence.** Retain raw and repaired results, model and prompt versions, chunk boundaries, retries, missing-page markers, elapsed time and cost. Count skipped papers and missing pages in coverage. Report silent omissions separately from flagged gaps. Treat unpriced requests as unknown.
6. **Proposal 6 — Separate enrichment and synthesis.** Label every imported field or asset. [paper-to-note](entries/paper-to-note.md) can use arXiv source figures and GitHub code. [zotero-llm-wiki](entries/zotero-llm-wiki.md) also uses library and discovery records. For generated notes, score whether cited passages support claims and whether the requested findings are covered. Short outputs from [tldr-scholar](entries/tldr-scholar.md) and page explanations from [openai-pdf-rag](entries/openai-pdf-rag.md) have different coverage goals.

## Gaps and uncertainties

The sample emphasizes public repositories and one archived cookbook. Most reviewed pages give no publication date or stable model revision. Exact prompts, input limits, scan coverage and cost denominators are unevenly documented. No reviewed comparison jointly measures bibliography, heading hierarchy, caption links, image recovery, tables and equations against the same human-reviewed scientific papers. Reported scores remain unverified. No surveyed system was installed or run.
