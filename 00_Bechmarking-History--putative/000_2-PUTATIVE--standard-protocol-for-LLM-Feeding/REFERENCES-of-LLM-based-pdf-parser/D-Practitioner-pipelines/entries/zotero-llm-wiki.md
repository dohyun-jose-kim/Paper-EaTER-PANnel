---
slug: zotero-llm-wiki
name: "zotero-llm-wiki"
category: D
source_type: software-repo
primary_url: https://github.com/nebula0/zotero-llm-wiki
other_urls: []
authors_or_org: "nebula0"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "Claude via Claude Code or Anthropic API"
license_or_cost: "MIT"
inputs: "Zotero PDFs and library records"
outputs: "Page-linked answers and Obsidian literature wiki"
structure_preserved: ["bibliographic-metadata"]
reported_evaluation: "none reported"
verification: not-verified
relevance: medium
---

## Summary

The project offers paper questions, literature discovery and an Obsidian database. Paper Chat sends the complete extracted text. The separate paper-ask skill retrieves relevant pages for a question.

## Reported claims

- Paper Chat cannot see figures and requires prior OCR for scans. It highlights quoted passages in the PDF. — https://github.com/nebula0/zotero-llm-wiki
- The wiki records the evidence basis for a judgment, distinguishing full text, abstracts and bibliography alone. — https://github.com/nebula0/zotero-llm-wiki

## Relevance to the benchmark protocol

Add an evidence-source field to each note and verify quoted page anchors against the PDF.

## Limitations and open questions

The discovery path uses OpenAlex. Its metadata should be isolated from PDF-only retrieval.
