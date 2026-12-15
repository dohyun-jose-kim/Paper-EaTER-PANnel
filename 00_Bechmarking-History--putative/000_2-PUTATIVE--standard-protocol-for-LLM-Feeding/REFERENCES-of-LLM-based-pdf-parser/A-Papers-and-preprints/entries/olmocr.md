---
slug: olmocr
name: "olmOCR: Unlocking Trillions of Tokens in PDFs with Vision Language Models"
category: A
source_type: preprint
primary_url: https://arxiv.org/html/2502.18443
other_urls: ["https://arxiv.org/abs/2502.18443","https://github.com/allenai/olmocr"]
authors_or_org: "Jake Poznanski et al."
published: 2025-02-25
accessed: 2026-12-14
approach: hybrid
model_dependency: "Qwen2-VL-7B-Instruct fine-tuned as olmOCR"
license_or_cost: "Reported under USD 176 per million PDF pages"
inputs: "PDF page render with optional extracted text hints"
outputs: "Linearized text with structural markup"
structure_preserved: ["reading-order","tables","equations"]
reported_evaluation: "olmOCR-Bench Table 4, v0.1.75 anchored 75.5 ± 1.0 versus unanchored 74.7 ± 1.1 mean unit test pass rate on the paper’s scale"
verification: not-verified
relevance: high
---

## Summary

olmOCR linearizes pages for language model training. Document anchoring supplies text from the PDF alongside a rendered page. The authors test difficult cases including tiny fonts, scans and equations.

## Reported claims

- The anchored configuration scores 75.5 in the reported benchmark comparison. — https://arxiv.org/html/2502.18443

## Relevance to the benchmark protocol

Place anchored inference in the tools arm and retain the unanchored condition as an ablation.

## Limitations and open questions

The intervals overlap. Do not assume an improvement on scientific papers alone.
