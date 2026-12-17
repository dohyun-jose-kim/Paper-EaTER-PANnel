"""Crop figure, table, and display-equation images from the source PDF with Poppler pdftoppm (protocol v0.1.6, D22-D24).

usage: python3 crop_figure_and_table_images_from_pdf_with_pdftoppm.py PAPER.pdf PAPER.md
           [--out DIR] [--dpi 200] [--margin 4] [--check-only]

- Reads every fenced `json` block in PAPER.md that has `id`, `page`, and `bbox`.
- `bbox` is [x0, y0, x1, y1] in PDF points, origin at the top-left corner of the CropBox after rotation (C13, D23).
  Rendering uses `pdftoppm -cropbox`, so the crop has the same frame.
- Writes DIR/<id>.png (default DIR: `figures/` next to PAPER.md): PNG, 200 dpi,
  bbox plus 4 points on each side, limited to the page (D22).
- Reports entries with `"bbox": null` (D21), invalid boxes, and image links without a usable box.
- --check-only: report only, write no files.
Exit status: 0 if every entry was cropped (or could be), 1 otherwise. No model is used.
"""
import argparse
import json
import math
import os
import re
import shutil
import subprocess
import sys

FENCE = re.compile(r"```json\s*\n(.*?)\n```", re.S)
LINK = re.compile(r"!\[[^\]]*\]\((figures/[^)\s]+)\)")


def tool(name):
    path = shutil.which(name)
    if not path:
        sys.exit(f"error: Poppler `{name}` not found on PATH")
    return path


def page_box(pdfinfo, pdf, page):
    """Return the displayed page size (width, height) in points, from the CropBox and the rotation."""
    out = subprocess.run([pdfinfo, "-box", "-f", str(page), "-l", str(page), pdf],
                         capture_output=True, text=True, check=True).stdout
    crop = re.search(rf"^Page\s+{page} CropBox:\s+([-\d.]+)\s+([-\d.]+)\s+([-\d.]+)\s+([-\d.]+)", out, re.M)
    rot = re.search(rf"^Page\s+{page} rot:\s+(\d+)", out, re.M)
    if not crop:
        return None
    x0, y0, x1, y1 = map(float, crop.groups())
    w, h = x1 - x0, y1 - y0
    if rot and int(rot.group(1)) % 180 == 90:
        w, h = h, w
    return w, h


def entries(md):
    for block in FENCE.findall(md):
        try:
            obj = json.loads(block)
        except ValueError:
            continue
        if isinstance(obj, dict) and "id" in obj and "page" in obj and "bbox" in obj:
            yield obj


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("pdf")
    ap.add_argument("markdown")
    ap.add_argument("--out")
    ap.add_argument("--dpi", type=int, default=200)
    ap.add_argument("--margin", type=float, default=4.0)
    ap.add_argument("--check-only", action="store_true")
    a = ap.parse_args()

    pdftoppm, pdfinfo = tool("pdftoppm"), tool("pdfinfo")
    md = open(a.markdown, encoding="utf-8").read()
    out_dir = a.out or os.path.join(os.path.dirname(os.path.abspath(a.markdown)), "figures")
    links = set(LINK.findall(md))
    report = {"cropped": [], "bbox_null": [], "invalid": [], "link_without_box": []}
    usable = set()
    sizes = {}

    for e in entries(md):
        eid, page, box = str(e["id"]), e["page"], e["bbox"]
        if box is None:
            report["bbox_null"].append(eid)
            continue
        if not (isinstance(page, int) and page >= 1 and isinstance(box, list) and len(box) == 4
                and all(isinstance(v, (int, float)) for v in box)):
            report["invalid"].append({"id": eid, "reason": "page or bbox has the wrong type"})
            continue
        if page not in sizes:
            sizes[page] = page_box(pdfinfo, a.pdf, page)
        size = sizes[page]
        if size is None:
            report["invalid"].append({"id": eid, "reason": f"page {page} not in the PDF"})
            continue
        x0, y0, x1, y1 = box
        w, h = size
        if not (x0 < x1 and y0 < y1) or x1 <= 0 or y1 <= 0 or x0 >= w or y0 >= h:
            report["invalid"].append({"id": eid, "reason": f"bbox {box} is empty or outside page {page} ({w:.1f} x {h:.1f} pt)"})
            continue
        m, k = a.margin, a.dpi / 72.0
        cx0, cy0 = max(0.0, x0 - m), max(0.0, y0 - m)
        cx1, cy1 = min(w, x1 + m), min(h, y1 + m)
        px, py = math.floor(cx0 * k), math.floor(cy0 * k)
        pw, ph = math.ceil(cx1 * k) - px, math.ceil(cy1 * k) - py
        usable.add(f"figures/{eid}.png")
        if not a.check_only:
            os.makedirs(out_dir, exist_ok=True)
            subprocess.run([pdftoppm, "-cropbox", "-f", str(page), "-l", str(page), "-r", str(a.dpi),
                            "-x", str(px), "-y", str(py), "-W", str(pw), "-H", str(ph),
                            "-png", "-singlefile", a.pdf, os.path.join(out_dir, eid)], check=True)
        report["cropped"].append({"id": eid, "page": page, "pixels": [pw, ph]})

    report["link_without_box"] = sorted(links - usable)
    ok = not (report["bbox_null"] or report["invalid"] or report["link_without_box"])
    report["ok"] = ok
    print(json.dumps(report, indent=2, ensure_ascii=False))
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
