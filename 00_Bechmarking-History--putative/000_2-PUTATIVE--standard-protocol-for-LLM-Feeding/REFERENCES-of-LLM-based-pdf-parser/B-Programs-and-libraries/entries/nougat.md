---
slug: nougat
name: Nougat
category: B
source_type: software-repo
primary_url: https://github.com/facebookresearch/nougat
other_urls: ["https://arxiv.org/abs/2308.13418"]
authors_or_org: Meta AI
published: 2023
accessed: 2026-12-14
approach: ocr
model_dependency: Nougat 0.1.0-small or 0.1.0-base
license_or_cost: "MIT code, CC-BY-NC weights"
inputs: Scientific PDF
outputs: "Mathpix-compatible Markdown (.mmd)"
structure_preserved: [tables, equations]
reported_evaluation: none reported
verification: not-verified
relevance: high
---

## Summary

Nougat learns to transcribe scientific pages into markup. Its visual transformer treats mathematical expressions as part of the transcription task. The command line produces one markup file per PDF.

## Reported claims

- The output dialect uses LaTeX tables and largely follows Mathpix Markdown. — https://github.com/facebookresearch/nougat
- The authors describe visual transformer OCR for scientific documents. — https://arxiv.org/abs/2308.13418
- The repository warns that its page failure detector can emit [MISSING_PAGE] on some devices. — https://github.com/facebookresearch/nougat

## Relevance to the benchmark protocol

Score page coverage before comparing equation strings. Keep the original table markup for conversion into a common cell representation.

## Limitations and open questions

Disabling page skipping changes the procedure. Neither an image bundle nor a bibliographic record is established by the documented prediction output.
