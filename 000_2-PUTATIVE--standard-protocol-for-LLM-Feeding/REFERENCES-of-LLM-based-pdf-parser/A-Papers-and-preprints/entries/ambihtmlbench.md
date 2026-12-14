---
slug: ambihtmlbench
name: "AmbiHTMLBench: A Benchmark for HTML-based Visually Rich Document parsing"
category: A
source_type: preprint
primary_url: https://arxiv.org/html/2611.06449
other_urls: ["https://arxiv.org/abs/2611.06449"]
authors_or_org: "Boyu Niu et al."
published: 2026-11-04
accessed: 2026-12-14
approach: n/a
model_dependency: "none"
license_or_cost: "unknown"
inputs: "Visually rich document pages"
outputs: "Executable HTML and rendered block comparisons"
structure_preserved: ["tables"]
reported_evaluation: "AmbiHTMLBench, Gemini 3.1 Pro Preview objective score 0.8092, text ED 0.1754, TEDS 0.6518 and layout 0.8410"
verification: not-verified
relevance: medium
---

## Summary

AmbiHTMLBench evaluates reconstruction of 1,115 pages as HTML. It aligns rendered blocks for content and geometry scoring. A second protocol assesses perceived fidelity relative to a reference.

## Reported claims

- Gemini 3.1 Pro Preview obtains 0.8410 for layout in the objective evaluation. — https://arxiv.org/html/2611.06449

## Relevance to the benchmark protocol

Use spatial comparisons as a diagnostic for misplaced blocks on complex pages.

## Limitations and open questions

Visual style is outside the core package requirements. Rendering choices may affect geometry.
