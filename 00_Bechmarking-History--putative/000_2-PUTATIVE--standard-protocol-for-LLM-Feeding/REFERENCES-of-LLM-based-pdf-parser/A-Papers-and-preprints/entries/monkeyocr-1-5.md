---
slug: monkeyocr-1-5
name: "MonkeyOCR v1.5 Technical Report: Unlocking Robust Document Parsing for Complex Patterns"
category: A
source_type: preprint
primary_url: https://arxiv.org/html/2511.10390
other_urls: ["https://arxiv.org/abs/2511.10390","https://github.com/Yuliang-Liu/MonkeyOCR"]
authors_or_org: "Jiarui Zhang et al."
published: 2025-11-13
accessed: 2026-12-14
approach: hybrid
model_dependency: "MonkeyOCR v1.5"
license_or_cost: "unknown"
inputs: "Document images including adjacent pages"
outputs: "Structured content including HTML tables with restored images"
structure_preserved: ["figure-images","reading-order","tables","equations"]
reported_evaluation: "OmniDocBench v1.5, overall 93.01, formula CDM 91.54 and table TEDS 91.99"
verification: not-verified
relevance: high
---

## Summary

This report extends MonkeyOCR to complex tables. It masks images within cells and restores them through placeholders after HTML prediction. It also addresses tables split across columns or pages.

## Reported claims

- The authors report an overall score of 93.01 on OmniDocBench v1.5. — https://arxiv.org/html/2511.10390

## Relevance to the benchmark protocol

Add a split table with repeated headers and images inside cells. Check the restored cell coordinates.

## Limitations and open questions

Recovery of embedded table images does not demonstrate general figure and caption pairing.
