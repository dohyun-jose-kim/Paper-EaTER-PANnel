# Full & Descriptive Implementation Plan: Step 1 PDF Ingestion Testbed (`pixi`, Rev 2)

## 1. Objective & Scope

Implement and verify `JoonAn30`'s Step 1 PDF ingestion pipeline ([README.md](README.md); source Gist `https://gist.github.com/joonan30/cbce305684d079dbe9a3fbaefe4e3959`) strictly inside `001-Brief-Test-JoonAn30-ingester/`, using **`pixi`** as a 100% self-contained runtime and reading PDFs strictly read-only from:

- `<repo>/testdata/local/inbox`

### End-to-End Data Flow

```mermaid
flowchart TD
    A["Source PDF (strictly read-only)\ntestdata/local/inbox/*.pdf (7 PDFs, 221p)"] --> B["Copy (shutil.copy2, never symlink, SHA-256 collision check)\n001-Brief-Test-JoonAn30-ingester/papers/"]
    B --> C["Page count inspection\n.pixi pdfinfo | grep Pages"]
    C --> D["scripts/extract_pdf_text.sh\nSource activate_java.sh + TMPDIR/java.io.tmpdir=.tmp\nProcess-group timeout & char_cap"]
    D --> E["Tier 1: opendataloader-pdf 2.6.0\n(isolated process group, format=markdown, image_output=off, to_stdout=True)"]
    E -->|error / timeout / empty| F["Tier 2: pypdf 7.3.1\n(isolated process group)"]
    F -->|error / timeout / empty| G["Tier 3: .pixi pdftotext -enc UTF-8"]
    E -->|success| H["scripts/clean_text.py\nPage-boundary-aware 4-rule contract + cleaning_audit.json"]
    F -->|success| H
    G -->|success| H
    H --> I["out/<stem>/provenance.yaml (complete: bool, winning tier)\n+ logs/YYYY-MM-DD.md (canonical re-extraction only)\n+ out/test_report.md"]
```

---

## 2. Verified Environment & Confirmed Decisions

### Verified Installed Toolchain (`001-Brief-Test-JoonAn30-ingester/.pixi/envs/default`)

| Component | Verified Version / Path | Source |
|---|---|---|
| `pixi` | `0.86.0` | User terminal |
| `python` | `3.12.*` (`.pixi/envs/default/bin/python`) | `conda-forge` |
| `openjdk` | `21.0.13.1 LTS` Zulu (`.pixi/envs/default/lib/jvm/bin/java`) | `conda-forge` |
| `poppler` | `26.12.*` (`.pixi/envs/default/bin/{pdfinfo,pdftotext}`) | `conda-forge` |
| `opendataloader-pdf` | `2.6.0` (verified `pages`, `image_output="off"`, `to_stdout=True`, `timeout`, `include_header_footer=False`) | PyPI via `pixi` |
| `pypdf` | `7.3.1` | PyPI via `pixi` |
| `pyyaml` | `6.0.4` | PyPI via `pixi` |

### Confirmed User Decisions

1. **Environment & external distribution**: `pixi` (`pixi.toml` + authoritative `pixi.lock` targeting `osx-arm64`, `osx-64`, `linux-64`), zero macOS or Homebrew runtime dependencies during execution, permanent `JAVA_HOME`/`PATH` activation via `[target.unix.activation]` (`scripts/activate_java.sh`), plus a non-authoritative Python-layer `requirements.txt` snapshot via `uv pip freeze`.
2. **Copy step vs read-only mode (Option A)**: Keep `testdata/local/inbox/` strictly untouched; copy PDFs to `001-Brief-Test-JoonAn30-ingester/papers/` (never symlink), assert `pdf_path` inside `papers/`, `pdf_filename == basename`, and SHA-256 equality; fail on basename collision with differing SHA-256; `--no-copy` only reuses an existing SHA-verified copy inside `papers/`.
3. **Test corpus scope (Option B)**: All 7 PDFs in `testdata/local/inbox/` (221 total pages, ~49 MB).
4. **`PyMuPDF` comparison (Option B)**: Excluded; focus strictly on `JoonAn30`'s default Step 1 chain (`opendataloader-pdf` -> `pypdf` -> `pdftotext`).
5. **Write scope**: Strictly inside `001-Brief-Test-JoonAn30-ingester/` only (including `TMPDIR` and JVM `java.io.tmpdir` redirected to `001-Brief-Test-JoonAn30-ingester/.tmp`).

