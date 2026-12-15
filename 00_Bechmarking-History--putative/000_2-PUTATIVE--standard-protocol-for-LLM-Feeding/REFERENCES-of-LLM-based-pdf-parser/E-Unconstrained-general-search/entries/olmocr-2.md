---
slug: olmocr-2
name: "olmOCR 2"
category: E
source_type: preprint
primary_url: https://arxiv.org/abs/2510.19817
other_urls: ["https://arxiv.org/html/2510.19817v1"]
authors_or_org: "Jake Poznanski, Luca Soldaini and Kyle Lo"
published: 2025-10-22
accessed: 2026-12-14
approach: vlm
model_dependency: "olmOCR-2-7B-1025 from Qwen2.5-VL-7B-Instruct"
license_or_cost: "Apache-2.0 (Table 1)"
inputs: "Digitized documents including PDFs"
outputs: "Ordered text, training targets include HTML tables and delimited math"
structure_preserved: ["reading-order","tables","equations"]
reported_evaluation: "olmOCR-Bench Table 1: 82.4 ± 1.1 versus 68.2 ± 1.1 for the initial release."
verification: not-verified
relevance: high
---

## Summary

The second generation uses binary tests as reinforcement learning rewards. Synthetic pages provide known source content for generating checks. The updated supervised examples distinguish inline and display math and include image alternative text.

## Reported claims

- The authors report gains on math, tables and columns. — https://arxiv.org/abs/2510.19817
- The paper reports a 14.2 point gain over the initial release. — https://arxiv.org/html/2510.19817v1

## Relevance to the benchmark protocol

Add checks for swapped variables, misplaced columns and incorrect table neighbors. Keep generated alternative text separate from printed captions.

## Limitations and open questions

The training serialization is evidence of the target convention only. The initial release comparator differs from the v0.1.75 comparison.
