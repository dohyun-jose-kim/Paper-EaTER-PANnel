# Protocol for LLM Feed — v0.1.5

| Field | Value |
|---|---|
| Version | v0.1.5 (draft) |
| Date | 2026-12-15 |
| Base | [`protocol--FULL-HUMAN-v0.1.1.md`](protocol--FULL-HUMAN-v0.1.1.md), human-authored |
| Previous version | [`Protocol-for-LLM-Feed-v0.1.4.md`](Protocol-for-LLM-Feed-v0.1.4.md) |
| Decision record | [`protocol-decisions.md`](protocol-decisions.md) |
| Scope | Output structure only. The method (execution mode, arms, prompt, runners, evaluation) is not defined yet. |

v0.1.1 is the human-authored source of the objective, the design philosophy, and the core principles (§1, §2, §4). It also proposes the architecture (§5–8). This file does not edit v0.1.1 and does not repeat it. This file fixes the output structure that v0.1.1 left open, and states where it differs from v0.1.1.

In this file, "must" and "must not" are requirements. "Dn" refers to decision n and "Cn" to correction or clarification n in the decision record.

## Changes from v0.1.4

v0.1.5 adds five items found by the prompt loop of 2026-12-15 (`../../PROMPT-LOOP/`, `protocol-clarifications.md`, items P-1 to P-5). In that loop, LLM workers converted sample papers under v0.1.4, and independent judges compared the outputs with the PDFs. Each item below resolved an issue class that recurred or that two judges read in opposite ways.

- D12 (P-2, 06): 06 holds only the paper's own availability statements. URLs and identifiers from 08 References or from other sections are not copied into 06. Confirmed (user).
- D13 (P-3, 09): a separate supplementary file whose name is not printed gets one fixed line in 09. The original statement stays in its own block. Confirmed (user); one fallback wording is LLM-Proposed.
- D14 (P-5, 01): a printed corresponding-author e-mail address is kept in `corresponding_authors`, after the name. Confirmed (user).
- C11 (P-1, 05): a conclusion printed as a subsection inside another section stays in 04. This applies C9. LLM-Confirmed.
- C12 (P-4, 08): "no other characters" in a reference entry includes Markdown emphasis and escape backslashes. This applies D10. LLM-Confirmed.

## Changes from v0.1.3

v0.1.4 clarifies five points from the [AGY review of 2026-12-15](reviews/2026-12-15-agy-v0.1.2/README.md) (clusters K8, K9, K10, E11, E9). Each clarification follows from an existing decision or from v0.1.1. They add no new decisions.

- C6 (K8): The original-order rule of 04 names the exception that D9 makes: Box sidebars and Glossary items move to 02.
- C7 (K9): Methods stays in 04 also when the paper prints it after the References.
- C8 (K10): The file states which parts of "Object Integrity" and "Referential Integrity" (v0.1.1 §4) D7 and D5 defer.
- C9 (E11): A combined heading such as "Discussion and Conclusions" stays in 04. It is not a conclusion outside the Discussion.
- C10 (E9): Reference entries are separated by a blank line, so that Markdown does not merge them into one paragraph.

## Changes from v0.1.2

v0.1.3 corrects five author errors in v0.1.2 that the [AGY review of 2026-12-15](reviews/2026-12-15-agy-v0.1.2/README.md) found (clusters K1–K5). The corrections make the text consistent with the existing decisions. They add no new decisions.

- C1 (K1): The mini-example sets `language` to `null`, as the no-inference rule of 01 requires.
- C2 (K2): The figure and table heading uses the label exactly as printed. The mini-example heading is now `### Fig. 1`, as its caption prints.
- C3 (K3): The rule on generated descriptions no longer contradicts itself. Generated descriptions must not be added in this version.
- C4 (K4): The `###` original-heading rule in 05, 06, and 07 is marked as provisional, because O-4 is still open.
- C5 (K5): The mini-example uses the same keywords in 01 and 02. O-3 stays open.

## Changes from v0.1.1

- There are 9 top-level sections instead of 7. 06 Resources and 07 Declarations are added (D6).
- Heading levels are fixed (D3).
- Semantic information on figures and tables is a fenced `json` block (D1).
- Tables are image-first. Cell-level conversion is not required (D4).
- Figure panels are a label list. There are no panel crops (D7). This defers the subfigure part of "Object Integrity" (v0.1.1 §4) (C8).
- In-text references stay verbatim, without links (D5). This defers the linking part of "Referential Integrity" (v0.1.1 §4). The relation stays readable from the verbatim text (C8).
- Main Text paragraphs carry no source location in this version (D2). This defers the paragraph part of "Source Traceability" (v0.1.1 §4).
- Separate supplementary PDFs are listed only (D11).

