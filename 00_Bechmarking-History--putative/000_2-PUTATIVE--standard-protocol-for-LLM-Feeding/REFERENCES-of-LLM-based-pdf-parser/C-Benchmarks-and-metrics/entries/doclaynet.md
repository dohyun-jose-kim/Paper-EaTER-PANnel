---
slug: doclaynet
name: DocLayNet
category: C
source_type: preprint
primary_url: "https://arxiv.org/html/2206.01062"
other_urls: ["https://arxiv.org/abs/2206.01062","https://github.com/DS4SD/DocLayNet"]
authors_or_org: "Birgit Pfitzmann et al."
published: "2022-06-02"
accessed: "2026-12-14"
approach: rule-based
model_dependency: none
license_or_cost: "unknown"
inputs: "Page images with corresponding PDFs"
outputs: "COCO bounding boxes and layout labels"
structure_preserved: ["figure-captions","figure-images","tables","equations","footnotes"]
reported_evaluation: "At IoU thresholds 0.50–0.95, YOLOv5x6 scored 76.8% overall mAP and 77.7% on captions. Mask R-CNN R50 scored 72.4% and 68.4% respectively."
verification: not-verified
relevance: medium
---

## Summary

DocLayNet supports page segmentation across document types. It separates captions from pictures and section headers from titles. Repeated annotations on a subset allow comparisons with human agreement.

## Reported claims

- The paper reports an overall human agreement range of 82–83% in Table 2. — https://arxiv.org/html/2206.01062
- At IoU thresholds 0.50–0.95, YOLOv5x6 scored 76.8% overall mAP and 77.7% on captions. Mask R-CNN R50 scored 72.4% and 68.4% respectively. — https://arxiv.org/html/2206.01062
- The collection contains 80,863 manually annotated pages. — https://arxiv.org/abs/2206.01062

## Relevance to the benchmark protocol

Use region metrics on a layout subset and record the page-to-image transform for every box.

## Limitations and open questions

A caption box says little about its transcription or attachment to the correct image.
