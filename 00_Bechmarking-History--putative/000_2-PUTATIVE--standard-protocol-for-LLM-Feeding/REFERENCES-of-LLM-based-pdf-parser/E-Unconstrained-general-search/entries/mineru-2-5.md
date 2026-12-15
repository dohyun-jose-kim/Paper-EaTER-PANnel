---
slug: mineru-2-5
name: "MinerU2.5"
category: E
source_type: preprint
primary_url: https://arxiv.org/abs/2509.22186
other_urls: ["https://arxiv.org/html/2509.22186v2"]
authors_or_org: "Junbo Niu et al."
published: 2025-09-26
accessed: 2026-12-14
approach: vlm
model_dependency: "MinerU2.5 (1.2B)"
license_or_cost: "unknown"
inputs: "Document page images"
outputs: "Recognized regions in reading order, including LaTeX formulas"
structure_preserved: ["reading-order","equations","tables"]
reported_evaluation: "OmniDocBench Table 5: overall 90.67, text edit 0.047, formula CDM 88.46, table TEDS 88.22, TEDS-S 92.38, order edit 0.044."
verification: not-verified
relevance: high
---

## Summary

The model first locates elements on a reduced page image. It then reads crops at native resolution. Its formula pipeline can reconstruct multiline expressions from individual lines.

## Reported claims

- The two stages separate layout decisions from local recognition. — https://arxiv.org/abs/2509.22186
- Table 5 gives 90.67 overall and reports reading order separately. — https://arxiv.org/html/2509.22186v2

## Relevance to the benchmark protocol

Include small symbols and wide tables to test the value of local crops. Count this as a specialized pipeline.

## Limitations and open questions

The model results do not specify a complete package writer. Keep later Pro variants separate.
