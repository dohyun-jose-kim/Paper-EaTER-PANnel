# Scientific PDF conversion for LLM input

**Scope and date.** 2026-12-14. The target is a faithful full-text package from one scientific PDF. The central question is whether Markdown can preserve the roles and relationships that a reader needs to reconstruct the paper. The comparison uses a fixed code extractor and general-purpose agents under two access conditions. [Benchmark proposals](C-Benchmarks-and-metrics/SUMMARY.md) · [Package proposal](E-Unconstrained-general-search/SUMMARY.md)

**Evidence status.** All survey entries carry `verification: not-verified`. The survey records source claims. It supplies no independent replication. [Papers](A-Papers-and-preprints/SUMMARY.md) · [Programs](B-Programs-and-libraries/SUMMARY.md) · [Benchmarks](C-Benchmarks-and-metrics/SUMMARY.md) · [Workflows](D-Practitioner-pipelines/SUMMARY.md) · [General search](E-Unconstrained-general-search/SUMMARY.md)

**Reading guide.** Links point to local reports. Unmarked descriptions and scores summarize those reports. **Synthesis** identifies interpretations and proposed benchmark choices. Compare scores only when the task, metric and reference agree.

## Overall market survey

**Synthesis.** The survey covers both page recognition and whole-paper reconstruction. A system can locate a figure, transcribe its caption and still link the caption to the wrong image. The survey offers separate tests for these operations. It leaves their joint reliability across a complete paper unresolved. [Paper survey](A-Papers-and-preprints/SUMMARY.md) · [Figure evaluation](C-Benchmarks-and-metrics/entries/pdffigures2-evaluation.md) · [Evaluation gaps](C-Benchmarks-and-metrics/SUMMARY.md)

### Actors, methods and outputs

| Survey group | Reported work | Representative output |
|---|---|---|
| Papers and preprints | [Nougat](A-Papers-and-preprints/entries/nougat.md) transcribes scientific pages. [MinerU2.5](A-Papers-and-preprints/entries/mineru-2-5.md) locates regions before reading crops. [MonkeyOCR](A-Papers-and-preprints/entries/monkeyocr.md) predicts relations between blocks. | Mathematical Markdown, ordered regions or linked blocks |
| Local programs and libraries | [OpenDataLoader](B-Programs-and-libraries/entries/opendataloader-pdf.md) computes reading order locally. [Docling](B-Programs-and-libraries/entries/docling.md) builds a document tree. [GROBID](B-Programs-and-libraries/entries/grobid.md) labels scholarly content. | Markdown, positional JSON, a document tree or TEI XML |
| Hosted services | [Adobe Extract](B-Programs-and-libraries/entries/adobe-pdf-extract.md) offers separate structural JSON and Markdown endpoints. [Mistral OCR](B-Programs-and-libraries/entries/mistral-ocr.md) embeds page Markdown in JSON. | Cell spans, page records or optional image data |
| Benchmark authors | [READoc](A-Papers-and-preprints/entries/readoc.md) evaluates whole documents. [OmniDocBench](A-Papers-and-preprints/entries/omnidocbench.md) aligns page elements. [olmOCR-Bench](C-Benchmarks-and-metrics/entries/olmocr-bench.md) tests selected facts. | Reference Markdown, region annotations or pass/fail checks |
| Practitioners | [Chen](D-Practitioner-pipelines/entries/chen-pdf2md.md) reviews visual transcriptions. [Suho](D-Practitioner-pipelines/entries/suho-pdf-to-markdown.md) records uncertainty and missing material. | Markdown, image crops and audit reports |
| General search | [Granite Docling](E-Unconstrained-general-search/entries/granite-docling-v2-2b.md) assigns roles to visual content. [PaperFlow](E-Unconstrained-general-search/entries/paperflow.md) adds fields and links after extraction. | Positioned DocLang or Markdown with frontmatter |

### What the evaluations cover

