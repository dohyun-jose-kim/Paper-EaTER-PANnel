---
slug: paddleocr-vl
name: "PaddleOCR-VL: Boosting Multilingual Document Parsing via a 0.9B Ultra-Compact Vision-Language Model"
category: A
source_type: preprint
primary_url: https://arxiv.org/html/2510.14528
other_urls: ["https://arxiv.org/abs/2510.14528","https://github.com/PaddlePaddle/PaddleOCR"]
authors_or_org: "Cheng Cui et al."
published: 2025-10-16
accessed: 2026-12-14
approach: hybrid
model_dependency: "PaddleOCR-VL-0.9B with ERNIE-4.5-0.3B"
license_or_cost: "unknown"
inputs: "Multilingual document pages"
outputs: "Markdown and JSON, with OTSL for table recognition"
structure_preserved: ["reading-order","tables","equations"]
reported_evaluation: "OmniDocBench v1.5, overall 92.86 compared with 90.67 for MinerU2.5"
verification: not-verified
relevance: high
---

## Summary

PaddleOCR-VL segments a page before sending elements to a compact visual language model. It recognizes text, math, tables and charts. Post-processing combines the results into structured exports.

## Reported claims

- The authors report 92.86 overall on the expanded 1,355-page benchmark. — https://arxiv.org/html/2510.14528

## Relevance to the benchmark protocol

Use both exports to test whether conversion to Markdown loses cell structure.

## Limitations and open questions

A chart converted to a data table still needs a separate image asset for this project.
