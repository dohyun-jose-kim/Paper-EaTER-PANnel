---
slug: tldr-scholar
name: "tldr-scholar"
category: D
source_type: software-repo
primary_url: https://github.com/davdittrich/tldr-scholar
other_urls: []
authors_or_org: "davdittrich"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "Gemini 3 Flash Preview in example, Lemonade or Ollama"
license_or_cost: "unknown"
inputs: "Academic PDF or text"
outputs: "Plain text, JSON or Markdown"
structure_preserved: []
reported_evaluation: "none reported"
verification: not-verified
relevance: low
---

## Summary

PyMuPDF supplies text to a scientific summarization prompt. The prompt prioritizes results and conclusions while giving methods little attention. It asks the model to review factual accuracy against the source.

## Reported claims

- Length settings request three, five or seven sentences and the intended audience changes the wording. — https://github.com/davdittrich/tldr-scholar
- Automatic backend selection can fall back to extractive TF-IDF summarization. — https://github.com/davdittrich/tldr-scholar

## Relevance to the benchmark protocol

Use as a length-controlled comparison for selective notes and log the actual backend.

## Limitations and open questions

Input chunk size is unclear. The requested self-check has no reported validation rate.
