---
slug: unimer-test
name: UniMER-Test
category: C
source_type: software-repo
primary_url: "https://github.com/opendatalab/UniMERNet"
other_urls: ["https://arxiv.org/html/2409.03643"]
authors_or_org: "UniMERNet team"
published: "2024-05-06"
accessed: "2026-12-14"
approach: rule-based
model_dependency: none
license_or_cost: "Apache-2.0 (repository)"
inputs: "Isolated mathematical expression images"
outputs: "LaTeX predictions and reference expressions"
structure_preserved: ["equations"]
reported_evaluation: "Table 1 of the CDM paper reports UniMERNet BLEU 0.8425 and CDM 0.9680 versus Mathpix BLEU 0.8067 and CDM 0.9510."
verification: not-verified
relevance: medium
---

## Summary

The project released a dedicated test set alongside its training collection. The CDM paper separates simple print, complex print, screenshots and handwriting. These groups distinguish image quality from notation complexity.

## Reported claims

- The repository dates the public test release to May 2024. — https://github.com/opendatalab/UniMERNet
- Table 1 of the CDM paper reports UniMERNet BLEU 0.8425 and CDM 0.9680 versus Mathpix BLEU 0.8067 and CDM 0.9510. — https://arxiv.org/html/2409.03643
- The CDM study describes 23,757 formula samples. — https://arxiv.org/html/2409.03643

## Relevance to the benchmark protocol

Use cropped equations to diagnose recognition failures after measuring full-page formula recall.

## Limitations and open questions

An isolated expression omits equation numbering, placement and association with nearby sentences.
