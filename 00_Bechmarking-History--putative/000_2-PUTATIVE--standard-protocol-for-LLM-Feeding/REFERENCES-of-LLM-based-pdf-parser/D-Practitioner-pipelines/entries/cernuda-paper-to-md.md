---
slug: cernuda-paper-to-md
name: "Paper to MD"
category: D
source_type: software-repo
primary_url: https://github.com/JaimeCernuda/paper-to-md
other_urls: []
authors_or_org: "JaimeCernuda"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "Claude via Agent SDK or local LLM/VLM"
license_or_cost: "MIT"
inputs: "Scientific PDF"
outputs: "Markdown, PNG and JSON sidecars"
structure_preserved: ["bibliographic-metadata","heading-hierarchy","paragraphs","figure-captions","figure-images","tables","equations"]
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

Docling extracts the paper before rules repair formatting. At medium depth an agent edits author details, section headings and broken paragraphs. High depth adds visual descriptions and structured enrichment.

## Reported claims

- The Authors section groups names, affiliations and email addresses. Image links precede captions. — https://github.com/JaimeCernuda/paper-to-md
- High-depth figure records include page, caption, class and description. Equation records pair LaTeX with context. — https://github.com/JaimeCernuda/paper-to-md

## Relevance to the benchmark protocol

Compare low, medium and high depth on identical PDFs to isolate the value of cleanup and enrichment.

## Limitations and open questions

The README describes document stages without specifying prompt windows. Author formatting supplies only part of a citation.
