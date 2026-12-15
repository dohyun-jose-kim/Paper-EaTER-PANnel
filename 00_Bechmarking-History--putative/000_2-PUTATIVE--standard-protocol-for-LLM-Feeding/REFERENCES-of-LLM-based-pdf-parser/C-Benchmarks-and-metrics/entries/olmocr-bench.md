---
slug: olmocr-bench
name: olmOCR-Bench
category: C
source_type: preprint
primary_url: "https://arxiv.org/html/2510.19817"
other_urls: ["https://github.com/allenai/olmocr"]
authors_or_org: "Jake Poznanski, Luca Soldaini and Kyle Lo"
published: "2025-10-22"
accessed: "2026-12-14"
approach: rule-based
model_dependency: none
license_or_cost: "unknown"
inputs: "Documents and OCR predictions"
outputs: "Markdown or linearized text and binary test results"
structure_preserved: ["reading-order","tables","equations"]
reported_evaluation: "Table 1 gives olmOCR 2 a benchmark score of 82.4 ± 1.1, original olmOCR 68.2 ± 1.1 and Mistral OCR API 72.0 ± 1.1."
verification: not-verified
relevance: high
---

## Summary

The benchmark checks selected properties of English documents. Tests cover required and forbidden phrases, sentence order and relative cell positions. Other checks compare KaTeX renderings and flag repetition.

## Reported claims

- The authors distinguish manually checked benchmark tests from synthetic training tests. — https://arxiv.org/html/2510.19817
- Table 1 gives olmOCR 2 a benchmark score of 82.4 ± 1.1, original olmOCR 68.2 ± 1.1 and Mistral OCR API 72.0 ± 1.1. — https://arxiv.org/html/2510.19817
- The toolkit describes over 7,000 tests across 1,400 documents. — https://github.com/allenai/olmocr

## Relevance to the benchmark protocol

Write targeted checks for column transitions, repeated headers, table neighbors and equation rendering.

## Limitations and open questions

Untested omissions can pass. Some rows in the paper come from model authors.
