"""Test both scripts on the synthetic fixtures in fixtures/ (issue #39 crop criterion, issue #33 checks).

usage: python3 test_scripts_on_synthetic_cropbox_and_rotation_fixtures.py [-v]

The expected coordinates come from the fixture geometry
(fixtures/expected-marker-boxes-in-displayed-cropbox-frame.json), not from Poppler. For every fixture:
  - the displayed page size, from `pdfinfo -box`, matches the CropBox after rotation;
  - the `pdftotext -bbox -cropbox` word boxes of the marker and the equation numbers contain their anchors;
  - the crop of `fig-1` has the black square in its centre and white margins;
  - the check script finds equation number (1) inside `eq-1`, reports (2) as missing, ignores the inline (3),
    and finds the footer at the bottom edge in section 10.
Requires Poppler on PATH. Standard library only; no model is used.
"""
import html
import json
import os
import re
import subprocess
import sys
import tempfile
import unittest
import zlib

HERE = os.path.dirname(os.path.abspath(__file__))
FIX = os.path.join(HERE, "fixtures")
MD = os.path.join(FIX, "converted-markdown-for-all-synthetic-fixtures.md")
CROP = os.path.join(HERE, "crop_figure_and_table_images_from_pdf_with_pdftoppm.py")
CHECK = os.path.join(HERE, "check_converted_markdown_against_pdf_without_llm.py")
with open(os.path.join(FIX, "expected-marker-boxes-in-displayed-cropbox-frame.json")) as f:
    EXPECTED = json.load(f)


def read_png_gray(path):
    """Decode an 8-bit, non-interlaced PNG (gray, RGB or RGBA) to (width, height, rows of luminance)."""
    with open(path, "rb") as f:
        data = f.read()
    assert data[:8] == b"\x89PNG\r\n\x1a\n"
    pos, idat, ihdr = 8, b"", None
    while pos < len(data):
        n = int.from_bytes(data[pos:pos + 4], "big")
        kind, body = data[pos + 4:pos + 8], data[pos + 8:pos + 8 + n]
        if kind == b"IHDR":
            ihdr = body
        elif kind == b"IDAT":
            idat += body
        pos += 12 + n
    w, h = int.from_bytes(ihdr[0:4], "big"), int.from_bytes(ihdr[4:8], "big")
    depth, ctype, interlace = ihdr[8], ihdr[9], ihdr[12]
    assert depth == 8 and interlace == 0 and ctype in (0, 2, 6), "unsupported PNG"
    bpp = {0: 1, 2: 3, 6: 4}[ctype]
    raw, stride, prev, rows, i = zlib.decompress(idat), w * bpp, bytearray(w * bpp), [], 0
    for _ in range(h):
        ftype, line = raw[i], bytearray(raw[i + 1:i + 1 + stride])
        i += 1 + stride
        for x in range(stride):
            a = line[x - bpp] if x >= bpp else 0
            b, c = prev[x], (prev[x - bpp] if x >= bpp else 0)
            if ftype == 1:
                line[x] = (line[x] + a) & 255
            elif ftype == 2:
                line[x] = (line[x] + b) & 255
            elif ftype == 3:
                line[x] = (line[x] + (a + b) // 2) & 255
            elif ftype == 4:
                p = a + b - c
                pa, pb, pc = abs(p - a), abs(p - b), abs(p - c)
                line[x] = (line[x] + (a if pa <= pb and pa <= pc else b if pb <= pc else c)) & 255
        rows.append([sum(line[x * bpp:x * bpp + min(bpp, 3)]) // min(bpp, 3) for x in range(w)])
        prev = line
    return w, h, rows


def words(pdf):
    out = subprocess.run(["pdftotext", "-bbox", "-cropbox", pdf, "-"], capture_output=True, text=True, check=True).stdout
    return [(float(a), float(b), float(c), float(d), html.unescape(t)) for a, b, c, d, t in
            re.findall(r'<word xMin="([-\d.]+)" yMin="([-\d.]+)" xMax="([-\d.]+)" yMax="([-\d.]+)">(.*?)</word>', out)]


def contains(word, point):
    return word[0] <= point[0] <= word[2] and word[1] <= point[1] <= word[3]


class Fixtures(unittest.TestCase):
    def each(self):
        for fx in EXPECTED["fixtures"]:
            with self.subTest(fixture=fx["pdf"]):
                yield fx, os.path.join(FIX, fx["pdf"])

    def test_displayed_page_size(self):
        sys.path.insert(0, HERE)
        from crop_figure_and_table_images_from_pdf_with_pdftoppm import page_box
        for fx, pdf in self.each():
            self.assertEqual(list(page_box("pdfinfo", pdf, 1)), fx["displayed_size"])

    def test_word_boxes_in_displayed_frame(self):
        for fx, pdf in self.each():
            ws = words(pdf)
            mark = [w for w in ws if w[4] == "MARK"]
            self.assertEqual(len(mark), 1)
            self.assertTrue(contains(mark[0], EXPECTED["mark_anchor"]), mark[0])
            for n in EXPECTED["equation_numbers"]:
                box = [w for w in ws if w[4] == f"({n['label']})"]
                self.assertEqual(len(box), 1)
                self.assertTrue(contains(box[0], n["anchor"]), box[0])

    def test_crop_contains_the_square(self):
        x0, y0, x1, y1 = EXPECTED["square_fig_1"]
        for fx, pdf in self.each():
            with tempfile.TemporaryDirectory() as out:
                r = subprocess.run([sys.executable, CROP, pdf, MD, "--out", out], capture_output=True, text=True)
                self.assertEqual(r.returncode, 0, r.stdout + r.stderr)
                w, h, px = read_png_gray(os.path.join(out, "fig-1.png"))
            k = 200 / 72.0                      # default 200 dpi, default 4-point margin
            self.assertLessEqual(abs(w - (x1 - x0 + 8) * k), 2)
            self.assertLessEqual(abs(h - (y1 - y0 + 8) * k), 2)
            self.assertLess(px[h // 2][w // 2], 64, "the centre of the crop is not the black square")
            inset = int(2 * k)                  # 2 points inside the 4-point margin
            for x, y in ((inset, inset), (w - 1 - inset, inset), (inset, h - 1 - inset), (w - 1 - inset, h - 1 - inset)):
                self.assertGreater(px[y][x], 192, f"margin pixel ({x}, {y}) is not white")

    def test_check_script(self):
        for fx, pdf in self.each():
            r = subprocess.run([sys.executable, CHECK, pdf, MD], capture_output=True, text=True, check=True)
            rep = json.loads(r.stdout)
            eq = rep["equations"]
            self.assertEqual(eq["pdf_numbers"], 2, eq)       # (1) and (2); the inline (3) is not counted
            self.assertEqual(eq["matched"], 1, eq)
            self.assertEqual(eq["number_outside_bbox"], [], eq)
            self.assertEqual(eq["pdf_number_without_entry"], ["p1 (2) with_text_left"], eq)
            self.assertEqual(eq["id_sequence_errors"], [], eq)
            footer = [l for l in rep["page_edges"]["single"]["lines"] if l["text"] == "Synthetic fixture footer"]
            self.assertEqual(len(footer), 1, rep["page_edges"])
            self.assertEqual(footer[0]["sections"], ["10"])


if __name__ == "__main__":
    unittest.main()
