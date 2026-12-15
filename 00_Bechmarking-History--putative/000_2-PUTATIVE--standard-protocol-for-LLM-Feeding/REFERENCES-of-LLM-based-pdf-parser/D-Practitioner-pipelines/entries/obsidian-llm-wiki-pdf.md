---
slug: obsidian-llm-wiki-pdf
name: "Obsidian LLM Wiki PDF ingestion"
category: D
source_type: software-repo
primary_url: https://github.com/GD4AI/obsidian-llm-wiki/blob/main/docs/PDF-OCR-GUIDE.md
other_urls: []
authors_or_org: "GD4AI"
published: "unknown"
accessed: "2026-12-14"
approach: vlm
model_dependency: "Claude Opus 4.8 and other PDF-capable provider models"
license_or_cost: "Guide quotes $3–15 per million output tokens for Anthropic"
inputs: "Vault PDF"
outputs: "Cached Markdown"
structure_preserved: ["tables"]
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

The guide describes a cloud path that sends the PDF as a file attachment. Its conversion prompt requests searchable one-line descriptions for figures. The cache also accepts results from separate local and hosted conversion paths.

## Reported claims

- The provider path returns only text and cannot save the source pictures. — https://github.com/GD4AI/obsidian-llm-wiki/blob/main/docs/PDF-OCR-GUIDE.md
- Endpoints that reject file parts cause a notice in the plugin. — https://github.com/GD4AI/obsidian-llm-wiki/blob/main/docs/PDF-OCR-GUIDE.md

## Relevance to the benchmark protocol

Use the cloud route as a native PDF baseline and score descriptions separately from source captions.

## Limitations and open questions

The guide gives an update date only. It does not specify a cloud chunk schedule or quantify its table comparison.
