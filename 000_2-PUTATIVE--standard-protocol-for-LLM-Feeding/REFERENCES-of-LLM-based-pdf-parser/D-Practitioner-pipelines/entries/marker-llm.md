---
slug: marker-llm
name: "Marker with optional LLM processing"
category: D
source_type: software-repo
primary_url: https://github.com/datalab-to/marker
other_urls: []
authors_or_org: "datalab-to"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "gemini-3.5-flash by default with --use_llm, Claude and other backends supported"
license_or_cost: "Apache-2.0 code, modified AI Pubs Open Rail-M terms for weights"
inputs: "PDF"
outputs: "Markdown with images, JSON, chunks or HTML"
structure_preserved: ["reading-order","figure-images","tables","equations","references"]
reported_evaluation: "OmniParseBench / olmOCR-bench scores reported for balanced 80.5 / 85.6 and vllm 85.9 / 83.7. OmniParseBench fast 78.6. No isolated --use_llm score identified."
verification: not-verified
relevance: high
---

## Summary

The README gives a workflow for adding model assistance to Marker extraction. It targets inline math, table formatting and joins across pages. The renderer exposes both structured blocks and a Markdown package.

## Reported claims

- JSON exposes children, block type and metadata. The table converter supports HTML and page bounding boxes. — https://github.com/datalab-to/marker
- OmniParseBench covers text and order, table structure and layout with 16,288 binary tests on 2,937 pages in 92 languages. — https://github.com/datalab-to/marker

## Relevance to the benchmark protocol

Pair the same extraction mode with and without the optional model and reuse the benchmark categories.

## Limitations and open questions

Published mode scores do not establish the gain from the optional Gemini pass. The prompt window is unspecified.
