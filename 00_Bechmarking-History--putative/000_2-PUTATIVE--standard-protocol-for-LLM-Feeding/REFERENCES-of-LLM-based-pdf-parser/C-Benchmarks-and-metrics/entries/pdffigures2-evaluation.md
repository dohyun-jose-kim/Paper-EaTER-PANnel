---
slug: pdffigures2-evaluation
name: "PDFFigures2 evaluation datasets and scoring"
category: C
source_type: software-repo
primary_url: "https://github.com/allenai/pdffigures2/blob/master/evaluation/README.md"
other_urls: []
authors_or_org: "Allen Institute for AI"
published: "unknown"
accessed: "2026-12-14"
approach: rule-based
model_dependency: none
license_or_cost: "unknown"
inputs: "PDFs and manually annotated figure, table and caption regions"
outputs: "Page, identifier, region and caption boxes, caption text and match decisions"
structure_preserved: ["figure-images","figure-captions","tables"]
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

The evaluation README describes two annotated collections and a section-title subset. It matches detections by page and identifier. Missing and extra keys count as false negatives and false positives respectively.

## Reported claims

- Correct regions require intersection over union of at least 0.8. A caption can also qualify through text agreement. — https://github.com/allenai/pdffigures2/blob/master/evaluation/README.md

## Relevance to the benchmark protocol

Require figure IDs to join crops to captions and score both the pair and its individual parts.

## Limitations and open questions

The opened evaluation guide gives criteria without a numeric system result. A matching caption string can mask incorrect localization.
