---
slug: angelotc-pdf2md
name: "pdf2md by angelotc"
category: D
source_type: software-repo
primary_url: https://github.com/angelotc/pdf2md
other_urls: []
authors_or_org: "angelotc"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "Gemini 3.1 Flash Lite via OpenRouter by default"
license_or_cost: "Default model quoted at $0.25 per million input tokens"
inputs: "Academic PDFs"
outputs: "Full Markdown extracts, PNG crops, summary Markdown and index"
structure_preserved: ["bibliographic-metadata","figure-images","figure-captions"]
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

The pipeline extracts the title and matches cropped regions to captions. A vision prompt asks what each figure depicts and how to interpret it. A text model summarizes chunks and a final prompt combines those summaries.

## Reported claims

- Default limits are 12,000 characters per chunk and eight chunks per paper. The author warns that the tail may be skipped. — https://github.com/angelotc/pdf2md
- The raw Markdown includes generated visual descriptions and the summary is saved separately. — https://github.com/angelotc/pdf2md

## Relevance to the benchmark protocol

Use the paired outputs to measure whether late results disappear during summarization.

## Limitations and open questions

Even the raw extract contains interpretation. Check whether a source caption survives verbatim before awarding caption credit.
