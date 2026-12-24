#!/usr/bin/env python3
"""Build the reStella View English patch for Kid Klown no Crazy Chase (BS): intro story and ending text.

    build.py ROM OUT_ROM [--bps OUT.bps]

ROM: the user's `Kid Klown no Crazy Chase (Japan) (BS).sfc` (sha256 fa4e1f40...). The story screens draw a 16x16-cell
text map (BG, 2bpp, char base VRAM 0x6000) that the game decompresses from the ROM (LZSS, see lz.py); the font block
is decompressed too. English needs about two letters per 16x16 cell, so the font block is replaced by our own
two-letter cells (tools/translate/latin5x9.py) and both text maps are rebuilt from the English script below. The
recompressed streams are packed into the areas the old streams used (the ROM has no free space) and the scene-table
pointers are moved. Writes the patched ROM (outside the repo), fixes the BS checksum and optionally writes the BPS.
Machine translation by reStella View (AI), unreviewed.
"""
import argparse, hashlib, os, struct, sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, "..", ".."))
sys.path.insert(0, HERE)
import bs_checksum, bps, latin5x9, lz  # noqa: E402

SOURCE_SHA256 = "fa4e1f405091f48019d677c15ed5377ffd1edceffc7375900b44b018282c1755"

FONT = 0x82FEB          # LZ stream: 0x2C00 bytes of 2bpp tiles -> VRAM 0x6000, loaded by the intro and the ending
INTRO = 0x85246         # LZ stream: 80 rows x 32 words text map (5 pages)
ENDING = 0x85727        # LZ stream: 64 rows x 32 words text map (ending)
# scene-table entries (24-bit pointer, VRAM word address, DMA size): intro font, intro text, ending font, ending text
INTRO_FONT_PTR, INTRO_FONT_SIZE = 0x1D617, 0x1D61C
INTRO_TEXT_PTR = 0x1D625
END_FONT_PTR = 0x1D92A
END_TEXT_PTR = 0x1D938
# One cell allocation serves both scenes: the ending's cells come first and stay below tile 0x2C0, so the ending loads
# the first 0x2C00 bytes (its original DMA size) from its own stream; the intro needs more cells and loads all 0x400
# tiles (VRAM 0x6000-0x9FFF; 0x8C00-0x9FFF is empty during the whole intro, checked with VRAM dumps), DMA size 0x4000.
INTRO_TILES, END_TILES = 0x400, 0x2C0

PAL = {"Honey": 0x0800, "Joe": 0x0400, "Kid": 0x0C00, "King": 0x1000}

# (map row, text); a line starting with "<Name>:" gets the speaker colour on its name cells. Text starts at column 1.
# Machine translation by reStella View (AI), unreviewed.
INTRO_SCRIPT = [
    (0, "Ta-daaa! Princess Honey of"),
    (1, "Planet Clown has just been"),
    (2, "kidnapped by Dirty Joe, a"),
    (3, "space pirate who came out"),
    (4, "of nowhere!"),
    (5, "Honey: Waaah~♥ No, no! Not"),
    (6, "  this crew-cut pirate!"),
    (7, "Joe: Uh, hey now..."),

    (15, "Vrooom! Away flees Dirty"),
    (16, "Joe at full speed."),
    (17, "Joe: Nehehe. Want her back?"),
    (18, "  Then hand over Planet"),
    (19, "  Clown! Just kidding,"),
    (20, "  kekeke!"),
    (21, "Honey: Sniff... You creep."),

    (28, "King: Listen well, Kid. You"),
    (29, "  must rescue my daughter!"),
    (30, "Kid: Roger!"),
    (31, "King: A klutz of a foe needs"),
    (32, "  a klutz to fight him. Only"),
    (33, "  you can do it!"),
    (34, "Kid: Roger!... Huh?"),

    (42, "ENEMY SHIP SIGHTED..."),
    (43, "ENEMY SHIP SIGHTED!"),
    (44, "Kid: Hey, Dirty Joe! Let go"),
    (45, "  of Princess Honey! Kiss"),
    (46, "  her and Kid Klown will"),
    (47, "  never forgive you!"),

    (54, "Kaboom! Klutzy as ever, Kid"),
    (55, "pressed the wrong button and"),
    (56, "blew up his own ship!"),
    (57, "Kid: Bleeeargh~!"),
    (58, "Joe: What an idiot! Fine,"),
    (59, "  I'll blast you away with"),
    (60, "  my bombs!"),
    (61, "The stubborn Joe went after"),
    (62, "Kid."),
    (63, "Honey: Ugh, whatever! But"),
    (64, "  what happens to me? And"),
    (65, "  so... let the game begin!"),
    (66, "  Hee-hee♥"),
]

