---
slug: paper-notes
name: "paper-notes"
category: D
source_type: software-repo
primary_url: https://github.com/ZinSheng/paper-notes
other_urls: []
authors_or_org: "ZinSheng"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "AI agent, model unspecified"
license_or_cost: "MIT"
inputs: "Local PDF or Zotero collection with PDFs"
outputs: "Section JSON, HTML, Markdown vault and extracted images"
structure_preserved: ["bibliographic-metadata","figure-images"]
reported_evaluation: "none reported"
verification: not-verified
relevance: medium
---

## Summary

The agent builds reading notes section by section from extracted body text. It can import Zotero metadata and highlights. A separate PyMuPDF step collects embedded figures for inspection.

## Reported claims

- The model reads section_text.json without images and full notes are blocked if extraction fails. — https://github.com/ZinSheng/paper-notes
- Small or low-resolution images are filtered and note fields can display LaTeX. — https://github.com/ZinSheng/paper-notes

## Relevance to the benchmark protocol

Count blocked documents in the denominator and distinguish displayed images from evidence supplied to the model.

## Limitations and open questions

The prompt window per section is unclear. Formula display support gives no measure of transcription accuracy.
