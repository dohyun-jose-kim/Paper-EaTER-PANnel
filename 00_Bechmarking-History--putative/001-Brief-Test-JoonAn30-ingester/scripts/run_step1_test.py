#!/usr/bin/env python3
"""End-to-end Step 1 PDF ingestion harness for 001-Brief-Test-JoonAn30-ingester.

Enforces:
- Strictly read-only access to testdata/local/inbox
- Copy (never symlink) into papers/ with SHA-256 and basename collision checks
- Page count inspection via .pixi pdfinfo
- 3-tier extraction via scripts/extract_pdf_text.sh
- Bounded 4-rule cleaning via scripts/clean_text.py
- Mandatory provenance YAML + canonical re-extraction daily log (logs/YYYY-MM-DD.md)
- Deterministic out/test_report.md generation with runtime audit & excerpts
"""

from __future__ import annotations

import argparse
import datetime as dt
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path
from typing import Any

import yaml

SCRIPT_DIR = Path(__file__).resolve().parent
BASE_DIR = SCRIPT_DIR.parent
PIXI_ENV = BASE_DIR / ".pixi" / "envs" / "default"
PAPERS_DIR = BASE_DIR / "papers"
CANONICAL_OUT_DIR = BASE_DIR / "out"
LOGS_DIR = BASE_DIR / "logs"

sys.path.insert(0, str(SCRIPT_DIR))
from clean_text import clean_text_bounded  # noqa: E402


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as fh:
        for chunk in iter(lambda: fh.read(1024 * 1024), b""):
            h.update(chunk)
    return h.hexdigest()


def inspect_pages_pdfinfo(pdf_path: Path) -> int:
    pdfinfo_bin = PIXI_ENV / "bin" / "pdfinfo"
    if not pdfinfo_bin.is_file():
        raise RuntimeError(f"Expected pixi pdfinfo at {pdfinfo_bin}")
    res = subprocess.run(
        [str(pdfinfo_bin), str(pdf_path)],
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        timeout=30,
        check=True,
    )
    m = re.search(r"^Pages:\s+(\d+)\s*$", res.stdout, re.MULTILINE)
    if not m:
        raise RuntimeError(f"Could not parse Pages from pdfinfo output for {pdf_path.name}")
    return int(m.group(1))


def ensure_paper_copy(src: Path, papers_dir: Path, no_copy: bool) -> tuple[Path, str, str]:
    """Return (dest_path, sha256, copy_action). Never allows symlinks or external pdf_path."""
    papers_dir.mkdir(parents=True, exist_ok=True)
    src_sha = sha256_file(src)
    dest = papers_dir / src.name

    if no_copy:
        if not dest.exists():
            raise RuntimeError(
                f"--no-copy rejected: {dest} does not exist inside papers/. "
                "Step 1 forbids putting an external inbox path in pdf_path."
            )
        if dest.is_symlink():
            raise RuntimeError(f"Contract violation: {dest} is a symlink.")
        if not dest.resolve().is_relative_to(papers_dir.resolve()):
            raise RuntimeError(f"Contract violation: {dest} resolves outside papers/.")
        dest_sha = sha256_file(dest)
        if dest_sha != src_sha:
            raise RuntimeError(
                f"--no-copy SHA-256 mismatch for {src.name}: inbox={src_sha[:12]} vs papers={dest_sha[:12]}"
            )
        return dest.resolve(), src_sha, "reused_verified"

    if dest.exists() or dest.is_symlink():
        if dest.is_symlink():
            raise RuntimeError(f"Contract violation: existing {dest} is a symlink.")
        dest_sha = sha256_file(dest)
        if dest_sha != src_sha:
            raise RuntimeError(
                f"Basename collision for {src.name}: existing copy SHA {dest_sha[:12]} "
                f"differs from inbox SHA {src_sha[:12]}. Refusing silent overwrite."
            )
        copy_action = "already_copied_verified"
    else:
        shutil.copy2(src, dest)
        if dest.is_symlink():
            raise RuntimeError(f"Contract violation: {dest} became a symlink after copy.")
        dest_sha = sha256_file(dest)
        if dest_sha != src_sha:
            raise RuntimeError(f"Post-copy SHA-256 mismatch for {src.name}")
        copy_action = "copied"

    resolved = dest.resolve()
    if not resolved.is_relative_to(papers_dir.resolve()):
        raise RuntimeError(f"Contract violation: {resolved} is outside {papers_dir.resolve()}")
    if resolved.name != src.name:
        raise RuntimeError(f"Contract violation: pdf_filename mismatch ({resolved.name} != {src.name})")
    return resolved, src_sha, copy_action


