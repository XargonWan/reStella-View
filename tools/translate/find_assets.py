#!/usr/bin/env python3
"""Find which BG tile sets of a VRAM dump are stored raw in the ROM (4bpp), and where their maps are.

    find_assets.py VRAM ROM
"""
import sys, collections

v = open(sys.argv[1], "rb").read(); rom = open(sys.argv[2], "rb").read()

def entries(mb):
    return [int.from_bytes(v[mb + 2 * i:mb + 2 * i + 2], "little") for i in range(1024)]

for mb in range(0, 0x10000, 0x800):
    e = entries(mb)
    tiles = sorted(set(x & 0x3FF for x in e if x & 0x3FF))
    if len(tiles) < 8:
        continue
    for cb in range(0, 0x10000, 0x2000):
        locs = []
        for t in tiles:
            d = v[(cb + t * 32) & 0xFFFF:((cb + t * 32) & 0xFFFF) + 32]
            if len(d) < 32 or d.count(0) > 26 or len(set(d)) < 4:
                continue
            i = rom.find(d)
            if i >= 0:
                locs.append((t, i))
        if len(locs) >= 6:
            # consistent ROM base: rom = base + t*32
            bases = collections.Counter(i - t * 32 for t, i in locs)
            base, n = bases.most_common(1)[0]
            if n >= 6:
                ts = [t for t, i in locs if i - t * 32 == base]
                print(f"map {mb:#06x} chars {cb:#06x}: {n} tiles raw, ROM tile0 at {base:#x} (tiles {min(ts):#x}-{max(ts):#x}, rom {base+min(ts)*32:#x}-{base+max(ts)*32+32:#x})")