---

## 3. Target Directory Layout

```text
001-Brief-Test-JoonAn30-ingester/
├── .gitignore                  # [NEW] Ignores .pixi/, .venv/, .tmp/, papers/, out/, logs/, __pycache__/
├── PLAN.md                     # [EXISTING] This document (Rev 2)
├── README.md                   # [EXISTING] Read-only reference spec (untouched)
├── pixi.toml                   # [MODIFY] Add [target.unix.activation] + portable [tasks]
├── pixi.lock                   # [EXISTING] Authoritative unified conda-forge + PyPI lockfile
├── requirements.txt            # [NEW] Non-authoritative Python-only snapshot (uv pip freeze)
├── scripts/
│   ├── activate_java.sh        # [NEW] Single source of truth for JAVA_HOME & PATH activation
│   ├── extract_pdf_text.sh     # [NEW] Bash CLI matching `extract_pdf_text.sh <pdf> <range> <cap>`
│   ├── extract_worker.py       # [NEW] 3-tier extraction engine + process-group timeout + truncation + fault injection
│   ├── clean_text.py           # [NEW] Page-boundary-aware 4-rule cleaner + cleaning_audit.json
│   └── run_step1_test.py       # [NEW] End-to-end 7-PDF harness + provenance YAML + daily log + report
├── .pixi/                      # [IGNORED] Self-contained pixi environment
├── .venv/                      # [IGNORED] Previous empty venv (left untouched)
├── .tmp/                       # [IGNORED] Local TMPDIR & JVM java.io.tmpdir scratch space
├── papers/                     # [GENERATED / IGNORED] Byte-identical copies of inbox PDFs (never symlinks)
├── out/                        # [GENERATED / IGNORED]
│   ├── <pdf_stem>/             # Canonical extraction outputs
│   │   ├── raw.txt             # Uncleaned extractor output (UTF-8)
│   │   ├── cleaned.txt         # Post-bounded-contract output (UTF-8)
│   │   ├── extract_meta.json   # Extraction metadata & tier attempt trace
│   │   ├── provenance.yaml     # Mandatory provenance metadata + completeness flags
│   │   └── cleaning_audit.json # Exact per-rule removal counts & samples
│   ├── verify/                 # Isolated outputs for V4 fallback & V5 truncation tests (never overwrites canonical)
│   │   └── <case>/
│   └── test_report.md          # Consolidated benchmark, fallback, truncation, and excerpt report
└── logs/                       # [GENERATED / IGNORED]
    └── YYYY-MM-DD.md           # Daily log recording canonical re-extraction events only
```

---

## 4. Detailed File-by-File Design

### 4.1 `[NEW] 001-Brief-Test-JoonAn30-ingester/.gitignore`

```gitignore
.pixi/
.venv/
.tmp/
papers/
out/
logs/
__pycache__/
*.pyc
.DS_Store
```

---

### 4.2 `[NEW] 001-Brief-Test-JoonAn30-ingester/scripts/activate_java.sh`

Single source of truth for `JAVA_HOME` and `PATH`, used both by `pixi.toml` `[target.unix.activation]` and sourced by `scripts/extract_pdf_text.sh`:

```bash
if [ -n "${CONDA_PREFIX:-}" ] && [ -d "${CONDA_PREFIX}/lib/jvm/bin" ]; then
  export JAVA_HOME="${CONDA_PREFIX}/lib/jvm"
  case ":${PATH}:" in
    *":${JAVA_HOME}/bin:"*) ;;
    *) export PATH="${JAVA_HOME}/bin:${PATH}" ;;
  esac
fi
```

---

### 4.3 `[MODIFY] 001-Brief-Test-JoonAn30-ingester/pixi.toml`

Add permanent activation script registration and portable relative-path tasks (with `INBOX` env override):

```toml
[target.unix.activation]
scripts = ["scripts/activate_java.sh"]

[tasks]
check-env = "which python java pdfinfo pdftotext && java -version && pdftotext -v"
test-all = "python scripts/run_step1_test.py --inbox \"${INBOX:-../../testdata/local/inbox}\""
```

---

### 4.4 `[NEW] 001-Brief-Test-JoonAn30-ingester/requirements.txt`

Non-authoritative Python-layer snapshot requested by the user (`pixi.lock` remains the authoritative unified lockfile for conda-forge + PyPI):

