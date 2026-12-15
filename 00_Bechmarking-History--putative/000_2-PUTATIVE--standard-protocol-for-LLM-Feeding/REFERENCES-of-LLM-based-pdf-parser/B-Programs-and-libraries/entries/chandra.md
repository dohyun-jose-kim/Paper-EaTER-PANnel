---
slug: chandra
name: Chandra OCR 2
category: B
source_type: software-repo
primary_url: https://github.com/datalab-to/chandra
other_urls: ["https://huggingface.co/datalab-to/chandra-ocr-2"]
authors_or_org: Datalab
published: 2026
accessed: 2026-12-14
approach: vlm
model_dependency: datalab-to/chandra-ocr-2
license_or_cost: "Apache-2.0 code, modified OpenRAIL-M weights with commercial restrictions"
inputs: "PDF, images"
outputs: "Markdown, HTML, JSON, image files"
structure_preserved: [figure-captions, figure-images, tables, equations]
reported_evaluation: "olmOCR benchmark overall 85.8 ± 0.8, tables 92.1, old scans 51.1 (developer run)"
verification: not-verified
relevance: high
---

## Summary

Chandra OCR 2 converts document images and PDFs into structured text. It exports labeled regions with coordinates alongside the text. The project distinguishes its downloadable model from its hosted service.

## Reported claims

- The March 2026 release lists image and diagram extraction with captions, mathematical content and table support. — https://github.com/datalab-to/chandra
- The chunks JSON contains bounding boxes and labels, while metadata JSON records processing details such as token counts. — https://github.com/datalab-to/chandra
- Datalab reports 85.8 ± 0.8 overall for Chandra 2 on the olmOCR benchmark. — https://github.com/datalab-to/chandra

## Relevance to the benchmark protocol

Compare each returned caption with the printed caption and check the corresponding crop. Track generated descriptions in a separate field.

## Limitations and open questions

The wording about adding captions leaves their provenance uncertain. Processing metadata cannot substitute for author and journal fields.
