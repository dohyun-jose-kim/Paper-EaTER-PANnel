"""Write synthetic one-page PDFs that test the page frame of protocol v0.1.6 (C13, D23; issue #39).

usage: python3 make_synthetic_pdfs_with_cropbox_offset_and_rotation.py [--out DIR]

Four PDFs share one layout in the displayed frame: the CropBox after rotation, origin at the top-left
corner, x to the right, y downward, in PDF points. Only the MediaBox, the CropBox and /Rotate differ:

  media-equals-crop.pdf               control
  cropbox-offset.pdf                  CropBox offset from the MediaBox on all four sides, by different amounts
  rotate-90.pdf                       /Rotate 90, CropBox equal to the MediaBox
  cropbox-offset-and-rotate-90.pdf    both

The content stream maps the displayed frame to user space with one `cm` matrix, so every marker has the
same displayed coordinates in all four files. The expected coordinates are written to
expected-marker-boxes-in-displayed-cropbox-frame.json. They come from this geometry, not from Poppler.
The files contain no paper text. Standard library only; no model is used.
"""
import argparse
import json
import os

MEDIA = [0, 0, 612, 792]
OFFSET_CROP = [30, 50, 560, 750]   # left 30, bottom 50, right 52, top 42
FIXTURES = [
    ("media-equals-crop", MEDIA, 0),
    ("cropbox-offset", OFFSET_CROP, 0),
    ("rotate-90", MEDIA, 90),
    ("cropbox-offset-and-rotate-90", OFFSET_CROP, 90),
]
SIZE = 12.0                        # Helvetica size for every text item
HELV = {"(": 333, ")": 333, "1": 556, "2": 556, "3": 556}  # AFM advance widths of the glyphs used in labels

# Layout in the displayed frame: (x, y of the baseline, text). Every item fits in 500 x 500 points.
SQUARE = [60, 80, 140, 140]        # filled black rectangle: the figure `fig-1`
TEXT = [
    (60, 200, "MARK"),
    (120, 260, "E = m c"),         # equation 1
    (440, 260, "(1)"),             # its printed number at the right margin
    (60, 300, "Apply step (3) before the next one."),  # an inline number: not an equation number
    (120, 340, "a + b = c"),       # equation 2, which the fixture Markdown leaves out
    (440, 340, "(2)"),
]
FOOTER = "Synthetic fixture footer"  # drawn 20 points above the bottom edge of the displayed page


def width(text):
    return sum(HELV[c] for c in text) * SIZE / 1000.0


def displayed_size(crop, rotate):
    w, h = crop[2] - crop[0], crop[3] - crop[1]
    return (h, w) if rotate % 180 == 90 else (w, h)


def frame_matrix(crop, rotate):
    """Matrix from display-up coordinates (origin bottom-left of the displayed page, y up) to user space."""
    x0, y0 = crop[0], crop[1]
    if rotate == 0:
        return [1, 0, 0, 1, x0, y0]
    if rotate == 90:               # the viewer turns the page 90 degrees clockwise
        _, h = displayed_size(crop, rotate)
        return [0, 1, -1, 0, x0 + h, y0]
    raise ValueError("rotate must be 0 or 90")


def content(crop, rotate):
    _, h = displayed_size(crop, rotate)
    m = " ".join(f"{v:g}" for v in frame_matrix(crop, rotate))
    sx0, sy0, sx1, sy1 = SQUARE
    ops = [f"q {m} cm", f"0 g {sx0:g} {h - sy1:g} {sx1 - sx0:g} {sy1 - sy0:g} re f"]
    for x, y, t in TEXT + [(60, h - 20, FOOTER)]:
        esc = t.replace("\\", "\\\\").replace("(", "\\(").replace(")", "\\)")
        ops.append(f"BT /F1 {SIZE:g} Tf {x:g} {h - y:g} Td ({esc}) Tj ET")
    ops.append("Q")
    return "\n".join(ops)


def write_pdf(path, media, crop, rotate):
    body = content(crop, rotate)
    objs = [
        "<< /Type /Catalog /Pages 2 0 R >>",
        "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
        f"<< /Type /Page /Parent 2 0 R /MediaBox [{' '.join(map(str, media))}] "
        f"/CropBox [{' '.join(map(str, crop))}] /Rotate {rotate} "
        "/Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>",
        f"<< /Length {len(body)} >>\nstream\n{body}\nendstream",
        "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
    ]
    out, offsets = b"%PDF-1.4\n", []
    for i, obj in enumerate(objs, 1):
        offsets.append(len(out))
        out += f"{i} 0 obj\n{obj}\nendobj\n".encode()
    xref = len(out)
    out += f"xref\n0 {len(objs) + 1}\n0000000000 65535 f \n".encode()
    out += b"".join(f"{o:010d} 00000 n \n".encode() for o in offsets)
    out += f"trailer\n<< /Size {len(objs) + 1} /Root 1 0 R >>\nstartxref\n{xref}\n%%EOF\n".encode()
    with open(path, "wb") as f:
        f.write(out)


def expected():
    eq1_num = next(t for t in TEXT if t[2] == "(1)")
    eq2_num = next(t for t in TEXT if t[2] == "(2)")
    out = {
        "frame": "CropBox after /Rotate, origin top-left, x right, y down, PDF points (C13, D23)",
        "square_fig_1": SQUARE,
        "mark_anchor": [62, 196],  # a point inside the glyph M of MARK
        "equation_numbers": [
            {"label": "1", "anchor": [eq1_num[0] + width("(1)") / 2, eq1_num[1] - 4]},
            {"label": "2", "anchor": [eq2_num[0] + width("(2)") / 2, eq2_num[1] - 4]},
        ],
        "inline_number_not_an_equation_number": "3",
        "footer_baseline_above_bottom": 20,
        "fixtures": [],
    }
    for name, crop, rotate in FIXTURES:
        w, h = displayed_size(crop, rotate)
        out["fixtures"].append({"pdf": f"{name}.pdf", "media_box": MEDIA, "crop_box": crop,
                                "rotate": rotate, "displayed_size": [w, h]})
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", default=os.path.dirname(os.path.abspath(__file__)))
    a = ap.parse_args()
    for name, crop, rotate in FIXTURES:
        write_pdf(os.path.join(a.out, f"{name}.pdf"), MEDIA, crop, rotate)
    with open(os.path.join(a.out, "expected-marker-boxes-in-displayed-cropbox-frame.json"), "w") as f:
        json.dump(expected(), f, indent=2)
        f.write("\n")


if __name__ == "__main__":
    main()
