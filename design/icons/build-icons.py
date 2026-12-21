#!/usr/bin/env python3
"""Generate replaceable Peter Pan icon assets for Paper-EaTER-PANnel (#42).

Reads the unchanged master artwork in design/mascot/peter-pan/ and writes:
  - build/macos/launcher/AppIcon.icns          (macOS app and Dock icon)
  - build/macos/launcher/MenuBarIcon.png       (18x18 monochrome template image)
  - build/macos/launcher/MenuBarIcon@2x.png    (36x36 monochrome template image)
  - web/src/assets/favicon.png                 (64x64 Chrome favicon)
  - web/src/assets/mascot.svg                  (optional Profile cover artwork)

Uses Python 3 standard library plus macOS sips and iconutil.
"""

from __future__ import annotations

import shutil
import struct
import subprocess
import tempfile
import zlib
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
MASTER_PNG = REPO / "design/mascot/peter-pan/original-approved.png"
MASTER_SVG = REPO / "design/mascot/peter-pan/mascot.svg"

OUT_ICNS = REPO / "build/macos/launcher/AppIcon.icns"
OUT_MENUBAR_1X = REPO / "build/macos/launcher/MenuBarIcon.png"
OUT_MENUBAR_2X = REPO / "build/macos/launcher/MenuBarIcon@2x.png"
OUT_FAVICON = REPO / "web/src/assets/favicon.png"
OUT_MASCOT_SVG = REPO / "web/src/assets/mascot.svg"


def paeth(a: int, b: int, c: int) -> int:
    p = a + b - c
    pa, pb, pc = abs(p - a), abs(p - b), abs(p - c)
    if pa <= pb and pa <= pc:
        return a
    return b if pb <= pc else c


def read_rgba_png(path: Path) -> tuple[int, int, bytearray]:
    raw = path.read_bytes()
    if raw[:8] != b"\x89PNG\r\n\x1a\n":
        raise ValueError(f"not a PNG: {path}")
    pos = 8
    width = height = bit_depth = color_type = 0
    idat = bytearray()
    while pos < len(raw):
        length = struct.unpack(">I", raw[pos : pos + 4])[0]
        ctype = raw[pos + 4 : pos + 8]
        chunk = raw[pos + 8 : pos + 8 + length]
        pos += 12 + length
        if ctype == b"IHDR":
            width, height, bit_depth, color_type, _, _, _ = struct.unpack(">IIBBBBB", chunk)
        elif ctype == b"IDAT":
            idat.extend(chunk)
        elif ctype == b"IEND":
            break
    if bit_depth != 8 or color_type != 6:
        raise ValueError(f"expected 8-bit RGBA PNG, got depth={bit_depth} type={color_type}")
    data = zlib.decompress(bytes(idat))
    bpp = 4
    stride = width * bpp
    out = bytearray(height * stride)
    in_pos = 0
    for y in range(height):
        flt = data[in_pos]
        in_pos += 1
        row_start = y * stride
        prev_start = (y - 1) * stride
        for x in range(stride):
            v = data[in_pos + x]
            a = out[row_start + x - bpp] if x >= bpp else 0
            b = out[prev_start + x] if y > 0 else 0
            c = out[prev_start + x - bpp] if (y > 0 and x >= bpp) else 0
            if flt == 0:
                recon = v
            elif flt == 1:
                recon = (v + a) & 0xFF
            elif flt == 2:
                recon = (v + b) & 0xFF
            elif flt == 3:
                recon = (v + ((a + b) >> 1)) & 0xFF
            elif flt == 4:
                recon = (v + paeth(a, b, c)) & 0xFF
            else:
                raise ValueError(f"unsupported PNG filter {flt}")
            out[row_start + x] = recon
        in_pos += stride
    return width, height, out


def write_rgba_png(path: Path, width: int, height: int, rgba: bytes | bytearray) -> None:
    def chunk(ctype: bytes, payload: bytes) -> bytes:
        crc = zlib.crc32(ctype + payload) & 0xFFFFFFFF
        return struct.pack(">I", len(payload)) + ctype + payload + struct.pack(">I", crc)

    stride = width * 4
    raw_rows = bytearray()
    for y in range(height):
        raw_rows.append(0)  # filter type 0
        raw_rows.extend(rgba[y * stride : (y + 1) * stride])
    ihdr = struct.pack(">IIBBBBB", width, height, 8, 6, 0, 0, 0)
    png = (
        b"\x89PNG\r\n\x1a\n"
        + chunk(b"IHDR", ihdr)
        + chunk(b"IDAT", zlib.compress(bytes(raw_rows), 9))
        + chunk(b"IEND", b"")
    )
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(png)


