---
slug: french-pdf-to-markdown
name: "French PDF-to-Markdown benchmark"
category: C
source_type: preprint
primary_url: "https://arxiv.org/html/2602.11960"
other_urls: []
authors_or_org: "Bruno Rigal et al."
published: "2026-02-12"
accessed: "2026-12-14"
approach: rule-based
model_dependency: none
license_or_cost: "unknown"
inputs: "Challenging French document pages"
outputs: "Markdown with category-level binary test results"
structure_preserved: ["reading-order","tables"]
reported_evaluation: "Aggregate pass rates were 0.786 for gemini-3-pro-preview, 0.755 for gemini-3-flash-preview and 0.664 for datalab-to/chandra."
verification: not-verified
relevance: medium
---

## Summary

The authors select difficult pages using model disagreement. The tests check text, sequence and local table relations while allowing presentation differences. Categories include handwriting, graphics and long tables.

## Reported claims

- On long tables Gemini Flash Preview scored 0.828 and Pro Preview scored 0.813. — https://arxiv.org/html/2602.11960
- Aggregate pass rates were 0.786 for gemini-3-pro-preview, 0.755 for gemini-3-flash-preview and 0.664 for datalab-to/chandra. — https://arxiv.org/html/2602.11960

## Relevance to the benchmark protocol

Keep a disagreement-selected stress set alongside a representative random sample.

## Limitations and open questions

The selected pages cannot establish prevalence of failures in scientific papers.
