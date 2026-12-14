---
slug: paperbridge
name: "PaperBridge"
category: D
source_type: software-repo
primary_url: https://github.com/haoyunLi/PaperBridge
other_urls: []
authors_or_org: "haoyunLi"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "User-selected Ollama or OpenAI models"
license_or_cost: "Local Ollama without per-token cost, optional OpenAI API"
inputs: "Scientific PDF"
outputs: "Source, translated, bilingual and analysis Markdown with assets"
structure_preserved: ["heading-hierarchy","paragraphs","figure-images","tables","equations"]
reported_evaluation: "none reported"
verification: not-verified
relevance: medium
---

## Summary

An optional MinerU pass supplies structured Markdown for a bilingual reader. Translation prompts protect scientific identifiers, formulas and image paths when processing individual items. Whole-paper summaries use numbered claims linked to quotations.

## Reported claims

- Failed translation blocks can be resumed and completed blocks retained. — https://github.com/haoyunLi/PaperBridge
- Unmatched quotations remain unlinked. The author cautions that an exact match cannot certify the reasoning. — https://github.com/haoyunLi/PaperBridge

## Relevance to the benchmark protocol

Check source-span matches and semantic support separately for each generated claim.

## Limitations and open questions

The original structure comes from a parser. Summary context limits and the frequency of bad references are unclear.
