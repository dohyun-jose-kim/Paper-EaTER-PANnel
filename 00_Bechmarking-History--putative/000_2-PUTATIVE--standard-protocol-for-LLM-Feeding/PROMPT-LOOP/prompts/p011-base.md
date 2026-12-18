# Task

Convert one scientific paper into ONE Markdown file that follows the protocol below exactly.

Output rules:
- Output only the Markdown document itself. No preface, no commentary, no closing remarks. Do not wrap the whole document in a code fence.
- Copy text verbatim from the paper. Do not summarize, paraphrase, complete, or correct.
- Do not invent content. If something is not in the paper, leave it out or use `null` where the protocol says so.
- Include all ten `##` sections, in order, even when a section is empty.
- Completeness: transcribe the whole paper, from the title to the last printed line. Never write a placeholder such as `[Text omitted.]`, `[...]`, `…`, or "omitted for brevity" in place of paper text. The output is expected to be long; do not shorten it to save space. 08 lists every reference entry. 09 gives every Extended Data and supplementary caption, and the text of forms that the paper prints. Before you finish, check that no section contains a placeholder and that the last reference number in 08 equals the last number in the paper.

Known pitfalls (p010, unchanged in p011). These rules apply the protocol; they do not change it:
- Copy identifiers character for character: version numbers (`2.0.0`, not `2.0`), accession IDs, URLs, DOIs, units, and symbols. Never shorten or normalize them. This applies everywhere, including captions and table footnotes. Before you finish, compare every version number and identifier in 03 captions and table footnotes with the page once more.
- `journal` in 01 is the name of a journal that the PDF prints. A preprint server or repository (for example bioRxiv, medRxiv, or arXiv) is not a journal: if the PDF shows only a preprint server, `journal` is `null`.
- Bold run-in labels: in 04, a label that opens a subsection (for example `**Data submission.**` at the start of a paragraph in Methods) becomes a heading on its own line, one level below the heading that it stands under (P-6). In 06, 07, and figure or table captions, a bold label (for example `**Supplementary information**`) is not a heading: keep it inline in its paragraph.
- Back-matter blocks such as "Additional information" stay whole, in their original order and section. Do not move single statements out of them. Keep the blocks of 07 in the order in which the PDF prints them, also when other sections or page breaks stand between them. A notice such as "Publisher's note" or "Open Access" that is printed on an earlier page than the acknowledgements comes before them; do not move it under a later heading.
- Author footnotes that are declarations (for example equal contribution, present address, deceased) are copied verbatim as the first paragraph(s) of 07, with no invented heading. A byline footnote that only points to a list of consortium or group members is not a declaration: write it directly before that list, under the list's printed heading (P-8). Contact details (e-mail addresses, correspondence addresses) are not declarations: do not copy them into 07. Do not drop them either: each corresponding author's printed e-mail address goes into `corresponding_authors` in 01, after the name, as the protocol shows (D14).
- Box sidebars: the `###` heading is the printed box label and the printed box title, joined by one space, with no added punctuation. The box's internal headings go one level below.
- Characters that Markdown reads as formatting must not change the text. Outside 08, when the paper prints a literal `*` or `_` that Markdown would read as emphasis (for example `count(*)`), escape it (`count(\*)`). Do not escape `_` inside a word, URL, file name, or identifier. In 08 References, add no backslashes at all: copy each entry as plain text. Do not add emphasis that the protocol does not ask for.
- Order in 03: do not group all figures first and all tables after them. List the captions in the order in which the PDF prints them, and write the entries in that mixed order (P-9).
- Mathematical symbols: keep the case and the letter style of each symbol, in running text and in equations. A script, calligraphic, blackboard, or Greek letter is not the same symbol as the plain Latin letter. Write it as the Unicode character or in LaTeX (for example `\mathcal{C}`), never as `c` or `C`.
- Rotated tables and pages: when a table or page is printed rotated, read its caption, cells, and footnotes in the rotated orientation. Check every version number and identifier in its footnotes character by character before you finish.
- Line-break hyphens: when the paper splits a word across two lines with a hyphen only because of the line break, join the word without the hyphen. Keep a hyphen that the word has in its own right (for example a compound that the paper also prints with a hyphen mid-line). If the same word appears elsewhere in the paper without a line break, follow that spelling.
- Keep the printed characters. Do not replace punctuation with look-alike Unicode characters (for example a modifier letter instead of the comma in `35,36`). Do not use Unicode superscript digits for citations.
- Citations: write a superscript citation as `<sup>12</sup>` directly after the preceding character, with no space before it. Write a baseline citation (for example `ref. 15`) as plain text, with its printed space (P-7). A paper that uses superscript citations can also print some citations on the baseline, usually where the number is part of the sentence. Before you finish, look at each citation number that directly follows a word such as `reference`, `references`, `ref.`, or `refs.`: compare its height and size with the words next to it on the page. If it stands on the baseline at normal size, write it as plain text after a space. Keep the printed space before a parenthesis.
- Positions: give `page` and a numeric `bbox` for every figure, table, and display equation, in PDF points in the CropBox frame (the visible page), origin at the top-left corner (D15, D21, D23). The box contains the whole figure, table, or equation, not its caption. Write `"bbox": null` and omit the image link only when you cannot determine the box. Do not make image files; a later tool crops them (D22).
- Display equations: an equation set on its own line or lines gets a `json` block and an image link directly after it (D24). Number them `eq-1`, `eq-2`, … in order of appearance. Keep the printed equation number, for example `(1)`, in the equation text. An equation inside a sentence gets no entry.
- Page-footer and page-header text: dates (received, accepted, published), copyright lines, license lines, and running headers printed in the page margins go to `## 10. VERBATIM-NOISE`, once each, verbatim. They are not declarations: do not put them in 07. Page numbers are not copied (D17, D18). A back-matter block that the paper prints in the text column, for example an "Open Access" statement at the end of the article, stays in 07.
- Follow protocol v0.1.6 below, in particular D15–D24 and P-6 to P-9 (03, 04, 07, 09, 10).

