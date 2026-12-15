---
slug: comp-hrdoc
name: "Comp-HRDoc"
category: E
source_type: software-repo
primary_url: https://github.com/microsoft/CompHRDoc
other_urls: ["https://arxiv.org/html/2401.11874","https://arxiv.org/abs/2401.11874"]
authors_or_org: "Microsoft"
published: 2024-01-22
accessed: 2026-12-14
approach: n/a
model_dependency: "none"
license_or_cost: "MIT repository, HRDoc-Hard images subject to separate restrictions"
inputs: "Document page images and predicted hierarchy"
outputs: "JSON annotations for hierarchy and table of contents, evaluation scripts"
structure_preserved: ["heading-hierarchy","reading-order"]
reported_evaluation: "Comp-HRDoc Table 6, Detect-Order-Construct: macro Semantic-TEDS 0.8788 for contents and 0.8365 for hierarchy."
verification: not-verified
relevance: high
---

## Summary

Comp-HRDoc extends HRDoc to evaluate structure across several tasks. It distinguishes object detection, order, table of contents and document trees. The evaluation directories include separate JSON files for full structure and contents.

## Reported claims

- The repository describes reading order through preorder traversal and provides a tree evaluation script. — https://github.com/microsoft/CompHRDoc
- Table 6 separates contents extraction from full hierarchy reconstruction. — https://arxiv.org/html/2401.11874

## Relevance to the benchmark protocol

Build a heading tree from each output and separately count correct parent links and sibling order.

## Limitations and open questions

A Markdown heading tree omits many page objects. Define the projection before using any full-tree measure.
