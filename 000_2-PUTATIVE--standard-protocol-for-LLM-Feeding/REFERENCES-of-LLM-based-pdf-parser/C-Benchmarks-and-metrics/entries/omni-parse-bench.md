---
slug: omni-parse-bench
name: "Omni Parse Bench"
category: C
source_type: software-repo
primary_url: "https://github.com/datalab-to/omni_parse_bench"
other_urls: []
authors_or_org: Datalab
published: "unknown"
accessed: "2026-12-14"
approach: rule-based
model_dependency: none
license_or_cost: "Apache-2.0 (repository)"
inputs: "Document pages and parser predictions"
outputs: "Text, table and labeled layout blocks with test verdicts"
structure_preserved: ["tables","reading-order"]
reported_evaluation: "Headline / text / tables / layout scores were 86.1 / 74.9 / 91.6 / 91.7 for MinerU2.5-Pro and 63.3 / 35.6 / 63.8 / 90.6 for Docling."
verification: not-verified
relevance: high
---

## Summary

The suite applies deterministic tests to individual pages. It checks cell neighbors and whether lines receive the expected block types. Format and figure transcription have separate results.

## Reported claims

- The suite contains 16,288 tests on 2,937 pages and withholds the headline score for parsers lacking layout blocks. — https://github.com/datalab-to/omni_parse_bench
- Headline / text / tables / layout scores were 86.1 / 74.9 / 91.6 / 91.7 for MinerU2.5-Pro and 63.3 / 35.6 / 63.8 / 90.6 for Docling. — https://github.com/datalab-to/omni_parse_bench

## Relevance to the benchmark protocol

Define which fields every arm must supply and publish coverage alongside conditional scores.

## Limitations and open questions

A heading label does not establish depth. Datalab also evaluates its own systems.
