---
slug: openai-pdf-rag
name: "How to parse PDF docs for RAG"
category: D
source_type: official-docs
primary_url: https://developers.openai.com/cookbook/examples/parse_pdf_docs_for_rag
other_urls: []
authors_or_org: "Katia Gil Guzman and Mitch Welzen (OpenAI)"
published: "2024-09-29"
accessed: "2026-12-14"
approach: hybrid
model_dependency: "GPT-4o"
license_or_cost: "unknown"
inputs: "PDF slides and web exports"
outputs: "Page-level narrative text and embeddings"
structure_preserved: []
reported_evaluation: "none reported"
verification: not-verified
relevance: low
---

## Summary

The cookbook converts pages to images and also demonstrates text extraction with pdfminer. Its prompt asks for a beginner-friendly explanation of diagrams and table contents. The workflow groups material by page before embedding.

## Reported claims

- The prompt requests a title when available and tells the model to leave out page numbers and layout positions. — https://developers.openai.com/cookbook/examples/parse_pdf_docs_for_rag
- The examples use material about OpenAI APIs and the recipe is marked archived. — https://developers.openai.com/cookbook/examples/parse_pdf_docs_for_rag

## Relevance to the benchmark protocol

Use as a retrieval comparison for visual explanations and keep page IDs outside generated prose.

## Limitations and open questions

The examples do not establish scientific transcription quality. The archive warns of potentially outdated APIs.
