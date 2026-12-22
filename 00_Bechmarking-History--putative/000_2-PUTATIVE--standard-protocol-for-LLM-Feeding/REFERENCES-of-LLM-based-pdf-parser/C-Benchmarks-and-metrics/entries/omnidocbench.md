---
slug: omnidocbench
name: OmniDocBench
category: C
source_type: preprint
primary_url: "https://arxiv.org/html/2412.07626"
other_urls: ["https://github.com/opendatalab/OmniDocBench"]
authors_or_org: "Linke Ouyang et al."
published: "2025-03-25"
accessed: "2026-12-14"
approach: rule-based
model_dependency: none
license_or_cost: "Apache-2.0 (repository)"
inputs: "PDF pages and predicted Markdown"
outputs: "Matched paragraphs, tables, formulas and order sequences"
structure_preserved: ["paragraphs","reading-order","tables","equations"]
reported_evaluation: "English overall edit distance in the paper (lower is better) was 0.150 for MinerU, 0.233 for GPT4o and 0.452 for Nougat."
verification: not-verified
relevance: high
---

## Summary

The paper compares pipelines, specialist vision models and general VLMs across nine document sources. Its evaluator extracts LaTeX, HTML and Markdown tables before splitting prose. It recovers order from positions in the original prediction.

## Reported claims

- MinerU scored 0.061 on English text edit distance, 0.079 on order edit distance and 78.6 on table TEDS. — https://arxiv.org/html/2412.07626
- English overall edit distance in the paper (lower is better) was 0.150 for MinerU, 0.233 for GPT4o and 0.452 for Nougat. — https://arxiv.org/html/2412.07626
- The repository records a change to the overall formula in 2025. — https://github.com/opendatalab/OmniDocBench

## Relevance to the benchmark protocol

Keep page offsets and raw Markdown so order and transcription can be scored independently.

## Limitations and open questions

The repository later averaged transformed text accuracy, table TEDS and formula CDM. This excludes order and changes the scale.
