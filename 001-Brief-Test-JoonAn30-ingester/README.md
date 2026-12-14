# 제작 둉기


 안준용 교수 님 의 llm wiki 쓰기에 앞서 peterpan 내가 만들고 있었다. 
 나는 ``PYTHON BASED pdf to md`` 가 기본적으로 불완전하다고 보고 llm 에게 시키려고 했었다. 
 혹시 양쪽에 차이가 어떤지 base line 으로  삼는다
 
 >>
 > https://gist.github.com/joonan30/cbce305684d079dbe9a3fbaefe4e3959

 
## instructions 

1.look for

  {{

### Step 1 — copy to `papers/` and extract text

Copy, never symlink. `pdf_path` is always an absolute path inside `papers/`; `pdf_filename` matches its basename. Never put an external path in `pdf_path`.

Default extractor is [opendataloader-pdf](https://github.com/opendataloader-project/opendataloader-pdf): it reconstructs two-column paragraphs as continuous prose, separates figure captions, tidies references, and strips page furniture, where simpler extractors interleave figure-panel scaffolding into the body. It needs Java. Wrap it in a helper that discovers a working Python and Java on the current machine, applies a timeout, and falls back to `pypdf` then `pdftotext`.

```bash
pdfinfo "/path/to/paper.pdf" | grep Pages          # check length first
bash scripts/extract_pdf_text.sh "/path/to/paper.pdf" 1-25 400000
```

The arguments are a page range and a character cap. A small character cap truncates the paper mid-Methods and still reports success. Be generous with the cap and widen the range for long PDFs.

For gene or relation extraction rather than summarization, PyMuPDF is the better tool: it keeps columns pure, needs no Java, and is much faster.

Clean the raw output with a bounded contract — list exactly what may be removed (page furniture, running headers, line-break hyphenation, empty pseudo-tables) and remove nothing else.

Record the provenance. Mandatory on every new or re-extracted record:

```yaml
source_format: pdf
text_extractor: opendataloader-pdf-{version}
text_extracted_date: YYYY-MM-DD
```

Never ingest without naming the tool. Update these fields on re-extraction, and note the re-extraction in the day's log rather than in the page body. Do not invent values for legacy records that lack them.

```Source PDF
    │
    ▼
Copy to papers/
    │
    ▼
Page count inspection
    │
    ▼
opendataloader-pdf
    │ failure
    ▼
  pypdf
    │ failure
    ▼
 pdftotext

Successful extraction
    │
    ▼
Bounded text cleaning
    │
    ▼
Provenance recording``` 

  }}
  2. will use 001-Brief-Test-JoonAn30-ingester/.venv  , and u can install things needed  for it.
  3. write in 001-Brief-Test-JoonAn30-ingester/ only
  4. examplary pdf input is '''<repo>/testdata/local/inbox''' <-- strictly
  5.