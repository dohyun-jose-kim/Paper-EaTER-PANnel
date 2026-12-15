---
slug: chen-pdf2md
name: "PDF2MD Claude Code skill"
category: D
source_type: software-repo
primary_url: https://github.com/Chen-yuyang/pdf2md_skill
other_urls: []
authors_or_org: "Chen-yuyang"
published: "unknown"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "Claude multimodal via Claude Code"
license_or_cost: "MIT"
inputs: "PDF including scans and custom fonts"
outputs: "Markdown, cropped images and validation reports"
structure_preserved: ["figure-captions","figure-images","tables","equations"]
reported_evaluation: "none reported"
verification: not-verified
relevance: high
---

## Summary

The skill renders high-resolution pages for visual transcription. It directs Claude to reproduce every word, formula and cell. A second prompt presents the image alongside the draft for review.

## Reported claims

- The workflow groups 10–15 pages for processing and performs transcription and review per page. — https://github.com/Chen-yuyang/pdf2md_skill
- The audit targets missing captions, incorrect subscripts and misaligned cells. Tables may use Markdown or HTML. — https://github.com/Chen-yuyang/pdf2md_skill

## Relevance to the benchmark protocol

Measure errors before and after review on the same images, recording resolution and calls.

## Limitations and open questions

The two calls per page describe the main passes. Repairs may require additional work.
