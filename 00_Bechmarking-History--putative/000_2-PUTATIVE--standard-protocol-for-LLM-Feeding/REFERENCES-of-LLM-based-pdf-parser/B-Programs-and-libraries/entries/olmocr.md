---
slug: olmocr
name: olmOCR
category: B
source_type: software-repo
primary_url: https://github.com/allenai/olmocr
other_urls: ["https://arxiv.org/abs/2502.18443", "https://arxiv.org/abs/2510.19817"]
authors_or_org: Allen Institute for AI
published: 2025
accessed: 2026-12-14
approach: vlm
model_dependency: allenai/olmOCR-2-7B-1025-FP8
license_or_cost: Apache-2.0
inputs: "PDF, PNG, JPEG"
outputs: Markdown
structure_preserved: [reading-order, tables, equations]
reported_evaluation: "olmOCR-Bench v0.4.0 pipeline overall 82.4 ± 1.1"
verification: not-verified
relevance: high
---

## Summary

olmOCR uses a seven-billion-parameter vision-language model to turn documents into linear Markdown. Its authors target pages where insets or columns interrupt the text. They distribute a test suite alongside the parser.

## Reported claims

- The repository describes over 7,000 tests across 1,400 documents and reports 82.4 ± 1.1 overall for v0.4.0. — https://github.com/allenai/olmocr
- The output supports equations and tables in addition to prose. — https://github.com/allenai/olmocr

## Relevance to the benchmark protocol

Use as a dedicated VLM baseline. Include pages where a full-width figure interrupts two columns and test the order of sentences on either side.

## Limitations and open questions

The aggregate conceals variation across tasks. The same row gives 47.7 for old scans and 84.9 for tables.
