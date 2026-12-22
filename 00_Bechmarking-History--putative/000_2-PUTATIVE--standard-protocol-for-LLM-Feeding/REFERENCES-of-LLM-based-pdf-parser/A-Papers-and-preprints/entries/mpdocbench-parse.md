---
slug: mpdocbench-parse
name: "MPDocBench-Parse: Benchmarking Practical Multi-page Document Parsing"
category: A
source_type: preprint
primary_url: https://arxiv.org/html/2605.22100
other_urls: ["https://arxiv.org/abs/2605.22100","https://github.com/Tongyi-Zhiwen/Qwen-Doc"]
authors_or_org: "Bangbang Zhou et al."
published: 2026-05-21
accessed: 2026-12-14
approach: n/a
model_dependency: "none"
license_or_cost: "unknown"
inputs: "Multi-page documents and parser outputs"
outputs: "Document annotations, figure boxes, heading relations and Markdown-based scores"
structure_preserved: ["heading-hierarchy","reading-order","paragraphs","tables","equations"]
reported_evaluation: "MPDocBench-Parse Table 2, GLM-OCR overall 74.70, figure F1 71.90, heading TEDS 44.79 and truncated table TEDS 63.10"
verification: not-verified
relevance: high
---

## Summary

MPDocBench-Parse evaluates structure across pages. It measures whether parsers reconnect interrupted text and tables. It derives a predicted heading tree from Markdown depth and matches figure boxes page by page.

## Reported claims

- GLM-OCR scores 71.90 for figure F1 and 44.79 for heading TEDS. — https://arxiv.org/html/2605.22100

## Relevance to the benchmark protocol

Use its document-level tasks to test page joins, figure localization and section ancestry.

## Limitations and open questions

Box overlap cannot establish that an image file opens or that its caption is correct.
