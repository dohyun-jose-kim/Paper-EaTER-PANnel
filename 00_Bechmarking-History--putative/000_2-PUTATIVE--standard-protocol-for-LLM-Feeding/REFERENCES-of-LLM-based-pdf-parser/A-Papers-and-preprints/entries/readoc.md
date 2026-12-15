---
slug: readoc
name: "READoc: A Unified Benchmark for Realistic Document Structured Extraction"
category: A
source_type: peer-reviewed
primary_url: https://arxiv.org/html/2409.05137
other_urls: ["https://arxiv.org/abs/2409.05137","https://github.com/icip-cas/READoc"]
authors_or_org: "Zichao Li et al."
published: 2024-09-08
accessed: 2026-12-14
approach: n/a
model_dependency: "none"
license_or_cost: "unknown"
inputs: "Complete PDFs including arXiv papers"
outputs: "Reference Markdown and document-level evaluation scores"
structure_preserved: ["paragraphs","heading-hierarchy","reading-order","tables","equations"]
reported_evaluation: "READoc-arXiv Table 3, Nougat-base average 81.42, heading tree 88.50 and table tree 52.30"
verification: not-verified
relevance: high
---

## Summary

READoc frames extraction as converting a whole PDF to Markdown. Its evaluation separates semantic units from their ordering. It tests heading trees and distinguishes embedded from standalone formulas.

## Reported claims

- Nougat-base receives 88.50 for heading trees and 52.30 for table trees on the arXiv subset. — https://arxiv.org/html/2409.05137

## Relevance to the benchmark protocol

Use the arXiv subset for whole-paper comparisons and include unnumbered headings as a challenge.

## Limitations and open questions

Regular section numbering can make reconstruction easier. Results from GitHub documents may transfer poorly to articles.
