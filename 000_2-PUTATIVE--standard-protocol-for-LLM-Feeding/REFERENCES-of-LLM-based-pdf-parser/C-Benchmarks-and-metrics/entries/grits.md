---
slug: grits
name: "Grid Table Similarity (GriTS)"
category: C
source_type: preprint
primary_url: "https://arxiv.org/abs/2203.12555"
other_urls: ["https://github.com/microsoft/table-transformer"]
authors_or_org: "Brandon Smock, Rohith Pesala and Robin Abraham"
published: "2022-03-23"
accessed: "2026-12-14"
approach: rule-based
model_dependency: none
license_or_cost: "MIT (linked implementation)"
inputs: "Reference and predicted cell matrices"
outputs: "Topology, content and location similarities"
structure_preserved: ["tables"]
reported_evaluation: "On PubTables-1M, TATR-v1.0 scored 0.9849 for topology, 0.9850 for content and 0.9786 for location."
verification: not-verified
relevance: high
---

## Summary

GriTS compares tables as two-dimensional matrices. The authors approximate the most similar substructures with a polynomial-time heuristic. It supplies upper and lower bounds on similarity.

## Reported claims

- The same framework evaluates cell topology, location and content. — https://arxiv.org/abs/2203.12555
- On PubTables-1M, TATR-v1.0 scored 0.9849 for topology, 0.9850 for content and 0.9786 for location. — https://github.com/microsoft/table-transformer
- The repository reports content accuracy of 0.8243 alongside the three GriTS scores. — https://github.com/microsoft/table-transformer

## Relevance to the benchmark protocol

Map spanning cells to explicit grid coordinates. Reserve location scoring for outputs that include boxes.

## Limitations and open questions

Grid conversion can introduce errors before scoring. A crop-level score omits missed tables.