- **Text and order.** [OmniDocBench](C-Benchmarks-and-metrics/entries/omnidocbench.md) uses edit distance and recovers sequence from prediction offsets. [SCORE](C-Benchmarks-and-metrics/entries/score.md) distinguishes missing tokens from additions. [olmOCR-Bench](C-Benchmarks-and-metrics/entries/olmocr-bench.md) can miss omissions outside its checks.
- **Article identity.** The [academic extraction benchmark](C-Benchmarks-and-metrics/entries/academic-pdf-extraction.md) compares title, abstract, authors and references against DocBank-derived targets. Its cumulative metadata F1 leaves author order and DOI accuracy unresolved.
- **Tables and equations.** [GriTS](C-Benchmarks-and-metrics/entries/grits.md) compares cell topology, content and location. [Character Detection Matching](C-Benchmarks-and-metrics/entries/cdm.md) compares rendered mathematical symbols and their positions. Visual agreement alone cannot establish mathematical equivalence.
- **Figures.** [DocLayNet](C-Benchmarks-and-metrics/entries/doclaynet.md) distinguishes picture and caption regions. [PDFFigures2 evaluation](C-Benchmarks-and-metrics/entries/pdffigures2-evaluation.md) matches objects by page and identifier. [Read, Parse, Describe](A-Papers-and-preprints/entries/read-parse-describe.md) evaluates generated descriptions separately from localization.

### Where the proposals converge

**Synthesis.** The summaries for [papers](A-Papers-and-preprints/SUMMARY.md), [programs](B-Programs-and-libraries/SUMMARY.md), [benchmarks](C-Benchmarks-and-metrics/SUMMARY.md) and [practitioner workflows](D-Practitioner-pipelines/SUMMARY.md) propose similar deliverables. The [general search summary](E-Unconstrained-general-search/SUMMARY.md) supplies the filenames below. They describe a proposed comparison format. Implementations vary.

| Proposed component | Information to preserve | Evidence for the choice |
|---|---|---|
| `body.md` | Complete text in reading order, heading levels, table spans and equation source | [Paper survey](A-Papers-and-preprints/SUMMARY.md) · [Benchmark survey](C-Benchmarks-and-metrics/SUMMARY.md) |
| `metadata.json` | Title, ordered authors, venue, year and DOI, with separate cited works | [General search](E-Unconstrained-general-search/SUMMARY.md) · [GROBID](B-Programs-and-libraries/entries/grobid.md) |
| `figures.json` | Stable ID, page, box, printed caption and relative path. Keep generated descriptions separate. | [Practitioner survey](D-Practitioner-pipelines/SUMMARY.md) · [PDFFigures2](B-Programs-and-libraries/entries/pdffigures2.md) |
| `figures/` | Image files that open and contain the intended panels | [Program survey](B-Programs-and-libraries/SUMMARY.md) · [General search](E-Unconstrained-general-search/SUMMARY.md) |

**Synthesis.** The survey lacks a comparison on the same human-reviewed papers under both access conditions. Such a comparison should test cross-page joins, section parents, metadata and working caption-to-file links together. Score localization separately from file delivery when a reader can return coordinates only. Label any crops that the evaluator creates. [Evidence gaps](D-Practitioner-pipelines/SUMMARY.md) · [Asset scoring proposal](E-Unconstrained-general-search/SUMMARY.md) · [Cross-page tests](A-Papers-and-preprints/entries/mpdocbench-parse.md)

## Code-centric versus LLM-centric approaches

**Synthesis.** General-purpose models can transcribe a paper directly from a PDF or page images. Classify each configuration by the component that produces the initial transcription. Record tool access separately. A model can write every word even when software prepares its input. [PDF attachment](D-Practitioner-pipelines/entries/obsidian-llm-wiki-pdf.md) · [Page images](D-Practitioner-pipelines/entries/zyocum-pdf2md.md) · [Marked regions](D-Practitioner-pipelines/entries/gptpdf.md)

### Who produces the text?

| Class (synthesis) | Source of the transcription | Reported examples |
|---|---|---|
| Code-centric parser | Software extracts and orders PDF text. | [Local OpenDataLoader](B-Programs-and-libraries/entries/opendataloader-pdf.md) uses layout rules. [Local MarkItDown](B-Programs-and-libraries/entries/markitdown.md) uses pdfplumber and pdfminer. [PyMuPDF4LLM](B-Programs-and-libraries/entries/pymupdf4llm.md) can infer headings from fonts or outlines with layout disabled. |
| Specialist-model-centric | A vision-language model (VLM) or visual recognizer trained for document conversion reads pages or regions. | [Nougat](A-Papers-and-preprints/entries/nougat.md) and [olmOCR](A-Papers-and-preprints/entries/olmocr.md) read pages. [PaddleOCR-VL](A-Papers-and-preprints/entries/paddleocr-vl.md) reads segmented elements. [Chandra](B-Programs-and-libraries/entries/chandra.md) also exports labeled blocks. |
| General-LLM-centric | A general-purpose multimodal model writes the source text from visual or PDF input. | [gemmd](D-Practitioner-pipelines/entries/gemmd.md) prompts Gemini with PDF segments. [Chen](D-Practitioner-pipelines/entries/chen-pdf2md.md) prompts Claude with page images. |
| LLM-as-repair | A parser supplies a draft. A model revises selected content. | [Cernuda](D-Practitioner-pipelines/entries/cernuda-paper-to-md.md) starts with Docling. [Marker](D-Practitioner-pipelines/entries/marker-llm.md) offers optional help with mathematics, tables and page joins. |

