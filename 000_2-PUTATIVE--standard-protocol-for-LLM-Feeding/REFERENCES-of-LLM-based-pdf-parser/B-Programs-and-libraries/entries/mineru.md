---
slug: mineru
name: MinerU
category: B
source_type: software-repo
primary_url: https://github.com/opendatalab/MinerU
other_urls: ["https://arxiv.org/abs/2409.18839", "https://arxiv.org/abs/2509.22186", "https://github.com/opendatalab/MinerU/blob/master/LICENSE.md", "https://github.com/opendatalab/OmniDocBench", "https://github.com/opendataloader-project/opendataloader-pdf"]
authors_or_org: OpenDataLab
published: 2024
accessed: 2026-12-14
approach: hybrid
model_dependency: "PDF-Extract-Kit in original pipeline, MinerU2.5 1.2B VLM in later work, tier dependent"
license_or_cost: Apache-2.0 with additional commercial and attribution terms
inputs: "PDF, images, office documents"
outputs: "Markdown, JSON"
structure_preserved: [tables, equations]
reported_evaluation: "OpenDataLoader comparison on 200 PDFs, MinerU overall 0.831, table 0.873 (version unspecified)"
verification: not-verified
relevance: high
---

## Summary

MinerU combines document recognition with preprocessing and cleanup. The original report describes PDF-Extract-Kit models. The later MinerU2.5 model first examines a reduced page and then reads selected regions at native resolution.

## Reported claims

- The repository describes table cell recovery, formula delimiter repair and a ten-page default for the document library parse command. — https://github.com/opendatalab/MinerU
- MinerU2.5 separates layout analysis from content recognition with a 1.2B VLM. — https://arxiv.org/abs/2509.22186
- OpenDataLoader reports 0.831 overall for an unspecified MinerU version. — https://github.com/opendataloader-project/opendataloader-pdf
- OmniDocBench describes a v1.5 overall score averaging scaled text similarity, table TEDS and formula CDM. — https://github.com/opendatalab/OmniDocBench

## Relevance to the benchmark protocol

Check that the final page and bibliography survive long-document processing. Use the three OmniDocBench measures separately to locate transcription failures.

## Limitations and open questions

The first report, the 2.5 paper and the current repository describe different generations. The external score cannot be assigned to a particular tier.
