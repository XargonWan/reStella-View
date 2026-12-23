#!/usr/bin/env python3
"""Build the reStella View English patch for Space Invaders - The Original Game (BS).

    build.py ROM FONT_VRAM OUT_ROM [--bps OUT.bps]

ROM: the user's `Space Invaders - The Original Game (Japan).bs` (sha256 a7ce2926...). FONT_VRAM: a VRAM dump of
the arcade screen (`boot_check.py` with PROBEARGS=-dump, any frame showing SCORE<1>); the game's own 8x8 Latin font
is read from it (2bpp at VRAM 0x8000), so no font data is stored here. Writes the patched ROM (outside the repo),
fixes the BS checksum and optionally writes the BPS.
"""
import argparse, hashlib, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, "..", ".."))
from gfxlabel import Pool, Label, relabel, font_from_vram  # noqa: E402
import bs_checksum, bps  # noqa: E402

SOURCE_SHA256 = "a7ce2926ffa11ca14c35e10283ae7dff7fe3288d99dd97535fcb635d0c38710b"

# title menu: tiles from 0x227E0 (value 1), 13x6 map at 0x22E80; value 0x21 = the cursor arrow (kept)
TITLE = Pool(0x227C0, [(0x22E80, 13, 6)])
TITLE_LABELS = [
    Label(0x22E80, 13, 0, 0, 13, 2, [(4, "ORIGINAL MODE")]),
    Label(0x22E80, 13, 2, 0, 9, 2, [(4, "VERSUS")]),
    Label(0x22E80, 13, 4, 0, 13, 2, [(4, "OPTIONS")]),
]

# game select (32x28 map 0x299C0) and versus match length (32x28 map 0x2A2C8) share one tile pool (value v at 0x27FE0 + v*32);
# value 4 is the panel background, 0x2A1C0 holds the cabinet picture map (kept)
SEL, VS = 0x299C0, 0x2A2C8
SELECT = Pool(0x27FE0, [(SEL, 32, 28), (VS, 32, 28), (0x2A1C0, 132, 1)], blank=4)
SELECT_LABELS = [
    Label(SEL, 32, 4, 4, 24, 2, [(4, "SELECT A GAME")], align="center"),
    Label(SEL, 32, 8, 7, 11, 2, [(4, "TABLE B&W")]),
    Label(SEL, 32, 11, 7, 11, 2, [(4, "TABLE CELLO")]),
    Label(SEL, 32, 14, 7, 11, 2, [(4, "TABLE COLOR")]),
    Label(SEL, 32, 17, 7, 11, 2, [(4, "UPRIGHT")]),
    Label(SEL, 32, 21, 7, 16, 2, [(4, "BACK TO MENU")]),
    Label(VS, 32, 4, 4, 24, 2, [(4, "SELECT A MATCH")], align="center"),
    Label(VS, 32, 9, 7, 11, 2, [(4, "1 ROUND")]),
    Label(VS, 32, 12, 7, 11, 2, [(4, "BEST OF 3")]),
    Label(VS, 32, 15, 7, 11, 2, [(4, "BEST OF 5")]),
    Label(VS, 32, 21, 7, 16, 2, [(4, "BACK TO MENU")]),
]

# options: tiles from 0x1D242 (value 1), labels are 16x2 records from 0x1DD12
OPT = 0x1DD12
# (2bpp, values 0-0xAF at 0x1D222); value records (3, 1500PTS, ...) follow at 0x1DED2, the two sound values are
# 7x2 cells interleaved (top rows 0x1DF92/0x1DFA0, bottom rows 0x1DFB2/0x1DFC0)
OPTIONS = Pool(0x1D222, [(OPT, 16, 14), (0x1DED2, 124, 1)], bpp=2)
OPTIONS_LABELS = [
    Label(OPT, 16, 0, 0, 16, 2, [(4, "OPTIONS")]),  # a record starting with an empty cell is not drawn
    Label(OPT, 16, 2, 0, 14, 2, [(4, "PLAYER STOCK")]),
    Label(OPT, 16, 4, 0, 14, 2, [(4, "EXTEND")]),
    Label(OPT, 16, 6, 0, 14, 2, [(4, "SOUND")]),
    Label(OPT, 16, 12, 0, 16, 2, [(4, "BACK TO MENU")]),
    Label.rows([0x1DF92, 0x1DFB2], 7, [(4, "STEREO")], align="right"),
    Label.rows([0x1DFA0, 0x1DFC0], 7, [(4, "MONO")], align="right"),
]


# versus player panels (1P/2P): BG3 2bpp, tile v at 0x11FA0 + v*16 (v = entry & 0x3FF). The panel map at 0x13500 is
# 16 words wide and holds each row twice (one copy per panel); value records (8x2) follow at 0x13860:
# easy, normal, hard, infinite, then the stock digits and the cursor (kept). Column 4 of a label row is the cursor.
P = 0x13500
VERSUS = Pool(0x11FA0, [(P, 16, 27), (0x13860, 96, 1)], bpp=2)
VERSUS_LABELS = [
    Label.rows([P + 0x20 + 10, P + 0x60 + 10], 6, [(4, "LEVEL")], fg=1, outline=2),
    Label.rows([P + 0x40 + 10, P + 0x80 + 10], 6, [(4, "LEVEL")], fg=1, outline=2),
    Label.rows([P + 0xE0 + 8, P + 0x120 + 8], 8, [(4, "NORMAL")], align="center", fg=1, outline=2),
    Label.rows([P + 0x100 + 8, P + 0x140 + 8], 8, [(4, "NORMAL")], align="center", fg=1, outline=2),
    Label.rows([P + 0x1E0 + 10, P + 0x220 + 10], 6, [(4, "STOCK")], fg=1, outline=2),
    Label.rows([P + 0x200 + 10, P + 0x240 + 10], 6, [(4, "STOCK")], fg=1, outline=2),
    Label.rows([0x13860, 0x13870], 8, [(4, "EASY")], align="center", fg=1, outline=2),
    Label.rows([0x13880, 0x13890], 8, [(4, "NORMAL")], align="center", fg=1, outline=2),
    Label.rows([0x138A0, 0x138B0], 8, [(4, "HARD")], align="center", fg=1, outline=2),
    Label.rows([0x138C0, 0x138D0], 8, [(4, "INFINITE")], align="center", fg=1, outline=2),
]


def build(rom, font):
    rom = bytearray(rom)
    report = {}
    for name, pool, labels in (("title", TITLE, TITLE_LABELS), ("select", SELECT, SELECT_LABELS),
                               ("options", OPTIONS, OPTIONS_LABELS), ("versus", VERSUS, VERSUS_LABELS)):
        report[name] = relabel(rom, pool, labels, font)
    bs_checksum.fix(rom)
    return bytes(rom), report


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("rom")
    ap.add_argument("font_vram")
    ap.add_argument("out")
    ap.add_argument("--bps")
    a = ap.parse_args()
    src = open(a.rom, "rb").read()
    if hashlib.sha256(src).hexdigest() != SOURCE_SHA256:
        sys.exit("not the expected ROM (sha256 mismatch)")
    out, report = build(src, font_from_vram(open(a.font_vram, "rb").read(), 0x8000))
    open(a.out, "wb").write(out)
    print(report, "sha256", hashlib.sha256(out).hexdigest())
    if a.bps:
        p = bps.create(src, out)
        assert bps.apply(src, p) == out
        open(a.bps, "wb").write(p)
        print("bps", a.bps, len(p), "bytes")


if __name__ == "__main__":
    main()