## 1. Document skeleton

One Markdown file per paper. The sections must appear in this order, with these headings, even when a section is empty.

```text
# <Paper title, verbatim>
## 01. Bibliographic Metadata
## 02. Abstract
## 03. Figures & Tables
## 04. Main Text
## 05. Conclusion
## 06. Resources
## 07. Declarations
## 08. References
## 09. Supplementary Materials
```

Heading levels (D3):

- `#` is used once, for the paper title.
- `##` is used only for the nine fixed sections.
- Original headings of the paper start at `###`. Four original levels fit (`###`–`######`).
- If the paper has more than four levels, the extra levels must not be invented as headings. Record the case as an open issue for the next version.

## 2. Rules per section

### 01. Bibliographic Metadata

- One fenced `json` block. The fields follow v0.1.1 §3.1: `title`, `authors`, `affiliations`, `corresponding_authors`, `journal`, `publisher`, `publication_date`, `volume`, `issue`, `pages_or_article_number`, `doi`, `keywords`, `article_type`, `language`.
- `authors` must keep the printed order.
- Each `corresponding_authors` entry is the printed name. If the PDF prints an e-mail address for that author, the entry is the name followed by the address in parentheses, verbatim, for example `"B. Author (b.author@example.org)"`. Without a printed address, the entry is the name only (D14).
- A value that the PDF does not show must be `null`. It must not be inferred or looked up.
- Whether `keywords` stays here in addition to 02 is open (O-3).

### 02. Abstract

- If the abstract has a printed heading (for example "Abstract" or "Summary"), write it verbatim as `###` (D8).
- Structured-abstract parts (for example "Background", "Results") are `####` (D8).
- If the abstract has no printed heading, the text follows `## 02. Abstract` directly.
- At the end of the section, after the abstract text, place Keywords, Key points, Glossary, and Box sidebars. Each keeps its original heading as `###` (D9).
- The abstract text must be verbatim. It must not be summarized or rewritten.

### 03. Figures & Tables

Each figure and each table is one `###` entry, in the order of first appearance in the paper. An entry has these parts, in this order:

1. The heading, with the label exactly as the caption prints it, for example `### Fig. 1` or `### Table 1`. Do not expand or normalize the label (C2).
2. A fenced `json` block (D1). Fields:
   - `id` (`fig-1`, `tab-1`);
   - `page` (PDF page number, 1-based);
   - `bbox` (region on the page, in PDF points, `[x0, y0, x1, y1]`), or `null` if unknown;
   - `panels`, for figures only: a list of printed panel labels (D7), or `[]`.
3. The original image link: `![Figure 1](figures/fig-1.png)`.
4. `#### Original Caption`: the printed caption, verbatim. It must not be summarized or shortened.
5. For tables, `#### Footnotes`: the printed table footnotes, verbatim, if any.

Rules:

- The whole figure must be kept as one image. Panel crops are not required (D7).
- Tables are image-first and caption-reliant (D4). A structured cell-level copy is not required. If a structured copy is added, it must not replace the image or the caption.
- Generated descriptions must not be added in this version (C3). The printed caption is the only description.

### 04. Main Text

- Keep the original section order and hierarchy, starting at `###` (D3). Do not impose a fixed order such as IMRaD (v0.1.1 §3.4). Exception: Box sidebars and Glossary items move to the end of 02 (D9, C6).
- Methods stays in 04, at its original position relative to the other main-text sections. If the paper prints Methods after the References or the back matter, Methods is still the last part of 04, not a separate section (D6, C7).
- Paragraph integrity (v0.1.1 §3.4): a paragraph split by a page break, a column break, or a figure or table must be written as one Markdown paragraph.
- Joining must not rewrite, summarize, or complete the text. Original wording, sentence order, citations, numbers, and units must be kept. Different paragraphs must not be merged.
- In-text references ("Fig. 2a", "Table 1", "[12]") must stay verbatim. Do not add links (D5).
- Do not add source-location markers to paragraphs in this version (D2).
- If text cannot be read, omit it and mark the gap. Do not reconstruct it. An omission is less harmful than a hallucination (v0.1.1 §3.4).

### 05. Conclusion

- Contains only a section that the paper itself marks as a conclusion, outside the Discussion (v0.1.1 §3.5.2). A combined heading such as "Discussion and Conclusions" is part of the Discussion and stays in 04 (C9). A conclusion printed as a subsection inside another section (for example inside Results) also stays in 04, at its original position and level (C11). Keep its original heading as `###`. This heading rule is provisional until O-4 is decided (C4).
- If the paper has no such section, state this explicitly, for example `_No separate conclusion section in the source._` Do not write a conclusion.

### 06. Resources

