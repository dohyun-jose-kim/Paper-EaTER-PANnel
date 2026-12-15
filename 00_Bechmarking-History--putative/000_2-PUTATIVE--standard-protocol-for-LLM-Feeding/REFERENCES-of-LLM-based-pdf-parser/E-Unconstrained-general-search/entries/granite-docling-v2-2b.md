---
slug: granite-docling-v2-2b
name: "Granite Docling V2 2B"
category: E
source_type: official-docs
primary_url: https://huggingface.co/ibm-granite/granite-docling-v2-2b
other_urls: []
authors_or_org: "IBM Granite"
published: unknown
accessed: 2026-12-14
approach: vlm
model_dependency: "Granite Docling V2 2B"
license_or_cost: "Apache-2.0"
inputs: "Page images"
outputs: "DocLang with positions, exportable to Markdown, HTML and JSON"
structure_preserved: ["reading-order","paragraphs","figure-captions","tables","equations"]
reported_evaluation: "IBM DocLang evaluation: character-weighted content similarity (1 minus normalized edit distance) 95.8% over 20,502 pages."
verification: not-verified
relevance: high
---

## Summary

The model emits positioned elements in reading order. Tables encode spans and headers, while formulas use LaTeX. Picture captions, text inside pictures and optional descriptions have distinct roles.

## Reported claims

- IBM reports 95.8% content similarity using references converted to DocLang and reviewed by hand. — https://huggingface.co/ibm-granite/granite-docling-v2-2b

## Relevance to the benchmark protocol

Evaluate caption transcription separately from text printed inside a plot. Retain positional information when converting DocLang.

## Limitations and open questions

IBM cautions that its rescoring is incompatible with original leaderboards. Picture markup does not guarantee a saved crop.
