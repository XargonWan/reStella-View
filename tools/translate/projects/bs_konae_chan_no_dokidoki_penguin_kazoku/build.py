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


def build(src):
    rom = bytearray(src)
    img, n = logo(rom)
    result_ten(rom)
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
