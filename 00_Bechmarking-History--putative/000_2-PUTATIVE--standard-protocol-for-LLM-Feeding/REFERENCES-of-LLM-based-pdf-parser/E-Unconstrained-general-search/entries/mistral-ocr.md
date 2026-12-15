---
slug: mistral-ocr
name: "Mistral OCR"
category: E
source_type: official-docs
primary_url: https://docs.mistral.ai/studio/document-processing/process-documents
other_urls: []
authors_or_org: "Mistral AI"
published: unknown
accessed: 2026-12-14
approach: ocr
model_dependency: "mistral-ocr-latest"
license_or_cost: "unknown"
inputs: "PDFs and images via upload, URL or encoded data"
outputs: "Per-page Markdown in JSON with optional images, tables, positioned blocks and scores"
structure_preserved: ["figure-images","tables"]
reported_evaluation: "none reported"
verification: not-verified
relevance: medium
---

## Summary

Mistral exposes document OCR through an API. Its response separates pages and embeds Markdown in JSON. Options govern inclusion of image data, tables, coordinates and confidence information.

## Reported claims

- The documentation shows a model alias and page-specific Markdown responses. — https://docs.mistral.ai/studio/document-processing/process-documents

## Relevance to the benchmark protocol

Use as a hosted comparator when upload is allowed. Record the resolved version and request options.

## Limitations and open questions

The alias can change. The cited example does not establish a bibliographic record or figure-caption matching accuracy.
