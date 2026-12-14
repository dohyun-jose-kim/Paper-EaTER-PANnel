---
slug: gaik-multimodal-parser
name: "GAIK MultimodalParser"
category: D
source_type: software-repo
primary_url: https://github.com/GAIK-project/gaik-toolkit/blob/main/implementation_layer/src/gaik/software_components/parsers/multimodal_parser/README.md
other_urls: []
authors_or_org: "GAIK-project"
published: "unknown"
accessed: "2026-12-14"
approach: vlm
model_dependency: "OpenAI, Claude or Gemini, including gemini-3-flash-preview"
license_or_cost: "unknown"
inputs: "PDF"
outputs: "Raw and cleaned Markdown, optional HTML"
structure_preserved: ["tables"]
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

The shared client renders PDF pages as PNG for vision models. Users can append instructions to the extraction prompt. The parser exposes both the model response with layout annotations and a cleaned version.

## Reported claims

- Raw wrappers carry data-bbox and data-label attributes. Cleaning keeps the enclosed Markdown or HTML. — https://github.com/GAIK-project/gaik-toolkit/blob/main/implementation_layer/src/gaik/software_components/parsers/multimodal_parser/README.md
- Cross-page table merging is optional and off by default. Unknown model prices appear as zero in local accounting. — https://github.com/GAIK-project/gaik-toolkit/blob/main/implementation_layer/src/gaik/software_components/parsers/multimodal_parser/README.md

## Relevance to the benchmark protocol

Retain raw coordinates for localization scoring and compare the cleaned output separately.

## Limitations and open questions

Page grouping is unspecified. Zero recorded price may mean missing pricing information.