**Synthesis.** Some components require a narrower label. [GROBID](B-Programs-and-libraries/entries/grobid.md) uses conditional random fields by default. [CERMINE](B-Programs-and-libraries/entries/cermine.md) bundles learned models. [PDFFigures2](E-Unconstrained-general-search/entries/pdffigures2.md) targets captioned regions. Use these as component baselines. Keep [Docling’s modular and VLM paths](B-Programs-and-libraries/entries/docling.md) separate. The [program survey](B-Programs-and-libraries/SUMMARY.md) leaves the underlying architectures of Adobe and Mistral unresolved.

### What does the general-purpose model see?

**Synthesis.** For this comparison, **native-only** gives the model the original PDF alone. **Tool-allowed** permits external extraction, splitting, rendering, cropping and repair. Some survey proposals also admit fixed page images as native input. Treat evaluator-supplied images as a separate diagnostic here. Keep the code extractor and fixed specialist models as independent baselines. [Access proposals](A-Papers-and-preprints/SUMMARY.md) · [Alternative image condition](D-Practitioner-pipelines/SUMMARY.md) · [Matched inputs](C-Benchmarks-and-metrics/SUMMARY.md)

| Input mode | Reported workflow | Arm for the described run (synthesis) |
|---|---|---|
| Whole PDF | [Obsidian LLM Wiki’s cloud route](D-Practitioner-pipelines/entries/obsidian-llm-wiki-pdf.md) sends a PDF attachment to a model such as Claude Opus 4.8. It returns text with figure descriptions. | Native-only candidate. The provider path cannot save source pictures. |
| PDF segments | [gemmd](D-Practitioner-pipelines/entries/gemmd.md) sends three pages per request by default. Rules remove duplicate headings and repair sentence breaks. | Tool-allowed for splitting and cleanup |
| PDF segments with context | [pdf2md-claude](D-Practitioner-pipelines/entries/pdf2md-claude.md) uses ten-page groups by default. Claude receives the end of the previous response. Rules join continued tables. | Tool-allowed. The detailed steps specify disjoint inputs despite a separate mention of overlap. |
| Independent page images | [Zyocum](D-Practitioner-pipelines/entries/zyocum-pdf2md.md) renders at 200 DPI by default for GPT-4o. [Vision Parse](D-Practitioner-pipelines/entries/vision-parse.md) applies vision models to pages. | Tool-allowed when the workflow renders pages |
| Page images with review or labels | [Chen](D-Practitioner-pipelines/entries/chen-pdf2md.md) shows Claude the image and draft together for review. [GAIK](D-Practitioner-pipelines/entries/gaik-multimodal-parser.md) sends PNG pages and retains raw and cleaned outputs. | Tool-allowed for rendering and processing |
| Annotated visual input | [gptpdf](D-Practitioner-pipelines/entries/gptpdf.md) uses PyMuPDF to mark regions before GPT-4o transcribes the page. | Tool-allowed. The model produces the initial text. |
| Agent with extraction tools | [Suho’s skill](D-Practitioner-pipelines/entries/suho-pdf-to-markdown.md) supports Claude Code, Codex or Gemini CLI. The [same skill](E-Unconstrained-general-search/entries/pdf-to-markdown-agent.md) uses Poppler and optional extractors. | Tool-allowed. Record which tool supplied any draft. |
| Agent with automatic routing | [Gemini OCR Agent](D-Practitioner-pipelines/entries/gemini-ocr-agent.md) samples text, chooses upload or rendering and can add local text. | Tool-allowed in automatic mode. Only an unaided PDF request qualifies as native-only. |

### Which outputs count as full text?

**Synthesis.** Separate transcription from translation, notes and retrieval. [PaperBridge](D-Practitioner-pipelines/entries/paperbridge.md) can use MinerU for source structure. Its model translates and summarizes. [Angelotc](D-Practitioner-pipelines/entries/angelotc-pdf2md.md) saves both a full extract and a summary. Evaluate the extract separately and flag its generated visual interpretations.