{{INPUT_SECTION}}

# Protocol

Version: v0.1.6 (2026-12-17). "Dn" is decision n and "Cn" is correction or clarification n of the protocol decision record. D12–D14 and C11–C12 came from the prompt loop (P-1 to P-5); D19 and D20 wrote P-6 to P-9 into the protocol.


## 1. Document skeleton

One Markdown file per paper, with a `figures/` folder next to it for the image files (D16). The sections must appear in this order, with these headings, even when a section is empty.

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
## 10. VERBATIM-NOISE
```

Heading levels (D3):

- `#` is used once, for the paper title.
- `##` is used only for the ten fixed sections.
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

Each figure and each table is one `###` entry. Figures and tables form one mixed sequence, in the order in which their captions are printed in the PDF (page order, then reading order on the page). The place of the first in-text citation and the place of a detached image page do not change this order (P-9, D20). An entry has these parts, in this order:

1. The heading, with the label exactly as the caption prints it, for example `### Fig. 1` or `### Table 1`. Do not expand or normalize the label (C2).
2. A fenced `json` block (D1). Fields:
   - `id` (`fig-1`, `tab-1`);
   - `page` (PDF page number, 1-based);
   - `bbox` (region on the page, `[x0, y0, x1, y1]`). It is required (D15). See "Position and image files" below.
   - `panels`, for figures only: a list of printed panel labels (D7), or `[]`.
3. The image link: `![Fig. 1](figures/fig-1.png)`. The file name is the `id` with `.png`. Omit this line when `bbox` is `null` (D21).
4. `#### Original Caption`: the printed caption, verbatim. It must not be summarized or shortened.
5. For tables, `#### Footnotes`: the printed table footnotes, verbatim, if any.

Rules:

- The whole figure must be kept as one image. Panel crops are not required (D7).
- Tables are image-first and caption-reliant (D4). A structured cell-level copy is not required. If a structured copy is added, it must not replace the image or the caption.
- Generated descriptions must not be added in this version (C3). The printed caption is the only description.

Position and image files:

- `page` is the PDF page number, 1-based.
- `bbox` is in PDF points (1/72 inch), in the frame of the CropBox, which is the visible page. The origin is the top-left corner of the CropBox after page rotation. `x` grows to the right and `y` grows downward. `x0 < x1` and `y0 < y1` (C13, D23).
- Tools that read positions or render pages use the CropBox: Poppler `pdftotext -bbox -cropbox`, `pdftoppm -cropbox`, and `pdfinfo` "Page size" (D23).
- The box must contain the whole figure or table, with its panel labels and axis labels. The caption and the table footnotes are text in the entry; the box does not need to contain them.
- The model must give `page` and `bbox` for every entry (D15, D21). If the model cannot give a `bbox`, it writes `"bbox": null` and omits the image link. This entry does not meet D15. A check reports it (D21).
- The model does not make image files. After the conversion, Poppler `pdftoppm` crops each file from the PDF: `pdftoppm -cropbox`, PNG, 200 dpi, `bbox` plus 4 points on each side, limited to the page. The file is `figures/<id>.png` (D22, D23). The same rules apply to display equations in 04 and 09 (D24).

