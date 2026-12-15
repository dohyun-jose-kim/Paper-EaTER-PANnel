---
slug: docling
name: Docling
category: B
source_type: software-repo
primary_url: https://github.com/docling-project/docling
other_urls: ["https://arxiv.org/abs/2408.09869", "https://docling-project.github.io/docling/concepts/docling_document/", "https://github.com/opendataloader-project/opendataloader-pdf"]
authors_or_org: Docling Project
published: 2024
accessed: 2026-12-14
approach: hybrid
model_dependency: "DocLayNet layout model and TableFormer in technical report, optional GraniteDocling VLM"
license_or_cost: "MIT code, model licenses vary"
inputs: "PDF, images, office documents"
outputs: "DoclingDocument, JSON, Markdown, HTML, DocTags"
structure_preserved: [bibliographic-metadata, heading-hierarchy, reading-order, tables, equations]
reported_evaluation: "OpenDataLoader comparison on 200 PDFs, Docling overall 0.882, table 0.887 (version unspecified)"
verification: not-verified
relevance: high
---

## Summary

Docling represents document structure before exporting it to several formats. Its technical report describes separate layout and table models. The project also offers a VLM route through GraniteDocling.

## Reported claims

- Document items refer to parents and children with JSON pointers, allowing sections and groups to form a hierarchy. — https://docling-project.github.io/docling/concepts/docling_document/
- The repository lists reading order, formulas and table structure among PDF features and names title, authors and references for metadata extraction. — https://github.com/docling-project/docling
- OpenDataLoader lists Docling at 0.882 overall in its comparison. — https://github.com/opendataloader-project/opendataloader-pdf

## Relevance to the benchmark protocol

Compare the document tree with its Markdown export to measure the information lost in serialization. Treat the VLM setting as a separate configuration.

## Limitations and open questions

The feature list does not say which metadata fields every PDF pipeline populates. JATS input support alone cannot establish JATS output.