[Obsidian Paper Summary](D-Practitioner-pipelines/entries/obsidian-paper-summary.md), [Zotero Summarizer](D-Practitioner-pipelines/entries/zotero-summarizer.md) and [TLDR Scholar](D-Practitioner-pipelines/entries/tldr-scholar.md) generate selective notes.

[Zotero LLM Wiki](D-Practitioner-pipelines/entries/zotero-llm-wiki.md) supports questions and retrieval. [Paper-to-Note](D-Practitioner-pipelines/entries/paper-to-note.md) can import figures from arXiv source files. [Paper Notes](D-Practitioner-pipelines/entries/paper-notes.md) builds notes from extracted text while a separate step collects figures. [Read-Summarize-Papers](D-Practitioner-pipelines/entries/read-summarize-papers.md) may use the abstract alone.

The [archived OpenAI cookbook](D-Practitioner-pipelines/entries/openai-pdf-rag.md) generates page explanations for retrieval.

**Synthesis.** Exclude translations, notes, retrieval answers and summaries from full-text fidelity comparisons. A generated section title gives no evidence that the original heading survived. [Practitioner survey](D-Practitioner-pipelines/SUMMARY.md)

### How strong is the quantitative evidence?

| Source | Reference or test | Reported general-model result |
|---|---|---|
| [Vision Parse](D-Practitioner-pipelines/entries/vision-parse.md) | Marker-generated Markdown for 100 arXiv machine learning papers | GPT-4o Accuracy Score **92%**. The script weights sentence BLEU and normalized Levenshtein similarity equally. |
| [OmniDocBench paper](C-Benchmarks-and-metrics/entries/omnidocbench.md) | Annotated English pages from a mixed document benchmark | GPT-4o overall edit distance **0.233**. Lower values indicate closer agreement. |
| [French PDF-to-Markdown](C-Benchmarks-and-metrics/entries/french-pdf-to-markdown.md) | Binary tests of text, sequence and local table relations on pages selected by model disagreement | Aggregate pass rate **0.786** for gemini-3-pro-preview and **0.755** for gemini-3-flash-preview |
| [SCORE](C-Benchmarks-and-metrics/entries/score.md) | Reference annotations across 1,114 pages. Adjustments allow alternative table structures. | Similarity before and after adjustment. GPT-5 Mini **0.888 → 0.896**. Gemini 2.5 Flash **0.891 → 0.895**. |
| [READoc, Table 8](E-Unconstrained-general-search/entries/readoc.md) | Reference headings in GitHub documents of up to five pages | GPT-4o-mini heading tree score **45.12** with single-page context and **68.11** with multipage context |
| [Scientific table evaluation](C-Benchmarks-and-metrics/entries/semantic-table-evaluation.md) | LaTeX references for arXiv tables on synthetic PDF pages | Gemini 3 Pro table tree edit distance similarity (TEDS) **0.85**. Gemma-4-31b-it rated its output **9.55/10**. |

**Synthesis.** Vision Parse gives a direct scientific-paper comparison against a parser. Its score measures agreement with Marker. Marker errors can therefore earn credit. The benchmark entries do not always specify how each model received the input. The page tests sample specific properties or document types. The heading and table results concern individual structures. None establishes complete scientific-paper fidelity or isolates the benefit of tool access. [Vision Parse limitations](D-Practitioner-pipelines/entries/vision-parse.md) · [Benchmark gaps](C-Benchmarks-and-metrics/SUMMARY.md) · [Workflow gaps](D-Practitioner-pipelines/SUMMARY.md)

### HTML reconstruction and optional repair

[AmbiHTMLBench](A-Papers-and-preprints/entries/ambihtmlbench.md) reports a layout score of 0.8410 for Gemini 3.1 Pro Preview against aligned reference blocks in rendered HTML. This metric concerns visual reconstruction.

[Marker](B-Programs-and-libraries/entries/marker.md) reports overall scores of 80.5 for balanced mode and 85.9 for vllm mode on OmniParseBench’s binary tests. Its corresponding olmOCR-bench suite scores are 85.6 and 83.7. The [optional LLM report](D-Practitioner-pipelines/entries/marker-llm.md) identifies no isolated score for `--use_llm`.

