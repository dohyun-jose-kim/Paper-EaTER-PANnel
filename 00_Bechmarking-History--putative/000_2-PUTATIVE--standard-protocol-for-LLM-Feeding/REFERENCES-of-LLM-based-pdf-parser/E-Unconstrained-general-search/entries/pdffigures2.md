---
slug: pdffigures2
name: "PDFFigures 2.0"
category: E
source_type: software-repo
primary_url: https://github.com/allenai/pdffigures2
other_urls: []
authors_or_org: "Allen Institute for AI"
published: unknown
accessed: 2026-12-14
approach: rule-based
model_dependency: "none"
license_or_cost: "Apache-2.0"
inputs: "Scholarly PDFs"
outputs: "Figure and caption records with boxes, raster images and experimental vector export"
structure_preserved: ["figure-images","figure-captions","tables"]
reported_evaluation: "Repository supplies evaluation scripts and two labeled datasets without a numeric result in the README."
verification: not-verified
relevance: high
---

## Summary

This extractor targets captioned figures and tables, especially in computer science papers. It associates the caption and its coordinates with the visual region and label. The project treats a multipart figure as one object when it shares a caption.

## Reported claims

- The repository limits targets to captioned objects and supports raster image export. — https://github.com/allenai/pdffigures2

## Relevance to the benchmark protocol

Use as a region and caption baseline. Match whole panels by shared label and evaluate the crop separately.

## Limitations and open questions

Uncaptioned images fall outside the target. A table crop provides no cell-level transcription.
