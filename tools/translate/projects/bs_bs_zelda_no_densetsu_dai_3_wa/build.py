#!/usr/bin/env python3
"""Build the reStella View English patch for BS Zelda no Densetsu - Dai-3-wa (1995, the BS Zelda "map 1" week 3).

    uv run python build.py ROM OUT_ROM [--bps OUT.bps]

The dialogue is stored as fixed boxes: 0x800-byte pages of six 0x140-byte records, two messages per record (A at +0,
B at +0x20), each message 5 rows x 16 cells (row r at +0x40*r), one 16-bit word per cell = a BG3 tile of the 2bpp
font at ROM 0x70000 (tile t at 0x70000 + 16*t, uploaded to VRAM $7000). The font has kana and digits but no Latin
letters, so our own bold capitals (tools/translate/boldfont.py) are drawn over kana tiles 0x71-0x91 (every message is
rewritten, none of them uses those kana any more), and every message gets its English rows from script.en.yml.
"""
import argparse, hashlib, os, sys

import yaml

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, "..", ".."))
import boldfont, bps, bs_checksum, smallfont, tinyfont  # noqa: E402
from gfxlabel import tile_bytes  # noqa: E402

SOURCE_SHA256 = "51202594b4cf39c2211ef6db6780e3fcb67222d819ec6f851d456523e6d673ec"
FONT = 0x70000
PAGES = [0x67400] + list(range(0x6D000, 0x70000, 0x800))
CHARS = "ABCDEFGHIJKLMNOPQRSTUVWXYZ!?',.:-"
CODE = {c: 0x71 + i for i, c in enumerate(CHARS)}
CODE.update({str(d): 0x04 + d for d in range(10)}, **{" ": 0x20})


def message_bases(rom):
    """Offsets of every message that holds text (any cell other than 0x0000 / 0x0020)."""
    out = []
    for page in PAGES:
        for rec in range(6):
            for half in (0, 0x20):
                base = page + rec * 0x140 + half
                cells = [rom[base + r * 0x40 + i] | rom[base + r * 0x40 + i + 1] << 8
                         for r in range(5) for i in range(0, 32, 2)]
                if 0xFFFF not in cells and any(c not in (0, 0x20) for c in cells):
                    out.append(base)
    return out


def encode_row(text):
    if len(text) > 16:
        raise ValueError(f"{text!r} is {len(text)} characters, the box row holds 16")
    left = (16 - len(text)) // 2
    cells = [0] * left + [CODE[c] for c in text]
    return cells + [0] * (16 - len(cells))


def build(src, script):
    rom = bytearray(src)
    bases = message_bases(src)
    missing = sorted(set(bases) - set(script))
    extra = sorted(set(script) - set(bases))
    if missing or extra:
        raise SystemExit(f"script does not match the ROM: missing {[hex(b) for b in missing]}, "
                         f"unknown {[hex(b) for b in extra]}")
    for ch, t in CODE.items():
        if ch in boldfont.GLYPHS:
            rom[FONT + t * 16:FONT + t * 16 + 16] = tile_bytes(boldfont.pixels(ch), 2)
    for base, rows in script.items():
        if len(rows) > 3:
            raise ValueError(f"{base:#x}: at most 3 rows")
        rows = list(rows) + [""] * (5 - len(rows))
        for r, text in enumerate(rows):
            for i, c in enumerate(encode_row(text)):
                rom[base + r * 0x40 + 2 * i:base + r * 0x40 + 2 * i + 2] = c.to_bytes(2, "little")
    for lb in LABELS:
        draw_label(rom, *lb)
    for off, old, new in MAP_EDITS:
        assert rom[off:off + 2] == old.to_bytes(2, "little"), hex(off)
        rom[off:off + 2] = new.to_bytes(2, "little")
    bs_checksum.fix(rom)
    return bytes(rom)


# Pre-drawn 4bpp labels (BG tiles at ROM 0x72000 + 32*t): inventory screen (map at ROM 0x62800) and the HUD's
# "ZELDA TIME" plate. (tiles, (x0, x1, y0, y1) cleared box, background colour, ink colour, text, font, x, y)
LABELS = [
    ([0x3A7, 0x3A8, 0x3B8, 0x3A9, 0x3AA, 0x3AB, 0x3BB], (0, 56, 0, 8), 9, 1, "TRIFORCE", smallfont, 0, 1),
    ([0x3B0, 0x3B1, 0x3B2, 0x3B3, 0x3B4], (0, 40, 0, 8), 9, 1, "B BUTTON", smallfont, 0, 0),
    ([0x3B5, 0x3B6, 0x3B7, 0x3B9, 0x3BA], (0, 40, 0, 8), 9, 1, "ITEM", smallfont, 0, 0),
    ([0x399, 0x39A, 0x39B], (0, 21, 1, 6), 1, 15, "ZELDA", tinyfont, 1, 1),
]
# tile 0x3B8 is shared by both inventory labels: the B-button row gets the (now blank) 0x3B9 in its place (the
# inventory map is stored three times: 0x62800, 0x9E000, 0x9F000)
MAP_EDITS = [(m + 2 * (11 * 32 + 10), 0x2BB8, 0x2BB9) for m in (0x62800, 0x9E000, 0x9F000)]
TILE4 = 0x72000


def draw_label(rom, tiles, box, bg, ink, text, font, tx, ty):
    from gfxlabel import tile_px as px4
    img = [[0] * (8 * len(tiles)) for _ in range(8)]
    for c, t in enumerate(tiles):
        p = px4(rom[TILE4 + t * 32:TILE4 + t * 32 + 32], 4)
        for y in range(8):
            img[y][c * 8:c * 8 + 8] = p[y]
    x0, x1, y0, y1 = box
    for y in range(y0, y1):
        for x in range(x0, x1):
            img[y][x] = bg
    w, rows = font.render(text)
    if tx + w > x1:
        raise ValueError(f"{text!r} is {w}px, the label has {x1 - tx}")
    for y, row in enumerate(rows):
        for x, on in enumerate(row):
            if on:
                img[ty + y][tx + x] = ink
    for c, t in enumerate(tiles):
        rom[TILE4 + t * 32:TILE4 + t * 32 + 32] = tile_bytes([r[c * 8:c * 8 + 8] for r in img], 4)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("rom")
    ap.add_argument("out")
    ap.add_argument("--bps")
    a = ap.parse_args()
    src = open(a.rom, "rb").read()
    sha = hashlib.sha256(src).hexdigest()
    if sha != SOURCE_SHA256:
        sys.exit(f"not the catalog dump bs_bs_zelda_no_densetsu_dai_3_wa (sha256 {sha})")
    script = yaml.safe_load(open(os.path.join(HERE, "script.en.yml"), encoding="utf-8"))
    out = build(src, script)
    open(a.out, "wb").write(out)
    print("messages", len(script), "sha256", hashlib.sha256(out).hexdigest())
    if a.bps:
        p = bps.create(src, out)
        assert bps.apply(src, p) == out
        open(a.bps, "wb").write(p)
        print("bps", a.bps, len(p), "bytes", hashlib.sha256(p).hexdigest())


if __name__ == "__main__":
    main()