**Synthesis.** The [Marker comparison](E-Unconstrained-general-search/entries/marker.md) changes extraction mode. To estimate the benefit of repair, hold the mode fixed and toggle only the [optional LLM pass](D-Practitioner-pipelines/entries/marker-llm.md).

## Prior work toward semantically structured Markdown

**Synthesis.** Several systems encode scientific structure directly in Markdown. [OvisOCR2](A-Papers-and-preprints/entries/ovisocr2.md) encodes image coordinates, HTML tables and LaTeX-style mathematics. [Mathpix](E-Unconstrained-general-search/entries/mathpix-ocr.md) describes structured captions and footnotes. The survey leaves open whether a single Markdown file can preserve every required relation across an entire paper. [Paper survey](A-Papers-and-preprints/SUMMARY.md) · [Program survey](B-Programs-and-libraries/SUMMARY.md)

### What richer representations preserve

| System and format | Reported semantics | What a Markdown export must retain (synthesis) |
|---|---|---|
| [GROBID](B-Programs-and-libraries/entries/grobid.md) · TEI XML | Article authors and cited authors have distinct roles. Citation markers can point to bibliography entries. | Author roles and citation targets |
| [CERMINE](B-Programs-and-libraries/entries/cermine.md) · JATS XML | The article and parsed references have structured records. Separate exports provide geometry and images. | Field boundaries and reference identity |
| [DoclingDocument](B-Programs-and-libraries/entries/docling.md) · JSON | JSON pointers connect parents and children in sections and groups. | Group membership and explicit parent links |
| [SmolDocling](A-Papers-and-preprints/entries/smoldocling.md) · DocTags | Typed regions have coordinates. Pictures and tables can contain captions. Table cells encode spans and headers. | Caption ownership, location and cell roles |
| [Granite Docling V2](E-Unconstrained-general-search/entries/granite-docling-v2-2b.md) · DocLang | Positioned elements follow reading order. Captions, text inside pictures and optional descriptions have distinct roles. | The origin and role of each text span |

**Reported export behavior.** [GAIK](D-Practitioner-pipelines/entries/gaik-multimodal-parser.md) provides a concrete example of information loss. Its raw wrappers contain `data-bbox` and `data-label`. Cleaning keeps the enclosed Markdown or HTML and removes the wrappers. [Docling](E-Unconstrained-general-search/entries/docling.md) describes lossless JSON and human-readable Markdown. The [program survey](B-Programs-and-libraries/SUMMARY.md) warns that a single Markdown file can lose relationships.

**Synthesis.** A caption placed after an image can remain readable even if the export drops its parent ID. A list of author names can survive without the distinction between article and reference authors. These are risks to test against the original records. The entries do not document a universal loss or a Markdown exporter for every format above. [Caption nesting](A-Papers-and-preprints/entries/smoldocling.md) · [Author roles](B-Programs-and-libraries/entries/grobid.md) · [Export comparison](B-Programs-and-libraries/entries/docling.md)

### What structure can the benchmarks measure?

| Evaluation | Reported target | Interpretation for Markdown (synthesis) |
|---|---|---|
| [READoc](A-Papers-and-preprints/entries/readoc.md) | Whole-document Markdown units, their order, heading and table trees, embedded and standalone formulas | Separates content recovery from sequence and hierarchy |
| [MPDocBench-Parse](A-Papers-and-preprints/entries/mpdocbench-parse.md) | Heading TEDS from a tree inferred from Markdown depth, interrupted text and tables, figure boxes | Depth supplies the heading signal. Other tests assess continuity and localization. |
| [OpenDataLoader Benchmark](C-Benchmarks-and-metrics/entries/opendataloader-bench.md) | Flat heading comparison, sequence similarity and table TEDS | A heading match leaves parent assignment uncertain. |
| [olmOCR-Bench](C-Benchmarks-and-metrics/entries/olmocr-bench.md) | Required phrases, sentence order, relative cell positions and equation renderings in Markdown or linear text | Checks selected relations without reconstructing a full tree |
| [Comp-HRDoc](E-Unconstrained-general-search/entries/comp-hrdoc.md) | Semantic-TEDS for contents and document hierarchy against separate JSON trees | Define a mapping first. A Markdown outline omits other page objects. |
| [HiPS](C-Benchmarks-and-metrics/entries/hips.md) | Heading titles, depth, page anchors and section boundaries in legal books | Useful for boundary tests. Transfer to scientific Markdown remains uncertain. |

