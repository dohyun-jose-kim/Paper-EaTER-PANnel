---
slug: omnidocbench
name: "OmniDocBench"
category: E
source_type: software-repo
primary_url: https://github.com/opendatalab/OmniDocBench
other_urls: ["https://arxiv.org/abs/2412.07626"]
authors_or_org: "OpenDataLab and Linke Ouyang et al."
published: 2024-12-10
accessed: 2026-12-14
approach: n/a
model_dependency: "none"
license_or_cost: "Apache-2.0 repository"
inputs: "PDF page predictions in Markdown"
outputs: "Region and span annotations, formula LaTeX, table HTML and LaTeX, component scores"
structure_preserved: ["paragraphs","reading-order","tables","equations"]
reported_evaluation: "Repository leaderboard: MinerU2.5-Pro overall 95.75, text edit 0.036, formula CDM 97.45, table TEDS 93.42, order edit 0.120."
verification: not-verified
relevance: high
---

## Summary

The benchmark combines page transcription and element-level scoring. Its repository describes region labels and reading order alongside text and markup. The documented aggregate averages rescaled text similarity, table TEDS and formula CDM.

## Reported claims

- The repository describes 28 block and four span categories. — https://github.com/opendatalab/OmniDocBench
- The original paper includes academic articles among nine sources. — https://arxiv.org/abs/2412.07626
- Reading-order edit distance appears outside the three-part aggregate. — https://github.com/opendatalab/OmniDocBench

## Relevance to the benchmark protocol

Report the components and reading order separately. Pin the matching code and dataset revision.

## Limitations and open questions

The repository has evolved since the paper. The Pro leaderboard row is distinct from the MinerU2.5 technical report.
