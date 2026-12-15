---
slug: olmocr
name: "olmOCR"
category: E
source_type: preprint
primary_url: https://arxiv.org/abs/2502.18443
other_urls: ["https://arxiv.org/html/2502.18443"]
authors_or_org: "Jake Poznanski et al."
published: 2025-02-25
accessed: 2026-12-14
approach: hybrid
model_dependency: "olmOCR-7B-0225-preview from Qwen2-VL-7B-Instruct"
license_or_cost: "Authors estimate USD 176 per million PDF pages"
inputs: "PDF pages with optional text anchors"
outputs: "Linearized text with sections, tables and equations"
structure_preserved: ["reading-order","tables","equations"]
reported_evaluation: "olmOCR-Bench Table 4, v0.1.75: anchored 75.5 ± 1.0, unanchored 74.7 ± 1.1."
verification: not-verified
relevance: high
---

## Summary

The toolkit converts varied PDF layouts into a text stream for language models. Its anchored configuration supplies auxiliary PDF text alongside page pixels. The authors compare both input settings on the same evaluation.

## Reported claims

- The training collection includes 260,000 pages. — https://arxiv.org/abs/2502.18443
- Table 4 reports 75.5 with anchors and 74.7 without them. — https://arxiv.org/html/2502.18443

## Relevance to the benchmark protocol

Record extraction of text anchors as tool use. Compare both configurations on PDFs with defective text layers.

## Limitations and open questions

The cost estimate depends on the inference setup. Linearization alone does not deliver separate figure files.
