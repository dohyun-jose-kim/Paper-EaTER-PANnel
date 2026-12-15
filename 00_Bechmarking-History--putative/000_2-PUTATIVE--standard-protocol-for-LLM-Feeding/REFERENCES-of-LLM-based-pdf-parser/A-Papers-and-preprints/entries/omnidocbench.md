---
slug: omnidocbench
name: "OmniDocBench: Benchmarking Diverse PDF Document Parsing with Comprehensive Annotations"
category: A
source_type: peer-reviewed
primary_url: https://arxiv.org/html/2412.07626
other_urls: ["https://arxiv.org/abs/2412.07626","https://github.com/opendatalab/OmniDocBench"]
authors_or_org: "Linke Ouyang et al."
published: 2024-12-10
accessed: 2026-12-14
approach: n/a
model_dependency: "none"
license_or_cost: "unknown"
inputs: "English and Chinese PDF pages and parser predictions"
outputs: "Annotated page elements and scores for Markdown predictions"
structure_preserved: ["reading-order","tables","equations"]
reported_evaluation: "OmniDocBench comparison by language (MinerU), English text edit 0.061, formula CDM 57.3, table TEDS 78.6 and order edit 0.079"
verification: not-verified
relevance: high
---

## Summary

OmniDocBench evaluates both pipelines and end-to-end models across document types. It aligns predictions with annotated elements. Reading order receives a separate score derived from positions in the predicted text.

## Reported claims

- MinerU scores 78.6 for English table TEDS and 62.1 for Chinese table TEDS. — https://arxiv.org/html/2412.07626

## Relevance to the benchmark protocol

Break down text and order errors by language and layout complexity.

## Limitations and open questions

The paper’s edit-based overall score cannot be pooled with later versions’ higher-is-better scores.
