---
slug: obsidian-paper-summary
name: "Obsidian Paper Summary"
category: D
source_type: software-repo
primary_url: https://github.com/TodFrog/obsidian-paper-summary
other_urls: []
authors_or_org: "TodFrog"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "Configurable model including Gemini via compatible endpoint"
license_or_cost: "MIT"
inputs: "PDF in Obsidian vault"
outputs: "Markdown with frontmatter and related-note links"
structure_preserved: ["bibliographic-metadata"]
reported_evaluation: "none reported"
verification: not-verified
relevance: medium
---

## Summary

The plugin extracts text from a vault PDF and generates a structured note. Users choose JSON object or JSON schema mode and can supply a Markdown template. Local matching adds links to related notes.

## Reported claims

- Frontmatter includes authors, year, venue, URL, code, source path and source link alongside workflow fields. — https://github.com/TodFrog/obsidian-paper-summary
- The author recommends checking model support for structured output after generation failures. — https://github.com/TodFrog/obsidian-paper-summary

## Relevance to the benchmark protocol

Score author order, year and venue independently from user status fields and vault-generated links.

## Limitations and open questions

The page grouping and exact prompt are unclear. Local links depend on the contents of the vault.
