---
slug: nougat
name: "Nougat"
category: E
source_type: preprint
primary_url: https://arxiv.org/abs/2308.13418
other_urls: ["https://github.com/facebookresearch/nougat","https://arxiv.org/html/2308.13418"]
authors_or_org: "Lukas Blecher et al."
published: 2023-08-25
accessed: 2026-12-14
approach: ocr
model_dependency: "Nougat small and base"
license_or_cost: "MIT code, CC-BY-NC weights"
inputs: "Scientific PDFs"
outputs: "Mathpix-compatible .mmd with LaTeX tables"
structure_preserved: ["tables","equations"]
reported_evaluation: "arXiv test, base, All: edit distance 0.071, BLEU 89.1, F1 93.1 (Table 1)."
verification: not-verified
relevance: high
---

## Summary

Nougat uses a visual transformer to transcribe academic pages. The implementation saves a markup file per paper. The paper separates whole-output performance from results for different kinds of content.

## Reported claims

- A visual OCR model produces markup from scientific documents. — https://arxiv.org/abs/2308.13418
- The converter uses LaTeX tables in its .mmd dialect. — https://github.com/facebookresearch/nougat
- The base model obtains 0.071 edit distance on the combined arXiv output. — https://arxiv.org/html/2308.13418

## Relevance to the benchmark protocol

Use as an academic OCR control on dense mathematical papers. Parse LaTeX tables before comparing cells.

## Limitations and open questions

The arXiv evaluation leaves transfer to journal scans and figure asset recovery open.
