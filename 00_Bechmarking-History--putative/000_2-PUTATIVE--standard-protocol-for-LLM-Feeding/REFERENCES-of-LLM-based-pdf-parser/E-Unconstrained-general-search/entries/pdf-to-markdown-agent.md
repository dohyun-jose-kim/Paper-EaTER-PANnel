---
slug: pdf-to-markdown-agent
name: "PDF to Markdown agent skill"
category: E
source_type: software-repo
primary_url: https://github.com/suho-han/pdf-to-markdown
other_urls: []
authors_or_org: "suho-han"
published: unknown
accessed: 2026-12-14
approach: hybrid
model_dependency: "Host agent model unspecified, optional Marker or Nougat"
license_or_cost: "MIT"
inputs: "PDFs"
outputs: "Markdown, image assets and conversion report"
structure_preserved: ["figure-captions","figure-images","tables","equations","references"]
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

This workflow combines an agent with Poppler utilities and optional extractors. It requests GitHub-flavored tables, LaTeX math and individual reference lines. A conversion report records unrecovered material and tool usage.

## Reported claims

- The skill supports full assets, captions alone or text alone and marks uncertain regions. — https://github.com/suho-han/pdf-to-markdown

## Relevance to the benchmark protocol

Use full mode as a tool-enabled comparator. Require the agent to list missing assets and reconcile that list with the reference.

## Limitations and open questions

The host model and selected tools can vary. Declared uncertainty needs independent checking.