```bash
uv pip freeze --python 001-Brief-Test-JoonAn30-ingester/.pixi/envs/default/bin/python \
  > 001-Brief-Test-JoonAn30-ingester/requirements.txt
```

---

### 4.5 `[NEW] 001-Brief-Test-JoonAn30-ingester/scripts/extract_pdf_text.sh`

Exact CLI matching `JoonAn30`'s Step 1 snippet:

```bash
bash scripts/extract_pdf_text.sh "<pdf_path>" [page_range=1-25] [char_cap=400000]
```

Behavior:
- Resolves `BASE_DIR` relative to script location and pins `CONDA_PREFIX="$BASE_DIR/.pixi/envs/default"`.
- Fails fast if `$CONDA_PREFIX/bin/python` is missing (never falls back to macOS system Python or `/usr/bin/java`).
- Prepends `$CONDA_PREFIX/bin` to `PATH` and sources `"$BASE_DIR/scripts/activate_java.sh"` (single source of truth).
- **Strict write containment**: Creates `$BASE_DIR/.tmp` and exports:
  ```bash
  export TMPDIR="$BASE_DIR/.tmp"
  export JAVA_TOOL_OPTIONS="-Djava.io.tmpdir=$BASE_DIR/.tmp ${JAVA_TOOL_OPTIONS:-}"
  ```
  so neither Python nor the OpenJDK JVM writes temp files to `/var/folders/...` or `/tmp`.
- Delegates to `"$CONDA_PREFIX/bin/python" "$BASE_DIR/scripts/extract_worker.py" "$PDF_PATH" "$PAGE_RANGE" "$CHAR_CAP"`.
- **Stream contract**: `stdout` receives extracted UTF-8 text only; `stderr` receives diagnostics, tier attempt traces, partial-range warnings, and truncation alerts.
- **Exit codes**: `0` on extraction success (any tier), `1` if all 3 tiers fail or arguments are invalid.

Supported environment variables:
- `EXTRACT_TIMEOUT_SEC` (default `180`): per-tier hard timeout in seconds.
- `ODL_FORMAT` (default `markdown`; allowed `markdown`, `text`): `opendataloader-pdf` output format.
- `FORCE_FAIL_EXTRACTORS` (default empty; e.g., `opendataloader-pdf` or `opendataloader-pdf,pypdf`): deterministic fallback test hook.
- `METADATA_OUT` (default empty): JSON output path for provenance & diagnostics.

---

### 4.6 `[NEW] 001-Brief-Test-JoonAn30-ingester/scripts/extract_worker.py`

Implements page inspection, isolated process-group timeouts, ordered 3-tier extraction, explicit UTF-8 handling, and provenance metadata:

1. **Page Count Inspection & Range Parsing**:
   - Runs `.pixi/envs/default/bin/pdfinfo <pdf_path>` and parses `Pages:\s+(\d+)`, falling back to `pypdf.PdfReader`.
   - Parses `page_range` (`"all"` or `"start-end"`, clamping `end = min(end, total_pages)`).
   - Emits a warning to `stderr` whenever `start > 1` or `end < total_pages`.

2. **Tier 1 — `opendataloader-pdf` (`2.6.0`) in an Isolated Process Group**:
   - Runs a child Python process via `subprocess.Popen(..., start_new_session=True)` with `os.killpg(proc.pid, signal.SIGKILL)` on timeout (`timeout_sec`), guaranteeing zero orphan JVM processes even on 118-page PDFs.
   - Child calls verified API:
     ```python
     text = opendataloader_pdf.convert(
         input_path=str(pdf_path),
         output_dir=str(odl_tmp_dir),  # .tmp/odl/<run_id>, defensive containment
         format=odl_format,            # "markdown" (default) or "text"
         pages=effective_range_str,    # e.g., "1-118"
         image_output="off",           # no PNG dumps
         include_header_footer=False,  # native header/footer stripping
         quiet=True,
         to_stdout=True,               # return content directly
         timeout=float(timeout_sec),   # inner JVM timeout guard
     )
     ```
     *(If `to_stdout=True` rejects `output_dir` in 2.6.0, omit `output_dir` after verifying on V1 smoke test; `TMPDIR`/`java.io.tmpdir` still enforces `.tmp/` containment.)*
   - Cleans up `.tmp/odl/<run_id>` in `finally`.
   - Rejects empty/whitespace-only output and logs exact exception/reason in `attempts`.
   - Winning provenance string derived dynamically: `f"opendataloader-pdf-{importlib.metadata.version('opendataloader-pdf')}"`.

