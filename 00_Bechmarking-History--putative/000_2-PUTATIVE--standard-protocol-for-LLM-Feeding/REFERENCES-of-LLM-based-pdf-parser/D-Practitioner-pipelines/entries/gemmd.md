---
slug: gemmd
name: "gemmd"
category: D
source_type: software-repo
primary_url: https://github.com/ketthub/gemmd
other_urls: []
authors_or_org: "ketthub"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "Gemini 2.5 Flash or Pro"
license_or_cost: "MIT, author estimates less than one cent for a typical 30-page paper with Flash"
inputs: "Academic PDF or textbook"
outputs: "Markdown"
structure_preserved: ["heading-hierarchy","paragraphs","equations"]
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

The converter sends small PDF files directly to Gemini with an academic transcription prompt. It joins results in page order and repairs sentence breaks. Regular expressions normalize theorem labels and remove duplicate headings.

## Reported claims

- The default is three pages per concurrent request with Gemini 2.5 Flash. — https://github.com/ketthub/gemmd
- The coverage check uses page counts and the PDF outline. Timeouts or rate limits can leave explicit missing-content markers and a nonzero exit. — https://github.com/ketthub/gemmd

## Relevance to the benchmark protocol

Compare one and three pages per request and retain the raw responses before cleanup.

## Limitations and open questions

Splitting and postprocessing require an external harness. The cost estimate lacks a detailed workload.
