---
slug: grobid
name: GROBID
category: B
source_type: software-repo
primary_url: https://github.com/grobidOrg/grobid
other_urls: ["https://doi.org/10.1007/978-3-642-04346-8_62", "https://researchr.org/publication/Lopez09-1/bibtex"]
authors_or_org: GROBID project / Patrice Lopez
published: 2009
accessed: 2026-12-14
approach: hybrid
model_dependency: "GROBID CRF models by default, optional DeLFT RNN or transformer models"
license_or_cost: Apache-2.0
inputs: Scientific and technical PDFs
outputs: TEI XML
structure_preserved: [bibliographic-metadata, paragraphs, figure-captions, tables, references, footnotes]
reported_evaluation: "Reference extraction and parsing F1 about 0.87 on 1,943 PMC PDFs and 0.90 on 2,000 bioRxiv PDFs with deep learning citation model"
verification: not-verified
relevance: high
---

## Summary

GROBID segments papers and labels their contents for TEI XML. It distinguishes author information in the article header from names in cited works. It can also associate citation markers with bibliography entries.

## Reported claims

- The project identifies title, affiliations, DOI, paragraphs, section titles, footnotes and figure captions among its labels. — https://github.com/grobidOrg/grobid
- With the deep learning citation model it reports reference F1 near 0.87 on PubMed Central and 0.90 on bioRxiv. — https://github.com/grobidOrg/grobid
- Default inference uses CRFs and optional consolidation can query external bibliographic services. — https://github.com/grobidOrg/grobid

## Relevance to the benchmark protocol

Use the header and reference fields as a specialist baseline. Disable external consolidation for PDF-only comparisons and measure citation links separately.

## Limitations and open questions

The reference scores concern the deep learning citation model. A section title label alone does not specify nesting depth.
