---
slug: puredocbench
name: "PureDocBench"
category: E
source_type: preprint
primary_url: https://arxiv.org/abs/2605.07492
other_urls: []
authors_or_org: "Zhiheng Li et al."
published: 2026-05-08
accessed: 2026-12-14
approach: n/a
model_dependency: "none"
license_or_cost: "unknown"
inputs: "Matched clean, digitally degraded and real-world page images"
outputs: "Source-derived element annotations and condition scores"
structure_preserved: ["reading-order","tables","equations"]
reported_evaluation: "58 models, three-track mean 63.84/100, best 79.69. Mean drops from clean: digital 3.34 points, real 11.61."
verification: not-verified
relevance: high
---

## Summary

PureDocBench varies image quality while keeping page content fixed. Its 1,475 source pages yield 4,425 images. The annotations cover text, math, tables and order.

## Reported claims

- The revised study reports larger average losses on real captures than on simulated degradation. — https://arxiv.org/abs/2605.07492

## Relevance to the benchmark protocol

Pair clean and degraded versions by source ID and report within-page differences.

## Limitations and open questions

The abstract does not break out complete scientific papers or metadata recovery.
