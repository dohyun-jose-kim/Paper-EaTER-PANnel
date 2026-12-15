---
slug: academic-pdf-benchmark
name: "Multi-task academic PDF extraction benchmark"
category: E
source_type: preprint
primary_url: https://arxiv.org/abs/2303.09957
other_urls: ["https://arxiv.org/html/2303.09957"]
authors_or_org: "Norman Meuschke et al."
published: 2023-03-17
accessed: 2026-12-14
approach: n/a
model_dependency: "none"
license_or_cost: "unknown"
inputs: "Academic PDFs with DocBank-derived labels"
outputs: "Task-specific extraction comparisons and F1 scores"
structure_preserved: ["bibliographic-metadata","references","tables"]
reported_evaluation: "GROBID F1: title 0.91, abstract 0.82, authors 0.52, references 0.79."
verification: not-verified
relevance: high
---

## Summary

The study evaluates ten systems across several academic extraction tasks. It builds on DocBank annotations from arXiv pages. Different tools lead on bibliographic and table tasks.

## Reported claims

- The authors rank GROBID first for metadata and references and Adobe Extract first for tables. — https://arxiv.org/abs/2303.09957
- Author F1 trails title F1 by 0.39 for GROBID. — https://arxiv.org/html/2303.09957

## Relevance to the benchmark protocol

Publish separate title, author and reference scores so that strong title recovery cannot hide author errors.

## Limitations and open questions

These results describe the tested versions. The size of the parent corpus is not the number of papers evaluated.
