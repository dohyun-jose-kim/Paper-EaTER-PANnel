---
slug: adobe-pdf-extract
name: Adobe PDF Extract API
category: B
source_type: official-docs
primary_url: https://developer.adobe.com/document-services/docs/overview/pdf-extract-api/
other_urls: []
authors_or_org: Adobe
published: unknown
accessed: 2026-12-14
approach: hybrid
model_dependency: "Adobe Sensei AI, checkpoint unspecified"
license_or_cost: Free tier of 500 document transactions per month
inputs: Native or scanned PDF
outputs: "JSON, Markdown, PNG, Base64 images, optional CSV and XLSX"
structure_preserved: [reading-order, paragraphs, figure-images, tables, footnotes]
reported_evaluation: none reported
verification: not-verified
relevance: high
---

## Summary

Adobe provides separate cloud endpoints for structural JSON and Markdown. The JSON representation includes layout and reading order. The selected endpoint also determines how callers receive figures and tables.

## Reported claims

- Extract PDF supplies cell-level data including spans, optional spreadsheets and PNG figures. — https://developer.adobe.com/document-services/docs/overview/pdf-extract-api/
- The Markdown endpoint uses Markdown tables and can embed figures as Base64 data. — https://developer.adobe.com/document-services/docs/overview/pdf-extract-api/
- The overview lists headings, paragraphs and footnotes among contextual text blocks. — https://developer.adobe.com/document-services/docs/overview/pdf-extract-api/

## Relevance to the benchmark protocol

Compare the two endpoints on merged cells. Decode image payloads before evaluating crop fidelity and count the endpoints as separate calls.

## Limitations and open questions

The overview does not identify a model version, specify a scholarly metadata record or explain caption linkage.
