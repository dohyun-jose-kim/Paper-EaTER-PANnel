---
slug: academic-pdf-extraction
name: "Multi-task academic PDF extraction benchmark"
category: C
source_type: preprint
primary_url: "https://arxiv.org/html/2303.09957"
other_urls: ["https://arxiv.org/abs/2303.09957"]
authors_or_org: "Norman Meuschke et al."
published: "2023-03-17"
accessed: "2026-12-14"
approach: rule-based
model_dependency: none
license_or_cost: "unknown"
inputs: "Academic PDFs with DocBank-derived targets"
outputs: "Field records and element-specific evaluation data frames"
structure_preserved: ["bibliographic-metadata","references","tables","equations"]
reported_evaluation: "GROBID scored 2.25 out of 3 on cumulative metadata F1 and 0.79 on reference F1. CERMINE scored 1.97 and 0.74 respectively."
verification: not-verified
relevance: high
---

## Summary

The study compares ten tools across scholarly extraction tasks. Metadata comprises title, abstract and authors. It converts tool-specific results such as CERMINE XML into comparable records.

## Reported claims

- Science Parse scored 2.03 on cumulative metadata F1 and PdfAct scored 1.14. — https://arxiv.org/html/2303.09957
- GROBID scored 2.25 out of 3 on cumulative metadata F1 and 0.79 on reference F1. CERMINE scored 1.97 and 0.74 respectively. — https://arxiv.org/html/2303.09957
- The authors rank Adobe Extract first on tables and describe equations as difficult across tools. — https://arxiv.org/abs/2303.09957

## Relevance to the benchmark protocol

Keep paper metadata separate from cited works and publish each field score before aggregation.

## Limitations and open questions

The cumulative score sums three F1 values. It gives no evidence about DOI correctness or author order by itself.
