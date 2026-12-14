---
slug: nougat
name: "Nougat: Neural Optical Understanding for Academic Documents"
category: A
source_type: preprint
primary_url: https://arxiv.org/html/2308.13418
other_urls: ["https://arxiv.org/abs/2308.13418","https://github.com/facebookresearch/nougat"]
authors_or_org: "Lukas Blecher et al."
published: 2023-08-25
accessed: 2026-12-14
approach: vlm
model_dependency: "Nougat base and small"
license_or_cost: "unknown"
inputs: "Academic PDF page images"
outputs: "Markdown with mathematical markup"
structure_preserved: ["paragraphs","tables","equations"]
reported_evaluation: "arXiv test set, base model, all content, normalized edit distance 0.071 and F1 93.1"
verification: not-verified
relevance: high
---

## Summary

Nougat transcribes scientific pages with a visual transformer. Its training pairs align rendered pages with markup derived from article sources. The evaluation separates prose, math and tables to expose errors hidden by the aggregate.

## Reported claims

- The base model scores 0.071 edit distance across all modalities in Table 1. — https://arxiv.org/html/2308.13418

## Relevance to the benchmark protocol

Use as a science-specific image baseline and retain a separate inline math score.

## Limitations and open questions

Equivalent formulas can differ as strings. Caption alignment in training does not establish figure export.
