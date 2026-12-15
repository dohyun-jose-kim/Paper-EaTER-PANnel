---
slug: read-parse-describe
name: "Read, Parse, Describe: Unified Document Parsing with Visual Element Description Generation"
category: A
source_type: peer-reviewed
primary_url: https://arxiv.org/html/2610.20335
other_urls: ["https://arxiv.org/abs/2610.20335","https://github.com/yuheng98chen/RPD-Unidoc"]
authors_or_org: "Yuheng Chen et al."
published: 2026-10-14
accessed: 2026-12-14
approach: vlm
model_dependency: "Qwen3.5-2B + SARA and other VLMs"
license_or_cost: "unknown"
inputs: "Document page images"
outputs: "Ordered records with boxes, labels, text, indices and visual descriptions"
structure_preserved: ["reading-order"]
reported_evaluation: "Read-Parse-Describe Table 2, Qwen3.5-2B + SARA layout F1 0.9189, reading-order score 0.9774 and alt-text METEOR 0.3834"
verification: not-verified
relevance: high
---

## Summary

This benchmark combines page parsing with visual description generation. The dataset includes 18,163 pages and 11,338 visual instances. SARA adds spatial information to the model’s visual features.

## Reported claims

- The authors report 0.9774 for order and 0.3834 METEOR for generated descriptions with Qwen3.5-2B plus SARA. — https://arxiv.org/html/2610.20335

## Relevance to the benchmark protocol

Store generated descriptions in a separate optional field and score printed captions against the source.

## Limitations and open questions

Description similarity does not establish literal transcription or pixel fidelity.
