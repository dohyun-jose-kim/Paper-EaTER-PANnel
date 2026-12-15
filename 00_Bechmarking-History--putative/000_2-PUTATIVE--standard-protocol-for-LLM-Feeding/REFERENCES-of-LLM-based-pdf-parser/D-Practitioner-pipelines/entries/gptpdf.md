---
slug: gptpdf
name: "gptpdf"
category: D
source_type: software-repo
primary_url: https://github.com/cosmosshadow/gptpdf
other_urls: []
authors_or_org: "CosmosShadow"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "GPT-4o by default"
license_or_cost: "MIT, reported average $0.013 per page"
inputs: "PDF"
outputs: "Markdown and image paths"
structure_preserved: ["figure-images","tables","equations"]
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

PyMuPDF locates and marks regions outside the text before the vision model reads the annotated input. Separate instructions govern the parser role, ordinary transcription and marked regions. The function returns text alongside paths to assets.

## Reported claims

- The author reports an average cost of $0.013 per page. — https://github.com/cosmosshadow/gptpdf
- The README suggests adapting the prompt when another model responds poorly to the defaults. — https://github.com/cosmosshadow/gptpdf

## Relevance to the benchmark protocol

Compare marked and unmarked views to measure whether region cues improve placement of image links.

## Limitations and open questions

The source gives no fixed context window or quantitative test of its fidelity claim. Caption linkage remains unclear.
