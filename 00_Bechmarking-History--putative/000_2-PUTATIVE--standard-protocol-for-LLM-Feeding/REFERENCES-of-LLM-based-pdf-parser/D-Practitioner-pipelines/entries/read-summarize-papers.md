---
slug: read-summarize-papers
name: "read-summarize-papers"
category: D
source_type: software-repo
primary_url: https://github.com/Angelamer/read-summarize-papers
other_urls: []
authors_or_org: "Angelamer"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "Claude Sonnet 4.6 or Llama 3.2 in examples"
license_or_cost: "MIT"
inputs: "Zotero papers with full text or PDF fallback"
outputs: "Obsidian Markdown, analysis JSON and research graph"
structure_preserved: ["bibliographic-metadata"]
reported_evaluation: "none reported"
verification: not-verified
relevance: medium
---

## Summary

A keyword screen determines how much evidence reaches the model. Full analysis uses a configurable set of research questions. The alternate path summarizes the abstract alone.

## Reported claims

- The documented flow sends papers with at least two keyword matches to full analysis and estimates about tenfold lower token use for summary notes. — https://github.com/Angelamer/read-summarize-papers
- Full notes record title, Zotero key, DOI, model, processing time, question pack version and tier. — https://github.com/Angelamer/read-summarize-papers

## Relevance to the benchmark protocol

Require evidence tier and prompt version in each output so abstract-only runs can be separated.

## Limitations and open questions

A full-tier label alone does not prove that the PDF was used. The diagram leaves request sizes open.