def append_reextraction_log(
    log_date: str,
    pdf_filename: str,
    prev_prov: dict[str, Any],
    new_prov: dict[str, Any],
) -> Path:
    LOGS_DIR.mkdir(parents=True, exist_ok=True)
    log_path = LOGS_DIR / f"{log_date}.md"
    now_iso = dt.datetime.now().astimezone().isoformat(timespec="seconds")
    prev_ext = prev_prov.get("text_extractor", "<missing>")
    prev_date = prev_prov.get("text_extracted_date", "<missing>")
    prev_range = (prev_prov.get("extraction_details") or {}).get("effective_page_range", "<unknown>")
    new_ext = new_prov["text_extractor"]
    new_details = new_prov["extraction_details"]

    header_needed = not log_path.exists()
    lines: list[str] = []
    if header_needed:
        lines.append(f"# Daily Extraction Log ({log_date})\n\n")
    lines.append(
        f"- `{now_iso}` **Re-extracted** `{pdf_filename}`: "
        f"extractor `{prev_ext}` ({prev_date}, range `{prev_range}`) -> "
        f"`{new_ext}` (range `{new_details['effective_page_range']}`, "
        f"complete=`{new_details['complete']}`, raw_chars=`{new_details['raw_chars']}`, "
        f"cleaned_chars=`{new_details['cleaned_chars']}`, sha256=`{new_details['pdf_sha256'][:12]}`)\n"
    )
    with log_path.open("a", encoding="utf-8") as fh:
        fh.writelines(lines)
    return log_path


def extract_snippet(text: str, pattern: str, max_chars: int = 500) -> str:
    m = re.search(pattern, text, re.IGNORECASE | re.MULTILINE)
    if not m:
        return "(no match found)"
    start = max(0, m.start())
    snippet = text[start : start + max_chars].strip()
    return snippet.replace("```", "'''")


def build_report(
    out_dir: Path,
    results: list[dict[str, Any]],
    inbox_dir: Path,
) -> Path:
    now_iso = dt.datetime.now().astimezone().isoformat(timespec="seconds")
    lines: list[str] = [
        "# Step 1 PDF Ingestion Test Report",
        "",
        f"- Generated: `{now_iso}`",
        f"- Inbox (read-only): `{inbox_dir.resolve()}`",
        f"- Output directory: `{out_dir.resolve()}`",
        f"- Total PDFs processed: `{len(results)}`",
        "",
        "## 1. Resolved Runtime Path Audit",
        "",
    ]

    first_bins = next((r["meta"].get("resolved_bins") for r in results if r.get("meta")), None)
    if first_bins:
        lines.append("| Binary | Resolved Path | Strictly inside `.pixi/envs/default`? |")
        lines.append("|---|---|---|")
        pixi_prefix = str(PIXI_ENV.resolve())
        for name, path_val in first_bins.items():
            inside = bool(path_val and str(Path(path_val).resolve()).startswith(pixi_prefix))
            lines.append(f"| `{name}` | `{path_val}` | `{'YES' if inside else 'NO'}` |")
        lines.append("")

    lines.extend(
        [
            "## 2. Per-PDF Extraction & Cleaning Summary",
            "",
            "| PDF | Pages | Range | Extractor | Complete | Time (s) | Raw Chars | Cleaned Chars | PF / RH / Hyph / EPT | Status |",
            "|---|---:|---|---|---|---:|---:|---:|---|---|",
        ]
    )

    for r in results:
        meta = r.get("meta") or {}
        audit = r.get("audit") or {}
        rules = audit.get("rules") or {}
        pf = (rules.get("page_furniture") or {}).get("count", 0)
        rh = (rules.get("running_headers") or {}).get("count", 0)
        hy = (rules.get("linebreak_hyphenation") or {}).get("count", 0)
        ept = (rules.get("empty_pseudo_tables") or {}).get("count", 0)
        ext = meta.get("text_extractor") or "FAILED"
        if meta.get("winning_tier") and meta.get("winning_tier") != "opendataloader-pdf":
            ext = f"WARN: {ext}"
        lines.append(
            f"| `{r['filename']}` | {meta.get('total_pages', '-')} | `{meta.get('effective_page_range', '-')}` "
            f"| `{ext}` | `{meta.get('complete', False)}` | {meta.get('elapsed_sec', '-')} "
            f"| {meta.get('raw_chars', '-')} | {audit.get('chars_after', '-')} "
            f"| {pf} / {rh} / {hy} / {ept} | `{r['status']}` |"
        )

    lines.extend(["", "## 3. Deterministic Qualitative Excerpts (Manual Inspection)", ""])
    for r in results:
        cleaned_path = r.get("cleaned_path")
        lines.append(f"### `{r['filename']}`")
        if not cleaned_path or not Path(cleaned_path).is_file():
            lines.append(f"- Error: `{r.get('error', 'no output')}`\n")
            continue
        text = Path(cleaned_path).read_text(encoding="utf-8")
        opening = text[:750].strip().replace("```", "'''")
        fig_snip = extract_snippet(text, r"(?:^|\n)(?:#+\s*)?(?:Figure|Fig\.?)\s*1\b", max_chars=450)
        ref_snip = extract_snippet(text, r"(?:^|\n)(?:#+\s*)?References\b", max_chars=450)
        audit = r.get("audit") or {}
        hy_rule = (audit.get("rules") or {}).get("linebreak_hyphenation") or {}

        lines.extend(
            [
                f"- Copy action: `{r['copy_action']}` | Re-extracted: `{r['reextracted']}` | "
                f"Hyphenation (no-hyphen / keep-hyphen): `{hy_rule.get('joined_without_hyphen', 0)} / {hy_rule.get('joined_keeping_hyphen', 0)}`",
                "",
                "**Opening prose excerpt:**",
                "```text",
                opening,
                "```",
                "",
                "**Figure 1 caption excerpt:**",
                "```text",
                fig_snip,
                "```",
                "",
                "**References excerpt:**",
                "```text",
                ref_snip,
                "```",
                "",
            ]
        )

    report_path = out_dir / "test_report.md"
    report_path.write_text("\n".join(lines), encoding="utf-8")
    return report_path


