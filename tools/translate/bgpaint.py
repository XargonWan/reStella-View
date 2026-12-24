#!/usr/bin/env python3
"""Repaint a rectangle of a BG map (pre-drawn logos, big titles) as a pixel image, and draw outlined, scaled text.

    img = read_rect(rom, tile_base, map_offset, map_width, row, col, w, h, bpp=4)   -> rows of colour indices
    write_rect(rom, tile_base, map_offset, map_width, row, col, img, free_values, attr, bpp=4)
        cuts img into 8x8 tiles, shares identical tiles, stores new ones into `free_values` (tile values the caller
        knows are used by nothing else) and rewrites the map cells with `attr` (palette/priority bits, e.g. 0x0C00)
    text_layer(text, glyphs, sx=1, sy=1, gap=1) -> (width, rows of 0/1)   glyphs = font GLYPHS dict ('#' = ink)
    stamp(img, layer, x, y, fill, outline=None)   draws ink in `fill` with an optional 8-neighbour outline

Used by projects/bs_konae_chan_no_dokidoki_penguin_kazoku/build.py (title logo). Sprite glyphs that are plain tiles
in the ROM can be repainted with the same helpers through gfxlabel.tile_px/tile_bytes.
"""
from gfxlabel import tile_px, tile_bytes, flip


def _word(rom, o):
    return rom[o] | rom[o + 1] << 8


def read_rect(rom, tile_base, map_offset, map_width, row, col, w, h, bpp=4):
    ts = 8 * bpp
    img = [[0] * (w * 8) for _ in range(h * 8)]
    for r in range(h):
        for c in range(w):
            e = _word(rom, map_offset + 2 * ((row + r) * map_width + col + c))
            v = e & 0x3FF
            px = flip(tile_px(rom[tile_base + v * ts:tile_base + v * ts + ts], bpp), e)
            for y in range(8):
                img[r * 8 + y][c * 8:c * 8 + 8] = px[y]
    return img


def write_rect(rom, tile_base, map_offset, map_width, row, col, img, free_values, attr, bpp=4):
    ts = 8 * bpp
    h, w = len(img) // 8, len(img[0]) // 8
    free = list(free_values)
    new = {}
    for r in range(h):
        for c in range(w):
            px = [img[r * 8 + y][c * 8:c * 8 + 8] for y in range(8)]
            b = tile_bytes(px, bpp)
            if b not in new:
                if not free:
                    raise ValueError("no free tile values left")
                new[b] = free.pop(0)
                o = tile_base + new[b] * ts
                rom[o:o + ts] = b
            e = attr | new[b]
            o = map_offset + 2 * ((row + r) * map_width + col + c)
            rom[o:o + 2] = bytes((e & 0xFF, e >> 8))
    return len(new)


def text_layer(text, glyphs, sx=1, sy=1, gap=1, space=4):
    cols = []
    for i, ch in enumerate(text):
        if ch == " ":
            cols += [[0] * len(next(iter(glyphs.values())))] * space
            continue
        g = glyphs[ch]
        if i and cols:
            cols += [[0] * len(g)] * gap
        for x in range(len(g[0])):
            cols.append([1 if g[y][x] == "#" else 0 for y in range(len(g))])
    rows = [[cols[x][y] for x in range(len(cols))] for y in range(len(cols[0]))]
    rows = [[v for v in row for _ in range(sx)] for row in rows for _ in range(sy)]
    return len(rows[0]), rows


def stamp(img, layer, x, y, fill, outline=None):
    H, W = len(img), len(img[0])
    if outline is not None:
        for ly, row in enumerate(layer):
            for lx, v in enumerate(row):
                if v:
                    for dy in (-1, 0, 1):
                        for dx in (-1, 0, 1):
                            yy, xx = y + ly + dy, x + lx + dx
                            if 0 <= yy < H and 0 <= xx < W:
                                img[yy][xx] = outline
    for ly, row in enumerate(layer):
        for lx, v in enumerate(row):
            if v:
                img[y + ly][x + lx] = fill
