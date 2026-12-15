---
slug: gemini-ocr-agent
name: "Gemini OCR agent skill"
category: D
source_type: software-repo
primary_url: https://github.com/codecell-germany/gemini-pdf-img-ocr-agent-skill/blob/main/README.md
other_urls: []
authors_or_org: "codecell-germany"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "gemini-3.1-flash-lite-preview or gemini-3-flash-preview"
license_or_cost: "unknown"
inputs: "PDF or image"
outputs: "Markdown or typed OCR JSON"
structure_preserved: []
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

The document preset requests transcription while the analysis command accepts an open prompt. Automatic mode samples text to select direct upload or page rendering. It can supply local text as additional evidence.

## Reported claims

- A native request that times out in automatic mode can be retried as raster OCR when pdftoppm is available. — https://github.com/codecell-germany/gemini-pdf-img-ocr-agent-skill/blob/main/README.md
- The analysis path returns free text outside the document schema. — https://github.com/codecell-germany/gemini-pdf-img-ocr-agent-skill/blob/main/README.md

## Relevance to the benchmark protocol

Log the actual modality, local text attachment and any fallback for every request.

## Limitations and open questions

Selecting native upload alone does not establish that the model saw only PDF bytes. Field-level coverage is unclear.
