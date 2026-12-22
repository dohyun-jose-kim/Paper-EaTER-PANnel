## Search queries

1. `PDF to markdown benchmarks OmniDocBench olmOCR bench PDF parsing leaderboard opendataloader`
2. `PDF to markdown benchmarks OmniDocBench olmOCR bench PDF parsing leaderboard opendataloader`
3. `site:github.com opendataloader-bench MHS`
4. `site:arxiv.org/html olmOCR 2 bench unit tests`
5. `site:arxiv.org/html scientific PDF extraction benchmark GROBID metadata captions tables tools`
6. `site:arxiv.org/html PDF document hierarchy benchmark headings reading order PDF extraction`
7. `site:arxiv.org/html PDF to markdown benchmark scientific papers equations tables benchmark 2026`
8. `scientific figure caption extraction benchmark PDFFigures2 precision recall dataset github`
9. `site:github.com document layout DocLayNet mAP table figure caption`
10. `site:github.com formula CDM benchmark UniMERTest scores`
11. `site:github.com microsoft pubtables-1m GriTS results`
12. `site:github.com reading order benchmark ReadingBank BLEU LayoutReader`
13. `site:github.com PDF Markdown benchmark olmOCR benchmark marker olmocr bench mathpix benchmark`
14. `site:arxiv.org CDM formula recognition metric UniMER-Test character matching`
15. `site:github.com OmniParseBench datalab scores benchmark`
16. `site:arxiv.org PDF benchmark scientific documents full text metadata figures markdown parsing benchmark full document PDF2`
17. `site:arxiv.org OmniDocBench V1.5 MinerU2.5 score table CDM`
18. `scientific papers PDF to Markdown benchmark full document figures captions equations benchmark arxiv olmocr Nougat academic LaTeX`
19. `PDF parsing benchmark heading hierarchy captions metadata opendataloader omnidocbench olmocr comparison benchmark github`

The first query was repeated after a result-processing error. Within-page lookup used `MinerU` in the semantic table paper. The last broad searches mostly returned existing benchmarks, mirrors and tool comparisons.

## Sources that failed to open

- https://academic.oup.com/bioinformatics/article/35/21/4381/5428177 — publisher page inaccessible.
- https://pmc.ncbi.nlm.nih.gov/articles/PMC6821181/ — browser verification screen.
- https://github.com/opendatalab/UniMERNet/tree/main/cdm — repository subdirectory inaccessible. The CDM entry uses the opened paper.
- https://github.com/datalab-to/omniparsebench — inaccessible repository path. The separate official repository at https://github.com/datalab-to/omni_parse_bench opened successfully.

## Excluded items

- Biomedical figure and caption extraction study — neither article page yielded readable content.
- Kordoc and PDFluent benchmark reports — parser-specific runs of OpenDataLoader Benchmark, already covered by its repository.
- Marker benchmark guide and EvalScope olmOCR documentation — wrappers around benchmark suites already included.
- DocBank as a separate entry — the opened academic extraction study uses it as an annotation source. Its original benchmark was not examined separately.
- UniMER-1M — training collection. The evaluation split has its own entry.
- MDEval — general Markdown awareness, without a PDF extraction task established by the reviewed citation.
- Parser-only projects and repository mirrors — no separate benchmark identified for these candidates. No PDF files, datasets or repositories were downloaded and no parser or scorer was executed.
