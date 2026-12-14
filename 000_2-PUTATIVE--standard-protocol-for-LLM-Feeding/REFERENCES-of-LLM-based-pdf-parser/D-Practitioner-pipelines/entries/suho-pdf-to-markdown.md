---
slug: suho-pdf-to-markdown
name: "PDF to Markdown agent skill"
category: D
source_type: software-repo
primary_url: https://github.com/suho-han/pdf-to-markdown
other_urls: []
authors_or_org: "suho-han"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "Claude Code, Codex or Gemini CLI, model unspecified"
license_or_cost: "MIT"
inputs: "PDF"
outputs: "Markdown, figure assets and conversion report"
structure_preserved: ["figure-captions","figure-images","tables","equations","references"]
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

The default prompt requests full conversion. Users can request a table-only extraction or an Obsidian note. An inspection helper produces candidate text and page renders for review.

## Reported claims

- The output pairs figures with source captions, uses GFM tables and LaTeX, and puts each reference on its own line. — https://github.com/suho-han/pdf-to-markdown
- The report records tools, uncertainty markers and unrecovered content. — https://github.com/suho-han/pdf-to-markdown

## Relevance to the benchmark protocol

Use the full asset mode as a package baseline and count flagged gaps separately from silent omissions.

## Limitations and open questions

The inspection example accepts page ranges. A standard model context size is unspecified.
