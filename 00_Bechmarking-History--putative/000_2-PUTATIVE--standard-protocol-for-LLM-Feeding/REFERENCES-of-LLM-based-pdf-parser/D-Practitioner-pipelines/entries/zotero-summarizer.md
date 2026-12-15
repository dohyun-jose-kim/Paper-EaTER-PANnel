---
slug: zotero-summarizer
name: "Zotero Summarizer"
category: D
source_type: software-repo
primary_url: https://github.com/mkassaf/zotero-summarizer
other_urls: []
authors_or_org: "mkassaf"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "DeepSeek, Gemini 2.5 Flash, GPT-4o mini or Ollama"
license_or_cost: "MIT"
inputs: "Zotero PDF attachments"
outputs: "Structured PaperSummary or RQAnswer rendered as HTML notes"
structure_preserved: []
reported_evaluation: "none reported"
verification: not-verified
relevance: medium
---

## Summary

A LangGraph workflow extracts text and writes a child note per paper. The standard prompt covers motivation, findings, methods and future work. An alternate prompt asks a research question and assigns relevance.

## Reported claims

- The default input cap is 48,000 characters and longer text is truncated. — https://github.com/mkassaf/zotero-summarizer
- Image-only PDFs are skipped because the extraction path lacks OCR. — https://github.com/mkassaf/zotero-summarizer

## Relevance to the benchmark protocol

Place critical evidence after the cutoff in a long-paper test and track skipped inputs separately.

## Limitations and open questions

The summary sections are generated headings. They provide little evidence about the original section tree.
