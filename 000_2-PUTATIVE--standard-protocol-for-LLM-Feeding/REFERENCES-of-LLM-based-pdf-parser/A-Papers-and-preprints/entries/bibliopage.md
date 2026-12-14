---
slug: bibliopage
name: "BiblioPage: A Dataset of Scanned Title Pages for Bibliographic Metadata Extraction"
category: A
source_type: preprint
primary_url: https://arxiv.org/html/2503.19658
other_urls: ["https://arxiv.org/abs/2503.19658","https://github.com/DCGM/biblio-dataset"]
authors_or_org: "Jan Kohút et al."
published: 2025-03-25
accessed: 2026-12-14
approach: n/a
model_dependency: "GPT-4o, Llama 3.2-Vision and detector/OCR pipelines"
license_or_cost: "unknown"
inputs: "Scanned title pages from Czech libraries"
outputs: "Attribute JSON with scalar or list values and YOLO boxes"
structure_preserved: ["bibliographic-metadata"]
reported_evaluation: "BiblioPage, best visual LLM F1 67 versus detector plus OCR F1 59 and detection mAP 52"
verification: not-verified
relevance: medium
---

## Summary

BiblioPage annotates 2,118 title pages across 16 attribute categories. Fields include title, subtitle, publisher, publication date and contributor information. Repeated values can share a key, with locations recorded separately.

## Reported claims

- The authors report a best visual LLM F1 of 67 for metadata extraction. — https://arxiv.org/html/2503.19658

## Relevance to the benchmark protocol

Use field-level evaluation and test multiple contributors, absent dates and ambiguous titles.

## Limitations and open questions

Historical title pages differ from journal articles. DOI and affiliation extraction need separate evidence.
