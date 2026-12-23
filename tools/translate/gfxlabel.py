#!/usr/bin/env python3
"""Redraw pre-drawn 2bpp/4bpp menu labels with an 8x8 font and rewrite their map cells (ROM in, ROM out).

Used by per-title build scripts for games whose menus are raw tiles plus 16-bit maps stored in the ROM.

    Pool(tile_base, maps=[(offset, width_words, height_rows)], blank=0, bpp=4)
        tile_base: ROM offset of tile value 0 (tile v lives at tile_base + v*8*bpp); blank: map value of an empty
        cell (0 = transparent); maps: every ROM map that uses this pool (tiles they use outside the labels are kept)
    Label(map_offset, map_width, row, col, w, h, lines=[(y_px, text)], align='left'|'center'|'right')
    Label.rows([row0_offset, row1_offset, ...], w, lines)   for labels whose rows are not in one regular map

relabel(rom, pool, labels, font) rewrites, in place: the label cells become the English text drawn with `font`
(dict char -> 8 rows of 8-bit masks) over the blank tile, in the colour the old label used most; identical tiles
are shared; new tiles go into values used only by the replaced labels. Raises if the text needs more tiles than are
free. Check the BG depth in a real run: a block copied to VRAM matches the ROM at both 2bpp and 4bpp strides, so
find_assets cannot tell them apart.
"""


def tile_px(b, bpp=4):
    return [[sum(((b[(p // 2) * 16 + y * 2 + (p % 2)] >> (7 - x)) & 1) << p for p in range(bpp)) for x in range(8)]
            for y in range(8)]


def tile_bytes(px, bpp=4):
    out = bytearray(8 * bpp)
    for y in range(8):
        for x in range(8):
            c = px[y][x]
            for p in range(bpp):
                if (c >> p) & 1:
                    out[(p // 2) * 16 + y * 2 + (p % 2)] |= 0x80 >> x
    return bytes(out)


def flip(px, e):
    if e & 0x8000:
        px = px[::-1]
    if e & 0x4000:
        px = [r[::-1] for r in px]
    return px


class Pool:
    def __init__(self, tile_base, maps, blank=0, bpp=4, reserve=()):
        self.tile_base, self.maps, self.blank, self.bpp, self.reserve = tile_base, maps, blank, bpp, set(reserve)


class Label:
    def __init__(self, map_offset, map_width, row, col, w, h, lines, align="left", x=0, fg=None, outline=None):
        self.row_offsets = [map_offset + 2 * ((row + r) * map_width + col) for r in range(h)]
        self.w, self.h, self.lines, self.align, self.x, self.fg = w, h, lines, align, x, fg
        self.outline = outline

    @classmethod
    def rows(cls, row_offsets, w, lines, align="left", x=0, fg=None, outline=None):
        lb = cls(0, 0, 0, 0, w, len(row_offsets), lines, align, x, fg, outline)
        lb.row_offsets = list(row_offsets)
        return lb

    def cells(self):
        for r, ro in enumerate(self.row_offsets):
            for c in range(self.w):
                yield r, c, ro + 2 * c


def word(rom, o):
    return rom[o] | rom[o + 1] << 8


def relabel(rom, pool, labels, font):
    tb, ts = pool.tile_base, 8 * pool.bpp

    def get(v):
        return tile_px(rom[tb + v * ts:tb + v * ts + ts], pool.bpp)

    label_cells = {o for lb in labels for _, _, o in lb.cells()}
    used_label, keep = set(), set(pool.reserve)
    for mo, mw, mh in pool.maps:
        for i in range(mw * mh):
            o = mo + 2 * i
            if o not in label_cells:
                keep.add(word(rom, o) & 0x3FF)
    for lb in labels:  # labels may live in maps not listed in pool.maps
        for _, _, o in lb.cells():
            used_label.add(word(rom, o) & 0x3FF)
    free = sorted(used_label - keep - {pool.blank})
    blank = [[0] * 8 for _ in range(8)] if pool.blank == 0 else get(pool.blank)  # value 0 = transparent
    fgs = []
    for lb in labels:  # colour: the one the old label used most where it differs from the blank tile
        if lb.fg is None:
            cnt = {}
            for _, _, o in lb.cells():
                v = word(rom, o) & 0x3FF
                if v in keep or v == pool.blank:
                    continue
                p = get(v)
                for y in range(8):
                    for x in range(8):
                        if p[y][x] != blank[y][x]:
                            cnt[p[y][x]] = cnt.get(p[y][x], 0) + 1
            fgs.append(max(cnt, key=lambda k: cnt[k]))
        else:
            fgs.append(lb.fg)
    new = {}  # tile bytes -> value
    writes = []
    for lb, fg in zip(labels, fgs):
        W, H = lb.w * 8, lb.h * 8
        img = [[blank[y % 8][x % 8] for x in range(W)] for y in range(H)]
        for y0, text in lb.lines:
            tw = 8 * len(text)
            if tw > W - lb.x:
                raise ValueError(f"{text!r} is {tw}px, label is {W - lb.x}px")
            room = W - lb.x - tw
            x0 = lb.x + {"left": 0, "center": room // 2, "right": room}[lb.align]
            for i, ch in enumerate(text):
                g = font[ch]
                for gy in range(8):
                    for gx in range(8):
                        if (g[gy] >> (7 - gx)) & 1:
                            img[y0 + gy][x0 + 8 * i + gx] = fg
        if lb.outline is not None:  # 8-neighbour outline around the ink, like the original glyphs
            ink = [[img[y][x] == fg for x in range(W)] for y in range(H)]
            for y in range(H):
                for x in range(W):
                    if not ink[y][x] and any(0 <= y + dy < H and 0 <= x + dx < W and ink[y + dy][x + dx]
                                             for dy in (-1, 0, 1) for dx in (-1, 0, 1)):
                        img[y][x] = lb.outline
        # palette/priority bits for cells that were empty: those of the label's first drawn cell
        bits = next((word(rom, o) & 0x3C00 for _, _, o in lb.cells() if word(rom, o) & 0x3FF), 0)
        for r, c, o in lb.cells():
            px = [row[c * 8:c * 8 + 8] for row in img[r * 8:r * 8 + 8]]
            old = word(rom, o)
            if px == blank:
                v = pool.blank
            else:
                b = tile_bytes(px, pool.bpp)
                if b not in new:
                    if not free:
                        raise ValueError("tile pool exhausted")
                    new[b] = free.pop(0)
                    writes.append((tb + new[b] * ts, b))
                v = new[b]
            nv = ((old if old & 0x3FF else bits) & 0x3C00) | v if v else old & 0x3C00
            rom[o:o + 2] = bytes((nv & 0xFF, nv >> 8))
    for o, b in writes:
        rom[o:o + ts] = b
    return {"fg": fgs, "tiles_used": len(new), "tiles_free_left": len(free)}


def font_from_vram(vram, base):
    """ASCII font (0x20-0x5F) from a VRAM dump: 2bpp tile n at base + n*16, any nonzero pixel is ink."""
    return {chr(ch): [vram[base + ch * 16 + 2 * y] | vram[base + ch * 16 + 2 * y + 1] for y in range(8)]
            for ch in range(0x20, 0x60)}
