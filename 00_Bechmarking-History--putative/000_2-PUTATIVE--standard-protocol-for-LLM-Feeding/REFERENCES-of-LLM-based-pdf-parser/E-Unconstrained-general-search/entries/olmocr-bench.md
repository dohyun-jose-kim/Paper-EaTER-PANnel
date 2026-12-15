---
slug: olmocr-bench
name: "olmOCR-Bench"
category: E
source_type: software-repo
primary_url: https://github.com/allenai/olmocr/blob/main/olmocr/bench/README.md
other_urls: ["https://arxiv.org/html/2502.18443"]
authors_or_org: "Allen Institute for AI"
published: 2025-02-25
accessed: 2026-12-14
approach: n/a
model_dependency: "none"
license_or_cost: "unknown"
inputs: "PDF pages and Markdown or plain text predictions"
outputs: "Machine-checkable assertions and aggregated pass scores"
structure_preserved: ["reading-order","equations","tables"]
reported_evaluation: "Repository comparison: Marker 1.10.1 scores 76.1 ± 1.1 and Mistral OCR API 72.0 ± 1.1 overall."
verification: not-verified
relevance: high
---

## Summary

This benchmark checks discrete facts about page transcriptions. A check can require a specific passage while leaving unrelated order choices free. The original paper averages scores over source groups.

## Reported claims

- The evaluation accepts both plain text and Markdown. — https://github.com/allenai/olmocr/blob/main/olmocr/bench/README.md
- The paper defines an overall mean over document sources. — https://arxiv.org/html/2502.18443

## Relevance to the benchmark protocol

Write assertions for exact signs, required sentences and relative order within columns. Include negatives for running headers.

## Limitations and open questions

Unchecked omissions can escape sparse tests. Combine assertion accuracy with a coverage measure.