3. **Tier 2 — `pypdf` (`7.3.1`) in an Isolated Process Group** (on Tier-1 failure/timeout/empty):
   - Runs via `subprocess.Popen(..., start_new_session=True)` with `os.killpg` timeout guard.
   - Extracts `reader.pages[start - 1 : end]`, joining pages with form-feed `\f` so `clean_text.py` has an exact page boundary map.
   - Winning provenance string: `f"pypdf-{importlib.metadata.version('pypdf')}"`.

4. **Tier 3 — `pdftotext` (`.pixi` Poppler `26.12.*`)** (on Tier-2 failure/timeout/empty):
   - Runs `[pdftotext_bin, "-enc", "UTF-8", "-f", str(start), "-l", str(end), str(pdf_path), "-"]` with process-group timeout guard (`encoding="utf-8", errors="replace"`). (`pdftotext` emits `\f` page breaks natively.)
   - Parses version from `pdftotext -v` (`stderr`) -> `f"pdftotext-{version}"`.

5. **Character Cap & Completeness Flag**:
   - Computes `raw_chars = len(text)`.
   - If `raw_chars > char_cap`: slices `text = text[:char_cap]`, sets `truncated = True`, warns `stderr`.
   - Computes `complete = (not truncated) and (start == 1) and (end == total_pages)`.

6. **`METADATA_OUT` JSON Schema** (written with `encoding="utf-8"`):
   - Includes `pdf_path`, `total_pages`, `requested_page_range`, `effective_page_range`, `partial_page_coverage`, `char_cap`, `raw_chars`, `emitted_chars`, `truncated`, `complete`, `winning_tier` (`opendataloader-pdf` | `pypdf` | `pdftotext`), `text_extractor` (always derived from `winning_tier` + detected version), `odl_format`, `elapsed_sec`, `resolved_bins`, and `attempts` (list of `{tier, status, elapsed_sec, error}`).

---

### 4.7 `[NEW] 001-Brief-Test-JoonAn30-ingester/scripts/clean_text.py`

Implements the **bounded 4-rule cleaning contract** with page-boundary safety so scientific data lines and hyphenated terms are never corrupted:

**Inputs**: raw text (`UTF-8`) + `--extractor-tier` (`opendataloader-pdf` | `pypdf` | `pdftotext`).

| # | Rule Key | Exact Removal / Normalization Rule | Safety Guard Against False Positives |
|---|---|---|---|
| 1 | `page_furniture` | **Before** replacing `\f`, split pages by `\f` (present in `pypdf` and `pdftotext`). On page-mapped output, remove bare numeric lines (`^\s*\d{1,4}\s*$`) **only** within the first 2 or last 2 non-empty lines of each page; also remove explicit page markers (`^\s*(?:Page\s+\d+(?:\s+of\s+\d+)?\|\|\s*\d{1,4}\s*\|)\s*$`) at page boundaries. On `opendataloader-pdf` output (`include_header_footer=False`, no `\f`), **skip bare-number deletion** and only remove explicit `Page N` / `| N |` marker lines. | Never deletes numeric table cells, axis ticks, residue coordinates, or reference indices in body text. |
| 2 | `running_headers` | On page-mapped output (`pypdf` / `pdftotext`), collect exact short standalone lines (`10 <= len <= 120`, non-heading/non-list/non-table) appearing in the **first 2 or last 2 non-empty lines of `>= 3` distinct pages** and remove those boundary occurrences only. Skipped on `opendataloader-pdf` (where `include_header_footer=False` already removes running headers/footers natively). | Never deletes repeated body lines such as reagent rows, primer names, figure panel labels, or canonical section headers (`Abstract`, `Introduction`, `Methods`, `Results`, `Discussion`, `References`, etc.). |
| 3 | `linebreak_hyphenation` | Match `([A-Za-z]{2,})-\n([a-z]{2,})`. Check whether the unhyphenated joined word `a + b` (case-insensitive) appears elsewhere in the document as a whole word (`\b<a+b>\b`): if **yes**, replace with `a + b` (`biosyn-\nthetic` -> `biosynthetic`); if **no**, preserve the hyphen and join the line break as `a + "-" + b` (`non-\ncoding` -> `non-coding`, `cis-\nregulatory` -> `cis-regulatory`). | Eliminates corruption of hyphenated genomics/chemistry compounds (`non-coding`, `cross-linking`, `trans-acting`, `Boc-protected`) while still fixing soft line-break wraps. |
| 4 | `empty_pseudo_tables` | Remove contiguous markdown pipe-table blocks (`>= 2` lines starting/ending with `\|`, containing a separator row `\|[\s:\-\|]+\|`) whose non-separator cells contain zero `[A-Za-z0-9]` characters. | Any table with even one alphanumeric character is preserved untouched. |

