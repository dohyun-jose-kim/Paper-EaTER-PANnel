---
slug: marker
name: "Marker"
category: E
source_type: software-repo
primary_url: https://github.com/datalab-to/marker
other_urls: []
authors_or_org: "Datalab"
published: unknown
accessed: 2026-12-14
approach: hybrid
model_dependency: "Indra ONNX and Surya 2.5, optional LLM"
license_or_cost: "Apache-2.0 code, modified AI Pubs Open Rail-M weights with commercial conditions"
inputs: "PDFs and images among other formats"
outputs: "Markdown, JSON, HTML, chunks and saved images"
structure_preserved: ["figure-images","tables","equations","references"]
reported_evaluation: "Repository reports Marker vllm at 85.9 OmniParseBench, 83.7 olmOCR-bench and 4.5 pages/s."
verification: not-verified
relevance: high
---

## Summary

Marker combines layout analysis, text extraction and visual recognition. Balanced mode routes difficult content to a VLM while retaining a CPU path for clean prose. Optional language model processing adds a further configuration.

## Reported claims

- The repository reports 4.5 pages per second for its vllm configuration and lists separate licensing terms for weights. — https://github.com/datalab-to/marker

## Relevance to the benchmark protocol

Run balanced and full-page modes as distinct systems. Record any optional LLM calls in the tool log.

## Limitations and open questions

The throughput claim is configuration-specific. Saved images alone do not establish caption pairing.
