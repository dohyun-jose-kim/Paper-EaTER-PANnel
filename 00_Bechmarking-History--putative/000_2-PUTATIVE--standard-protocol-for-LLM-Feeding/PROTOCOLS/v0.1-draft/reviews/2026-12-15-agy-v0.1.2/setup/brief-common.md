# Task: independent review of a document-conversion protocol

You are an independent reviewer. You did not write these documents. Review them critically.

## What the protocol is for
The protocol instructs a large language model (LLM) to convert a scientific paper (PDF) into a semantically structured Markdown file. The converted Markdown is later used as input for LLM-based knowledge work (for example, an LLM-maintained wiki). The primary consumer of the protocol text is therefore an LLM that executes the conversion.

## Review perspectives
Report findings from all three perspectives:
1. consistency - rules that conflict with each other, or text that contradicts a stated decision.
2. executability - rules that an executing LLM cannot follow without interpretation: vague terms, undefined fields, missing output format details, rules that need information a PDF does not give.
3. coverage - elements that real scientific papers contain but the protocol does not handle (state which element and where it would break).

## Rules for you
- Use only the documents below. References to other files that are not included are not available to you; do not guess their content. You may note a missing reference as a finding if it affects executability.
- Do not use any tools. Do not read, create, or edit files. Answer only in the required JSON.
- Every finding must quote the documents verbatim in `evidence` (max 40 words), except a coverage gap where no text exists.
- Do not invent problems. Report fewer, well-supported findings rather than many weak ones. Severity "high" means an executing LLM would likely produce wrong or inconsistent output.
- Do not rewrite the protocol. Propose the minimal fix for each finding.
- Write in English.

