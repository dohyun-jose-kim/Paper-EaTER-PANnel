---
slug: semantic-table-evaluation
name: "Semantic evaluation of PDF table extraction"
category: C
source_type: preprint
primary_url: "https://arxiv.org/html/2603.18652"
other_urls: []
authors_or_org: "Pius Horn and Janis Keuper"
published: "2026-06-01"
accessed: "2026-12-14"
approach: llm
model_dependency: "Gemma-4-31b-it (parser scoring)"
license_or_cost: "unknown"
inputs: "100 synthetic PDF pages with 451 arXiv tables"
outputs: "Parsed tables paired with LaTeX references and numerical ratings"
structure_preserved: ["tables"]
reported_evaluation: "Gemma-4-31b-it rated Gemini 3 Pro 9.55/10 and Mistral OCR 3 8.89/10. Their TEDS values were 0.85 and 0.88 respectively."
verification: not-verified
relevance: high
---

## Summary

The study evaluates 21 parsers on real scientific tables inserted into synthetic pages. Three people rated each of 518 table pairs. The authors compare judge scores and structural metrics against mean human ratings.

## Reported claims

- The paper reports Pearson correlations of 0.93 for an LLM judge, 0.68 for TEDS and 0.70 for GriTS. — https://arxiv.org/html/2603.18652
- Gemma-4-31b-it rated Gemini 3 Pro 9.55/10 and Mistral OCR 3 8.89/10. Their TEDS values were 0.85 and 0.88 respectively. — https://arxiv.org/html/2603.18652

## Relevance to the benchmark protocol

Audit cases where structure and value fidelity disagree, particularly negative signs, exponents and decimal points.

## Limitations and open questions

Synthetic placement limits evidence about finding tables in intact papers. Judge agreement depends on the validation sample.
