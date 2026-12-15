---
slug: monkeyocr
name: "MonkeyOCR: Document Parsing with a Structure-Recognition-Relation Triplet Paradigm"
category: A
source_type: preprint
primary_url: https://arxiv.org/html/2506.05218
other_urls: ["https://arxiv.org/abs/2506.05218","https://github.com/Yuliang-Liu/MonkeyOCR"]
authors_or_org: "Zhang Li et al."
published: 2025-06-05
accessed: 2026-12-14
approach: hybrid
model_dependency: "MonkeyOCR-3B"
license_or_cost: "unknown"
inputs: "Document page images"
outputs: "Recognized text, table and formula blocks with ordering relations"
structure_preserved: ["reading-order","tables","equations"]
reported_evaluation: "OmniDocBench, MonkeyOCR-3B overall edit 0.118 English and 0.151 Chinese, table TEDS 84.2 and 89.5 respectively"
verification: not-verified
relevance: medium
---

## Summary

MonkeyOCR divides parsing into structure detection, recognition and relation prediction. A shared recognition model handles several content types. The authors also study smaller variants created by skipping layers.

## Reported claims

- English overall edit rises from 0.118 at 3B to 0.133 at 1.2B. — https://arxiv.org/html/2506.05218

## Relevance to the benchmark protocol

Compare ordering and recognition separately when changing model size.

## Limitations and open questions

These results concern the original release. They do not establish cross-page table handling.
