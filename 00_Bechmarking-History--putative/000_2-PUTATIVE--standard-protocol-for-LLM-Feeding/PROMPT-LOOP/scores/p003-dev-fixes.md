# p003-dev: verified critical issues and gate failures

- [codex/natcomm12] omission · 01. Bibliographic Metadata · x1: The corresponding author's printed email address is missing from the metadata. | FIX: Preserve each corresponding author's printed name and email address in corresponding_authors.
- [codex/natcomm12] protocol · 08. References · x4: References 35, 39, 42 and 44 contain added backslashes before literal underscores in repository names or URLs. This violates the prohibition on adding characters to reference entries under D10 and P-4. | FIX: Copy reference entries as literal plain text, preserving underscores without Markdown escape backslashes.
- [agy/natcomm12] omission · 01. Bibliographic Metadata · x1: The corresponding author's printed email address is missing. | FIX: Preserve each printed corresponding-author email alongside the author's name in corresponding_authors.
- [agy/natcomm12] alteration · 03. Figures & Tables · x1: The Table 2 footnote shortens the software version from 2.0.0 to 2.0. | FIX: Transcribe table footnotes verbatim, checking every component of software version numbers against the page image.