**Synthesis.** Heading depth is one source of evidence. A benchmark can also test whether a table continues across a page or whether a formula belongs inside a sentence. Neither test establishes that each printed caption points to a working image file. [MPDocBench-Parse](A-Papers-and-preprints/entries/mpdocbench-parse.md) · [READoc](A-Papers-and-preprints/entries/readoc.md) · [Package gaps](E-Unconstrained-general-search/SUMMARY.md)

### Practitioner workflows closest to the goal

| Workflow | Reported contribution | Qualification |
|---|---|---|
| [JaimeCernuda/paper-to-md](D-Practitioner-pipelines/entries/cernuda-paper-to-md.md) | An agent repairs headings and paragraphs. Figure records separate captions from descriptions. Equation records pair LaTeX with context. | Structured enrichment requires high depth. |
| [akougkas/paper-to-md](E-Unconstrained-general-search/entries/paper-to-md.md) | Rules link citations and place figures. Optional `figures.json` and `equations.json` accompany Markdown and PNG files. | The author flags equation extraction as untested. |
| [pdf2md-claude](D-Practitioner-pipelines/entries/pdf2md-claude.md) | Page markers, heading hierarchy, HTML tables with spanning cells and cross-page joins | Complex spans can trigger another model pass. [Workflow summary](D-Practitioner-pipelines/SUMMARY.md) |
| [PaperFlow](E-Unconstrained-general-search/entries/paperflow.md) | Rules add YAML frontmatter and internal figure links to existing Markdown. | The caller can supply metadata. |
| [Suho](D-Practitioner-pipelines/entries/suho-pdf-to-markdown.md) | Full conversion pairs assets with source captions and records unrecovered content. | The [same project](E-Unconstrained-general-search/entries/pdf-to-markdown-agent.md) also offers text-only output. |

**Synthesis.** The dominant design in the survey proposals combines readable Markdown with JSON sidecars. A sidecar is a separate file that records relationships for the same paper. The [Cernuda workflow](D-Practitioner-pipelines/entries/cernuda-paper-to-md.md) illustrates the separation of printed and generated text. The [general search proposal](E-Unconstrained-general-search/SUMMARY.md) extends this pattern to article fields, heading parents and figure identifiers. These proposals provide no estimate of adoption.

**Open design decision (synthesis).** Consider a reader who needs the printed caption, the parent figure and the source page. [PDFFigures2](B-Programs-and-libraries/entries/pdffigures2.md) records these associations. The [package proposal](C-Benchmarks-and-metrics/SUMMARY.md) links captions to files. Must the reader recover these relationships from `body.md` alone? Should Markdown encode them inline, or should a JSON sidecar carry them through stable identifiers?

## Limitations of this synthesis

- **Coverage.** The survey samples public repositories, papers and selected services. It cannot establish market share or exhaustive coverage. [Practitioner survey](D-Practitioner-pipelines/SUMMARY.md) · [Paper survey](A-Papers-and-preprints/SUMMARY.md)
- **Source identity.** This synthesis groups entries with identical primary URLs. Examples include [Suho in D](D-Practitioner-pipelines/entries/suho-pdf-to-markdown.md) and [Suho in E](E-Unconstrained-general-search/entries/pdf-to-markdown-agent.md). Different URLs alone do not establish project identity. The [Cernuda](D-Practitioner-pipelines/entries/cernuda-paper-to-md.md) and [akougkas](E-Unconstrained-general-search/entries/paper-to-md.md) reports remain separate.
- **Conflicting descriptions.** The [program entry](B-Programs-and-libraries/entries/docling.md) lists title and author extraction for Docling. The [general search entry](E-Unconstrained-general-search/entries/docling.md) describes that work as upcoming. Automatic population of these fields remains uncertain.
- **Comparability.** The [OmniDocBench paper](C-Benchmarks-and-metrics/entries/omnidocbench.md) and [repository](E-Unconstrained-general-search/entries/omnidocbench.md) use different aggregates. Model revisions, prompts, costs and failure handling also vary. These reports cannot support a common ranking. [Program survey](B-Programs-and-libraries/SUMMARY.md) · [Practitioner survey](D-Practitioner-pipelines/SUMMARY.md)
- **Coverage gap.** The survey does not cover MyST directives and roles. Pandoc fenced divs and attributes also fall outside its scope. Their suitability remains unverified. The surveyed [paper formats](A-Papers-and-preprints/SUMMARY.md) and [practitioner formats](D-Practitioner-pipelines/SUMMARY.md) give no basis for choosing among them.
