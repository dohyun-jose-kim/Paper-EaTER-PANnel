---
slug: pubtables-1m
name: PubTables-1M
category: C
source_type: software-repo
primary_url: "https://github.com/microsoft/table-transformer"
other_urls: []
authors_or_org: Microsoft
published: "2021-10-21"
accessed: "2026-12-14"
approach: rule-based
model_dependency: none
license_or_cost: "MIT (repository)"
inputs: "Page and table images with word and region annotations"
outputs: "Table boxes, cell geometry and content, with HTML or CSV inference output"
structure_preserved: ["tables"]
reported_evaluation: "DETR R18 scored 0.970 detection AP and 0.995 AP50 on PubTables-1M. TATR-v1.0 scored 0.902 structure recognition AP."
verification: not-verified
relevance: medium
---

## Summary

The dataset separates table detection from structure recognition and functional analysis. It provides cell text and spatial annotations. The associated Table Transformer pipeline takes text from a separate OCR or PDF extraction step.

## Reported claims

- The repository lists 947,642 tables with structure annotations. — https://github.com/microsoft/table-transformer
- DETR R18 scored 0.970 detection AP and 0.995 AP50 on PubTables-1M. TATR-v1.0 scored 0.902 structure recognition AP. — https://github.com/microsoft/table-transformer

## Relevance to the benchmark protocol

Report detection recall before conditional cell quality and record the source of cell text.

## Limitations and open questions

Using supplied words would give a system information unavailable to a native PDF arm.
