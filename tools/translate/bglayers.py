#!/usr/bin/env python3
"""Render each BG layer of a probe dump (f<frame>.vram + the bg line of f<frame>.oam.txt) as a grey PNG with a
tile grid, and write f<frame>.bgN.txt with the raw map words, to locate text drawn as background tiles.

    bglayers.py DUMP_PREFIX        e.g. out/f05300  (needs out/f05300.vram and out/f05300.oam.txt from -oam -dump)
"""
import re
import sys

from PIL import Image

BPP = {0: (2, 2, 2, 2), 1: (4, 4, 2, 0), 2: (4, 4, 0, 0), 3: (8, 4, 0, 0)}


def tile_px(v, addr, bpp):
    out = [[0] * 8 for _ in range(8)]
    for y in range(8):
        for x in range(8):
            p = 0
            for pl in range(bpp // 2):
                o = (addr + pl * 16 + y * 2) & 0xFFFF
                p |= (((v[o] >> (7 - x)) & 1) | (((v[o + 1] >> (7 - x)) & 1) << 1)) << (pl * 2)
            out[y][x] = p
    return out


def main():
    pre = sys.argv[1]
    v = open(pre + ".vram", "rb").read()
    line = [l for l in open(pre + ".oam.txt") if l.startswith("bg_mode")][0]
    mode = int(line.split()[1])
    bgs = re.findall(r"bg(\d) map ([0-9A-F]{4}) char ([0-9A-F]{4}) size (\d+) scroll (\d+),(\d+)", line)
    for n, mp, ch, size, hs, vs in bgs:
        n = int(n)
        bpp = BPP[mode][n - 1]
        if not bpp:
            continue
        mp, ch = int(mp, 16), int(ch, 16)
        im = Image.new("L", (256 * 2, 256 * 2), 0)
        rows = []
        for r in range(32):
            row = []
            for c in range(32):
                w = v[mp + 2 * (r * 32 + c)] | v[mp + 2 * (r * 32 + c) + 1] << 8
                row.append(w)
                px = tile_px(v, ch + (w & 0x3FF) * 8 * bpp, bpp)
                for y in range(8):
                    for x in range(8):
                        xx = 7 - x if w & 0x4000 else x
                        yy = 7 - y if w & 0x8000 else y
                        val = px[yy][xx] * (255 // ((1 << bpp) - 1))
                        im.putpixel((2 * (c * 8 + x), 2 * (r * 8 + y)), val)
                        im.putpixel((2 * (c * 8 + x) + 1, 2 * (r * 8 + y)), val)
                        im.putpixel((2 * (c * 8 + x), 2 * (r * 8 + y) + 1), val)
                        im.putpixel((2 * (c * 8 + x) + 1, 2 * (r * 8 + y) + 1), val)
            rows.append(row)
        for i in range(0, 512, 16):
            for j in range(512):
                im.putpixel((i, j), 60)
                im.putpixel((j, i), 60)
        im.save(f"{pre}.bg{n}.png")
        with open(f"{pre}.bg{n}.txt", "w") as f:
            f.write(f"map {mp:04X} char {ch:04X} bpp {bpp}\n")
            for r, row in enumerate(rows):
                f.write(f"{r:2d} " + " ".join(f"{w:04x}" for w in row) + "\n")


if __name__ == "__main__":
    main()
