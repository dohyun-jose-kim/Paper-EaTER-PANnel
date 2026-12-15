---
slug: grobid
name: "GROBID"
category: E
source_type: software-repo
primary_url: https://github.com/kermitt2/grobid
other_urls: []
authors_or_org: "GROBID project"
published: 2011
accessed: 2026-12-14
approach: hybrid
model_dependency: "Feature-engineered CRF and optional DeLFT neural models"
license_or_cost: "Apache-2.0"
inputs: "Scholarly PDFs"
outputs: "TEI XML with structured header, body and bibliography"
structure_preserved: ["bibliographic-metadata","paragraphs","references","figure-captions","footnotes","tables"]
reported_evaluation: "Repository reports reference extraction F1 around 0.87 on 1,943 PMC PDFs and 0.90 on 2,000 bioRxiv PDFs."
verification: not-verified
relevance: high
---

## Summary

GROBID structures publications as TEI XML. It models article headers, body segmentation and reference entries separately. Optional external consolidation can resolve identifiers.

## Reported claims

- The project dates open-source availability to 2011 and describes labels for affiliations, identifiers and figure captions. — https://github.com/kermitt2/grobid

## Relevance to the benchmark protocol

Use as a metadata and reference baseline. Disable external resolution for a PDF-only score and log enriched results separately.

## Limitations and open questions

The date refers to initial public availability. Table identification does not demonstrate grid reconstruction.
