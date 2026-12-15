---
slug: mathpix-ocr
name: "Mathpix OCR API"
category: E
source_type: official-docs
primary_url: https://mathpix.com/ocr
other_urls: []
authors_or_org: "Mathpix"
published: unknown
accessed: 2026-12-14
approach: ocr
model_dependency: "none"
license_or_cost: "v3/pdf lists USD 0.0015 per page before volume adjustments"
inputs: "PDFs and STEM images"
outputs: "Mathpix Markdown and conversion formats including LaTeX, HTML and XLSX"
structure_preserved: ["figure-captions","footnotes","tables","equations"]
reported_evaluation: "none reported"
verification: not-verified
relevance: medium
---

## Summary

Mathpix offers a STEM-oriented OCR service with multiple math and table formats. The page describes structured captions and footnotes. PDF options can retain page boundaries and remove section numbers.

## Reported claims

- The API page lists LaTeX, MathML and AsciiMath for equations and multiple table representations. — https://mathpix.com/ocr

## Relevance to the benchmark protocol

Use as a math-focused comparator. Preserve numbering and page breaks for alignment.

## Limitations and open questions

No underlying model name is specified. Format choices span multiple endpoints and may require additional conversions.
