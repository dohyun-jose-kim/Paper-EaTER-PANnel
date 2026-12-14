#!/usr/bin/env python3
"""3-tier PDF text extraction worker (opendataloader-pdf -> pypdf -> pdftotext).

Runs strictly inside 001-Brief-Test-JoonAn30-ingester/.pixi/envs/default with
process-group timeouts, .tmp/ write containment, explicit truncation detection,
and structured METADATA_OUT reporting.
"""

from __future__ import annotations

import importlib.metadata
import json
import os
import re
import shutil
import signal
import subprocess
import sys
import time
import uuid
from pathlib import Path
from typing import Any


BASE_DIR = Path(__file__).resolve().parent.parent
TMP_ROOT = BASE_DIR / ".tmp"
PIXI_ENV = BASE_DIR / ".pixi" / "envs" / "default"


def log_err(msg: str) -> None:
    print(msg, file=sys.stderr, flush=True)


def run_process_group(
    cmd: list[str],
    *,
    timeout_sec: float,
    cwd: Path | None = None,
    env: dict[str, str] | None = None,
) -> tuple[int, bytes, bytes]:
    """Run cmd in its own process group and SIGKILL the entire group on timeout."""
    proc = subprocess.Popen(
        cmd,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        cwd=str(cwd) if cwd else None,
        env=env,
        start_new_session=True,
    )
    try:
        stdout_b, stderr_b = proc.communicate(timeout=timeout_sec)
        return proc.returncode, stdout_b, stderr_b
    except subprocess.TimeoutExpired as exc:
        try:
            os.killpg(proc.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        try:
            proc.communicate(timeout=5)
        except Exception:
            pass
        raise TimeoutError(f"Command timed out after {timeout_sec:.1f}s: {cmd[0]}") from exc


def inspect_page_count(pdf_path: Path, pdfinfo_bin: str | None) -> int:
    if pdfinfo_bin:
        try:
            rc, out_b, _ = run_process_group([pdfinfo_bin, str(pdf_path)], timeout_sec=30.0)
            if rc == 0:
                m = re.search(r"^Pages:\s+(\d+)\s*$", out_b.decode("utf-8", errors="replace"), re.MULTILINE)
                if m:
                    return int(m.group(1))
        except Exception as exc:
            log_err(f"WARN: pdfinfo failed ({exc}); falling back to pypdf page count")

    import pypdf  # local import to keep startup clean

    reader = pypdf.PdfReader(str(pdf_path))
    return len(reader.pages)


def parse_page_range(range_spec: str, total_pages: int) -> tuple[int, int, str]:
    spec = range_spec.strip().lower()
    if total_pages <= 0:
        raise ValueError(f"Invalid total_pages={total_pages}")
    if spec == "all":
        return 1, total_pages, f"1-{total_pages}"
    if re.fullmatch(r"\d+", spec):
        p = int(spec)
        if p < 1 or p > total_pages:
            raise ValueError(f"Page {p} out of bounds for {total_pages}-page PDF")
        return p, p, f"{p}-{p}"
    m = re.fullmatch(r"(\d+)\s*-\s*(\d+)", spec)
    if not m:
        raise ValueError(f"Invalid page_range '{range_spec}'. Expected 'all', 'N', or 'start-end'.")
    start = int(m.group(1))
    end = min(int(m.group(2)), total_pages)
    if start < 1 or start > end:
        raise ValueError(f"Invalid page_range '{range_spec}' for {total_pages}-page PDF (clamped {start}-{end}).")
    return start, end, f"{start}-{end}"


def get_pdftotext_version(pdftotext_bin: str) -> str:
    try:
        _, out_b, err_b = run_process_group([pdftotext_bin, "-v"], timeout_sec=10.0)
        combined = (out_b + b"\n" + err_b).decode("utf-8", errors="replace")
        m = re.search(r"pdftotext\s+version\s+([0-9A-Za-z._-]+)", combined, re.IGNORECASE)
        if m:
            return m.group(1)
    except Exception:
        pass
    return "unknown"


def extract_with_opendataloader(
    pdf_path: Path,
    effective_range: str,
    odl_format: str,
    timeout_sec: float,
    java_bin: str | None,
) -> tuple[str, str]:
    if not java_bin or not Path(java_bin).exists():
        raise RuntimeError("No working java executable discovered for opendataloader-pdf")

    version = importlib.metadata.version("opendataloader-pdf")
    work_dir = TMP_ROOT / "odl" / uuid.uuid4().hex
    work_dir.mkdir(parents=True, exist_ok=True)
    out_file = work_dir / "extracted.txt"

    child_code = (
        "import sys, pathlib, opendataloader_pdf\n"
        "pdf_path, fmt, pages, out_file, timeout_s = sys.argv[1:6]\n"
        "text = opendataloader_pdf.convert(\n"
        "    input_path=pdf_path,\n"
        "    format=fmt,\n"
        "    pages=pages,\n"
        "    image_output='off',\n"
        "    include_header_footer=False,\n"
        "    quiet=True,\n"
        "    to_stdout=True,\n"
        "    timeout=float(timeout_s),\n"
        ")\n"
        "pathlib.Path(out_file).write_text(text or '', encoding='utf-8')\n"
    )

    env = os.environ.copy()
    env["TMPDIR"] = str(TMP_ROOT)
    java_tmp_flag = f"-Djava.io.tmpdir={TMP_ROOT}"
    if java_tmp_flag not in env.get("JAVA_TOOL_OPTIONS", ""):
        env["JAVA_TOOL_OPTIONS"] = f"{java_tmp_flag} {env.get('JAVA_TOOL_OPTIONS', '')}".strip()

    try:
        rc, out_b, err_b = run_process_group(
            [
                sys.executable,
                "-c",
                child_code,
                str(pdf_path),
                odl_format,
                effective_range,
                str(out_file),
                str(timeout_sec),
            ],
            timeout_sec=timeout_sec + 10.0,
            cwd=work_dir,
            env=env,
        )
        if rc != 0:
            err_tail = err_b.decode("utf-8", errors="replace").strip()[-800:]
            out_tail = out_b.decode("utf-8", errors="replace").strip()[-400:]
            raise RuntimeError(f"opendataloader-pdf child exited {rc}: {err_tail or out_tail}")
        if not out_file.exists():
            raise RuntimeError("opendataloader-pdf produced no output file")
        text = out_file.read_text(encoding="utf-8")
        if not text.strip():
            raise RuntimeError("opendataloader-pdf returned empty output")
        return text, f"opendataloader-pdf-{version}"
    finally:
        shutil.rmtree(work_dir, ignore_errors=True)


def extract_with_pypdf(
    pdf_path: Path,
    start_page: int,
    end_page: int,
    timeout_sec: float,
) -> tuple[str, str]:
    version = importlib.metadata.version("pypdf")
    work_dir = TMP_ROOT / "pypdf" / uuid.uuid4().hex
    work_dir.mkdir(parents=True, exist_ok=True)
    out_file = work_dir / "extracted.txt"

    # Join pages with form-feed (\f) so clean_text.py has an exact page-boundary map.
    child_code = (
        "import sys, pathlib, pypdf\n"
        "pdf_path, start_s, end_s, out_file = sys.argv[1:5]\n"
        "reader = pypdf.PdfReader(pdf_path)\n"
        "pages = [p.extract_text() or '' for p in reader.pages[int(start_s)-1:int(end_s)]]\n"
        "pathlib.Path(out_file).write_text('\\f'.join(pages), encoding='utf-8')\n"
    )

    try:
        rc, _, err_b = run_process_group(
            [sys.executable, "-c", child_code, str(pdf_path), str(start_page), str(end_page), str(out_file)],
            timeout_sec=timeout_sec,
            cwd=work_dir,
        )
        if rc != 0:
            err_tail = err_b.decode("utf-8", errors="replace").strip()[-800:]
            raise RuntimeError(f"pypdf child exited {rc}: {err_tail}")
        text = out_file.read_text(encoding="utf-8")
        if not text.strip():
            raise RuntimeError("pypdf returned empty output")
        return text, f"pypdf-{version}"
    finally:
        shutil.rmtree(work_dir, ignore_errors=True)


def extract_with_pdftotext(
    pdf_path: Path,
    start_page: int,
    end_page: int,
    timeout_sec: float,
    pdftotext_bin: str | None,
) -> tuple[str, str]:
    if not pdftotext_bin or not Path(pdftotext_bin).exists():
        raise RuntimeError("pdftotext executable not found")
    version = get_pdftotext_version(pdftotext_bin)
    rc, out_b, err_b = run_process_group(
        [pdftotext_bin, "-enc", "UTF-8", "-f", str(start_page), "-l", str(end_page), str(pdf_path), "-"],
        timeout_sec=timeout_sec,
    )
    if rc != 0:
        err_tail = err_b.decode("utf-8", errors="replace").strip()[-800:]
        raise RuntimeError(f"pdftotext exited {rc}: {err_tail}")
    text = out_b.decode("utf-8", errors="replace")
    if not text.strip():
        raise RuntimeError("pdftotext returned empty output")
    return text, f"pdftotext-{version}"


def main() -> int:
    sys.stdout.reconfigure(encoding="utf-8")
    sys.stderr.reconfigure(encoding="utf-8")

    if len(sys.argv) != 4:
        log_err("Usage: extract_worker.py <pdf_path> <page_range> <char_cap>")
        return 1

    pdf_path = Path(sys.argv[1]).resolve()
    requested_range = sys.argv[2]
    try:
        char_cap = int(sys.argv[3])
        if char_cap <= 0:
            raise ValueError("char_cap must be positive")
    except ValueError as exc:
        log_err(f"ERROR: invalid char_cap '{sys.argv[3]}': {exc}")
        return 1

    if not pdf_path.is_file():
        log_err(f"ERROR: PDF file not found: {pdf_path}")
        return 1

    timeout_sec = float(os.environ.get("EXTRACT_TIMEOUT_SEC", "180"))
    odl_format = os.environ.get("ODL_FORMAT", "markdown").strip().lower()
    if odl_format not in {"markdown", "text"}:
        log_err(f"ERROR: invalid ODL_FORMAT '{odl_format}' (must be 'markdown' or 'text')")
        return 1

    force_fail = {
        item.strip().lower()
        for item in os.environ.get("FORCE_FAIL_EXTRACTORS", "").split(",")
        if item.strip()
    }
    metadata_out = os.environ.get("METADATA_OUT", "").strip()

    TMP_ROOT.mkdir(parents=True, exist_ok=True)

    resolved_bins = {
        "python": sys.executable,
        "java": shutil.which("java"),
        "pdfinfo": shutil.which("pdfinfo"),
        "pdftotext": shutil.which("pdftotext"),
    }

    try:
        total_pages = inspect_page_count(pdf_path, resolved_bins["pdfinfo"])
        start_page, end_page, effective_range = parse_page_range(requested_range, total_pages)
    except Exception as exc:
        log_err(f"ERROR: page inspection/range parsing failed: {exc}")
        return 1

    partial_coverage = (start_page > 1) or (end_page < total_pages)
    if partial_coverage:
        log_err(
            f"WARNING: requested range '{requested_range}' (effective '{effective_range}') "
            f"covers {end_page - start_page + 1} of {total_pages} pages."
        )

    attempts: list[dict[str, Any]] = []
    extracted_text: str | None = None
    winning_tier: str | None = None
    text_extractor: str | None = None

    overall_t0 = time.monotonic()

    tiers = [
        ("opendataloader-pdf", lambda: extract_with_opendataloader(pdf_path, effective_range, odl_format, timeout_sec, resolved_bins["java"])),
        ("pypdf", lambda: extract_with_pypdf(pdf_path, start_page, end_page, timeout_sec)),
        ("pdftotext", lambda: extract_with_pdftotext(pdf_path, start_page, end_page, timeout_sec, resolved_bins["pdftotext"])),
    ]

    for tier_name, runner in tiers:
        t0 = time.monotonic()
        if tier_name in force_fail:
            elapsed = round(time.monotonic() - t0, 3)
            err_msg = f"forced failure via FORCE_FAIL_EXTRACTORS={tier_name}"
            attempts.append({"tier": tier_name, "status": "forced_fail", "elapsed_sec": elapsed, "error": err_msg})
            log_err(f"INFO: skipping tier '{tier_name}' ({err_msg})")
            continue
        try:
            text, extractor_label = runner()
            elapsed = round(time.monotonic() - t0, 3)
            attempts.append({"tier": tier_name, "status": "ok", "elapsed_sec": elapsed, "error": ""})
            extracted_text = text
            winning_tier = tier_name
            text_extractor = extractor_label
            log_err(f"INFO: tier '{tier_name}' succeeded ({extractor_label}) in {elapsed:.2f}s")
            break
        except Exception as exc:
            elapsed = round(time.monotonic() - t0, 3)
            err_msg = str(exc)
            attempts.append({"tier": tier_name, "status": "failed", "elapsed_sec": elapsed, "error": err_msg})
            log_err(f"WARN: tier '{tier_name}' failed in {elapsed:.2f}s: {err_msg}")

    overall_elapsed = round(time.monotonic() - overall_t0, 3)

    if extracted_text is None or winning_tier is None or text_extractor is None:
        if metadata_out:
            meta_path = Path(metadata_out)
            meta_path.parent.mkdir(parents=True, exist_ok=True)
            meta_path.write_text(
                json.dumps(
                    {
                        "pdf_path": str(pdf_path),
                        "total_pages": total_pages,
                        "requested_page_range": requested_range,
                        "effective_page_range": effective_range,
                        "partial_page_coverage": partial_coverage,
                        "char_cap": char_cap,
                        "winning_tier": None,
                        "text_extractor": None,
                        "complete": False,
                        "elapsed_sec": overall_elapsed,
                        "resolved_bins": resolved_bins,
                        "attempts": attempts,
                    },
                    indent=2,
                    ensure_ascii=False,
                ),
                encoding="utf-8",
            )
        log_err("ERROR: all 3 extraction tiers failed.")
        return 1

    raw_chars = len(extracted_text)
    truncated = raw_chars > char_cap
    emitted_text = extracted_text[:char_cap] if truncated else extracted_text
    emitted_chars = len(emitted_text)
    complete = (not truncated) and (not partial_coverage)

    if truncated:
        log_err(
            f"WARNING: output truncated from {raw_chars} to {char_cap} chars "
            f"(dropped {raw_chars - char_cap} chars; widen char_cap for full text)."
        )

    if metadata_out:
        meta = {
            "pdf_path": str(pdf_path),
            "total_pages": total_pages,
            "requested_page_range": requested_range,
            "effective_page_range": effective_range,
            "partial_page_coverage": partial_coverage,
            "char_cap": char_cap,
            "raw_chars": raw_chars,
            "emitted_chars": emitted_chars,
            "truncated": truncated,
            "complete": complete,
            "winning_tier": winning_tier,
            "text_extractor": text_extractor,
            "odl_format": odl_format if winning_tier == "opendataloader-pdf" else None,
            "elapsed_sec": overall_elapsed,
            "resolved_bins": resolved_bins,
            "attempts": attempts,
        }
        meta_path = Path(metadata_out)
        meta_path.parent.mkdir(parents=True, exist_ok=True)
        meta_path.write_text(json.dumps(meta, indent=2, ensure_ascii=False), encoding="utf-8")

    sys.stdout.write(emitted_text)
    sys.stdout.flush()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
