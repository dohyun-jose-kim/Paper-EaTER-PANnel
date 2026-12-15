---
slug: pdffigures2
name: PDFFigures 2.0
category: B
source_type: software-repo
primary_url: https://github.com/allenai/pdffigures2
other_urls: ["https://ieeexplore.ieee.org/abstract/document/7559577", "https://github.com/allenai/pdffigures2/blob/master/src/main/scala/org/allenai/pdffigures2/FigureExtractorBatchCli.scala"]
authors_or_org: Christopher Clark and Santosh Divvala / AllenAI
published: 2016
accessed: 2026-12-14
approach: rule-based
model_dependency: none
license_or_cost: Apache-2.0
inputs: Scholarly PDF
outputs: "Figure JSON, extracted images"
structure_preserved: [figure-captions, figure-images, tables]
reported_evaluation: none reported
verification: not-verified
relevance: high
---

## Summary

PDFFigures 2.0 finds captioned figures and tables in scholarly articles. It scores candidate regions near captions and resolves overlaps. The program groups multiple panels under their shared caption.

## Reported claims

- Each record includes a zero-based page, separate figure and caption boxes, caption text, name and type. Boxes use a 72 DPI crop-box frame with a top-left origin. — https://github.com/allenai/pdffigures2
- The batch interface can save figure JSON and retain captions without matching regions. — https://github.com/allenai/pdffigures2/blob/master/src/main/scala/org/allenai/pdffigures2/FigureExtractorBatchCli.scala
- The project provides two annotated evaluation sets and notes limited testing outside computer science. — https://github.com/allenai/pdffigures2

## Relevance to the benchmark protocol

Use caption text, region overlap and correct pairing as separate outcomes. Include composite figures and unmatched captions in the annotations.

## Limitations and open questions

Uncaptioned graphics fall outside the stated target. A table region gives no guarantee of cell reconstruction.