def main() -> int:
    parser = argparse.ArgumentParser(description="Run Step 1 PDF ingestion end-to-end testbed.")
    parser.add_argument(
        "--inbox",
        default=os.environ.get("INBOX") or str((BASE_DIR / ".." / ".." / "testdata" / "local" / "inbox").resolve()),
        help="Read-only inbox directory containing exemplary PDFs (or set INBOX env var)",
    )
    parser.add_argument("--files", nargs="*", default=None, help="Optional subset of PDF basenames to process")
    parser.add_argument("--out-dir", default="out", help="Output directory relative to ingester root (default: out)")
    parser.add_argument("--default-range", default="1-25", help="Range used when --no-widen is passed")
    parser.add_argument("--char-cap", type=int, default=400000, help="Default character cap for <=25p PDFs")
    parser.add_argument("--wide-char-cap", type=int, default=2000000, help="Widened character cap for >25p PDFs")
    parser.add_argument("--timeout", type=int, default=180, help="Per-tier extraction timeout in seconds")
    parser.add_argument("--no-widen", action="store_true", help="Disable default range/cap widening")
    parser.add_argument("--allow-partial", action="store_true", help="Do not fail run when complete=false")
    parser.add_argument(
        "--require-tier",
        choices=["opendataloader-pdf", "pypdf", "pdftotext"],
        default=None,
        help="Fail run if winning tier does not match this tier",
    )
    parser.add_argument("--no-copy", action="store_true", help="Reuse existing SHA-verified copy inside papers/")
    args = parser.parse_args()

    inbox_dir = Path(args.inbox).resolve()
    if not inbox_dir.is_dir():
        print(f"ERROR: inbox directory not found: {inbox_dir}", file=sys.stderr)
        return 1

    out_dir = Path(args.out_dir)
    if not out_dir.is_absolute():
        out_dir = (BASE_DIR / out_dir).resolve()
    if not out_dir.is_relative_to(BASE_DIR.resolve()):
        print(f"ERROR: --out-dir must reside strictly inside {BASE_DIR}: {out_dir}", file=sys.stderr)
        return 1
    out_dir.mkdir(parents=True, exist_ok=True)

    is_canonical_out = out_dir.resolve() == CANONICAL_OUT_DIR.resolve()

    if args.files:
        sources = []
        for name in args.files:
            p = (inbox_dir / name).resolve()
            if p.parent != inbox_dir or not p.is_file() or p.suffix.lower() != ".pdf":
                print(f"ERROR: invalid inbox PDF '{name}' in {inbox_dir}", file=sys.stderr)
                return 1
            sources.append(p)
    else:
        sources = sorted(p.resolve() for p in inbox_dir.iterdir() if p.is_file() and p.suffix.lower() == ".pdf")

    if not sources:
        print(f"ERROR: no PDF files found in {inbox_dir}", file=sys.stderr)
        return 1

    today_str = dt.date.today().isoformat()
    extract_script = SCRIPT_DIR / "extract_pdf_text.sh"
    results: list[dict[str, Any]] = []
    any_failure = False

    for src in sources:
        stem = src.stem
        paper_out = out_dir / stem
        paper_out.mkdir(parents=True, exist_ok=True)
        record: dict[str, Any] = {
            "filename": src.name,
            "stem": stem,
            "status": "PASS",
            "reextracted": False,
            "copy_action": "",
        }

        try:
            dest_pdf, pdf_sha, copy_action = ensure_paper_copy(src, PAPERS_DIR, no_copy=args.no_copy)
            record["copy_action"] = copy_action

            total_pages = inspect_pages_pdfinfo(dest_pdf)
            if args.no_widen:
                page_range = args.default_range
                char_cap = args.char_cap
            else:
                page_range = f"1-{total_pages}"
                char_cap = args.wide_char_cap if total_pages > 25 else args.char_cap

            meta_path = paper_out / "extract_meta.json"
            env = os.environ.copy()
            env["EXTRACT_TIMEOUT_SEC"] = str(args.timeout)
            env["METADATA_OUT"] = str(meta_path)

            print(
                f"[{src.name}] pages={total_pages} range={page_range} cap={char_cap} ({copy_action})...",
                flush=True,
            )
            proc = subprocess.run(
                ["bash", str(extract_script), str(dest_pdf), page_range, str(char_cap)],
                capture_output=True,
                text=True,
                encoding="utf-8",
                errors="replace",
                env=env,
            )
            if proc.stderr.strip():
                for line in proc.stderr.strip().splitlines():
                    print(f"  [stderr] {line}", flush=True)

            if proc.returncode != 0:
                raise RuntimeError(f"extract_pdf_text.sh exited {proc.returncode}")

            raw_path = paper_out / "raw.txt"
            raw_path.write_text(proc.stdout, encoding="utf-8")

            meta = json.loads(meta_path.read_text(encoding="utf-8"))
            record["meta"] = meta

            cleaned_text, audit = clean_text_bounded(proc.stdout, meta["winning_tier"])
            cleaned_path = paper_out / "cleaned.txt"
            audit_path = paper_out / "cleaning_audit.json"
            cleaned_path.write_text(cleaned_text, encoding="utf-8")
            audit_path.write_text(json.dumps(audit, indent=2, ensure_ascii=False), encoding="utf-8")
            record["audit"] = audit
            record["cleaned_path"] = str(cleaned_path)

            prov_path = paper_out / "provenance.yaml"
            prev_prov: dict[str, Any] | None = None
            if prov_path.exists():
                prev_prov = yaml.safe_load(prov_path.read_text(encoding="utf-8")) or {}

            provenance = {
                "source_format": "pdf",
                "text_extractor": meta["text_extractor"],
                "text_extracted_date": today_str,
                "pdf_path": str(dest_pdf),
                "pdf_filename": dest_pdf.name,
                "extraction_details": {
                    "winning_tier": meta["winning_tier"],
                    "total_pages": meta["total_pages"],
                    "requested_page_range": meta["requested_page_range"],
                    "effective_page_range": meta["effective_page_range"],
                    "char_cap": meta["char_cap"],
                    "raw_chars": meta["raw_chars"],
                    "cleaned_chars": audit["chars_after"],
                    "truncated": meta["truncated"],
                    "complete": meta["complete"],
                    "elapsed_sec": meta["elapsed_sec"],
                    "pdf_sha256": pdf_sha,
                },
            }
            prov_path.write_text(
                yaml.safe_dump(provenance, sort_keys=False, allow_unicode=True),
                encoding="utf-8",
            )

            if prev_prov is not None and is_canonical_out:
                record["reextracted"] = True
                log_path = append_reextraction_log(today_str, dest_pdf.name, prev_prov, provenance)
                print(f"  [re-extract] logged to {log_path}", flush=True)

            # Enforce strict assertions
            fail_reasons: list[str] = []
            if not meta["complete"] and not args.allow_partial:
                fail_reasons.append(
                    f"incomplete extraction (truncated={meta['truncated']}, range={meta['effective_page_range']}/{meta['total_pages']})"
                )
            if args.require_tier and meta["winning_tier"] != args.require_tier:
                fail_reasons.append(
                    f"tier mismatch (expected {args.require_tier}, got {meta['winning_tier']})"
                )

            if fail_reasons:
                record["status"] = "FAIL: " + "; ".join(fail_reasons)
                any_failure = True
            elif not meta["complete"]:
                record["status"] = "PARTIAL_ALLOWED"

            print(
                f"  -> {meta['text_extractor']} | complete={meta['complete']} | "
                f"{meta['raw_chars']} -> {audit['chars_after']} chars | {meta['elapsed_sec']}s | {record['status']}",
                flush=True,
            )

        except Exception as exc:
            record["status"] = f"ERROR: {exc}"
            record["error"] = str(exc)
            any_failure = True
            print(f"  -> ERROR: {exc}", file=sys.stderr, flush=True)

        results.append(record)

    report_path = build_report(out_dir, results, inbox_dir)
    print(f"\nReport written to: {report_path}", flush=True)
    return 1 if any_failure else 0


if __name__ == "__main__":
    raise SystemExit(main())
