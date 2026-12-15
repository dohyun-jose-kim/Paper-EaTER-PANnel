# `001-Brief-Test-JoonAn30-ingester`: Step 1 PDF Ingestion Testbed Walkthrough

Status: Executed and verified locally on `2026-12-14` (`Brief-Test-JoonAn30-ingester` branch).

## 1. Purpose and Scope

This testbed implements and empirically verifies **Step 1 (copy to `papers/`, extract text, bounded cleaning, provenance recording)** from `JoonAn30`'s LLM-Wiki ingestion specification ([README.md](README.md); source Gist `https://gist.github.com/joonan30/cbce305684d079dbe9a3fbaefe4e3959`).

### Scope Boundaries

- **In scope**: Step 1 ingestion pipeline (`opendataloader-pdf` -> `pypdf` -> `pdftotext`), bounded 4-rule text cleaning, provenance YAML, canonical re-extraction daily logging, and V0–V7 automated verification across 7 local scientific PDFs (221 pages total).
- **Read-only input**: Source PDFs are read strictly from `../../testdata/local/inbox` without modifying, adding, or deleting any file in that directory.
- **Write boundary**: All code, lockfiles, environments, copied PDFs, temporary files (`TMPDIR` and JVM `java.io.tmpdir`), extracted outputs, and daily logs remain strictly inside `001-Brief-Test-JoonAn30-ingester/`.
- **Out of scope**: Step 2+ LLM summarization or wiki synthesis, `PyMuPDF` gene/relation extraction comparison (explicitly excluded for this run), and main `Paper-EaTER-PANnel` product integration.

---

## 2. Pipeline Architecture

```mermaid
flowchart TD
    A["Source PDF (read-only)\n../../testdata/local/inbox/*.pdf"] --> B["Copy to papers/\n(shutil.copy2, never symlink,\nSHA-256 & collision check)"]
    B --> C["Page count inspection\n(.pixi pdfinfo)"]
    C --> D["scripts/extract_pdf_text.sh\n(.pixi Python + OpenJDK 21 + Poppler,\nTMPDIR & java.io.tmpdir = .tmp)"]
    D --> E["Tier 1: opendataloader-pdf 2.6.0\n(process group, format=markdown,\nimage_output=off, to_stdout=True)"]
    E -->|error / timeout / empty| F["Tier 2: pypdf 7.3.1\n(process group, form-feed page map)"]
    F -->|error / timeout / empty| G["Tier 3: .pixi pdftotext -enc UTF-8\n(form-feed page map)"]
    E -->|success| H["scripts/clean_text.py\nBounded 4-rule cleaner + cleaning_audit.json"]
    F -->|success| H
    G -->|success| H
    H --> I["out/<stem>/provenance.yaml\n+ logs/YYYY-MM-DD.md (canonical re-extract only)\n+ out/test_report.md"]
```

---

## 3. Self-Contained Runtime (`pixi`)

Because `opendataloader-pdf` requires **Java 11+** and Tier-3 fallback requires **Poppler (`pdfinfo`, `pdftotext`)**, a Python-only `.venv` cannot contain native binaries cleanly for cross-platform external distribution. We selected **`pixi`** (`0.86.0`) to contain both `conda-forge` native runtimes and PyPI packages inside `001-Brief-Test-JoonAn30-ingester/.pixi/envs/default/`.

### Verified Runtime Stack

| Component | Version | Channel / Layer | Resolved Path Inside `.pixi/envs/default/` |
|---|---|---|---|
| `python` | `3.12.16` | `conda-forge` | `bin/python` |
| `openjdk` | `21.0.13.1 LTS` (Zulu) | `conda-forge` | `lib/jvm/bin/java` |
| `poppler` | `26.12.0` | `conda-forge` | `bin/pdfinfo`, `bin/pdftotext` |
| `opendataloader-pdf` | `2.6.0` | PyPI (via `pixi` `uv`) | `lib/python3.12/site-packages/` |
| `pypdf` | `7.3.1` | PyPI (via `pixi` `uv`) | `lib/python3.12/site-packages/` |
| `pyyaml` | `6.0.4` | PyPI (via `pixi` `uv`) | `lib/python3.12/site-packages/` |

### Key Environment Design Details

