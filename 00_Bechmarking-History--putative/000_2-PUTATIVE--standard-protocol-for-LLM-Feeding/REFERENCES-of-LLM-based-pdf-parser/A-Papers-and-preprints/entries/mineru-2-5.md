---
slug: mineru-2-5
name: "MinerU2.5: A Decoupled Vision-Language Model for Efficient High-Resolution Document Parsing"
category: A
source_type: preprint
primary_url: https://arxiv.org/html/2509.22186
other_urls: ["https://arxiv.org/abs/2509.22186","https://github.com/opendatalab/MinerU"]
authors_or_org: "Junbo Niu et al."
published: 2025-09-26
accessed: 2026-12-14
approach: vlm
model_dependency: "MinerU2.5-1.2B"
license_or_cost: "unknown"
inputs: "High-resolution document pages"
outputs: "Ordered layout regions and recognized content including LaTeX math"
structure_preserved: ["reading-order","tables","equations"]
reported_evaluation: "OmniDocBench Table 5, overall 90.67, formula CDM 88.46, table TEDS 88.22 and order edit 0.044"
verification: not-verified
relevance: high
---

## Summary

MinerU2.5 first identifies page structure at reduced resolution. It then reads individual regions at higher resolution. A dedicated procedure separates compound formulas into lines before recombination.

## Reported claims

- Table 5 reports text edit distance 0.047 and reading-order edit distance 0.044. — https://arxiv.org/html/2509.22186

## Relevance to the benchmark protocol

Compare coarse-to-fine parsing with single-pass transcription on dense two-column pages.

## Limitations and open questions

Crop omissions can remove content before recognition. Record missed regions independently of transcription errors.