After rules 1–2 run on the `\f` page map, replace `\f` with `\n\n`. Write `cleaned.txt` (`encoding="utf-8"`) and `cleaning_audit.json` (`chars_before`, `chars_after`, `chars_removed`, per-rule `count` + `samples`, including separate counts for `linebreak_hyphenation.joined_without_hyphen` vs `joined_keeping_hyphen`).

---

### 4.8 `[NEW] 001-Brief-Test-JoonAn30-ingester/scripts/run_step1_test.py`

Orchestrates Step 1 end-to-end with strict invariant enforcement:

**CLI Interface**:
```bash
pixi run python scripts/run_step1_test.py \
  --inbox "../../testdata/local/inbox" \
  [--files gkag1174.pdf ...] \
  [--out-dir out] \
  [--default-range 1-25] \
  [--char-cap 400000] \
  [--wide-char-cap 2000000] \
  [--timeout 180] \
  [--no-widen] \
  [--allow-partial] \
  [--require-tier opendataloader-pdf] \
  [--no-copy]
```

*(Note: **widening is ON by default** so long PDFs are never silently truncated; `--no-widen` + `--allow-partial` are opt-in for intentional truncation probes.)*

**Execution Steps per PDF**:
1. **Inbox Boundary & Basename Collision Check**:
   - Assert every source PDF resolves inside `--inbox` and ends with `.pdf`. Compute `src_sha256`.
   - Target path is `dest = papers_dir / src.name`.
   - If `--no-copy`: require `dest.exists()`, `not dest.is_symlink()`, `dest.resolve().is_relative_to(papers_dir.resolve())`, and `sha256(dest) == src_sha256` (otherwise fail with error — **never** write an external inbox path into `pdf_path`).
   - If copying (default): if `dest.exists()` and `sha256(dest) != src_sha256`, **fail loudly** on basename collision; otherwise copy via `shutil.copy2` (skip copy if byte-identical), assert `not dest.is_symlink()`, `dest.resolve().is_relative_to(papers_dir.resolve())`, `dest.name == src.name`, and `sha256(dest) == src_sha256`.
2. **Page Count Inspection & Range/Cap Selection**:
   - Run `.pixi/envs/default/bin/pdfinfo <dest>` -> `total_pages`.
   - Default (widened): `page_range = f"1-{total_pages}"`; `char_cap = wide_char_cap` (`2000000`) if `total_pages > 25` else `char_cap` (`400000`).
3. **Extraction & Bounded Cleaning**:
   - Run `bash scripts/extract_pdf_text.sh <dest> <page_range> <char_cap>` with `METADATA_OUT=<out_dir>/<stem>/extract_meta.json`.
   - Write `<out_dir>/<stem>/raw.txt` (`encoding="utf-8"`).
   - Run `clean_text.py --extractor-tier <winning_tier>` -> write `<out_dir>/<stem>/cleaned.txt` and `<out_dir>/<stem>/cleaning_audit.json`.
4. **Provenance YAML & Canonical Re-Extraction Daily Log**:
   - Detect whether `<out_dir>/<stem>/provenance.yaml` already existed (reading previous `text_extractor`, `text_extracted_date`, `effective_page_range`).
   - Write `<out_dir>/<stem>/provenance.yaml` (`encoding="utf-8"`):
     ```yaml
     source_format: pdf
     text_extractor: opendataloader-pdf-2.6.0   # ALWAYS from winning_tier + detected version
     text_extracted_date: "2026-12-14"
     pdf_path: <repo>/001-Brief-Test-JoonAn30-ingester/papers/gkag1174.pdf
     pdf_filename: gkag1174.pdf
     extraction_details:
       winning_tier: opendataloader-pdf
       total_pages: 10
       requested_page_range: 1-10
       effective_page_range: 1-10
       char_cap: 400000
       raw_chars: 72410
       cleaned_chars: 71980
       truncated: false
       complete: true
       elapsed_sec: 3.42
       pdf_sha256: "..."
     ```
   - **Canonical daily log rule**: Only when `--out-dir` is canonical `out/` AND `provenance.yaml` already existed, append a timestamped entry to `logs/YYYY-MM-DD.md` recording `pdf_filename`, `previous_extractor -> new_extractor`, `page_range`, `complete`, and `pdf_sha256` (never writing into `cleaned.txt` or `raw.txt`). Verification runs using `--out-dir out/verify/<case>` never touch `logs/`.
