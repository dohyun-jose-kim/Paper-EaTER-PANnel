---
slug: pymupdf4llm
name: PyMuPDF4LLM
category: B
source_type: official-docs
primary_url: https://pymupdf.readthedocs.io/en/latest/pymupdf4llm/api.html
other_urls: ["https://github.com/opendataloader-project/opendataloader-pdf"]
authors_or_org: Artifex Software
published: unknown
accessed: 2026-12-14
approach: rule-based
model_dependency: none for layout-disabled header heuristics
license_or_cost: AGPL-3.0 per OpenDataLoader comparison
inputs: PDF path or PyMuPDF document
outputs: "Markdown, JSON, text"
structure_preserved: [heading-hierarchy]
reported_evaluation: "OpenDataLoader comparison on 200 PDFs, overall 0.732 and heading 0.412 (settings unspecified)"
verification: not-verified
relevance: medium
---

## Summary

PyMuPDF4LLM exposes Markdown, JSON and text conversion. With layout disabled, it offers explicit strategies for identifying headings. One relies on font sizes and another uses the table of contents.

## Reported claims

- The font-based helper uses the most common font size as a body-text threshold and maps larger sizes to Markdown heading levels. — https://pymupdf.readthedocs.io/en/latest/pymupdf4llm/api.html
- TocHeaders uses the document table of contents for heading identification. — https://pymupdf.readthedocs.io/en/latest/pymupdf4llm/api.html
- OpenDataLoader lists 0.412 for headings and 0.732 overall for PyMuPDF4LLM. — https://github.com/opendataloader-project/opendataloader-pdf

## Relevance to the benchmark protocol

Compare heading depth with and without embedded outlines. Include papers with large figure labels that resemble section titles.

## Limitations and open questions

The classification describes the documented layout-disabled path. The external benchmark does not identify its header settings.
