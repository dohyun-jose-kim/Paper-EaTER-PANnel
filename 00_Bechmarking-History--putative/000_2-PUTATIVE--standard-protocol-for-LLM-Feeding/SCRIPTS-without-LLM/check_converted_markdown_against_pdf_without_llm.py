"""Check a converted Markdown file against its source PDF without an LLM (issue #33, protocol v0.1.6).

usage: python3 check_converted_markdown_against_pdf_without_llm.py PAPER.pdf PAPER.md [--text-only-counts]

Checks (each is a proxy with stated limits; see README.md in this folder):
  citations    Numbers printed on the baseline after `ref.`, `refs.`, `reference(s)` must be plain text
               in the Markdown, not `<sup>` (D19). Word heights come from `pdftotext -bbox`.
  identifiers  Version numbers (three or more numeric parts) and DOIs must be copied character for
               character. Reports tokens that the Markdown has and the PDF does not, and the reverse.
  page_edges   Text lines printed at the top or bottom edge of pages (running headers, footers), except
               bare page numbers. Reports the section where each line appears (D17, D18: section 10).
Bbox and image checks: crop_figure_and_table_images_from_pdf_with_pdftoppm.py --check-only.

Output: a JSON report on stdout. With --text-only-counts, quoted text is left out of the report,
so that the report can be shared without paper text. No model is used.
"""
import argparse
import html
import json
import re
import shutil
import subprocess
import sys
import unicodedata
from collections import Counter

EDGE = 0.07          # top and bottom band of the page, as a fraction of its height
COL_GAP = 15.0       # points; a larger gap between words in one row starts a new segment
BASE_MIN = 0.90      # a numeric word at or above this height ratio is on the baseline
CITE_NUM = re.compile(r"\(?(\d+(?:[,–-]\d+)*)\)?[.,;:)]*")
REF_WORD = re.compile(r"(?i)(refs?\.|references?)")
VERSION = re.compile(r"(?<![\w.])v?\d+(?:\.\d+){2,}(?![\w.]*\d)")
DOI = re.compile(r"\b10\.\d{4,9}/[^\s\"<>)\]]+")
PAGE_NUM = re.compile(r"^\W*\d{1,4}\W*$")


def norm(s):
    s = unicodedata.normalize("NFKD", s.replace("­", ""))
    s = "".join(c for c in s if not unicodedata.combining(c))
    s = re.sub(r"</?(?:sup|sub|i|b|em|strong|br)\s*/?>", "", s, flags=re.I)
    s = re.sub(r"[*_`\\]", "", s)
    return re.sub(r"\s+", " ", s).strip().lower()


def pdf_words(pdf):
    exe = shutil.which("pdftotext") or sys.exit("error: Poppler `pdftotext` not found on PATH")
    out = subprocess.run([exe, "-bbox", "-cropbox", pdf, "-"], capture_output=True, text=True, check=True).stdout
    pages = []
    for m in re.finditer(r'<page width="([\d.]+)" height="([\d.]+)">(.*?)</page>', out, re.S):
        h = float(m.group(2))
        words = [(float(a), float(b), float(c), float(d), html.unescape(t)) for a, b, c, d, t in
                 re.findall(r'<word xMin="([-\d.]+)" yMin="([-\d.]+)" xMax="([-\d.]+)" yMax="([-\d.]+)">(.*?)</word>', m.group(3))]
        pages.append((h, words))
    return pages


def sections(md):
    """Map each line index range to its `##` section number (for example "07")."""
    out, cur, buf = {}, "00", []
    for line in md.splitlines():
        m = re.match(r"^## (\d\d)\.", line)
        if m:
            out[cur] = out.get(cur, "") + "\n".join(buf)
            cur, buf = m.group(1), []
        else:
            buf.append(line)
    out[cur] = out.get(cur, "") + "\n".join(buf)
    return {k: norm(v) for k, v in out.items()}


def check_citations(pages, md):
    res = {"baseline_after_ref_word": 0, "written_as_sup": [], "written_plain": 0, "not_located": []}
    for _, words in pages:
        for i, w in enumerate(words):
            if not CITE_NUM.fullmatch(w[4]) or i == 0:
                continue
            p = words[i - 1]
            ratio = (w[3] - w[1]) / max(p[3] - p[1], 1e-6)
            same_line = abs(w[3] - p[3]) < 1.5 and 0 <= w[0] - p[2] < 8
            if REF_WORD.fullmatch(p[4]) and ratio >= BASE_MIN and same_line:
                res["baseline_after_ref_word"] += 1
                num = CITE_NUM.fullmatch(w[4]).group(1)
                ref = re.escape(p[4])
                if re.search(ref + r"\s*<sup>\s*" + re.escape(num), md):
                    res["written_as_sup"].append(f"{p[4]} {num}")
                elif re.search(ref + r"\s+\(?" + re.escape(num), md):
                    res["written_plain"] += 1
                else:
                    res["not_located"].append(f"{p[4]} {num}")
    return res


