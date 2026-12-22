---
slug: hips
name: "HiPS hierarchy benchmark"
category: C
source_type: preprint
primary_url: "https://arxiv.org/html/2509.00909"
other_urls: []
authors_or_org: "Sabine Wehnert, Harikrishnan Changaramkulath and Ivan Habernal"
published: "2026-06-04"
accessed: "2026-12-14"
approach: rule-based
model_dependency: none
license_or_cost: "unknown"
inputs: "Long legal PDF books"
outputs: "Heading titles, depths, page anchors and section boundaries"
structure_preserved: ["heading-hierarchy"]
reported_evaluation: "The authors report median tolerant heading precision above 0.9 for the TOC-based PageParser."
verification: not-verified
relevance: high
---

## Summary

HiPS evaluates document-wide section recovery. It compares outline-based parsing with OCR and XML cues refined by an LLM. Baselines include Marker, Docling and GROBID.

## Reported claims

- The collection covers 49 books with 9,812 curated headings. Missing outline entries limit recall. — https://arxiv.org/html/2509.00909
- The authors report median tolerant heading precision above 0.9 for the TOC-based PageParser. — https://arxiv.org/html/2509.00909

## Relevance to the benchmark protocol

Stratify by outline availability and assess parent links, depth and boundary placement separately.

## Limitations and open questions

Legal books have deeper hierarchies than many articles. Tolerant precision alone misses dropped sections.