5. **Completeness & Tier Assertions**:
   - If `not meta["complete"]` and not `--allow-partial` -> mark PDF as **FAIL** and exit non-zero.
   - If `--require-tier` is set (e.g., `opendataloader-pdf`) and `meta["winning_tier"] != require_tier` -> mark PDF as **FAIL** and exit non-zero.
   - Flag any fallback (`winning_tier != "opendataloader-pdf"`) with `WARN` in `<out_dir>/test_report.md`.
6. **Consolidated Report (`<out_dir>/test_report.md`)**:
   - Per-PDF summary table (pages, range, winning tier / `text_extractor`, `complete`, elapsed seconds, raw vs cleaned chars, per-rule cleaning counts), resolved binary paths audit, and qualitative excerpts (2-column prose, separated captions, references).

---

## 5. Verification Matrix & Acceptance Criteria

All verification runs execute inside `001-Brief-Test-JoonAn30-ingester/`:

| Test ID | Command / Action | Pass Criterion |
|---|---|---|
| **V0. Inbox Pre-Run Snapshot** | Capture `{filename, size, mtime, sha256}` listing of `../../testdata/local/inbox/` before any test run | Baseline recorded for V7 exact diff. |
| **V1. Self-Contained Runtime & Tier-1 Smoke Test** | `pixi run check-env` + 1-page `opendataloader-pdf` smoke run on `gkag1174.pdf` into `out/verify/smoke/` | `python`, `java` (`.../lib/jvm/bin/java`), `pdfinfo`, `pdftotext` all resolve strictly under `.pixi/envs/default/`; Tier-1 smoke succeeds with `opendataloader-pdf-2.6.0` and zero stray files in `papers/` or `inbox/`. |
| **V2. Dependency Lock Check** | `ls -la pixi.toml pixi.lock requirements.txt` | All three exist inside `001-Brief-Test-JoonAn30-ingester/`; `requirements.txt` contains `opendataloader-pdf==2.6.0`, `pypdf==7.3.1`, `PyYAML==6.0.4`. |
| **V3. Full 7-PDF Canonical Step 1 Run** | `pixi run python scripts/run_step1_test.py --inbox ../../testdata/local/inbox --require-tier opendataloader-pdf` | Exit `0`; all 7 PDFs copied to `papers/` (0 symlinks, SHA-256 identical to `inbox`), **all 7 extracted by `opendataloader-pdf-2.6.0`** (`complete: true`, `truncated: false`), bounded cleaning + audit JSON + provenance YAML + `out/test_report.md` generated. |
| **V4. Isolated 3-Tier Fallback Verification** | Run `extract_pdf_text.sh papers/gkag1174.pdf 1-2 400000` with `FORCE_FAIL_EXTRACTORS=opendataloader-pdf` and `FORCE_FAIL_EXTRACTORS=opendataloader-pdf,pypdf` writing metadata/outputs strictly into `out/verify/fallback_*` | First produces `text_extractor == "pypdf-7.3.1"`; second produces `text_extractor == "pdftotext-26.12.*"`; both exit `0` with non-empty UTF-8 text; canonical `out/gkag1174/` and `logs/` untouched. |
| **V5. Isolated Truncation & Range-Widening Probe** | Run `run_step1_test.py --files cr4c00567.pdf --out-dir out/verify/trunc_10k --no-widen --char-cap 10000 --allow-partial --no-copy` and `... --out-dir out/verify/partial_25p --no-widen --char-cap 400000 --allow-partial --no-copy` | `trunc_10k` emits truncation warning + `truncated: true, complete: false`; `partial_25p` emits partial-coverage warning (`25 of 118`) + `complete: false`; without `--allow-partial`, exits non-zero; canonical `out/cr4c00567/` untouched. |
| **V6. Canonical Re-Extraction Daily Log Check** | Re-run `pixi run python scripts/run_step1_test.py --inbox ../../testdata/local/inbox --files gkag1174.pdf --no-copy --require-tier opendataloader-pdf` | `out/gkag1174/provenance.yaml` updated; `logs/2026-12-14.md` created with re-extraction entry (old/new extractor, range, SHA-256); `out/gkag1174/cleaned.txt` contains zero log text. |
| **V7. Strict Boundary & Inbox Immutability Audit** | `git status --short` from repo root + exact diff of post-run `../../testdata/local/inbox/` listing (names, sizes, mtimes, SHA-256) against V0 snapshot + verify `.tmp/` cleaned | Zero modifications outside `001-Brief-Test-JoonAn30-ingester/`; `.pixi/`, `.venv/`, `.tmp/`, `papers/`, `out/`, `logs/` all Git-ignored; `testdata/local/inbox/` has identical file list, sizes, mtimes, and SHA-256s; zero symlinks in `papers/`. |

