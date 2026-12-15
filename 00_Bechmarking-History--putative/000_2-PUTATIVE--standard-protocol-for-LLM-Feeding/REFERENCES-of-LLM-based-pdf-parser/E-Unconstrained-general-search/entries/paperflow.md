---
slug: paperflow
name: "PaperFlow"
category: E
source_type: software-repo
primary_url: https://github.com/TylerMorrison21/paperflow
other_urls: []
authors_or_org: "TylerMorrison21"
published: unknown
accessed: 2026-12-14
approach: rule-based
model_dependency: "none"
license_or_cost: "MIT"
inputs: "Raw parser Markdown and optional metadata"
outputs: "Enhanced Markdown with YAML frontmatter and internal links"
structure_preserved: ["bibliographic-metadata","footnotes","equations"]
reported_evaluation: "none reported"
verification: not-verified
relevance: medium
---

## Summary

PaperFlow refines Markdown produced by upstream parsers. Its examples include title, authors, date and tags in YAML. It rewrites footnote syntax, equation delimiters and internal figure references.

## Reported claims

- The package example passes metadata to the enhancement function and the README shows figure links. — https://github.com/TylerMorrison21/paperflow

## Relevance to the benchmark protocol

Apply the same optional cleanup to frozen predictions to measure formatting effects. Label supplied metadata in the results.

## Limitations and open questions

Frontmatter can contain caller-provided values. It is unsuitable as evidence of independent field recognition.