def alpha_bbox(w: int, h: int, rgba: bytearray, threshold: int = 24) -> tuple[int, int, int, int]:
    min_x, min_y, max_x, max_y = w, h, 0, 0
    for y in range(h):
        row = y * w * 4
        for x in range(w):
            if rgba[row + x * 4 + 3] >= threshold:
                if x < min_x:
                    min_x = x
                if y < min_y:
                    min_y = y
                if x > max_x:
                    max_x = x
                if y > max_y:
                    max_y = y
    if min_x > max_x:
        return 0, 0, w, h
    return min_x, min_y, max_x + 1, max_y + 1


def crop_and_pad_square(
    w: int, h: int, rgba: bytearray, box: tuple[int, int, int, int], margin_ratio: float
) -> tuple[int, bytearray]:
    x0, y0, x1, y1 = box
    cw, ch = x1 - x0, y1 - y0
    side = max(cw, ch)
    pad = int(round(side * margin_ratio))
    size = side + pad * 2
    out = bytearray(size * size * 4)
    ox = (size - cw) // 2
    oy = (size - ch) // 2
    for y in range(ch):
        src_start = ((y0 + y) * w + x0) * 4
        dst_start = ((oy + y) * size + ox) * 4
        out[dst_start : dst_start + cw * 4] = rgba[src_start : src_start + cw * 4]
    return size, out


def to_monochrome_template(rgba: bytearray) -> bytearray:
    out = bytearray(len(rgba))
    for i in range(0, len(rgba), 4):
        a = rgba[i + 3]
        if a > 32:
            # Pure black with preserved smooth alpha for macOS NSImage.isTemplate = true.
            out[i] = 0
            out[i + 1] = 0
            out[i + 2] = 0
            out[i + 3] = min(255, int(a * 1.15))
    return out


def sips_resize(src: Path, dst: Path, size: int) -> None:
    dst.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run(
        ["/usr/bin/sips", "-s", "format", "png", "-z", str(size), str(size), str(src), "--out", str(dst)],
        check=True,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )


def main() -> None:
    if not MASTER_PNG.is_file():
        raise FileNotFoundError(MASTER_PNG)
    w, h, rgba = read_rgba_png(MASTER_PNG)
    bbox = alpha_bbox(w, h, rgba)

    # Full-character square canvas with ~8% transparent margin for macOS App/Dock icon.
    app_size, app_rgba = crop_and_pad_square(w, h, rgba, bbox, margin_ratio=0.08)

    # Tighter crop (3% margin) for small-size favicon and menu bar template recognition.
    small_size, small_rgba = crop_and_pad_square(w, h, rgba, bbox, margin_ratio=0.03)
    mono_rgba = to_monochrome_template(small_rgba)

    with tempfile.TemporaryDirectory(dir="/tmp", prefix="pep-icons-") as td:
        tmp = Path(td)
        app_master = tmp / "app-square.png"
        small_master = tmp / "small-square.png"
        mono_master = tmp / "mono-square.png"
        write_rgba_png(app_master, app_size, app_size, app_rgba)
        write_rgba_png(small_master, small_size, small_size, small_rgba)
        write_rgba_png(mono_master, small_size, small_size, mono_rgba)

        # 1. macOS AppIcon.icns (standard PNG-encoded ICNS container)
        icns_specs = [
            (b"icp4", 16),
            (b"ic11", 32),
            (b"icp5", 32),
            (b"ic12", 64),
            (b"icp6", 64),
            (b"ic07", 128),
            (b"ic13", 256),
            (b"ic08", 256),
            (b"ic14", 512),
            (b"ic09", 512),
            (b"ic10", 1024),
        ]
        resized_cache: dict[int, bytes] = {}
        body = bytearray()
        for ostype, px in icns_specs:
            if px not in resized_cache:
                p = tmp / f"icon_{px}.png"
                sips_resize(app_master, p, px)
                resized_cache[px] = p.read_bytes()
            png_bytes = resized_cache[px]
            body.extend(ostype)
            body.extend(struct.pack(">I", 8 + len(png_bytes)))
            body.extend(png_bytes)
        OUT_ICNS.parent.mkdir(parents=True, exist_ok=True)
        OUT_ICNS.write_bytes(b"icns" + struct.pack(">I", 8 + len(body)) + bytes(body))

        # 2. Simplified monochrome menu bar template icons (1x and 2x)
        sips_resize(mono_master, OUT_MENUBAR_1X, 18)
        sips_resize(mono_master, OUT_MENUBAR_2X, 36)

        # 3. Simplified Chrome favicon
        sips_resize(small_master, OUT_FAVICON, 64)

    # 4. Copy vector mascot for optional Profile cover artwork
    if MASTER_SVG.is_file():
        OUT_MASCOT_SVG.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(MASTER_SVG, OUT_MASCOT_SVG)

    print("Generated:")
    for p in (OUT_ICNS, OUT_MENUBAR_1X, OUT_MENUBAR_2X, OUT_FAVICON, OUT_MASCOT_SVG):
        print(f"  {p.relative_to(REPO)} ({p.stat().st_size} bytes)")


if __name__ == "__main__":
    main()
