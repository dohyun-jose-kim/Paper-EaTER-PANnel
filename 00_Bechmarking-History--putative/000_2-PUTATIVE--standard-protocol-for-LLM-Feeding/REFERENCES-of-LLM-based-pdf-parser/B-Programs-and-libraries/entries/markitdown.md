---
slug: markitdown
name: MarkItDown
category: B
source_type: software-repo
primary_url: https://github.com/microsoft/markitdown
other_urls: ["https://raw.githubusercontent.com/microsoft/markitdown/main/packages/markitdown/src/markitdown/converters/_pdf_converter.py", "https://github.com/opendataloader-project/opendataloader-pdf"]
authors_or_org: Microsoft
published: unknown
accessed: 2026-12-14
approach: rule-based
model_dependency: none for local PDF converter
license_or_cost: MIT
inputs: PDF and other document formats
outputs: Markdown
structure_preserved: [tables]
reported_evaluation: "OpenDataLoader comparison on 200 PDFs, overall 0.589 and table 0.273 (settings unspecified)"
verification: not-verified
relevance: medium
---

## Summary

MarkItDown converts several document formats into Markdown for downstream text processing. Its local PDF implementation includes table-specific handling. The wider project also supports hosted services.

## Reported claims

- The PDF converter describes pdfplumber table extraction and a pdfminer fallback. — https://raw.githubusercontent.com/microsoft/markitdown/main/packages/markitdown/src/markitdown/converters/_pdf_converter.py
- The project identifies hosted dependencies for image captioning and optional Azure processing. — https://github.com/microsoft/markitdown
- OpenDataLoader reports 0.589 overall and 0.273 for tables for MarkItDown. — https://github.com/opendataloader-project/opendataloader-pdf

## Relevance to the benchmark protocol

Use the local PDF converter as a lightweight comparison for ordinary prose and simple tables. Record any hosted extension separately.

## Limitations and open questions

General format support does not establish a PDF-specific caption or author schema. The external score lacks a version pin.
