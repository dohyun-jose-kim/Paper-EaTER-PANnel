---
slug: paper-to-md
name: "paper-to-md"
category: E
source_type: software-repo
primary_url: https://github.com/akougkas/paper-to-md
other_urls: []
authors_or_org: "akougkas"
published: unknown
accessed: 2026-12-14
approach: hybrid
model_dependency: "Docling, optional Claude and figure description VLM"
license_or_cost: "MIT"
inputs: "Academic PDFs"
outputs: "Markdown, PNG figures, figures.json, equations.json and optional enrichment files"
structure_preserved: ["paragraphs","figure-captions","figure-images","tables","equations","references"]
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

Docling provides the initial extraction and deterministic steps link citations and place figures. Claude can review the converted document. Optional JSON files capture figure classes, pages and captions as well as equations with context.

## Reported claims

- The repository describes separate enrichment files and flags equation extraction as untested. — https://github.com/akougkas/paper-to-md

## Relevance to the benchmark protocol

Use the pipeline to compare extraction before and after agent review. Audit figure moves against source pages.

## Limitations and open questions

Moving an image closer to its citation can change reading order. The enrichment files do not establish article-level author coverage.
