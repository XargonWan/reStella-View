#!/usr/bin/env python3
"""Locate the tiles and map of an on-screen text area that a game keeps as raw 4bpp graphics.

    tilemap_locate.py VRAM ROM X Y W H      (tile coordinates of the text rectangle on screen, 32x28 grid)

For every 32x32 tilemap in VRAM and every char base, it reads the entries in the rectangle, looks the referenced
tiles up in the ROM (exact 32-byte match) and, when they agree on one ROM base, searches the ROM for the map rows as
16-bit words with a constant tile offset. Prints the candidates: map base, char base, ROM tile base, ROM map offset.
"""
import collections
import sys


def main():
    v = open(sys.argv[1], "rb").read()
    rom = open(sys.argv[2], "rb").read()
    x, y, w, h = (int(a, 0) for a in sys.argv[3:7])
    for mb in range(0, 0x10000, 0x800):
        rect = [[int.from_bytes(v[mb + 2 * ((y + r) * 32 + x + c):mb + 2 * ((y + r) * 32 + x + c) + 2], "little")
                 for c in range(w)] for r in range(h)]
        flat = [e for row in rect for e in row]
        tiles = set(e & 0x3FF for e in flat if e & 0x3FF)
        if len(tiles) < max(4, w * h // 4) or len(set(flat)) < 4:
            continue
        for cb in range(0, 0x10000, 0x1000):
            locs = []
            for t in tiles:
                o = (cb + t * 32) & 0xFFFF
                d = v[o:o + 32]
                if len(d) < 32 or len(set(d)) < 4:
                    continue
                i = rom.find(d)
                if i >= 0:
                    locs.append(i - t * 32)
            if len(locs) < len(tiles) // 2:
                continue
            base, n = collections.Counter(locs).most_common(1)[0]
            if n < len(tiles) // 2:
                continue
            # map search: first row with nonzero entries, relative words entry - k
            maps = []
            for r in range(h):
                row = rect[r]
                if sum(1 for e in row if e & 0x3FF) >= 3:
                    nz = [e for e in row if e & 0x3FF]
                    for k in range(0, 0x400):
                        pat = b"".join(((e - k) & 0xFFFF if e & 0x3FF else e).to_bytes(2, "little") for e in row)
                        i = rom.find(pat)
                        if i >= 0:
                            maps.append((r, k, i))
                            break
                    break
            print(f"map {mb:#06x} chars {cb:#06x}: {n}/{len(tiles)} tiles raw, ROM tile0 {base:#x}; map rows {maps}")
            for row in rect:
                print("   ", " ".join(f"{e:04x}" for e in row))


if __name__ == "__main__":
    main()
