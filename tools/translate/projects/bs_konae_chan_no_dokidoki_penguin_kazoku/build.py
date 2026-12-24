#!/usr/bin/env python3
"""Build the reStella View English patch for Konae-chan no Dokidoki Penguin Kazoku (BS).

    build.py ROM OUT_ROM [--bps OUT.bps] [--preview LOGO.png]

ROM: the user's `Konae-chan no Dokidoki Penguin Kazoku (Japan) (BS).sfc` (sha256 c0b0e30d...). Writes the patched
copy (outside the repo), fixes the BS checksum and optionally writes the BPS. Text: the title logo (BG) and the two
sprite labels of the stage/pause tally; everything else in the game is already English (PUSH START, STAGE, PAUSE,
STAGE Time). Glyphs are reStella View's own (tools/translate/boldfont.py, smallfont.py); no font data is copied.
"""
import argparse, collections, hashlib, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, "..", ".."))
from gfxlabel import tile_px, tile_bytes  # noqa: E402
from bgpaint import read_rect, write_rect, text_layer, stamp  # noqa: E402
import boldfont, smallfont, bps, bs_checksum  # noqa: E402

SOURCE_SHA256 = "c0b0e30d93f1933582ad424e3e3acee58ba7f492af09365e233077562076af5a"

# title screen BG: 4bpp, tile v at 0x24400 + v*32 (uploaded to VRAM 0x4000), 32x32 map at 0x29000. The logo is
# palette 3, tiles 0x100-0x1A9 (VRAM 0x6000-0x753F), map rows 2-8; tiles 0x1AA-0x1FF are blank and unused.
TILES, MAP = 0x24400, 0x29000
ATTR = 0x0C00  # palette 3
LOGO_ROW, LOGO_COL, LOGO_W, LOGO_H = 2, 1, 30, 7
FILL, OUTLINE, SHINE, SHADOW = 15, 10, 1, 3  # light pink, pink outline, white, grey shadow (original logo indices)
KEEP_TO = 80  # "KONAE" ends at x=79 of the logo rect; the kana after it are replaced

# sprite labels (4bpp, two copies of the sprite sheet in the ROM): 16x16 glyphs as tile pairs, top row at +0,
# bottom row at +0x200. Tiles 0-1 = "ten" (points), tiles 2-13 = "nokori jikan" (time left).
SPRITES = (0x16800, 0x1A800)
S_FILL, S_OUTLINE = 11, 14


def logo(rom):
    img = read_rect(rom, TILES, MAP, 32, LOGO_ROW, LOGO_COL, LOGO_W, LOGO_H)
    # background per tile row: the most common index of that row; rows 7-8 carry the ice band (tiles 0x17F/0x18F)
    bg_rows = []
    for r in range(LOGO_H):
        if LOGO_ROW + r in (7, 8):
            t = 0x17F if LOGO_ROW + r == 7 else 0x18F
            bg_rows += tile_px(rom[TILES + t * 32:TILES + t * 32 + 32])
        else:
            cnt = collections.Counter(v for y in range(8) for v in img[r * 8 + y])
            bg_rows += [[cnt.most_common(1)[0][0]] * 8 for _ in range(8)]
    bg = lambda x, y: bg_rows[y][x % 8]  # noqa: E731
    # keep "KONAE" (line 1, ends before the first empty column after x=60), clear the rest
    keep_to = KEEP_TO
    for y in range(LOGO_H * 8):
        for x in range(LOGO_W * 8):
            if y >= 24 or x >= keep_to:
                img[y][x] = bg(x, y)
    w1, l1 = text_layer("-CHAN'S THRILLING", boldfont.GLYPHS, sx=1, sy=2)
    stamp(img, l1, keep_to + 3, 9, SHADOW)
    stamp(img, l1, keep_to + 2, 8, FILL, OUTLINE)
    w2, l2 = text_layer("PENGUIN FAMILY", boldfont.GLYPHS, sx=2, sy=2, gap=1, space=4)
    x2 = (LOGO_W * 8 - w2) // 2
    stamp(img, l2, x2 + 2, 30, SHADOW)
    stamp(img, l2, x2, 28, FILL, OUTLINE)
    for ly in (0, 1):  # a light top edge on the big letters, like the original glyphs
        for lx, v in enumerate(l2[ly]):
            if v:
                img[28 + ly][x2 + lx] = SHINE
    # free values: every logo tile (only this map uses palette 3 / values 0x100-0x1FF) except the two ice tiles
    used_elsewhere = set()
    for i in range(1024):
        r, c = divmod(i, 32)
        if LOGO_ROW <= r < LOGO_ROW + LOGO_H and LOGO_COL <= c < LOGO_COL + LOGO_W:
            continue
        used_elsewhere.add((rom[MAP + 2 * i] | rom[MAP + 2 * i + 1] << 8) & 0x3FF)
    free = [v for v in range(0x100, 0x200) if v not in used_elsewhere]
    n = write_rect(rom, TILES, MAP, 32, LOGO_ROW, LOGO_COL, img, free, ATTR)
    return img, n