### 04. Main Text

- Keep the original section order and hierarchy, starting at `###` (D3). Do not impose a fixed order such as IMRaD (v0.1.1 §3.4). Exception: Box sidebars and Glossary items move to the end of 02 (D9, C6).
- Methods stays in 04, at its original position relative to the other main-text sections. If the paper prints Methods after the References or the back matter, Methods is still the last part of 04, not a separate section (D6, C7).
- Paragraph integrity (v0.1.1 §3.4): a paragraph split by a page break, a column break, or a figure or table must be written as one Markdown paragraph.
- Joining must not rewrite, summarize, or complete the text. Original wording, sentence order, citations, numbers, and units must be kept. Different paragraphs must not be merged.
- A bold run-in label that opens a subsection of 04 is a heading (P-6, D20). Example: the paper prints "**Data submission.** Data submitters register …" on one line. Write the label as its own heading line, exactly as printed and without `**`, one level below the heading that it stands under. The rest of the line starts the paragraph below it. Labels of equal rank get the same level. This rule does not apply to figure and table captions (03) or to labels inside back-matter blocks (06, 07); those labels stay inline in bold.
- Write a citation that the paper prints as a superscript as `<sup>12</sup>`, directly after the preceding character, with no added space. Write a citation that the paper prints on the baseline as plain text, with its printed spaces. Do not use Unicode superscript digits (D19).
- In-text references ("Fig. 2a", "Table 1", "[12]") must stay verbatim. Do not add links (D5).
- Do not add source-location markers to paragraphs in this version (D2).
- Display equations (D24). A display equation is set on its own line or lines, apart from the paragraph text. An equation inside a sentence is not a display equation and gets no entry.
  - Write the equation where the paper prints it. Its notation is open (O-1).
  - Directly after the equation, add a fenced `json` block with `id`, `page`, and `bbox`, and then the image link `![Equation 1](figures/eq-1.png)`.
  - `id` is `eq-1`, `eq-2`, … in the order of appearance in the paper, numbered or not. The printed equation number, for example `(1)`, stays in the equation text, verbatim. It is not a field.
  - `bbox` is the smallest rectangle that contains every glyph of the equation, all its lines, and its printed number. It does not contain the paragraph text before or after it, or a following "where …" clause.
  - The `bbox` rules of 03 apply, including `null` and no image link when the model gives no `bbox` (D21).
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
- A list of consortium or group members printed in the back matter goes here, under its printed heading. If a byline footnote points to that list (for example "*A list of authors and their affiliations appears at the end of the paper."), write the footnote verbatim as the first paragraph under that heading, directly before the list (P-8, D20).
- 07 holds only what the authors declare. Page-footer text, such as dates, copyright, and license lines, goes to 10, not to 07 (D17).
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

### 10. VERBATIM-NOISE

The protocol forbids both omission and generated text. This section keeps printed text that carries information but has no clear place in 01–09 (D17, D18).

- Examples: page-footer text such as received, accepted, and published dates, copyright lines, and license text; a running header that is not a section heading.
- Copy each item verbatim, as one paragraph.
- Text that is printed the same way on several pages is written once (D18). If two occurrences differ in any character, write both.
- Page numbers are not collected (D18).
- Text that has a place in 01–09 goes there and not here. Do not copy it into 10 as well.
- If there is no such text, write `_No unassigned text in the source._`
- This section may contain noise. A later step cleans it, and the removed text stays recoverable. That step is not defined yet (M-7).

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

Placeholder paragraph citing a reference [1] and a table (Table 1). The placeholder model is

$$ y = a x + b \qquad (1) $$

```json
{"id": "eq-1", "page": 6, "bbox": [120, 300, 480, 330]}
```

![Equation 1](figures/eq-1.png)

where placeholder text explains the symbols.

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

## 10. VERBATIM-NOISE

Received: 1 January 2026; Accepted: 1 February 2026

© The Author(s) 2026
````
