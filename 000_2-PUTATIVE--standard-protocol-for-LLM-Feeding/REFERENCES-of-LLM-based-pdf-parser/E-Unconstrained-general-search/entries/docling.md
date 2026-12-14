---
slug: docling
name: "Docling"
category: E
source_type: software-repo
primary_url: https://github.com/docling-project/docling
other_urls: []
authors_or_org: "Docling project"
published: unknown
accessed: 2026-12-14
approach: hybrid
model_dependency: "Configurable, including GraniteDocling"
license_or_cost: "MIT code, separate model licenses"
inputs: "PDFs, scans and other documents"
outputs: "DoclingDocument, JSON, Markdown, DocTags, DocLang, HTML"
structure_preserved: ["reading-order","tables","equations"]
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

Docling offers a shared document representation for multiple input types. The toolkit supports OCR and a choice of vision-language models. Its exporters include lossless JSON and human-readable Markdown.

## Reported claims

- The repository lists reading order, table structure and formulas among PDF features. It places title and author extraction under upcoming work. — https://github.com/docling-project/docling

## Relevance to the benchmark protocol

Retain native JSON and compare it with the Markdown export to locate serialization losses. Name the chosen pipeline.

## Limitations and open questions

Availability of a document field does not establish automatic metadata population or equivalent support across models.
