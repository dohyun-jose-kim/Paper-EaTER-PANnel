## Answers to the survey questions

**Q1. Which methods convert scientific PDFs?** [nougat](entries/nougat.md) directly targets scientific pages. [ovisocr2](entries/ovisocr2.md) emits Markdown from a page image and [smoldocling](entries/smoldocling.md) emits tagged elements. [mineru-2-5](entries/mineru-2-5.md) and [paddleocr-vl](entries/paddleocr-vl.md) locate regions before recognizing them. [monkeyocr](entries/monkeyocr.md) models relations between blocks, while [monkeyocr-1-5](entries/monkeyocr-1-5.md) adds reconstruction of split tables. [olmocr](entries/olmocr.md) and [olmocr-2](entries/olmocr-2.md) focus on producing text in reading order. A page parser still needs document assembly to deliver the project package.

**Q2. Where does structure survive?** [bibliopage](entries/bibliopage.md) provides a field dictionary for title pages. [smoldocling](entries/smoldocling.md) binds captions to their parents. [ovisocr2](entries/ovisocr2.md) combines image coordinates, HTML tables and LaTeX math in Markdown. [mpdocbench-parse](entries/mpdocbench-parse.md) links headings through parent relations. No reviewed paper establishes all of these capabilities together with validated image files.

**Q3. Which evaluations fit?** Start with [readoc](entries/readoc.md) for whole-paper Markdown and [mpdocbench-parse](entries/mpdocbench-parse.md) for cross-page joins, figure localization F1 and heading tree similarity. [omnidocbench](entries/omnidocbench.md) separates text and order edit distances, formula CDM and table tree edit distance similarity (TEDS). Lower edit distance and higher similarity are better. [olmocr-2](entries/olmocr-2.md) supplies binary content checks. [read-parse-describe](entries/read-parse-describe.md) evaluates localization, order and generated descriptions separately. [ambihtmlbench](entries/ambihtmlbench.md) adds a rendered layout diagnostic.

**Q4. Which baselines add useful comparisons?** Prioritize [nougat](entries/nougat.md) for science-specific transcription, [smoldocling](entries/smoldocling.md) for caption attachment and [mineru-2-5](entries/mineru-2-5.md) for region-based recognition alongside the code extractor. Add [monkeyocr-1-5](entries/monkeyocr-1-5.md) for split tables or [olmocr](entries/olmocr.md) for a controlled comparison with and without PDF text hints. These are candidate baselines selected by capability. The reported scores come from different experiments.

## Output schemas observed

| Paper slug | Representation | Structure available | What remains to check |
| --- | --- | --- | --- |
| bibliopage | JSON values or lists plus YOLO boxes | Title, contributor, publication and edition attributes | Article DOI, affiliations and author order |
| nougat | Scientific Markdown | Prose, formulas and tables | Figure assets and metadata fields |
| smoldocling | DocTags with locations | Nested captions and OTSL cells with spans | Cropping and stable file links |
| ovisocr2 | Markdown with HTML and LaTeX | Image coordinates, table cells, inline and display math | Cross-page identity |
| paddleocr-vl | JSON and Markdown | Recognized elements, OTSL at recognition time | Agreement across exports |
| monkeyocr-1-5 | HTML tables with placeholders | Images restored inside cells and merged fragments | Correct image in each cell |
| read-parse-describe | Ordered typed records | Boxes, recognized text and generated alt text | Literal caption fidelity |
| readoc | Reference Markdown | Headings, embedded and standalone formulas, tables and block order | Asset completeness |
| mpdocbench-parse | Annotated relations and figure regions | Parent headings compared with Markdown depth, continuation links | Actual image files and caption links |
| ambihtmlbench | Renderable HTML | Spatial block relations and table geometry | Semantic order after conversion |

## Implications for the benchmark protocol

1. **Proposal 1. Use matched whole papers.** Include born-digital PDFs and scans, single and double columns, numbered and unnumbered headings, dense equations, multi-panel figures and cross-page tables. Split by paper and keep all pages together. Include pages with no figures to measure spurious output.
2. **Proposal 2. Record what each arm sees.** Give the code extractor and both agents identical source files. Log native PDF versus page-image input, page resolution, model version, tool calls, retries, time and cost. Keep text extraction, cropping and external parsers in the tools arm. Report fixed specialist baselines separately.
3. **Proposal 3. Define a common package.** Require Markdown, metadata JSON with ordered authors and nullable fields, and a figure manifest with ID, page, box, literal caption and relative image path. Keep generated alt text separate. If a native interface cannot return files, score boxes separately and report any evaluator-generated crops as derived assets.
4. **Proposal 4. Test each output independently.** Measure metadata field precision and recall, author sequence accuracy, text and order edit distance, heading TEDS, table TEDS and formula CDM. Match figures by page and box overlap under a declared threshold. Score caption text, correct parent links and readable image files separately. Count missing predictions and extra figures.
5. **Proposal 5. Preserve evidence.** Retain raw outputs and a documented normalized copy. Predefine rules for whitespace, hyphenation and math delimiters. Average by paper, report paired uncertainty intervals and show failures by document type. Pin benchmark releases and reserve manually checked papers for final comparison.

## Gaps and uncertainties

- Bibliographic evidence here comes mainly from historical title pages. Journal identifiers, corresponding authors and reference lists need article-specific gold labels.
- Figure detection can succeed even when a crop clips a panel or includes unrelated text. Human review of a sample should cover these cases.
- Scores across OmniDocBench releases use different scales and task definitions. Even the two olmOCR papers report different original-model results. A common rerun is needed for a ranking.
- Coverage is selective. Publication status follows the consulted records. Licensing, availability, inference costs and performance remain independently unverified.
