---
slug: smoldocling
name: "SmolDocling: An ultra-compact vision-language model for end-to-end multi-modal document conversion"
category: A
source_type: preprint
primary_url: https://arxiv.org/html/2503.11576
other_urls: ["https://arxiv.org/abs/2503.11576","https://huggingface.co/ds4sd/SmolDocling-256M-preview"]
authors_or_org: "Ahmed Nassar et al."
published: 2025-03-14
accessed: 2026-12-14
approach: vlm
model_dependency: "SmolDocling-256M based on SmolVLM"
license_or_cost: "unknown"
inputs: "Document page images"
outputs: "DocTags with location tokens, nested captions and OTSL tables"
structure_preserved: ["figure-captions","tables","equations"]
reported_evaluation: "DocLayNet text recognition Table 2, full-page edit distance 0.48 and F1 0.80 excluding tables, equation F1 0.95"
verification: not-verified
relevance: high
---

## Summary

SmolDocling generates a tagged page sequence in one pass. DocTags associates content and coordinates with element types. Pictures and tables can contain captions, and OTSL encodes spans and headers.

## Reported claims

- Table 2 reports full-page F1 of 0.80 for the 256M model. — https://arxiv.org/html/2503.11576

## Relevance to the benchmark protocol

Retain the parent element when converting nested captions to Markdown and an asset manifest.

## Limitations and open questions

A picture region still needs a crop step. Text F1 does not measure correct caption attachment.