---

## 6. Adversarial Review Revision Log (`claude-opus-5-5-high`)

| Review Item | Severity | Action | Rationale |
|---|---|---|---|
| 1. Silent Tier-1 fallback passing V3 | CRITICAL | **Accepted** | Added V1 smoke check, per-tier error trace, and `--require-tier opendataloader-pdf` assertion in V3. |
| 2. Provenance `text_extractor` mismatch | CRITICAL | **Accepted** | Enforced dynamic `winning_tier` + version provenance and fallback `WARN` in report. |
| 3. Truncation / partial range marked success | CRITICAL | **Accepted** | Added `complete: bool`, made widening the default, and fail non-zero on `complete=false` unless `--allow-partial`. |
| 4. Write boundary (`java.io.tmpdir`, `TMPDIR`, V7 listing diff) | HIGH | **Accepted** | Export `TMPDIR` and `JAVA_TOOL_OPTIONS=-Djava.io.tmpdir=.tmp`; V0/V7 exact pre/post inbox listing diff. |
| 5. Orphan JVM on Tier-1 timeout | HIGH | **Accepted** | Isolate Tier 1 & Tier 2 in process groups (`start_new_session=True` + `os.killpg`). |
| 6. `linebreak_hyphenation` corrupting intentional hyphens | HIGH | **Accepted** | Document-corpus lookup: drop hyphen only when joined word appears elsewhere; otherwise keep hyphen (`non-coding`). |
| 7. `page_furniture` deleting numeric body/table lines | HIGH | **Accepted** | Preserve `\f` page map before cleanup; restrict bare-number removal to first/last 2 lines per page; skip bare-number rule on ODL output. |
| 8. `running_headers` false positives on repeated body lines | MEDIUM | **Accepted** | Restrict to first/last 2 lines of `>= 3` distinct pages using `\f` page map; skip on ODL (`include_header_footer=False`). |
| 9. V4–V6 overwriting canonical `out/` & polluting `logs/` | MEDIUM | **Accepted** | Added `--out-dir out/verify/<case>` isolation; daily log only written on canonical `out/` re-extraction. |
| 10. `--no-copy` external `pdf_path` & basename collision | MEDIUM | **Accepted** | `--no-copy` requires existing SHA-verified copy inside `papers/`; fail loudly on basename collision with different SHA-256. |
| Low-1. UTF-8 explicit encoding (`pdftotext -enc UTF-8`) | LOW | **Accepted** | Preserves Greek/math symbols in genomics & chemistry papers. |
| Low-2. Hardcoded inbox path in `pixi.toml` task | LOW | **Accepted** | Changed to relative `../testdata/local/inbox` with `INBOX` env override. |
| Low-3. Duplicate `JAVA_HOME`/`PATH` logic | LOW | **Accepted** | `extract_pdf_text.sh` sources `scripts/activate_java.sh` (single source of truth). |
| Low-4. Fallback discovery to system Python/Java | LOW | **Rejected** | Conflicts with explicit user requirement to avoid macOS/system runtimes and isolate strictly inside `.pixi/envs/default/`. |
| Low-5. Remove `requirements.txt` export | LOW | **Rejected** | Conflicts with explicit user request; retained as non-authoritative Python snapshot while documenting `pixi.lock` as authoritative. |
