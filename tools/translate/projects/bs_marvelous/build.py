#!/usr/bin/env python3
"""Build the reStella View English patches for BS Marvelous (all 8 courses: Camp Arnold and Time Athletic, weeks 1-4).

    build.py ROM OUT_ROM [--bps OUT.bps]

ROM: one of the user's eight `BS Marvelous - ... (Japan) (BS SoundLink).sfc` dumps (sha256 checked against SOURCES).
The courses share one engine and one 2bpp label block (ROM 0x52000 = BG3 tile 0x200); the English labels are redrawn
in place (same tile values, so no map changes) with our own small font (tools/translate/smallfont.py). The patched copy
keeps the broadcast header as it is (only the BS checksum is recomputed) and is written outside the repo.
"""
import argparse, hashlib, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, "..", ".."))
import bs_checksum, bps, smallfont  # noqa: E402
from gfxlabel import tile_px, tile_bytes  # noqa: E402

TILE0 = 0x50000  # ROM offset of BG3 2bpp tile value 0 for tiles 0x200-0x2FF (block at 0x52000)

SOURCES = {  # catalog id -> sha256 of the Japanese dump
    "bs_bs_marvelous_camp_arnold_course_dai_1_shuu": "536fffbf52b614f5308f71bfc3de3928da529b18f4482c5f4dd9a7bbfe91f8c9",
    "bs_bs_marvelous_camp_arnold_course_dai_2_shuu": "c327b0365d5ddf2a8ec4e57fa70f7e220ca765ec12c10bb394825069f024f375",
    "bs_bs_marvelous_camp_arnold_course_dai_3_shuu": "bab47e3edd1c6dbd7a632b954429019c7645923ae428e06204edfd92daf7b2e0",
    "bs_bs_marvelous_camp_arnold_course_dai_4_shuu": "30d511fdb273d627943ab518edc7164175fc6f5e7e187db1192353108950379b",
    "bs_bs_marvelous_time_athletic_course_dai_1_shuu": "6a5a0bd0d79b1a67ad787ab49c54b2424f1e89542e4a6e2d42b33a661447cef6",
    "bs_bs_marvelous_time_athletic_course_dai_2_shuu": "72980ba1572deb018bedca3a65dc3319d6758fdea640ec995d01ecf64907ed26",
    "bs_bs_marvelous_time_athletic_course_dai_3_shuu": "912fccfc620f9dc88f18b5cf4cbc0141422142e422adc8337d6264e421a023e7",
    "bs_bs_marvelous_time_athletic_course_dai_4_shuu": "f8774dae06a0c1647a3e563c1a6357ca098280cd8de7baa608eafafb166f48cc",
}


class Label:
    """Tiles `grid` (rows of tile values) form one image; `box` (x0, y0, x1, y1) is cleared to `bg` and the English
    `lines` [(y, text)] are drawn centred in it in colour `ink`, with an `outline` colour around the ink if given."""

    def __init__(self, name, grid, box, lines, ink, bg, outline=None):
        self.name, self.grid, self.box, self.lines = name, grid, box, lines
        self.ink, self.bg, self.outline = ink, bg, outline


LABELS = [
    # status screen (START): heading, ink 1 on 2
    Label("today", [list(range(0x240, 0x247)), list(range(0x250, 0x257))], (0, 0, 56, 16),
          [(1, "TODAY'S"), (9, "RESULTS")], ink=1, bg=2),
    # status screen badges (blue ITEM, green CARD; the arrow tips 0x223/0x22F are kept), white ink, dark outline
    Label("item", [[0x220, 0x221, 0x222], [0x230, 0x231, 0x232]], (1, 2, 24, 14), [(4, "ITEM")], ink=2, bg=3,
          outline=1),
    Label("card", [[0x200, 0x201, 0x22E], [0x210, 0x211, 0x23E]], (1, 2, 24, 14), [(4, "CARD")], ink=2, bg=3,
          outline=1),
    # framed labels 32x16 (frame kept)
    Label("card_frame", [[0x2E8, 0x2E9, 0x2EA, 0x2EB], [0x2F8, 0x2F9, 0x2FA, 0x2FB]], (4, 4, 28, 13),
          [(5, "CARD")], ink=2, bg=3, outline=1),
    Label("item_frame", [[0x2EC, 0x2ED, 0x2EE, 0x2EF], [0x2FC, 0x2FD, 0x2FE, 0x2FF]], (4, 4, 28, 13),
          [(5, "ITEM")], ink=2, bg=3, outline=1),
    # X menu over the field (transparent background), white ink, dark outline
    Label("call", [[0x249, 0x24A, 0x24B], [0x259, 0x25A, 0x25B]], (0, 0, 24, 16), [(5, "CALL")], ink=2, bg=0,
          outline=1),
    Label("quit", [[0x204, 0x205, 0x206], [0x214, 0x215, 0x216]], (0, 0, 24, 16), [(5, "QUIT")], ink=2, bg=0,
          outline=1),
    Label("return", [list(range(0x207, 0x20C)), list(range(0x217, 0x21C))], (0, 0, 40, 16), [(5, "RETURN")], ink=2,
          bg=0, outline=1),
]


