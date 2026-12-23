#!/usr/bin/env python3
"""Render a raw 4bpp tile asset (tiles followed by its 16-bit map) to a PPM for inspection.

    asset_view.py ROM MAP_OFFSET WIDTH HEIGHT OUT.ppm [TILE1_OFFSET]

TILE1_OFFSET defaults to MAP_OFFSET - max_tile*32 (tiles stored right before the map, index 0 = empty).
"""
import sys


def tile_pixels(d):
    px = [[0] * 8 for _ in range(8)]
    for y in range(8):
        for x in range(8):
            c = 0
            for pl in range(4):
                off = (pl // 2) * 16 + y * 2 + (pl % 2)
                c |= ((d[off] >> (7 - x)) & 1) << pl
            px[y][x] = c
    return px


def render(rom, mo, w, h, t1=None):
    words = [int.from_bytes(rom[mo + 2 * k:mo + 2 * k + 2], "little") for k in range(w * h)]
    mx = max(x & 0x3FF for x in words)
    if t1 is None:
        t1 = mo - mx * 32
    img = [[0] * (w * 8) for _ in range(h * 8)]
    for k, e in enumerate(words):
        t = e & 0x3FF
        if not t:
            continue
        p = tile_pixels(rom[t1 + (t - 1) * 32:t1 + t * 32])
        hf, vf = e & 0x4000, e & 0x8000
        for y in range(8):
            for x in range(8):
                img[(k // w) * 8 + y][(k % w) * 8 + x] = p[7 - y if vf else y][7 - x if hf else x]
    return img, t1, mx


def save(img, out):
    H, W = len(img), len(img[0])
    pal = [(0, 0, 0)] + [(255, 255, 255)] * 15
    pal = [(0, 0, 64)] + [(min(255, 40 + 15 * i), min(255, 40 + 15 * i), 255 if i == 1 else 200) for i in range(1, 16)]
    b = bytearray()
    for row in img:
        for c in row:
            b += bytes(pal[c])
    open(out, "wb").write(b"P6 %d %d 255\n" % (W, H) + bytes(b))


if __name__ == "__main__":
    rom = open(sys.argv[1], "rb").read()
    img, t1, mx = render(rom, int(sys.argv[2], 0), int(sys.argv[3]), int(sys.argv[4]),
                         int(sys.argv[6], 0) if len(sys.argv) > 6 else None)
    save(img, sys.argv[5])
    print(f"tile1 {t1:#x} max {mx:#x}")
