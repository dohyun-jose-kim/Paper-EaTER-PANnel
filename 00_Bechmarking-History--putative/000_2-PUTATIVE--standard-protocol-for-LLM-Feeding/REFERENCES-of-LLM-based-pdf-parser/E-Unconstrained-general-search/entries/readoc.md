---
slug: readoc
name: "READoc"
category: E
source_type: preprint
primary_url: https://arxiv.org/abs/2409.05137
other_urls: ["https://arxiv.org/html/2409.05137"]
authors_or_org: "Zichao Li et al."
published: 2024-09-08
accessed: 2026-12-14
approach: n/a
model_dependency: "none"
license_or_cost: "unknown"
inputs: "PDF documents and predicted Markdown"
outputs: "Standardized Markdown units and structure scores"
structure_preserved: ["heading-hierarchy","reading-order","tables","equations"]
reported_evaluation: "READoc-GitHub documents up to five pages, Table 8: GPT-4o-mini heading Concat/Tree 69.78/45.12 single-page and 83.71/68.11 multipage."
verification: not-verified
relevance: high
---

## Summary

READoc frames extraction as document conversion to Markdown. It draws 3,576 documents from arXiv, GitHub and Zenodo. Evaluation standardizes, segments and scores outputs, including the structure of headings.

## Reported claims

- The benchmark combines three document sources. — https://arxiv.org/abs/2409.05137
- Table 8 reports a higher heading tree score with multipage context. — https://arxiv.org/html/2409.05137

## Relevance to the benchmark protocol

Measure heading text and parent relationships independently. Record the number of pages visible together.

## Limitations and open questions

The context comparison is restricted to short GitHub documents. Its effect size may differ for long articles.
