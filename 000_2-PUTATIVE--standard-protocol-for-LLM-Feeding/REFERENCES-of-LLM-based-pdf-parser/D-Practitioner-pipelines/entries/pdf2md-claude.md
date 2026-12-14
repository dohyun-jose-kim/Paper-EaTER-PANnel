---
slug: pdf2md-claude
name: "pdf2md-claude"
category: D
source_type: software-repo
primary_url: https://github.com/hacker-cb/pdf2md-claude
other_urls: []
authors_or_org: "hacker-cb"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "Claude Opus 4.7, Sonnet 4.5 or Haiku 4.5 among options"
license_or_cost: "MIT"
inputs: "PDF"
outputs: "Markdown with HTML tables and image assets"
structure_preserved: ["heading-hierarchy","figure-images","tables","equations"]
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

Claude receives PDF segments with the end of the preceding response as context. Page markers guide assembly and continued tables are joined by rules. Complex spanning cells can trigger another model pass.

## Reported claims

- The detailed procedure uses disjoint groups of ten pages by default and renders image regions from bounding boxes. — https://github.com/hacker-cb/pdf2md-claude
- Validation checks page markers, tables and headings. A switch removes generated image descriptions. — https://github.com/hacker-cb/pdf2md-claude

## Relevance to the benchmark protocol

Test a table spanning the tenth and eleventh pages and score merged cells before and after repair.

## Limitations and open questions

The short description mentions overlap. The detailed steps describe context carryover across disjoint inputs, which should be checked before replication.