- **Cross-platform lockfile**: [pixi.toml](pixi.toml) targets `osx-arm64`, `osx-64`, and `linux-64`. [pixi.lock](pixi.lock) is the authoritative lockfile for both native and Python packages. [requirements.txt](requirements.txt) is a non-authoritative Python-only snapshot exported via `uv pip freeze`.
- **Direct Java resolution (no macOS `/usr/bin/java` stub)**: `conda-forge` installs `java` under `lib/jvm/bin/java` and sets `JAVA_HOME` without prepending `lib/jvm/bin` to `PATH`. [scripts/activate_java.sh](scripts/activate_java.sh) prepends `$CONDA_PREFIX/lib/jvm/bin` to `PATH` and is registered permanently in [pixi.toml](pixi.toml) under `[target.unix.activation]`. [scripts/extract_pdf_text.sh](scripts/extract_pdf_text.sh) sources the same script so direct shell invocations behave identically to `pixi run`.
- **Temp-file containment**: [scripts/extract_pdf_text.sh](scripts/extract_pdf_text.sh) exports `TMPDIR` and `JAVA_TOOL_OPTIONS="-Djava.io.tmpdir=..."` pointing to `001-Brief-Test-JoonAn30-ingester/.tmp`.

---

## 4. Directory Layout and File Responsibilities

### Portable Files (Trackable)

| File | Role |
|---|---|
| [README.md](README.md) | Original user specification memo (untouched). |
| [PLAN.md](PLAN.md) | Rev 2 implementation and verification plan (incorporating adversarial review revisions). |
| [README_V2-by-AGY.md](README_V2-by-AGY.md) | This walkthrough and empirical summary document. |
| [pixi.toml](pixi.toml) | Workspace manifest, `conda-forge` + PyPI dependencies, Unix Java activation hook, and `check-env` / `test-all` tasks. |
| [pixi.lock](pixi.lock) | Authoritative unified lockfile across `osx-arm64`, `osx-64`, and `linux-64`. |
| [requirements.txt](requirements.txt) | Python-layer dependency snapshot (`uv pip freeze`). |
| [.gitignore](.gitignore) | Excludes `.pixi/`, `.venv/`, `.tmp/`, `papers/`, `out/`, `logs/`, and `__pycache__/` so copied local PDFs cannot be staged accidentally in Git. |
| [scripts/activate_java.sh](scripts/activate_java.sh) | Single source of truth for `JAVA_HOME` and `PATH` pointing to `.pixi/envs/default/lib/jvm/bin`. |
| [scripts/extract_pdf_text.sh](scripts/extract_pdf_text.sh) | Bash CLI matching `extract_pdf_text.sh <pdf_path> [page_range=1-25] [char_cap=400000]`. |
| [scripts/extract_worker.py](scripts/extract_worker.py) | 3-tier extraction worker with `pdfinfo` page count, process-group timeout (`start_new_session=True` + `os.killpg`), UTF-8 output, truncation/completeness detection, `FORCE_FAIL_EXTRACTORS` fault injection, and `METADATA_OUT` JSON reporting. |
| [scripts/clean_text.py](scripts/clean_text.py) | Bounded 4-rule cleaner (`page_furniture`, `running_headers`, `linebreak_hyphenation`, `empty_pseudo_tables`) emitting UTF-8 cleaned text and `cleaning_audit.json`. |
| [scripts/run_step1_test.py](scripts/run_step1_test.py) | End-to-end Step 1 harness handling inbox validation, copy/SHA-256/collision checks, default range/cap widening, provenance YAML, canonical daily re-extraction logs, and deterministic `test_report.md` generation. |

### Runtime-Generated Directories (Git-Ignored)

- `.pixi/` — Self-contained `pixi` runtime environment.
- `.venv/` — Pre-existing empty venv (left untouched).
- `.tmp/` — Local scratch space for `TMPDIR` and JVM `java.io.tmpdir`.
- `papers/` — Byte-identical copies of the 7 inbox PDFs (regular files only, zero symlinks).
- `out/<pdf_stem>/` — Canonical per-PDF outputs (`raw.txt`, `cleaned.txt`, `extract_meta.json`, `cleaning_audit.json`, `provenance.yaml`).
- `out/test_report.md` — Consolidated 7-PDF runtime audit, metrics table, and deterministic prose/caption/reference excerpts.
- `out/verify/` — Isolated outputs for V0 snapshot, V1 smoke test, V4 fallback tests, and V5 truncation probes (never overwrites canonical `out/<pdf_stem>/`).
- `logs/YYYY-MM-DD.md` — Daily log of canonical re-extraction events (never written into `cleaned.txt` or `raw.txt`).

---

## 5. Usage Commands

Run all commands inside `001-Brief-Test-JoonAn30-ingester/`:

