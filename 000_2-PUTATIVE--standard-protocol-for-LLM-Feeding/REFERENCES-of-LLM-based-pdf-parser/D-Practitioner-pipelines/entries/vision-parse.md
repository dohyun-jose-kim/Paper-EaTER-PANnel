---
slug: vision-parse
name: "Vision Parse"
category: D
source_type: software-repo
primary_url: https://github.com/iamarunbrahma/vision-parse
other_urls: ["https://github.com/iamarunbrahma/vision-parse/blob/main/benchmarks/scoring.py"]
authors_or_org: "iamarunbrahma"
published: "unknown"
accessed: "2026-12-14"
approach: vlm
model_dependency: "GPT-4o, Gemini 2.5 Flash, Llama 3.2 Vision and others"
license_or_cost: "MIT"
inputs: "PDF including scans"
outputs: "Markdown with image options"
structure_preserved: ["heading-hierarchy","figure-images","tables","equations"]
reported_evaluation: "100 arXiv ML papers, Marker references, Accuracy Score of 92% for Vision Parse (GPT-4o), 67% for MarkItDown and 79% for Nougat. Script averages BLEU and normalized Levenshtein similarity."
verification: not-verified
relevance: high
---

## Summary

The library applies a vision model to PDF pages and supports concurrent processing. An example appends an instruction to preserve Markdown formatting for scans. The author warns that local models may struggle with complex layouts.

## Reported claims

- The author reports 92% for GPT-4o, 67% for MarkItDown and 79% for Nougat on 100 arXiv machine learning papers with Marker-generated references. — https://github.com/iamarunbrahma/vision-parse
- The scoring script averages sentence BLEU and normalized Levenshtein similarity with equal weight. — https://github.com/iamarunbrahma/vision-parse/blob/main/benchmarks/scoring.py

## Relevance to the benchmark protocol

Keep this metric as a secondary comparison and audit disagreements against the actual pages.

## Limitations and open questions

Reference errors can reward matching the parser. The displayed script benchmarks Vision Parse and MarkItDown, leaving the Nougat run unclear.