ENDING_SCRIPT = [
    (0, "Kid: Shwatch! I finally"),
    (1, "  saved Princess Honey! Or"),
    (2, "  so I wish."),
    (3, "Congratulations! You found"),
    (4, "all of Honey's heart items,"),
    (5, "so here is the best ending"),
    (6, "for you... ♥"),

    (13, "Honey: Kyaaah! Thank you,"),
    (14, "  Kid Klown!"),
    (15, "Smooch smooch smooch...♥"),
    (16, "Kid: Whoa~! Too much, too"),
    (17, "  much~~~!"),
    (18, "Smooch smooch... smack!♥"),

    (25, "Kid: Wahahaha! I did it, I"),
    (26, "  did it! Now Princess Honey"),
    (27, "  and I can be happy ♪..."),
    (28, "  and tomorrow I'll be the"),
    (29, "  King of Planet Clown!"),

    (37, "King: Well done, Kid. Now"),
    (38, "  Honey can finally marry"),
    (39, "  the groom we chose!"),
    (40, "Honey: Bye-byeee♥"),
    (41, "Kid: Oh no~!"),

    (49, "King: You numbskull! What"),
    (50, "  have you done to Honey's"),
    (51, "  looks?! As punishment,"),
    (52, "  polish the whole castle"),
    (53, "  until it sparkles!"),
    (54, "Kid: Eeek~! That's so"),
    (55, "  unfair~~~!"),
    (56, "Honey: Honestly! You're the"),
    (57, "  worst!"),
]

MAX_CHARS = 30          # columns 1-15


def layout(script):
    """Place words so that few distinct two-letter cells are needed: before each word, one extra space is added
    when that lowers the number of new cells (and the line still fits). Deterministic."""
    seen, out = set(), []
    for row, text in script:
        lead = len(text) - len(text.lstrip(" "))
        words = text.strip(" ").split(" ")
        s = " " * lead
        for wi, w in enumerate(words):
            if wi:
                s += " "
            rest = sum(len(x) + 1 for x in words[wi + 1:])
            best = None
            for extra in ((0, 1) if wi else (0,)):
                cand = s + " " * extra + w
                if len(cand) + rest > MAX_CHARS:
                    continue
                c = cand + " " * (len(cand) % 2)
                new = len({c[i:i + 2] for i in range(0, len(c), 2)} - seen)
                if best is None or new < best[0]:
                    best = (new, cand)
            if best is None:
                raise SystemExit(f"line too long: {text!r}")
            s = best[1]
        c = s + " " * (len(s) % 2)
        seen |= {c[i:i + 2] for i in range(0, len(c), 2)}
        out.append((row, s))
    return out


def cells(text):
    if len(text) % 2:
        text += " "
    return [text[i:i + 2] for i in range(0, len(text), 2)]


def name_cells(text):
    for name in PAL:
        if text.startswith(name + ":"):
            return name, (len(name) + 2) // 2
    return None, 0


def cell_values(tiles):
    """16x16 cells usable for drawing: v, v+1, v+16, v+17 inside the font block; 0 stays the blank cell."""
    return [v for v in range(2, tiles, 2) if not v & 0x10 and v + 17 < tiles]


def draw_cell(font, v, pair):
    pix = [[0] * 16 for _ in range(16)]
    for half, ch in enumerate(pair):
        x0, y0 = 1 + half * 8, 3
        for y, row in enumerate(latin5x9.glyph(ch)):
            for x, c in enumerate(row):
                if c == "#":
                    pix[y0 + y][x0 + x] = 1
    # outline (colour 3) around the ink (colour 1), like the game's own glyphs
    out = [r[:] for r in pix]
    for y in range(16):
        for x in range(16):
            if pix[y][x] == 0 and any(0 <= y + dy < 16 and 0 <= x + dx < 16 and pix[y + dy][x + dx] == 1
                                      for dy in (-1, 0, 1) for dx in (-1, 0, 1)):
                out[y][x] = 3
    for ty in (0, 1):
        for tx in (0, 1):
            o = (v + tx + ty * 16) * 16
            for y in range(8):
                p0 = p1 = 0
                for x in range(8):
                    c = out[ty * 8 + y][tx * 8 + x]
                    p0 |= (c & 1) << (7 - x)
                    p1 |= (c >> 1) << (7 - x)
                font[o + y * 2] = p0
                font[o + y * 2 + 1] = p1