- The paper's own availability statements, verbatim: Data availability, Code availability, Materials availability, and similar. Their printed links and identifiers stay inside them: repositories (GitHub, Zenodo, Hugging Face), accession IDs (NCBI, GenBank, or others), and websites (D6, v0.1.1 §3.5.1).
- URLs and identifiers from 08 References or from other sections must not be copied into 06 (D12).
- If the paper has no availability statement, state this explicitly: `_No resources section in the source._` (D12).
- Keep the original headings as `###`. This heading rule is provisional until O-4 is decided (C4).
- Keep identifiers and URLs verbatim.

### 07. Declarations

- Acknowledgements, Funding, Author contributions, Competing interests, and similar back matter (D6).
- Keep the original headings as `###`. This heading rule is provisional until O-4 is decided (C4).
- Keep the text verbatim.
- The section name is tentative (O-5).

### 08. References

- One entry per line, verbatim, with the printed label (`1.`, `[12]`, or the author-year form) (D10).
- Separate consecutive entries with one blank line. Without it, Markdown merges lines such as `[12] …` into one paragraph (C10). Do not add list markers or other characters to an entry. This includes Markdown emphasis for italic or bold type in the PDF, and escape backslashes such as `\_` or `\*` (C12).
- The printed label is the reference ID.
- Do not parse fields. Do not correct or complete an entry. If information is missing in the source, it stays missing.
- A mapping between in-text citations and entries is not required (v0.1.1 §3.6).

### 09. Supplementary Materials

- Supplementary content printed inside the main PDF goes here, under the same rules as 03 and 04. Supplementary figures and tables stay in 09, not in 03.
- A separate supplementary PDF is listed by file name only. It is not converted in this version (D11).
- If the paper mentions a separate supplementary file but does not print its name, 09 holds one line: `Separate supplementary file (not converted in this version): <printed URL or DOI>`. If neither is printed: `Separate supplementary file (not converted in this version): not named in the source` (LLM-Proposed). The original statement stays in its own block, for example in 07. The 09 line is a pointer, not a duplicate (D13).
- Peer-review files are ignored (v0.1.1 §3.7).

## 3. Mini-example

The example below shows the structure only. Its text is placeholder text, not content from a real paper.

````markdown
# Example title of a scientific paper

## 01. Bibliographic Metadata

```json
{
  "title": "Example title of a scientific paper",
  "authors": ["A. Author", "B. Author"],
  "affiliations": ["Example Institute"],
  "corresponding_authors": ["B. Author (b.author@example.org)"],
  "journal": "Example Journal",
  "publisher": null,
  "publication_date": "2026-01-01",
  "volume": "1",
  "issue": null,
  "pages_or_article_number": "e100",
  "doi": "10.0000/example.0001",
  "keywords": ["example", "placeholder"],
  "article_type": "Article",
  "language": null
}
```

## 02. Abstract

### Abstract

Placeholder abstract sentence one. Placeholder abstract sentence two.

### Keywords

example; placeholder

## 03. Figures & Tables

### Fig. 1

```json
{"id": "fig-1", "page": 3, "bbox": [50, 80, 545, 400], "panels": ["a", "b"]}
```

![Fig. 1](figures/fig-1.png)

#### Original Caption

**Fig. 1 | Placeholder caption title.** **a**, Placeholder panel text. **b**, Placeholder panel text.

### Table 1

```json
{"id": "tab-1", "page": 5, "bbox": [50, 100, 545, 300]}
```

![Table 1](figures/tab-1.png)

#### Original Caption

**Table 1 | Placeholder table caption.**

#### Footnotes

ᵃ Placeholder footnote.

## 04. Main Text

### Introduction

Placeholder paragraph that continued across a page break, written as one paragraph (Fig. 1a).

### Results

#### Placeholder subsection

Placeholder paragraph citing a reference [1] and a table (Table 1).

### Methods

Placeholder methods paragraph.

## 05. Conclusion

_No separate conclusion section in the source._

## 06. Resources

### Data availability

Placeholder statement with an accession ID: EXAMPLE000000.

## 07. Declarations

### Acknowledgements

Placeholder acknowledgement.

### Competing interests

Placeholder statement.

## 08. References

1. Placeholder, A. Placeholder reference title. Example J. 1, 1–2 (2020).

2. Placeholder, B. Second placeholder reference. Example J. 2, 3–4 (2021).

## 09. Supplementary Materials

Separate supplementary file (not converted in this version): `example_supplementary.pdf`
````

## 4. Open items

The open structure items (O-1 to O-5) and method items (M-1 to M-5) are listed in [`protocol-decisions.md`](protocol-decisions.md#open-items). The next version resolves them there first, then updates this protocol.
