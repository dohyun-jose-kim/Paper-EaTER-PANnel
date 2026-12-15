---
slug: mistral-ocr
name: Mistral OCR
category: B
source_type: official-docs
primary_url: https://docs.mistral.ai/studio/document-processing/process-documents
other_urls: ["https://github.com/allenai/olmocr"]
authors_or_org: Mistral AI
published: unknown
accessed: 2026-12-14
approach: ocr
model_dependency: mistral-ocr-latest API alias
license_or_cost: unknown
inputs: "PDF or image via URL, data URI or upload"
outputs: "Page JSON, Markdown, optional HTML tables and images"
structure_preserved: [figure-images, tables]
reported_evaluation: "AllenAI olmOCR-Bench comparison, Mistral OCR API overall 72.0 ± 1.1, model version unspecified"
verification: not-verified
relevance: medium
---

## Summary

Mistral OCR returns a JSON object with a Markdown string for each page. Callers can select pages and request embedded images, table formats and additional blocks. The documentation illustrates these options on a scientific paper.

## Reported claims

- The example uses mistral-ocr-latest and asks for HTML tables. The response includes page indexes, Markdown and image records. — https://docs.mistral.ai/studio/document-processing/process-documents
- AllenAI lists Mistral OCR API at 72.0 ± 1.1 overall on olmOCR-Bench. — https://github.com/allenai/olmocr

## Relevance to the benchmark protocol

Retain page indexes before joining Markdown. Compare HTML cell recovery with the Markdown rendition on tables that cross pages.

## Limitations and open questions

The moving alias may resolve differently over time. The published comparison does not establish performance for a present-day request.
