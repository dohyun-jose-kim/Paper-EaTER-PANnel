---
slug: ovisocr2
name: "OvisOCR2 Technical Report"
category: A
source_type: preprint
primary_url: https://arxiv.org/html/2607.13639
other_urls: ["https://arxiv.org/abs/2607.13639","https://huggingface.co/ATH-MaaS/OvisOCR2"]
authors_or_org: "Shiyin Lu et al."
published: 2026-07-15
accessed: 2026-12-14
approach: vlm
model_dependency: "OvisOCR2 based on Qwen3.5-0.8B"
license_or_cost: "unknown"
inputs: "Single document page image"
outputs: "Markdown with HTML tables, image tags and LaTeX-style math"
structure_preserved: ["reading-order","tables","equations"]
reported_evaluation: "OmniDocBench v1.6 overall 96.58 and PureDocBench Avg3 75.06"
verification: not-verified
relevance: high
---

## Summary

OvisOCR2 decodes an entire page in reading order. Synthetic examples pair rendered pages with markup from the same HTML source. The targets encode visual regions using normalized coordinates in image tags.

## Reported claims

- The technical report gives 96.58 overall on OmniDocBench v1.6. — https://arxiv.org/html/2607.13639

## Relevance to the benchmark protocol

Use as a compact page baseline and map normalized coordinates back to the original render.

## Limitations and open questions

An image tag identifies a region. Export and multi-page assembly require additional checks.
