"""Check a converted Markdown file against its source PDF without an LLM (issue #33, protocol v0.1.6).

usage: python3 check_converted_markdown_against_pdf_without_llm.py PAPER.pdf PAPER.md [--text-only-counts]

Checks (each is a proxy with stated limits; see README.md in this folder):
  citations    Numbers printed on the baseline after `ref.`, `refs.`, `reference(s)` must be plain text
               in the Markdown, not `<sup>` (D19). Word heights come from `pdftotext -bbox`.
  identifiers  Version numbers (three or more numeric parts) and DOIs must be copied character for
               character. Reports tokens that the Markdown has and the PDF does not, and the reverse.
  page_edges   Text lines printed at the top or bottom edge of pages (running headers, footers), except
               segments without a letter. Reports the section where each line appears (D17, D18: section 10).
  completeness Placeholders that stand in for paper text (for example `[Text omitted.]`), the number of
               reference entries in 08 against the last reference number in the PDF, and the share of the
               text layer's 8-word sequences that the Markdown contains (recall).
  equations    Printed equation numbers, for example `(1)`, set apart at the end of a text row, must each
               belong to an `eq-N` entry on the same page whose `bbox` contains the number (D24).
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
EQ_NUM = re.compile(r"\(([A-Z]?\d{1,3}(?:\.\d{1,2})?[a-z]?)\)")
EQ_ROW = 2.0         # points; words whose yMax differ by less than this share a text row
PLACEHOLDER = re.compile(r"(?im)\[(?:[\w ]{0,20})?omitted[^\]]{0,40}\]|\[\s*(?:\.\.\.|…)\s*\]|omitted for brevity|^\s*(?:\.\.\.|…)\s*$")
NGRAM = 8            # words per sequence for the recall measure
FENCE = re.compile(r"```json\s*\n(.*?)\n```", re.S)
DOI = re.compile(r"\b10\.\d{4,9}/[^\s\"<>)\]]+")
LETTER = re.compile(r"[^\W\d_]")  # a segment without a letter is a page number or a citation list


def norm(s):
    s = unicodedata.normalize("NFKD", s.replace("­", ""))
    s = "".join(c for c in s if not unicodedata.combining(c))
    s = re.sub(r"</?(?:sup|sub|i|b|em|strong|br)\s*/?>", "", s, flags=re.I)
    s = re.sub(r"[*_`\\]", "", s)
    return re.sub(r"\s+", " ", s).strip().lower()


def rotations(pdf):
    """Return {page: /Rotate} from `pdfinfo -box`."""
    exe = shutil.which("pdfinfo") or sys.exit("error: Poppler `pdfinfo` not found on PATH")
    out = subprocess.run([exe, "-box", "-f", "1", "-l", "100000", pdf], capture_output=True, text=True, check=True).stdout
    return {int(p): int(r) for p, r in re.findall(r"^Page\s+(\d+) rot:\s+(\d+)", out, re.M)}


def pdf_words(pdf):
    """Return [(displayed page height, words)] in the CropBox frame after rotation (C13, D23).
    `pdftotext -bbox -cropbox` (Poppler 26.12.0) gives word boxes after rotation but the page size before
    rotation, so the height is taken from the width when /Rotate is 90 or 270."""
    exe = shutil.which("pdftotext") or sys.exit("error: Poppler `pdftotext` not found on PATH")
    out = subprocess.run([exe, "-bbox", "-cropbox", pdf, "-"], capture_output=True, text=True, check=True).stdout
    rot = rotations(pdf)
    pages = []
    for pno, m in enumerate(re.finditer(r'<page width="([\d.]+)" height="([\d.]+)">(.*?)</page>', out, re.S), 1):
        h = float(m.group(1) if rot.get(pno, 0) % 180 == 90 else m.group(2))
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
    """Text segments in the top and bottom bands of each page, split at column gaps. Segments without a letter
    (page numbers, superscript citation lists such as `9,10`) are dropped."""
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
    return [(pno, t) for pno, t in out if LETTER.search(t)]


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


def entries(md):
    """Yield (offset of the fence, entry) for each fenced `json` block with `id`, `page`, and `bbox`."""
    for m in FENCE.finditer(md):
        try:
            obj = json.loads(m.group(1))
        except ValueError:
            continue
        if isinstance(obj, dict) and {"id", "page", "bbox"} <= obj.keys():
            yield m.start(), obj


def label_before(md, pos):
    """The printed number in the equation text directly before an entry: the last paragraph before the fence,
    extended back to an opening `$$`. Accepts `(1)` and `\\tag{1}`. Returns None for an unnumbered equation."""
    paras = [p for p in re.split(r"\n\s*\n", md[:pos]) if p.strip()]
    text = ""
    while paras:
        text = paras.pop() + "\n" + text
        if text.count("$$") % 2 == 0:
            break
    found = re.findall(r"\\tag\*?\{\(?([^{}()]+)\)?\}|" + EQ_NUM.pattern, text)
    return next(((a or b) for a, b in reversed(found)), None)


def eq_number_words(pages):
    """Words that are a printed equation number: an `(N)` token set apart from the words to its left and
    right by more than COL_GAP on its text row. `with_text_left`: the equation is on the same row.
    `alone_on_row`: nothing else is on the row (a number centred on a multi-line equation)."""
    out = []
    for pno, (_, words) in enumerate(pages, 1):
        for w in words:
            m = EQ_NUM.fullmatch(w[4])
            if not m:
                continue
            row = [v for v in words if v is not w and abs(v[3] - w[3]) < EQ_ROW]
            left = [v for v in row if v[2] <= w[0]]
            right = [v for v in row if v[0] >= w[2]]
            gap_l = w[0] - max(v[2] for v in left) if left else None
            gap_r = min(v[0] for v in right) - w[2] if right else None
            if (gap_l is None or gap_l > COL_GAP) and (gap_r is None or gap_r > COL_GAP):
                out.append({"page": pno, "label": m.group(1), "box": [round(c, 1) for c in w[:4]],
                            "kind": "with_text_left" if left else "alone_on_row"})
    return out


def check_equations(pages, md):
    nums = eq_number_words(pages)
    eqs = []
    for pos, e in entries(md):
        if str(e["id"]).startswith("eq-"):
            eqs.append({"id": str(e["id"]), "page": e["page"], "bbox": e["bbox"], "label": label_before(md, pos)})
    res = {"pdf_numbers": len(nums), "pdf_numbers_by_kind": dict(Counter(n["kind"] for n in nums)),
           "eq_entries": len(eqs), "eq_entries_without_number": sum(e["label"] is None for e in eqs),
           "matched": 0, "number_outside_bbox": [], "page_mismatch": [], "pdf_number_without_entry": [],
           "md_number_not_in_pdf": [], "id_sequence_errors": []}
    for n in nums:
        same = [e for e in eqs if e["label"] == n["label"] and e["page"] == n["page"]]
        if same:
            res["matched"] += 1
            x0, y0, x1, y1 = n["box"]
            inside = any(isinstance(e["bbox"], list) and len(e["bbox"]) == 4 and
                         e["bbox"][0] - 1 <= x0 and e["bbox"][1] - 1 <= y0 and
                         x1 <= e["bbox"][2] + 1 and y1 <= e["bbox"][3] + 1 for e in same)
            if not inside:
                res["number_outside_bbox"].append(f"p{n['page']} ({n['label']})")
        elif any(e["label"] == n["label"] for e in eqs):
            res["page_mismatch"].append(f"p{n['page']} ({n['label']})")
        else:
            res["pdf_number_without_entry"].append(f"p{n['page']} ({n['label']}) {n['kind']}")
    printed = {n["label"] for n in nums}
    res["md_number_not_in_pdf"] = [f"{e['id']} ({e['label']})" for e in eqs if e["label"] and e["label"] not in printed]
    res["id_sequence_errors"] = [f"{e['id']} at position {i}" for i, e in enumerate(eqs, 1) if e["id"] != f"eq-{i}"]
    return res


def ngrams(text):
    ws = re.findall(r"[a-z]+|[0-9]+", norm(text))
    return {tuple(ws[i:i + NGRAM]) for i in range(len(ws) - NGRAM + 1)}


def last_reference_number(pages):
    """Last reference number: the largest N such that at least 90% of 1..N occur as a word `N.` after the first
    word `References` that stands alone on its row. Stray numbers (table rows, list items) are ignored by the rule."""
    words = [w for _, ws in pages for w in ws]
    start = None
    for i, w in enumerate(words):
        if w[4].lower() == "references" and not any(v is not w and abs(v[3] - w[3]) < 2 and abs(v[0] - w[2]) < COL_GAP
                                                    for v in words[max(0, i - 3):i + 4]):
            start = i
            break
    if start is None:
        return None
    nums = {int(m.group(1)) for w in words[start + 1:] for m in [re.fullmatch(r"(\d{1,3})\.", w[4])] if m}
    best = None
    for n in sorted(nums):
        if sum(1 for k in range(1, n + 1) if k in nums) >= 0.9 * n:
            best = n
    return best


def check_completeness(pages, md):
    secs = {}
    cur = "00"
    for line in md.splitlines():
        m = re.match(r"^## (\d\d)\.", line)
        if m:
            cur = m.group(1)
        elif PLACEHOLDER.search(line):
            secs[cur] = secs.get(cur, 0) + 1
    s08 = re.search(r"^## 08\..*?$(.*?)(?=^## \d\d\.|\Z)", md, re.M | re.S)
    entries = [l for l in (s08.group(1).splitlines() if s08 else []) if l.strip()]
    text = " ".join(w[4] for _, words in pages for w in words)
    tg = ngrams(text)
    body = re.sub(r"```.*?```", "", md, flags=re.S)
    return {"placeholders": sum(secs.values()), "placeholders_by_section": secs,
            "s08_entries": len(entries), "pdf_last_reference_number": last_reference_number(pages),
            "recall_8gram": round(len(tg & ngrams(body)) / len(tg), 3) if tg else None}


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
        "equations": check_equations(pages, md),
        "completeness": check_completeness(pages, md),
    }
    if a.text_only_counts:
        c = report["citations"]
        c["written_as_sup"], c["not_located"] = len(c["written_as_sup"]), len(c["not_located"])
        for v in (report["identifiers"]["versions"], report["identifiers"]["dois"]):
            v["md_not_in_pdf"], v["pdf_not_in_md"] = len(v["md_not_in_pdf"]), len(v["pdf_not_in_md"])
        q = report["equations"]
        for k in ("number_outside_bbox", "page_mismatch", "pdf_number_without_entry", "md_number_not_in_pdf",
                  "id_sequence_errors"):
            q[k] = len(q[k])
    print(json.dumps(report, indent=2, ensure_ascii=False))


if __name__ == "__main__":
    main()