def get(rom, v):
    return tile_px(rom[TILE0 + v * 16:TILE0 + v * 16 + 16], 2)


def draw(rom, lb):
    W, H = 8 * len(lb.grid[0]), 8 * len(lb.grid)
    img = [[0] * W for _ in range(H)]
    for r, row in enumerate(lb.grid):
        for c, v in enumerate(row):
            p = get(rom, v)
            for y in range(8):
                for x in range(8):
                    img[r * 8 + y][c * 8 + x] = p[y][x]
    if all(px == 0 for row in img for px in row):
        return False  # label absent in this course (Time Athletic has no CARD badge)
    x0, y0, x1, y1 = lb.box
    for y in range(y0, y1):
        for x in range(x0, x1):
            img[y][x] = lb.bg
    ink = [[False] * W for _ in range(H)]
    for ty, text in lb.lines:
        w, rows = smallfont.render(text)
        pad = 2 if lb.outline is not None else 0
        if w + pad > x1 - x0:
            raise ValueError(f"{lb.name}: {text!r} is {w}px, box is {x1 - x0 - pad}px")
        tx = x0 + (x1 - x0 - w) // 2
        for y in range(7):
            for x in range(w):
                if rows[y][x]:
                    ink[ty + y][tx + x] = True
    for y in range(y0, y1):
        for x in range(x0, x1):
            if ink[y][x]:
                img[y][x] = lb.ink
            elif lb.outline is not None and any(0 <= y + dy < H and 0 <= x + dx < W and ink[y + dy][x + dx]
                                                for dy in (-1, 0, 1) for dx in (-1, 0, 1)):
                img[y][x] = lb.outline
    for r, row in enumerate(lb.grid):
        for c, v in enumerate(row):
            px = [line[c * 8:c * 8 + 8] for line in img[r * 8:r * 8 + 8]]
            rom[TILE0 + v * 16:TILE0 + v * 16 + 16] = tile_bytes(px, 2)
    return True


# The tail of the old ITEM badge text reaches into the lower arrow-tip tile 0x233; redraw that tile as a plain tip
# (the same edge as the CARD badge's 0x23F).
TIP_233 = ["33333331", "33333312", "33333122", "33331222", "33312222", "33122222", "31222222", "12222222"]


def build(src):
    rom = bytearray(src)
    done = [lb.name for lb in LABELS if draw(rom, lb)]
    if "item" in done:
        rom[TILE0 + 0x233 * 16:TILE0 + 0x234 * 16] = tile_bytes([[int(c) for c in r] for r in TIP_233], 2)
    bs_checksum.fix(rom)
    return bytes(rom), done


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("rom")
    ap.add_argument("out")
    ap.add_argument("--bps")
    a = ap.parse_args()
    src = open(a.rom, "rb").read()
    sha = hashlib.sha256(src).hexdigest()
    if sha not in SOURCES.values():
        sys.exit(f"not one of the expected BS Marvelous dumps (sha256 {sha})")
    out, done = build(src)
    open(a.out, "wb").write(out)
    print("labels", done, "sha256", hashlib.sha256(out).hexdigest())
    if a.bps:
        p = bps.create(src, out)
        assert bps.apply(src, p) == out
        open(a.bps, "wb").write(p)
        print("bps", a.bps, len(p), "bytes")


if __name__ == "__main__":
    main()
