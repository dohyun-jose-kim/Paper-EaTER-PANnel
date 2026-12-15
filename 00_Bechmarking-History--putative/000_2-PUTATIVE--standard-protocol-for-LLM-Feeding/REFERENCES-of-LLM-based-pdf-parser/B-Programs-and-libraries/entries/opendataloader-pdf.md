---
slug: opendataloader-pdf
name: OpenDataLoader PDF
category: B
source_type: software-repo
primary_url: https://github.com/opendataloader-project/opendataloader-pdf
other_urls: []
authors_or_org: OpenDataLoader project
published: unknown
accessed: 2026-12-14
approach: hybrid
model_dependency: "none in local mode, optional docling-fast backend and OCR"
license_or_cost: Apache-2.0
inputs: PDF
outputs: "Markdown, JSON with boxes, HTML, images"
structure_preserved: [heading-hierarchy, reading-order, paragraphs, figure-images, tables, equations]
reported_evaluation: "Project benchmark on 200 PDFs, local overall 0.831 and table 0.489, hybrid overall 0.907 and table 0.928"
verification: not-verified
relevance: high
---

## Summary

OpenDataLoader offers a deterministic local parser and a hybrid path that routes difficult pages to an AI backend. Local processing uses XY-Cut++ for reading order. The project exposes positions for extracted elements.

## Reported claims

- The feature list covers heading hierarchy, image coordinates and simple bordered tables, with complex tables and LaTeX formulas available through hybrid processing. — https://github.com/opendataloader-project/opendataloader-pdf
- On 200 PDFs the project reports overall scores of 0.831 locally and 0.907 in hybrid mode, with respective table scores of 0.489 and 0.928. — https://github.com/opendataloader-project/opendataloader-pdf

## Relevance to the benchmark protocol

Lock the code baseline to local mode. Record hybrid routing separately because the documented docling-fast backend overlaps with a standalone Docling arm.

## Limitations and open questions

Features listed here span both modes. The mixed-corpus scores do not isolate scientific articles.
