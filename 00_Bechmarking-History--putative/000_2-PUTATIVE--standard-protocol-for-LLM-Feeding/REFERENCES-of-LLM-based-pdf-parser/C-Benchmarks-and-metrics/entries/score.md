---
slug: score
name: SCORE
category: C
source_type: preprint
primary_url: "https://arxiv.org/html/2509.19345"
other_urls: []
authors_or_org: "Unstructured Technologies"
published: "2025-09-16"
accessed: "2026-12-14"
approach: "n/a"
model_dependency: none
license_or_cost: "unknown"
inputs: "Generative and deterministic parser outputs with reference annotations"
outputs: "Normalized representation, adjusted similarity and token diagnostics"
structure_preserved: ["tables"]
reported_evaluation: "In the reported comparison GPT-5 Mini and Gemini 2.5 Flash scored 0.888 and 0.891 before adjustment and 0.896 and 0.895 after adjustment."
verification: not-verified
relevance: high
---

## Summary

SCORE evaluates six parsing configurations across two datasets totaling 1,114 pages. It tracks added and missing tokens separately. Adjustments accommodate alternative interpretations of table structure.

## Reported claims

- The authors report ambiguous tables on 2–5% of pages and a 12–25% average penalty from conventional metrics on affected pages. — https://arxiv.org/html/2509.19345
- In the reported comparison GPT-5 Mini and Gemini 2.5 Flash scored 0.888 and 0.891 before adjustment and 0.896 and 0.895 after adjustment. — https://arxiv.org/html/2509.19345

## Relevance to the benchmark protocol

Publish strict and adjusted results side by side and review cases where adjustment changes a ranking.

## Limitations and open questions

An added token is a diagnostic signal. Human review is still needed to distinguish fabrication from a harmless formatting change.