def sprite_label(rom, base, first, count, text, glyphs, sx=1, sy=2, gap=1, y=1, outline=True):
    """Repaint `count` 8x16 sprite columns starting at tile `first` with outlined text, centred."""
    W = count * 8
    img = [[0] * W for _ in range(16)]
    w, layer = text_layer(text, glyphs, sx=sx, sy=sy, gap=gap)
    if w + (2 if outline else 0) > W:
        raise ValueError(f"{text!r} is {w}px, room {W}")
    if outline:
        stamp(img, layer, (W - w) // 2, y, S_FILL, S_OUTLINE)
    else:  # too small for an outline: dark ink only, like the original small kana
        stamp(img, layer, (W - w) // 2, y, S_OUTLINE)
    for c in range(count):
        for half in (0, 1):
            px = [img[half * 8 + yy][c * 8:c * 8 + 8] for yy in range(8)]
            o = base + half * 0x200 + (first + c) * 32
            rom[o:o + 32] = tile_bytes(px)


# stage results panel (BG, 4bpp): "ten" is two 8x8 tiles side by side (values 0x16C, 0x17C of that screen's char
# block), stored twice in the ROM; every copy of the two tiles is redrawn.
RESULT_TEN = (0x2CE00, 0x2D000)  # first copy of the left / right tile; the second copy is found by content
R_FILL, R_OUTLINE = 10, 14


def result_ten(rom):
    import tinyfont
    old = [bytes(rom[o:o + 32]) for o in RESULT_TEN]
    img = [[0] * 16 for _ in range(8)]
    w, layer = text_layer("PTS", tinyfont.GLYPHS, gap=1)
    stamp(img, layer, (16 - w) // 2, 1, R_FILL, R_OUTLINE)
    new = [tile_bytes([row[c * 8:c * 8 + 8] for row in img]) for c in (0, 1)]
    n = 0
    for o_old, b_new in zip(old, new):
        i = rom.find(o_old)
        while i >= 0:
            rom[i:i + 32] = b_new
            n += 1
            i = rom.find(o_old, i + 32)
    return n


# "today's results" panel after a game: sprites. Glyphs = 16x16 sprites (tiles t, t+1, t+16, t+17) in the block
# uploaded to OBJ VRAM 0x0000 from ROM 0x2EAA0 (tile t at +t*32), 32 slots in tiles 0x00-0x7F used only by this
# panel. The layout is a sprite list at 0xA724 (found with probe -trace): a count byte, then 6-byte records
# x, y (signed, from the panel centre 128,48), tile lo, tile hi, attr, size (1 = 16x16). Digit records (attr 0x24,
# tiles 0x80+) are kept; every label and unit record is rewritten.
PANEL_GLYPHS, PANEL_LIST, PANEL_RECORDS = 0x2EAA0, 0xA724, 54
P_FILL, P_OUTLINE, P_ATTR = 10, 14, 0x26
PANEL_SLOTS = [r * 0x20 + c * 2 for r in range(4) for c in range(8)]
PANEL_ROWS = [(-12, "TODAY'S RESULTS", None), (12, "PENGUINS SAVED", -96), (36, "CHESTS OPENED", -96),
              (60, "STAGES CLEARED", -96), (96, "SCORE", -96)]


def panel(rom):
    o = PANEL_LIST
    assert rom[o] == PANEL_RECORDS
    recs = [bytes(rom[o + 1 + 6 * i:o + 7 + 6 * i]) for i in range(PANEL_RECORDS)]
    keep = [r for r in recs if r[4] != P_ATTR]  # digits
    cells, out = {}, []
    for y, text, x0 in PANEL_ROWS:
        w, layer = text_layer(text, boldfont.GLYPHS, sx=1, sy=2, gap=1, space=3)
        n = (w + 2 + 15) // 16
        img = [[0] * (n * 16) for _ in range(16)]
        stamp(img, layer, (n * 16 - w) // 2, 1, P_FILL, P_OUTLINE)
        x = -n * 8 if x0 is None else x0
        for c in range(n):
            cell = tuple(tuple(row[c * 16:c * 16 + 16]) for row in img)
            if not any(any(r) for r in cell):
                continue
            if cell not in cells:
                if len(cells) == len(PANEL_SLOTS):
                    raise ValueError("results panel: more glyph cells than the 32 slots")
                t = PANEL_SLOTS[len(cells)]
                cells[cell] = t
                for half_y in (0, 1):
                    for half_x in (0, 1):
                        px = [list(cell[half_y * 8 + yy][half_x * 8:half_x * 8 + 8]) for yy in range(8)]
                        a = PANEL_GLYPHS + (t + half_y * 16 + half_x) * 32
                        rom[a:a + 32] = tile_bytes(px)
            out.append(bytes([(x + c * 16) & 0xFF, y & 0xFF, cells[cell], 0, P_ATTR, 1]))
    recs = keep + out
    if len(recs) > PANEL_RECORDS:
        raise ValueError(f"results panel: {len(recs)} records, room {PANEL_RECORDS}")
    rom[o] = len(recs)
    rom[o + 1:o + 1 + 6 * PANEL_RECORDS] = b"".join(recs) + bytes(rom[o + 1 + 6 * len(recs):o + 1 + 6 * PANEL_RECORDS])
    return len(cells), len(recs)


# Continue / Quit bar under the panel: BG 4bpp, tiles at ROM 0x2A080 + v*32 (VRAM 0x4000), map rows at 0x1EA00 and
# 0x1EA40 (32 words each). "tsudukeru" = cells 7-14 (values 0x4C-0x4F, 0x6C-0x6F over 0x5C.., 0x7C..), palette 7;
# "yameru" = cells 19-24 (0x0C-0x0F, then "ru" 0x6E/0x6F shared with tsudukeru), palette 6. Ink 6 on paper 3.
BAR_TILES, BAR_MAP = 0x2A080, 0x1EA00
BAR_INK, BAR_PAPER, BAR_BLANK = 6, 3, 0x2F


# St.GIGA postcard after Quit (score and password to mail in): BG 4bpp, same tiles as the bar (ROM 0x2A080),
# 32x32 map at 0x1EC00, ink 14 on paper 1, palette 7. Each pre-drawn Japanese label is repainted as a rectangle
# (row, col, w, h) of that map; tile values only those rectangles use are reused for the new tiles. The postal
# code boxes, "2-4-12", the lines and the score/password digits (written by the game) are kept. Values 0x200-0x25F
# are NOT from 0x2A080: the game uploads ROM 0x31C40 (96 tiles: digits, the score box labels) over them, so the two
# score-box rectangles use that block (tile v at 0x2DC40 + v*32) and only values of that range.
CARD_MAP, CARD_INK, CARD_PAPER, CARD_ATTR = 0x1EC00, 14, 1, 0x1C00
BOX_TILES, BOX_FIRST, BOX_END = 0x2DC40, 0x200, 0x260
CARD_BLANK = 0x1FB  # plain paper tile of the card
CARD_LINES = [  # (row, col, w, h), [(text, font, sy, y, align)]
    ((9, 3, 11, 2), [("JINGUMAE SHIBUYA", "small", 2, 1, "c")]),
    ((15, 3, 11, 2), [("ST.GIGA", "bold", 2, 1, "c")]),
    ((18, 2, 13, 5), [("NAE YUKI'S", "bold", 2, 1, "c"), ("ASHITA NI NAREBA", "small", 2, 17, "c"),
                      ("DESK", "small", 1, 32, "r")]),
    ((5, 18, 5, 10), [("ADDRESS", "small", 2, 1, "l"), ("NAME", "small", 2, 17, "l"), ("AGE", "small", 2, 33, "l"),
                      ("JOB", "small", 2, 49, "l"), ("PHONE", "small", 2, 65, "l")]),
    ((16, 18, 8, 2), [("STAGE-SCORE", "small", 2, 1, "l")]),
    ((20, 18, 8, 2), [("PASSWORD", "small", 2, 1, "l")]),
]


def postcard(rom):
    fonts = {"bold": boldfont.GLYPHS, "small": smallfont.GLYPHS}
    inside = set()
    for (row, col, w, h), _ in CARD_LINES:
        inside |= {(r, c) for r in range(row, row + h) for c in range(col, col + w)}
    word = lambda r, c: rom[CARD_MAP + 2 * (r * 32 + c)] | rom[CARD_MAP + 2 * (r * 32 + c) + 1] << 8  # noqa: E731
    mine = {word(r, c) & 0x3FF for r, c in inside}
    others = {word(r, c) & 0x3FF for r in range(32) for c in range(32) if (r, c) not in inside}
    others |= {rom[BAR_MAP + i] | (rom[BAR_MAP + i + 1] & 3) << 8 for i in range(0, 0x80, 2)}
    pools = {False: sorted(v for v in mine - others if v < BOX_FIRST),
             True: sorted(v for v in mine - others if BOX_FIRST <= v < BOX_END)}
    used = 0
    for (row, col, w, h), lines in CARD_LINES:
        box = any(BOX_FIRST <= word(r, c) & 0x3FF < BOX_END for r in range(row, row + h) for c in range(col, col + w))
        img = [[CARD_PAPER] * (w * 8) for _ in range(h * 8)]
        for text, font, sy, y, align in lines:
            tw, layer = text_layer(text, fonts[font], sx=1, sy=sy, gap=1, space=3 if font == "small" else 4)
            if tw > w * 8:
                raise ValueError(f"{text!r} is {tw}px, room {w * 8}")
            x = {"l": 1, "c": (w * 8 - tw) // 2, "r": w * 8 - tw - 1}[align]
            stamp(img, layer, x, y, CARD_INK)
        # only the columns with ink get new tiles; the other cells become the card's blank tile
        ink = [c for c in range(w) if any(v != CARD_PAPER for y in range(h * 8) for v in img[y][c * 8:c * 8 + 8])]
        c0, c1 = ink[0], ink[-1] + 1
        for r in range(row, row + h):
            for c in list(range(col, col + c0)) + list(range(col + c1, col + w)):
                rom[CARD_MAP + 2 * (r * 32 + c):CARD_MAP + 2 * (r * 32 + c) + 2] = (CARD_ATTR | CARD_BLANK).to_bytes(2, "little")
        sub = [line[c0 * 8:c1 * 8] for line in img]
        n = write_rect(rom, BOX_TILES if box else BAR_TILES, CARD_MAP, 32, row, col + c0, sub, pools[box], CARD_ATTR)
        pools[box], used = pools[box][n:], used + n
    return used


def bar(rom):
    def paint(text, values, first_col, ncells, pal):
        W = ncells * 8
        img = [[BAR_PAPER] * W for _ in range(16)]
        w, layer = text_layer(text, boldfont.GLYPHS, sx=1, sy=2, gap=1, space=4)
        if w > W:
            raise ValueError(f"{text!r} is {w}px, room {W}")
        stamp(img, layer, (W - w + 1) // 2, 1, BAR_INK)
        for c in range(ncells):
            for half in (0, 1):
                v = values[c] + 16 * half
                a = BAR_TILES + v * 32
                rom[a:a + 32] = tile_bytes([img[half * 8 + yy][c * 8:c * 8 + 8] for yy in range(8)])
                m = BAR_MAP + 0x40 * half + 2 * (first_col + c)
                rom[m:m + 2] = (v | pal << 10).to_bytes(2, "little")
    paint("CONTINUE", [0x4C, 0x4D, 0x4E, 0x4F, 0x6C, 0x6D, 0x6E, 0x6F], 7, 8, 7)
    # QUIT in the 4 "yame" cells, centred in the 6-cell slot: the two "ru" cells become blank bar cells
    paint("QUIT", [0x0C, 0x0D, 0x0E, 0x0F], 20, 4, 6)
    for half in (0, 1):
        for col in (19, 24):
            m = BAR_MAP + 0x40 * half + 2 * col
            rom[m:m + 2] = (BAR_BLANK | 6 << 10).to_bytes(2, "little")


def build(src):
    rom = bytearray(src)
    img, n = logo(rom)
    result_ten(rom)
    panel(rom)
    bar(rom)
    postcard(rom)
    for base in SPRITES:
        sprite_label(rom, base, 0, 2, "PTS", smallfont.GLYPHS, sy=1, gap=1, y=8, outline=False)
        sprite_label(rom, base, 2, 12, "TIME LEFT", boldfont.GLYPHS, sy=2, y=1)
    bs_checksum.fix(rom)
    return bytes(rom), img, n


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("rom")
    ap.add_argument("out")
    ap.add_argument("--bps")
    ap.add_argument("--preview")
    a = ap.parse_args()
    src = open(a.rom, "rb").read()
    if hashlib.sha256(src).hexdigest() != SOURCE_SHA256:
        sys.exit("not the expected ROM (sha256 mismatch)")
    out, img, n = build(src)
    open(a.out, "wb").write(out)
    print("logo tiles", n, "output sha256", hashlib.sha256(out).hexdigest())
    if a.preview:
        from PIL import Image
        im = Image.new("L", (len(img[0]), len(img)))
        im.putdata([v * 17 for row in img for v in row])
        im.resize((im.width * 4, im.height * 4), Image.NEAREST).save(a.preview)
    if a.bps:
        p = bps.create(src, out)
        assert bps.apply(src, p) == out
        open(a.bps, "wb").write(p)
        print("bps", a.bps, len(p), "bytes", hashlib.sha256(p).hexdigest())


if __name__ == "__main__":
    main()
