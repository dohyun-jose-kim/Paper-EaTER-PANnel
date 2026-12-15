---
slug: marker
name: Marker
category: B
source_type: software-repo
primary_url: https://github.com/datalab-to/marker
other_urls: []
authors_or_org: Datalab
published: unknown
accessed: 2026-12-14
approach: hybrid
model_dependency: "Indra ONNX, Surya 2.5 VLM depending on mode, optional LLM"
license_or_cost: "Apache-2.0 code, modified Open Rail-M weights"
inputs: "PDF, images, office documents"
outputs: "Markdown, JSON, chunks, HTML, images"
structure_preserved: [figure-images, tables, equations, references]
reported_evaluation: "OmniParseBench overall 80.5 balanced and 85.9 vllm, olmOCR-bench suites 85.6 balanced and 83.7 vllm"
verification: not-verified
relevance: high
---

## Summary

Marker converts PDFs into text, structured blocks and separate image files. Its balanced mode can process clean text on CPU. Its vllm mode applies visual OCR to every page, and optional LLM processing introduces another variable.

## Reported claims

- The project describes 16,288 pass/fail tests on 2,937 pages for OmniParseBench, covering text and order, table cells and layout. — https://github.com/datalab-to/marker
- The balanced and vllm scores are respectively 80.5 and 85.9 on OmniParseBench and 85.6 and 83.7 on the olmOCR suites. — https://github.com/datalab-to/marker
- The converter formats references, inline math and tables and saves images. — https://github.com/datalab-to/marker

## Relevance to the benchmark protocol

Compare balanced and full-page recognition on the same pages with optional LLM processing disabled. Report image recovery alongside Markdown scores.

## Limitations and open questions

The ordering of modes changes across the two reported suites. The managed platform uses additional models.
