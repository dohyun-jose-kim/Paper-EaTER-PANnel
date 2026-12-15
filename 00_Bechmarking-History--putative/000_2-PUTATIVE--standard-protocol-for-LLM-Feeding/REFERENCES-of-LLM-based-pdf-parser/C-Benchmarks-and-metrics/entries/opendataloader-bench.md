---
slug: opendataloader-bench
name: "OpenDataLoader Benchmark"
category: C
source_type: software-repo
primary_url: "https://github.com/opendataloader-project/opendataloader-bench"
other_urls: []
authors_or_org: "OpenDataLoader project"
published: "unknown"
accessed: "2026-12-14"
approach: rule-based
model_dependency: none
license_or_cost: "Apache-2.0 (repository)"
inputs: "200 PDFs and engine predictions"
outputs: "Markdown predictions and JSON evaluations"
structure_preserved: ["reading-order","tables","heading-hierarchy"]
reported_evaluation: "Overall / order / table / heading scores were 0.831 / 0.902 / 0.489 / 0.739 for OpenDataLoader, 0.907 / 0.934 / 0.928 / 0.821 for its hybrid configuration and 0.882 / 0.898 / 0.887 / 0.824 for Docling."
verification: not-verified
relevance: high
---

## Summary

The suite compares extraction engines on a shared corpus. Normalized indel similarity measures sequence agreement, with a variant that removes tables. Table and heading scores each have a structure-only variant.

## Reported claims

- The evaluator compares table DOM trees using TEDS and flattens headings for MHS. — https://github.com/opendataloader-project/opendataloader-bench
- Overall / order / table / heading scores were 0.831 / 0.902 / 0.489 / 0.739 for OpenDataLoader, 0.907 / 0.934 / 0.928 / 0.821 for its hybrid configuration and 0.882 / 0.898 / 0.887 / 0.824 for Docling. — https://github.com/opendataloader-project/opendataloader-bench

## Relevance to the benchmark protocol

Register plain and hybrid configurations separately and report all three component scores.

## Limitations and open questions

A flat heading comparison leaves parent assignment uncertain. Transcription errors also affect sequence similarity.
