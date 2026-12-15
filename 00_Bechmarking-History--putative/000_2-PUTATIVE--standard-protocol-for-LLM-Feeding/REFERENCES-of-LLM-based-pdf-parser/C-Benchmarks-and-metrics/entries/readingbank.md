---
slug: readingbank
name: ReadingBank
category: C
source_type: software-repo
primary_url: "https://github.com/microsoft/unilm/blob/master/layoutreader/README.md"
other_urls: []
authors_or_org: "Microsoft Research"
published: "2021"
accessed: "2026-12-14"
approach: rule-based
model_dependency: none
license_or_cost: "unknown"
inputs: "Document images and ordered text/layout inputs"
outputs: "Predicted reading sequences with page BLEU and ARD"
structure_preserved: ["reading-order"]
reported_evaluation: "With left-to-right, top-to-bottom source ordering, LayoutReader achieved 0.9819 average page BLEU and 1.75 ARD versus 0.6972 and 8.46 for the heuristic."
verification: not-verified
relevance: medium
---

## Summary

ReadingBank uses weak supervision from Word documents. LayoutReader compares text-only, layout-only and combined inputs. The reported metrics favor higher BLEU and lower ARD.

## Reported claims

- The repository describes 500,000 document images and reports 0.9732 BLEU for layout-only LayoutReader. — https://github.com/microsoft/unilm/blob/master/layoutreader/README.md
- With left-to-right, top-to-bottom source ordering, LayoutReader achieved 0.9819 average page BLEU and 1.75 ARD versus 0.6972 and 8.46 for the heuristic. — https://github.com/microsoft/unilm/blob/master/layoutreader/README.md

## Relevance to the benchmark protocol

Use shared text boxes in a diagnostic track to isolate ordering from recognition.

## Limitations and open questions

Word-derived order may differ from the intended flow of a scientific article with floating figures.
