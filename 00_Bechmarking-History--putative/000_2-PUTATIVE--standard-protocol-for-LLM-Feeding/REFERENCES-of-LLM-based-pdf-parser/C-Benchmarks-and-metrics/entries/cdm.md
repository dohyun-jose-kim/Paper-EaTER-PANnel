---
slug: cdm
name: "Character Detection Matching (CDM)"
category: C
source_type: preprint
primary_url: "https://arxiv.org/html/2409.03643"
other_urls: ["https://github.com/opendatalab/UniMERNet"]
authors_or_org: "Bin Wang et al."
published: "2025-03-24"
accessed: "2026-12-14"
approach: rule-based
model_dependency: none
license_or_cost: "Apache-2.0 (linked repository)"
inputs: "Reference and predicted LaTeX expressions"
outputs: "Rendered character matches, F1 and expression success rate"
structure_preserved: ["equations"]
reported_evaluation: "On UniMER-Test, UniMERNet scored 0.9680 CDM, Mathpix 0.9510 and Pix2tex 0.6360."
verification: not-verified
relevance: high
---

## Summary

CDM renders formulas and compares characters and their positions. Its default similarity is a match F1. This reduces sensitivity to alternative LaTeX spellings.

## Reported claims

- The paper assigns zero to predictions that fail to render. — https://arxiv.org/html/2409.03643
- On UniMER-Test, UniMERNet scored 0.9680 CDM, Mathpix 0.9510 and Pix2tex 0.6360. — https://arxiv.org/html/2409.03643

## Relevance to the benchmark protocol

Retain raw LaTeX, log rendering failures and check visually similar symbols manually on a sample.

## Limitations and open questions

Visual agreement alone cannot establish mathematical equivalence. Results depend on rendering support.
