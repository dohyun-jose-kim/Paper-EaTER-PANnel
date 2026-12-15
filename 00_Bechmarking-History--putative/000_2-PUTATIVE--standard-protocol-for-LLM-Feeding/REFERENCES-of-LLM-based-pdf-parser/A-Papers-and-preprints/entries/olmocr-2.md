---
slug: olmocr-2
name: "olmOCR 2: Unit Test Rewards for Document OCR"
category: A
source_type: preprint
primary_url: https://arxiv.org/html/2510.19817
other_urls: ["https://arxiv.org/abs/2510.19817","https://github.com/allenai/olmocr"]
authors_or_org: "Jake Poznanski et al."
published: 2025-10-22
accessed: 2026-12-14
approach: vlm
model_dependency: "olmOCR-2-7B-1025"
license_or_cost: "Apache 2.0 model license (Table 1)"
inputs: "Digitized document pages"
outputs: "Reading-order text with Markdown formatting"
structure_preserved: ["reading-order","tables","equations"]
reported_evaluation: "olmOCR-Bench Table 1, olmOCR 2 score 82.4 ± 1.1 versus olmOCR 68.2 ± 1.1"
verification: not-verified
relevance: high
---

## Summary

The second olmOCR paper uses reinforcement learning with verifiable rewards. Binary checks assess properties of a generated page. The fraction passing supplies a training signal and offers an interpretable evaluation pattern.

## Reported claims

- Table 1 reports 82.4 for the second generation on olmOCR-Bench. — https://arxiv.org/html/2510.19817

## Relevance to the benchmark protocol

Write held-out checks for missing lines, reversed columns and incorrect table neighbors.

## Limitations and open questions

The earlier model’s score differs across the two papers. Preserve the suite and checkpoint identifiers.
