#!/usr/bin/env python3
"""Bounded 4-rule text cleaner for Step 1 PDF extraction.

Removes ONLY the four explicitly allowlisted artifact classes and nothing else:
  1. page_furniture
  2. running_headers
  3. linebreak_hyphenation
  4. empty_pseudo_tables

Emits cleaned UTF-8 text and a structured cleaning_audit.json report.
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from collections import defaultdict
from pathlib import Path
from typing import Any


BARE_PAGE_NUM_RE = re.compile(r"^\s*\d{1,4}\s*$")
EXPLICIT_PAGE_MARKER_RE = re.compile(
    r"^\s*(?:Page\s+\d+(?:\s+of\s+\d+)?|\|\s*\d{1,4}\s*\|)\s*$",
    re.IGNORECASE,
)
HYPHEN_WRAP_RE = re.compile(r"([A-Za-z]{2,})-\n([a-z]{2,})")
PIPE_ROW_RE = re.compile(r"^\s*\|.*\|\s*$")
PIPE_SEP_RE = re.compile(r"^\s*\|[\s:\-\|]+\|\s*$")
ALNUM_RE = re.compile(r"[A-Za-z0-9]")

PROTECTED_HEADINGS = {
    "abstract",
    "introduction",
    "background",
    "methods",
    "materials and methods",
    "results",
    "results and discussion",
    "discussion",
    "conclusions",
    "conclusion",
    "references",
    "acknowledgments",
    "acknowledgements",
    "supplementary material",
    "supplementary information",
    "data availability",
    "code availability",
    "funding",
    "author contributions",
    "competing interests",
    "ethics statement",
}

PROTECTED_PREFIXES = ("#", "- ", "* ", "|", "figure", "fig.", "table", "supplementary")
MAX_SAMPLES = 15


def _boundary_line_indices(lines: list[str], edge_count: int = 2) -> set[int]:
    non_empty = [i for i, line in enumerate(lines) if line.strip()]
    if not non_empty:
        return set()
    return set(non_empty[:edge_count]) | set(non_empty[-edge_count:])


def _is_header_candidate(stripped: str) -> bool:
    if not (10 <= len(stripped) <= 120):
        return False
    low = stripped.lower()
    if low in PROTECTED_HEADINGS:
        return False
    for prefix in PROTECTED_PREFIXES:
        if low.startswith(prefix):
            return False
    return True


def clean_text_bounded(raw_text: str, extractor_tier: str) -> tuple[str, dict[str, Any]]:
    """Apply only the 4 allowlisted cleaning rules and return (cleaned_text, audit)."""
    chars_before = len(raw_text)
    normalized = raw_text.replace("\r\n", "\n").replace("\r", "\n")

    pf_count = 0
    pf_samples: list[str] = []
    rh_count = 0
    rh_samples: list[str] = []
    rh_skipped_reason: str | None = None
    pf_note: str | None = None

    is_odl = extractor_tier == "opendataloader-pdf"
    has_form_feed = "\f" in normalized

    if has_form_feed and not is_odl:
        # Page-mapped processing (pypdf / pdftotext): restrict furniture & header rules to page boundaries.
        pages_lines = [page.split("\n") for page in normalized.split("\f")]

        # Pass 1: collect repeated boundary lines across distinct pages for running_headers.
        candidate_pages: dict[str, set[int]] = defaultdict(set)
        page_boundaries: list[set[int]] = []
        for p_idx, lines in enumerate(pages_lines):
            b_idx = _boundary_line_indices(lines, edge_count=2)
            page_boundaries.append(b_idx)
            for l_idx in b_idx:
                stripped = lines[l_idx].strip()
                if _is_header_candidate(stripped):
                    candidate_pages[stripped].add(p_idx)

        running_header_set = {
            line_text for line_text, p_set in candidate_pages.items() if len(p_set) >= 3
        }

        cleaned_pages: list[str] = []
        for p_idx, lines in enumerate(pages_lines):
            b_idx = page_boundaries[p_idx]
            kept: list[str] = []
            for l_idx, line in enumerate(lines):
                stripped = line.strip()
                if l_idx in b_idx and stripped:
                    if BARE_PAGE_NUM_RE.match(line) or EXPLICIT_PAGE_MARKER_RE.match(line):
                        pf_count += 1
                        if len(pf_samples) < MAX_SAMPLES:
                            pf_samples.append(f"p{p_idx + 1}: {stripped}")
                        continue
                    if stripped in running_header_set:
                        rh_count += 1
                        if len(rh_samples) < MAX_SAMPLES:
                            rh_samples.append(f"p{p_idx + 1}: {stripped}")
                        continue
                kept.append(line)
            cleaned_pages.append("\n".join(kept))

        text = "\n\n".join(cleaned_pages)
    else:
        # ODL output (include_header_footer=False) or single-page text without \f:
        # Never strip bare numeric lines or unmapped repeated lines to prevent body data loss.
        if is_odl:
            pf_note = "bare-number rule skipped for opendataloader-pdf; explicit Page N / | N | markers only"
            rh_skipped_reason = "skipped for opendataloader-pdf (include_header_footer=False applied natively)"
        else:
            pf_note = "no form-feed page map; explicit Page N / | N | markers only"
            rh_skipped_reason = "skipped (fewer than 3 page boundaries / no form-feed page map)"

        kept_lines: list[str] = []
        for line in normalized.replace("\f", "\n\n").split("\n"):
            if EXPLICIT_PAGE_MARKER_RE.match(line):
                pf_count += 1
                if len(pf_samples) < MAX_SAMPLES:
                    pf_samples.append(line.strip())
                continue
            kept_lines.append(line)
        text = "\n".join(kept_lines)

    # Rule 3: linebreak_hyphenation with document-corpus lookup to protect intentional hyphens.
    doc_words = {m.group(0).lower() for m in re.finditer(r"\b[A-Za-z]{4,}\b", text)}
    hyph_joined_no_hyphen = 0
    hyph_joined_keep_hyphen = 0
    hyph_no_hyphen_samples: list[str] = []
    hyph_keep_hyphen_samples: list[str] = []

    def _replace_hyphen_wrap(match: re.Match[str]) -> str:
        nonlocal hyph_joined_no_hyphen, hyph_joined_keep_hyphen
        left, right = match.group(1), match.group(2)
        candidate = f"{left}{right}"
        if candidate.lower() in doc_words:
            hyph_joined_no_hyphen += 1
            if len(hyph_no_hyphen_samples) < MAX_SAMPLES:
                hyph_no_hyphen_samples.append(f"{left}-\\n{right} -> {candidate}")
            return candidate
        preserved = f"{left}-{right}"
        hyph_joined_keep_hyphen += 1
        if len(hyph_keep_hyphen_samples) < MAX_SAMPLES:
            hyph_keep_hyphen_samples.append(f"{left}-\\n{right} -> {preserved}")
        return preserved

    text = HYPHEN_WRAP_RE.sub(_replace_hyphen_wrap, text)

    # Rule 4: empty_pseudo_tables (markdown pipe-table blocks with zero alphanumeric cell content).
    ept_count = 0
    ept_samples: list[str] = []
    lines = text.split("\n")
    out_lines: list[str] = []
    i = 0
    n = len(lines)
    while i < n:
        if PIPE_ROW_RE.match(lines[i]):
            j = i
            while j < n and PIPE_ROW_RE.match(lines[j]):
                j += 1
            block = lines[i:j]
            has_sep = any(PIPE_SEP_RE.match(b) for b in block)
            if len(block) >= 2 and has_sep:
                non_sep_rows = [b for b in block if not PIPE_SEP_RE.match(b)]
                has_content = any(ALNUM_RE.search(row) for row in non_sep_rows)
                if not has_content:
                    ept_count += 1
                    if len(ept_samples) < MAX_SAMPLES:
                        ept_samples.append("\n".join(block[:4]))
                    i = j
                    continue
            out_lines.extend(block)
            i = j
        else:
            out_lines.append(lines[i])
            i += 1

    cleaned = "\n".join(out_lines)
    chars_after = len(cleaned)

    audit: dict[str, Any] = {
        "extractor_tier": extractor_tier,
        "has_page_boundary_map": bool(has_form_feed and not is_odl),
        "chars_before": chars_before,
        "chars_after": chars_after,
        "chars_removed": chars_before - chars_after,
        "rules": {
            "page_furniture": {
                "count": pf_count,
                "samples": pf_samples,
                "note": pf_note,
            },
            "running_headers": {
                "count": rh_count,
                "samples": rh_samples,
                "skipped_reason": rh_skipped_reason,
            },
            "linebreak_hyphenation": {
                "count": hyph_joined_no_hyphen + hyph_joined_keep_hyphen,
                "joined_without_hyphen": hyph_joined_no_hyphen,
                "joined_keeping_hyphen": hyph_joined_keep_hyphen,
                "samples_without_hyphen": hyph_no_hyphen_samples,
                "samples_keeping_hyphen": hyph_keep_hyphen_samples,
            },
            "empty_pseudo_tables": {
                "count": ept_count,
                "samples": ept_samples,
            },
        },
    }
    return cleaned, audit


def main() -> int:
    parser = argparse.ArgumentParser(description="Apply bounded 4-rule text cleaning contract.")
    parser.add_argument("--input", required=True, help="Path to raw extracted UTF-8 text file")
    parser.add_argument("--output", required=True, help="Path to write cleaned UTF-8 text file")
    parser.add_argument("--audit", required=True, help="Path to write cleaning_audit.json")
    parser.add_argument(
        "--extractor-tier",
        required=True,
        choices=["opendataloader-pdf", "pypdf", "pdftotext"],
        help="Winning extractor tier so page-boundary rules apply safely",
    )
    args = parser.parse_args()

    in_path = Path(args.input)
    out_path = Path(args.output)
    audit_path = Path(args.audit)

    raw_text = in_path.read_text(encoding="utf-8")
    cleaned, audit = clean_text_bounded(raw_text, args.extractor_tier)

    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text(cleaned, encoding="utf-8")

    audit_path.parent.mkdir(parents=True, exist_ok=True)
    audit_path.write_text(json.dumps(audit, indent=2, ensure_ascii=False), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