```bash
# 1. Restore the exact locked environment on a fresh checkout
pixi install --locked

# 2. Verify all 4 runtimes resolve strictly inside .pixi/envs/default/
pixi run check-env

# 3. Run the full 7-PDF Step 1 pipeline (widened range/cap by default, requires Tier 1)
pixi run test-all

# 4. Run a single PDF via the JoonAn30 CLI contract
bash scripts/extract_pdf_text.sh "papers/gkag1174.pdf" 1-10 400000 > /tmp/sample.txt

# 5. Re-extract a single already-copied PDF (logs to logs/YYYY-MM-DD.md)
pixi run python scripts/run_step1_test.py \
  --files gkag1174.pdf --no-copy --require-tier opendataloader-pdf

# 6. Probe fallback tiers into an isolated verification folder
FORCE_FAIL_EXTRACTORS=opendataloader-pdf \
  METADATA_OUT=out/verify/fallback_meta.json \
  bash scripts/extract_pdf_text.sh "papers/s41467-026-68733-5.pdf" 1-12 400000 > /dev/null

# 7. Probe truncation/partial-range guard (exits 1 unless --allow-partial is passed)
pixi run python scripts/run_step1_test.py \
  --files cr4c00567.pdf --out-dir out/verify/probe \
  --no-widen --char-cap 10000 --allow-partial --no-copy
```

---

## 6. Adversarial Review Refinements Incorporated

Before implementation, `claude-opus-5-5-high` conducted an adversarial review of Rev 1 of the plan (15 findings: 13 accepted, 2 rejected).

### Accepted Hardening Changes

1. **Prevent silent Tier-1 fallback**: Added V1 Tier-1 smoke check, per-tier attempt error traces, dynamic `text_extractor` generation from the winning tier, and `--require-tier opendataloader-pdf` in V3.
2. **Prevent silent truncation**: Added `complete: bool` (`not truncated and start == 1 and end == total_pages`) to `provenance.yaml`, made range/cap widening the default, and enforced non-zero exit when `complete=false` unless `--allow-partial` is explicit.
3. **Prevent orphan JVM processes**: Isolated Tier 1 and Tier 2 in dedicated process groups (`start_new_session=True`) with `os.killpg(..., SIGKILL)` on timeout.
4. **Prevent scientific text corruption during bounded cleaning**:
   - `linebreak_hyphenation` checks whether the unhyphenated joined word exists elsewhere in the document; if yes it de-hyphenates (`biosyn-\nthetic` -> `biosynthetic`), otherwise it preserves the hyphen (`non-\ncoding` -> `non-coding`, `cis-\nregulatory` -> `cis-regulatory`).
   - `page_furniture` and `running_headers` operate on the `\f` page-boundary map (first/last 2 lines per page only) before `\f` replacement, and skip bare-number/header deletion on `opendataloader-pdf` output where `include_header_footer=False` applies natively.
5. **Enforce write and verification isolation**: Redirected `TMPDIR` and `java.io.tmpdir` to `.tmp/`; isolated V4/V5 outputs under `out/verify/`; enforced `--no-copy` to require an existing SHA-verified copy inside `papers/` and fail on basename SHA collisions; added `pdftotext -enc UTF-8` and explicit UTF-8 file I/O.

### Rejected Recommendations

- **Fallback discovery to system Python/Java**: Rejected because the user explicitly forbade macOS/system runtime usage outside `.pixi/envs/default/`.
- **Drop `requirements.txt` export**: Rejected because the user explicitly requested a `uv pip freeze` snapshot; retained alongside authoritative `pixi.lock`.

---

## 7. Empirical Results (2026-12-14)

### 7.1 Full 7-PDF Canonical Run (V3: 221 Pages Total, ~16s Wall Time)

All 7 PDFs succeeded on Tier 1 (`opendataloader-pdf-2.6.0`) with `complete=True` and `truncated=False`:

| PDF | Pages | Range | Time (s) | Raw Chars | Cleaned Chars | PF / RH / Hyph / EPT | Status |
|---|---:|---|---:|---:|---:|---|---|
| `2025__Nat-Genet__Pangenome-Graphs-Review__...pdf` | 14 | `1-14` | 2.73 | 83,753 | 83,071 | 3 / 0 / 0 / 22 | `PASS` |
| `2026.11.19.767919v1.full.pdf` | 33 | `1-33` | 0.64 | 50,577 | 50,577 | 0 / 0 / 0 / 0 | `PASS` |
| `cr4c00567.pdf` | 118 | `1-118` | 4.08 | 595,649 | 595,385 | 0 / 0 / 0 / 12 | `PASS` |
| `gkag1174.pdf` | 10 | `1-10` | 3.24 | 55,132 | 55,098 | 0 / 0 / 0 / 3 | `PASS` |
| `gkag1174_supplemental_file.pdf` | 10 | `1-10` | 0.99 | 17,524 | 17,524 | 0 / 0 / 0 / 0 | `PASS` |
| `s41467-026-68733-5.pdf` | 12 | `1-12` | 1.40 | 73,153 | 72,701 | 0 / 0 / 0 / 8 | `PASS` |
| `s41592-025-02816-x.pdf` | 24 | `1-24` | 1.97 | 66,874 | 65,180 | 0 / 0 / 0 / 11 | `PASS` |

