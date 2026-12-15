---
slug: zyocum-pdf2md
name: "pdf2md by zyocum"
category: D
source_type: software-repo
primary_url: https://github.com/zyocum/pdf2md
other_urls: []
authors_or_org: "zyocum"
published: "unknown"
accessed: "2026-12-14"
approach: vlm
model_dependency: "GPT-4o"
license_or_cost: "MIT"
inputs: "PDF or selected page range"
outputs: "Markdown"
structure_preserved: ["heading-hierarchy","paragraphs","tables"]
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

The script asks GPT-4o to convert independently rendered pages into Markdown. The default rendering resolution is 200 DPI. An example includes a table.

## Reported claims

- The author warns that heading levels may drift when adjacent pages lack shared context. — https://github.com/zyocum/pdf2md
- Images are omitted and rate limits can trigger waits and retries. — https://github.com/zyocum/pdf2md

## Relevance to the benchmark protocol

Use as a page-independent vision baseline with fixed renders and a separate asset score.

## Limitations and open questions

The conversion objective is clear but the README leaves the exact system prompt unspecified.
