---
slug: paper-to-note
name: "paper-to-note"
category: D
source_type: software-repo
primary_url: https://github.com/liming-ai/paper-to-note
other_urls: []
authors_or_org: "liming-ai"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "Claude Code, Cursor or Codex, model unspecified"
license_or_cost: "MIT"
inputs: "Paper PDF, arXiv link or title"
outputs: "Chinese Obsidian Markdown, frontmatter and figure assets"
structure_preserved: ["figure-images"]
reported_evaluation: "none reported"
verification: not-verified
relevance: medium
---

## Summary

The agent reads a paper and organizes Chinese notes around motivation, idea, method, setup and results. It looks for implementation code to inform pseudocode. Separate reviewers check formatting, content and code.

## Reported claims

- The preferred figure source is arXiv LaTeX with PDF cropping as fallback. — https://github.com/liming-ai/paper-to-note
- The note contains tags, frontmatter and embedded figures. The workflow requires a GitHub code search. — https://github.com/liming-ai/paper-to-note

## Relevance to the benchmark protocol

Use this as an external-source comparison and label each figure by origin.

## Limitations and open questions

The README specifies a full-paper task without a request size. Source graphics may differ from the printed versions.