Full runtime audit and deterministic excerpts are recorded in [out/test_report.md](out/test_report.md).

### 7.2 Verification Summary (V0–V7)

| Check | Outcome | Evidence |
|---|---|---|
| **V0 / V7** Inbox immutability & Git boundary | **PASS** | Exact pre/post diff confirmed all 7 inbox files kept identical filename, size, `mtime_ns`, and SHA-256 (0 added/modified/deleted). `papers/` holds 7 regular PDFs (0 symlinks). `git status --short` shows 0 modifications outside `001-Brief-Test-JoonAn30-ingester/`. |
| **V1** Runtime containment & smoke test | **PASS** | `python`, `java`, `pdfinfo`, and `pdftotext` all resolved inside `.pixi/envs/default/`; 1-page smoke test succeeded in `4.16s`. |
| **V2** Dependency lockfiles | **PASS** | `pixi.toml`, `pixi.lock`, and `requirements.txt` present and consistent. |
| **V3** 7-PDF canonical run | **PASS** | 7/7 `opendataloader-pdf-2.6.0`, `complete=True`, exit code `0`. |
| **V4** Isolated 3-tier fallback | **PASS** | On `gkag1174.pdf` (13 MB vector-heavy PDF), forced Tier-1 skip triggered an authentic `pypdf 7.3.1` `LimitReachedError` and automatic Tier-3 recovery via `pdftotext-26.12.0` (`0.86s`). On `s41467-026-68733-5.pdf`, Tier-2 `pypdf-7.3.1` (`1.14s`) and Tier-3 `pdftotext-26.12.0` (`0.18s`) both succeeded with page-boundary cleaning verified. |
| **V5** Truncation & partial-range guard | **PASS** | `cr4c00567.pdf` `1-25 / 10000` emitted partial-coverage and truncation warnings, set `complete=False`, and exited `1` when `--allow-partial` was omitted. |
| **V6** Canonical re-extraction log | **PASS** | Re-extracting `gkag1174.pdf` updated `out/gkag1174/provenance.yaml`, appended an entry to [logs/2026-12-14.md](logs/2026-12-14.md), and left `out/gkag1174/cleaned.txt` unpolluted. |

### 7.3 Key Empirical Observations

1. **Speed and scalability of `opendataloader-pdf` on Zulu OpenJDK 21**: All 221 pages completed in ~16 seconds wall time, including the 118-page Chemical Reviews paper (`cr4c00567.pdf`) in `4.08s`.
2. **Real-world justification for 3-tier fallback**: `pypdf 7.3.1` failed on `gkag1174.pdf` with `LimitReachedError: Reached maximum number of tokens per stream`, proving the practical value of keeping `pdftotext` as Tier-3 fallback.
3. **Real-world justification for widening caps**: `cr4c00567.pdf` produced `595,649` characters; a fixed `400,000` cap would have dropped ~33% (`195,649` chars) of the document.
4. **Empty pseudo-table artifact prevalence**: `opendataloader-pdf` converted figure vector grids into empty markdown pipe tables (up to 40 columns wide) across 5 of 7 papers; the bounded cleaner removed **56 empty pseudo-tables** (e.g., `1,694` chars across 11 blocks in `s41592-025-02816-x.pdf`) with zero body text deleted.
5. **Corpus-aware hyphenation guard on fallback text**: On `s41467-026-68733-5.pdf` (`pypdf`), `82` soft line-break hyphens were joined while `55` compound hyphens were preserved intact.
6. **Preprint line-number quirk**: In `2026.11.19.767919v1.full.pdf` (bioRxiv preprint with margin line numbers), `opendataloader-pdf` emitted numbered margin lines as markdown list items (`- 1 ...`, `- 2 ...`). This was intentionally left untouched under the current 4-rule bounded contract.

---

## 8. Potential Next Steps (Not Yet Executed)

- Inspect [out/test_report.md](out/test_report.md) and full `cleaned.txt` files to evaluate whether `opendataloader-pdf` quality justifies carrying an OpenJDK runtime into the main `Paper-EaTER-PANnel` project.
- Optionally benchmark `PyMuPDF` (`fitz`) on the same 7 PDFs if gene/BGC entity-relation extraction becomes a target workflow.
- Decide whether preprint margin line-number stripping should be added as an explicit rule to the bounded cleaning contract.
