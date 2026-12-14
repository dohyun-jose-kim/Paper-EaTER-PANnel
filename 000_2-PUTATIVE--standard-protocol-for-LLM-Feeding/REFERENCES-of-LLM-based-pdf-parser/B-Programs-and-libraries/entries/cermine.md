---
slug: cermine
name: CERMINE
category: B
source_type: software-repo
primary_url: https://github.com/CeON/CERMINE
other_urls: ["https://doi.org/10.1007/s10032-015-0249-8"]
authors_or_org: "Centre for Open Science, ICM, University of Warsaw"
published: 2015
accessed: 2026-12-14
approach: hybrid
model_dependency: CERMINE bundled learned models including CRF affiliation parser
license_or_cost: AGPL-3.0
inputs: Academic PDFs
outputs: "NLM JATS XML, BibTeX, TrueViz, labeled zones, images"
structure_preserved: [bibliographic-metadata, figure-images, references]
reported_evaluation: none reported
verification: not-verified
relevance: high
---

## Summary

CERMINE is a Java library and service for extracting academic article content. It can return the article and parsed references in NLM JATS. Separate export options expose geometry, images and citation records.

## Reported claims

- The standalone application bundles learned models and defaults to JATS. — https://github.com/CeON/CERMINE
- Its export options include TrueViz geometry, labeled text zones, images and BibTeX references. — https://github.com/CeON/CERMINE

## Relevance to the benchmark protocol

Map JATS article metadata and reference records to the same fields used for GROBID. Count article-level and citation-level errors independently.

## Limitations and open questions

The export list does not establish how extracted images are associated with caption text or how complete the JATS body is.
