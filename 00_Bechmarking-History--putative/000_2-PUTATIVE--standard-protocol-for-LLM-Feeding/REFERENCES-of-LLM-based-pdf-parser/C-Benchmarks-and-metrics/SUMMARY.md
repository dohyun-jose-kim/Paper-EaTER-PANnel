## Answers to the survey questions

**Q1. Which LLM or VLM methods convert scientific PDFs to structured text?**

`omnidocbench` compares specialist models such as Nougat and GOT-OCR with general models including GPT4o and Qwen2-VL-72B on a mixed collection that includes academic pages. `olmocr-bench` documents the olmOCR 2 vision-language pipeline for ordered text and Markdown. `semantic-table-evaluation` provides narrower evidence for Gemini 3 Pro and LightOnOCR-2-1B on scientific tables in synthetic PDFs. These results do not establish full-paper package completeness.

**Q2. Which schemas do they use?**

The benchmarks expose different parts of the output. `omnidocbench` parses Markdown with embedded tables and math. `academic-pdf-extraction` maps extractor-specific outputs to field records. `pdffigures2-evaluation` uses page and identifier to connect regions and captions. `hips` adds heading levels and page anchors. The comparison below distinguishes evaluation targets from native parser formats.

**Q3. Which benchmarks and metrics measure parsing quality?**

- For page fidelity, `omnidocbench` measures normalized edit distance and `score` separates added and missing tokens. `olmocr-bench`, `omni-parse-bench` and `french-pdf-to-markdown` test selected properties. A high pass rate can coexist with missing untested text.
- For order and hierarchy, `opendataloader-bench` measures normalized indel similarity and heading similarity. `readingbank` compares ordered sequences and `hips` evaluates section boundaries. `doclaynet` measures region detection with mean average precision.
- For tables, `pubtables-1m` distinguishes finding tables from recovering cells. `grits` compares grids. `semantic-table-evaluation` compares a judge with structural measures and human ratings. For math, `unimer-test` supplies isolated expressions and `cdm` compares rendered characters. For figure–caption pairing, `pdffigures2-evaluation` combines identifier, region and text checks.

**Q4. Which systems could serve as additional baselines?**

Start with Docling and a fixed olmOCR 2 release for pipeline and specialist VLM comparisons (`opendataloader-bench`, `olmocr-bench`). Include OpenDataLoader hybrid separately if plain OpenDataLoader is the code baseline. Use GROBID for metadata and references (`academic-pdf-extraction`) and PDFFigures2 for region and caption extraction (`pdffigures2-evaluation`). Treat specialist results as component comparisons. The published scores come from different inputs and configurations.

## Output schemas observed

| Component | Representation in the sources | What the evaluator can check | Entry |
|---|---|---|---|
| Paper and references | Title, abstract and authors plus separate reference records, including XML-derived fields | Field and reference F1 | `academic-pdf-extraction` |
| Body and order | Markdown paragraphs and original offsets, or ordered text sequences | Text edits and sequence errors | `omnidocbench`, `readingbank` |
| Layout | COCO classes and page-image boxes | Localization by class | `doclaynet` |
| Figures and captions | Page, identifier, graphic box, caption box and caption text | Region overlap and caption match | `pdffigures2-evaluation` |
| Tables | Markdown, HTML or LaTeX converted for comparison, or cell matrices with optional locations | Tree or grid similarity, cell text and position | `omnidocbench`, `grits` |
| Equations | LaTeX and rendered characters | Visual F1 and render failures | `cdm` |
| Headings | Flat heading list or titles with depth and page anchors | Heading alignment, level and section boundaries | `opendataloader-bench`, `hips` |

## Implications for the benchmark protocol

1. **Proposal 1. Sample complete papers.** Stratify by scans versus embedded text, column count, PDF outline availability and density of equations, tables and figures. Keep a separate challenge set with page breaks inside tables and captions separated from figures.
2. **Proposal 2. Control access to tools.** Give all arms the same PDF bytes and schema. Record parser versions and settings. Use the same model and prompt for native and tool-enabled agents where possible, disable extraction tools in the native arm and log every tool call in the other. Report failures, time and cost per paper.
3. **Proposal 3. Keep a common package.** Save raw Markdown and a JSON manifest with title, ordered authors, abstract, DOI when present, references, heading IDs and parents, page anchors and links from caption IDs to image files. Preserve table spans and equation source. Validate file existence and identifier uniqueness before scoring.
4. **Proposal 4. Separate detection from correctness.** Report field F1, text edit distance, order accuracy on matched blocks, heading parent accuracy, table recall and GriTS, equation recall and CDM, and figure–caption pair F1. Count missing required outputs against coverage. Report box scores only where coordinates were requested. Audit caption text separately from crop overlap.
5. **Proposal 5. Freeze scoring before evaluation.** Publish normalization rules, metric versions and both strict and normalized scores. Average within papers first and bootstrap paired differences by paper. Blind reviewers to arm identity when adjudicating numerical discrepancies and uncertain figure links.

## Gaps and uncertainties

- None of the reviewed scorecards establishes that Markdown, metadata, captions and image assets all agree across a complete paper. DOI fidelity, author order, cross-page links and usable image files need additional annotations.
- The OmniDocBench paper and later repository use different aggregates. Live leaderboards may change. Cross-source score differences cannot isolate the effect of tool access.
- Entry dates refer to the cited study, revision or dataset release where stated. Approach and model dependency refer to evaluation, while structure tags describe targets, including regions. A repository license need not cover its documents.
- All results are source-reported and independently unverified. Training overlap, prompt parity, licensing of individual PDFs and generalization from legal books or synthetic pages remain unresolved.