def build_scenes(scenes, tiles):
    """One cell allocation for several scenes, in order: the first scene's cells get the lowest values, so a font
    block cut to fewer tiles still serves it. -> ([text map per scene], font block, [cells used after each scene])."""
    pairs, free, maps, counts = {}, cell_values(tiles), [], []
    rows = layout([(i, t) for i, (script, _) in enumerate(scenes) for _, t in script])
    k = 0
    for script, nrows in scenes:
        m = bytearray(nrows * 64)
        for row, _ in script:
            text = rows[k][1]
            k += 1
            name, ncells = name_cells(text)
            for i, pair in enumerate(cells(text)):
                if pair == "  ":
                    continue
                if pair not in pairs:
                    if not free:
                        raise SystemExit(f"out of font cells at {pair!r} ({len(pairs)} used)")
                    pairs[pair] = free.pop(0)
                struct.pack_into("<H", m, (row * 32 + 1 + i) * 2, pairs[pair] | (PAL[name] if i < ncells else 0))
        maps.append(bytes(m))
        counts.append(len(pairs))
    font = bytearray(tiles * 16)
    for pair, v in pairs.items():
        draw_cell(font, v, pair)
    return maps, bytes(font), counts


def snes_ptr(off):
    """LoROM pointer as the scene table stores it (90:D246 = file 0x85246)."""
    return bytes([off & 0xFF, 0x80 | ((off >> 8) & 0x7F), 0x80 | (off >> 15)])


# The ROM has no free space, so the four new streams are packed into the two areas the old ones used:
# the font stream area and the two text streams' area (first fit, fonts first).
def build(src):
    rom = bytearray(src)
    for p, off in ((INTRO_FONT_PTR, FONT), (END_FONT_PTR, FONT), (INTRO_TEXT_PTR, INTRO), (END_TEXT_PTR, ENDING)):
        assert rom[p:p + 3] == snes_ptr(off), hex(p)
    assert rom[INTRO_FONT_SIZE:INTRO_FONT_SIZE + 2] == b"\x00\x2c"
    (end_map, intro_map), font, (n2, n1) = build_scenes(
        [(ENDING_SCRIPT, len(lz.decompress(src, ENDING)[0]) // 64),
         (INTRO_SCRIPT, len(lz.decompress(src, INTRO)[0]) // 64)], INTRO_TILES)
    assert max(cell_values(INTRO_TILES)[:n2]) + 17 < END_TILES, "ending cells must fit the ending's 0x2C0 tiles"
    end_font, intro_font = font[:END_TILES * 16], font
    notes = [f"ending: {n2} two-letter cells (all below tile {END_TILES:#x}); intro + ending: {n1} of "
             f"{len(cell_values(INTRO_TILES))}"]
    font_area = (FONT, FONT + lz.decompress(src, FONT)[1])
    text_area = (INTRO, ENDING + lz.decompress(src, ENDING)[1])
    assert INTRO + lz.decompress(src, INTRO)[1] == ENDING
    areas = [[font_area[0], font_area[1]], [text_area[0], text_area[1]]]   # [next free, end]
    for data, ptr in ((intro_font, INTRO_FONT_PTR), (end_font, END_FONT_PTR), (intro_map, INTRO_TEXT_PTR),
                      (end_map, END_TEXT_PTR)):
        c = lz.compress(data)
        assert lz.decompress(c, 0)[0] == data
        area = next((a for a in areas if a[0] + len(c) <= a[1]), None)   # first fit
        if area is None:
            raise SystemExit(f"no room for the stream of pointer {ptr:#x} ({len(c)} bytes): {areas}")
        at = area[0]
        assert (at & 0x7FFF) + len(c) <= 0x8000, "stream would cross a LoROM bank"
        rom[at:at + len(c)] = c
        rom[ptr:ptr + 3] = snes_ptr(at)
        area[0] += len(c)
        notes.append(f"stream for pointer {ptr:#x}: {len(c)} bytes at {at:#x}")
    notes.append("bytes left per area: " + ", ".join(str(e - f) for f, e in areas))
    rom[INTRO_FONT_SIZE:INTRO_FONT_SIZE + 2] = struct.pack("<H", INTRO_TILES * 16)
    bs_checksum.fix(rom)
    return bytes(rom), notes


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("rom")
    ap.add_argument("out")
    ap.add_argument("--bps")
    a = ap.parse_args()
    src = open(a.rom, "rb").read()
    if hashlib.sha256(src).hexdigest() != SOURCE_SHA256:
        sys.exit("not the expected ROM (sha256 mismatch)")
    out, notes = build(src)
    open(a.out, "wb").write(out)
    print("\n".join(notes))
    print("sha256", hashlib.sha256(out).hexdigest())
    if a.bps:
        p = bps.create(src, out)
        assert bps.apply(src, p) == out
        open(a.bps, "wb").write(p)
        print("bps", a.bps, len(p), "bytes")


if __name__ == "__main__":
    main()