def flat(s):
    return re.sub(r"\s+", "", s)


def check_identifiers(pages, md):
    text = "\n".join(" ".join(w[4] for w in words) for _, words in pages)
    md_plain = re.sub(r"\\|</?sup>|</?sub>", "", md)
    pdf_flat, md_flat = flat(text), flat(md_plain)
    res = {"pages_without_text_layer": [i + 1 for i, (_, words) in enumerate(pages) if not words]}
    for name, pat in (("versions", VERSION), ("dois", DOI)):
        trim = (lambda t: t.rstrip(".,;:")) if name == "dois" else (lambda t: t)
        in_pdf = {trim(t) for t in pat.findall(text)}
        in_md = {trim(t) for t in pat.findall(md_plain)}
        # Substring tests on whitespace-free text, so that a token split by a line break still matches.
        res[name] = {"pdf": len(in_pdf), "md": len(in_md),
                     "md_not_in_pdf": sorted(t for t in in_md if t not in pdf_flat),
                     "pdf_not_in_md": sorted(t for t in in_pdf if t not in md_flat)}
    return res


def edge_lines(pages):
    """Text segments in the top and bottom bands of each page, split at column gaps. Bare page numbers are dropped."""
    out = []
    for pno, (h, words) in enumerate(pages, 1):
        rows = {}
        for w in words:
            mid = (w[1] + w[3]) / 2
            if mid < EDGE * h or mid > (1 - EDGE) * h:
                rows.setdefault(round(w[3]), []).append(w)
        for key in sorted(rows):
            seg = []
            for w in sorted(rows[key]):
                if seg and w[0] - seg[-1][2] > COL_GAP:
                    out.append((pno, " ".join(x[4] for x in seg)))
                    seg = []
                seg.append(w)
            if seg:
                out.append((pno, " ".join(x[4] for x in seg)))
    return [(pno, t) for pno, t in out if not PAGE_NUM.match(t)]


def check_page_edges(pages, md, quote):
    """Repeated segments (same text, digits ignored, on two or more pages) are running headers or footers.
    Single segments are weaker candidates: they include body lines that reach the page edge."""
    secs = sections(md)
    segs = edge_lines(pages)
    shape = lambda t: re.sub(r"\d+", "#", norm(t))
    pages_of = {}
    for pno, t in segs:
        pages_of.setdefault(shape(t), set()).add(pno)
    res = {}
    for kind in ("repeated", "single"):
        chosen = list(dict.fromkeys(t for _, t in segs if (len(pages_of[shape(t)]) > 1) == (kind == "repeated")))
        where, detail = Counter(), []
        for t in chosen:
            probe = " ".join(norm(t).split()[:8])
            found = [k for k, v in secs.items() if probe in v] if len(probe) >= 12 else []
            where[",".join(found) if found else ("not_found" if len(probe) >= 12 else "too_short")] += 1
            if quote:
                detail.append({"text": t, "sections": found})
        res[kind] = {"segments": len(chosen), "by_section": dict(where)}
        if quote:
            res[kind]["lines"] = detail
    return res


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("pdf")
    ap.add_argument("markdown")
    ap.add_argument("--text-only-counts", action="store_true")
    a = ap.parse_args()
    pages = pdf_words(a.pdf)
    md = open(a.markdown, encoding="utf-8").read()
    report = {
        "citations": check_citations(pages, md),
        "identifiers": check_identifiers(pages, md),
        "page_edges": check_page_edges(pages, md, not a.text_only_counts),
    }
    if a.text_only_counts:
        c = report["citations"]
        c["written_as_sup"], c["not_located"] = len(c["written_as_sup"]), len(c["not_located"])
        for v in (report["identifiers"]["versions"], report["identifiers"]["dois"]):
            v["md_not_in_pdf"], v["pdf_not_in_md"] = len(v["md_not_in_pdf"]), len(v["pdf_not_in_md"])
    print(json.dumps(report, indent=2, ensure_ascii=False))


if __name__ == "__main__":
    main()
