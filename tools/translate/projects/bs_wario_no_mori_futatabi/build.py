#!/usr/bin/env python3
"""Build reStella View's English patch for Wario no Mori - Futatabi (BS).

    build.py ROM OUT_ROM [--bps OUT.bps]

What it changes (details in NOTES.md):
- Every bank-81 text renderer reads one byte per character instead of a two-byte Shift-JIS code, through a new
  128-entry glyph table (`T1`); `0x20` is a blank cell, `0x01-0x03` are the game's button-letter glyphs.
- The glyph slots used by the English text get an 8x8 letter in the top tile and an empty bottom tile, so the lesson
  boxes and the ending can use 8-pixel lines (their line feeds are halved). The font stream is recompressed in place.
- All strings are rewritten from script.json and packed into the old string areas; pointer tables are updated.
The two renderers of the password buffer ($1DA6, at 81:C1F0 and 9C:8578) stay two-byte: the fullwidth letters and
digits keep their slots, so they show the new 8x8 glyphs.
"""
import argparse, hashlib, json, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, "..", ".."))
sys.path.insert(0, HERE)
import biglabel, bs_checksum, bps, latin5x9, wlz  # noqa: E402

ROM_SHA = "aa0335af75bedb508998314651ab9cd112b9ffc8e1f0bbdf6d9dd744b59bfa54"
FONT_STREAMS = [(0x9A652, 0xD34, 2), (0x9959F, 0xFA6, 4)]  # (offset, compressed size, bpp)
ICONS = {0x200: "A", 0x201: "B", 0x202: "Y"}


def _cells(top, bottom, n=8):
    return list(range(top, top + n)) + list(range(bottom, bottom + n))


# graphic label streams: (offset, compressed size, bpp, [(text, tile cells row-major, width px, (bg, ink, shadow))])
LABEL_STREAMS = [
    (0x96CE2, 0x35D, 2, [  # game select panels (VRAM 0x4000, BG3)
        ("EVENT", _cells(0x10, 0x18), 64, (2, 1, 3)),
        ("LESSON", _cells(0x28, 0x38), 64, (2, 1, 3)),
        ("OPTION", _cells(0x40, 0x50), 64, (2, 1, 3)),
    ]),
    (0x976A5, 0x0, 2, [  # difficulty buttons (VS COM)
        ("EASY", _cells(0x00, 0x10, 6), 48, (2, 1, 3)),
        ("NORMAL", _cells(0x06, 0x16, 6), 48, (2, 1, 3), {"gap": 1}),
        ("HARD", _cells(0x20, 0x26, 6), 48, (2, 1, 3)),
    ]),
    (0x97DAD, 0x0, 2, [  # option screen: sound / stereo / mono (outlined on a transparent background)
        ("SOUND", _cells(0x10, 0x20, 6), 48, (0, 1, 3), {"font": "narrow", "gap": 2, "style": "outline"}),
        ("STEREO", _cells(0x16, 0x26, 5), 40, (0, 1, 3), {"font": "narrow", "gap": 1, "style": "outline"}),
        ("MONO", _cells(0x1B, 0x2B, 5), 40, (0, 1, 3), {"font": "narrow", "gap": 2, "style": "outline"}),
    ]),
    (0x97A41, 0x0, 2, [  # lesson menu buttons ("A" + shared "BUTTON" cells)
        ("A", _cells(0x01, 0x11, 2), 16, (2, 1, 3)),
        ("B", _cells(0x04, 0x14, 2), 16, (2, 1, 3)),
        ("X", _cells(0x07, 0x17, 2), 16, (2, 1, 3)),
        ("Y", _cells(0x21, 0x31, 2), 16, (2, 1, 3)),
        ("BUTTON", [0x03, 0x24, 0x25, 0x26, 0x27, 0x28, 0x13, 0x34, 0x35, 0x36, 0x37, 0x38], 48, (2, 1, 3),
         {"gap": 1}),
        ("DIAMONDS", _cells(0x40, 0x50), 64, (2, 1, 3), {"gap": 1}),
        ("CHAINS", _cells(0x2A, 0x3A, 6), 48, (2, 1, 3), {"gap": 1}),
        ("OTHER", _cells(0x49, 0x59, 6), 48, (2, 1, 3), {"gap": 1}),
    ]),
    (0xE3027, 0x0, 2, [  # event menu buttons, relaid out (map cells rewritten in EVENT_BUTTON_CELLS)
        ("ROUND ATTACK", list(range(0, 10)) + list(range(10, 20)), 80, (2, 1, 3), {"font": "narrow", "gap": 1}),
        ("TIME ATTACK", list(range(20, 30)) + list(range(30, 40)), 80, (2, 1, 3), {"font": "narrow", "gap": 1}),
        ("COIN ATTACK", list(range(40, 50)) + list(range(50, 60)), 80, (2, 1, 3), {"font": "narrow", "gap": 1}),
    ]),
]
# map cells of the event menu buttons (map stream 0xE2EE9): button k uses stream tiles 20k..20k+19 = map 0x260+
EVENT_BUTTON_CELLS = [(r, 11 + c, 0x260 + 20 * k + c + 10 * h)
                      for k, r0 in enumerate((9, 15, 21)) for h, r in enumerate((r0, r0 + 1)) for c in range(10)]
# pictures stored as 128-pixel-wide 4bpp bitmaps (sprite sheets): stream -> [(clear rect x0,y0,x1,y1, bg colour,
# text, style)]; style "big" = our bold capitals with drop shadow, "small" = latin5x9 capitals with drop shadow
BITMAP_EDITS = {
    0xC1CB9: [  # option screen controller panels (sprites): type A, then type B
        ((64, 8, 114, 24), 4, "TYPE A", "big"),
        ((75, 36, 112, 44), 4, "KICK", "small"), ((62, 48, 114, 56), 4, "LIFT ALL", "small"),
        ((62, 60, 114, 68), 4, "LIFT ONE", "small"),
        ((64, 88, 114, 104), 4, "TYPE B", "big"),
        ((62, 116, 114, 124), 4, "LIFT ONE", "small"), ((75, 128, 112, 136), 4, "KICK", "small"),
        ((62, 140, 114, 148), 4, "LIFT ALL", "small"),
    ],
}
INK, SHADOW = 1, 7
# text drawn into background tiles: (tile stream, map stream, map width in screens, bpp) -> regions
# region: (screen, row0, row1, col0, col1, blank tile, kind, text); kind "para" = wrapped latin5x9 lines (bg 2,
# ink 4), "title" = outlined capitals (bg 4, ink 1, outline 3). Tiles used only inside the regions are reallocated.
REGION_TEXT = {
    (0xE468C, 0xE434E, 2, 4): [  # rules pages shown after the title screen
        (0, 3, 5, 5, 27, 0x001, "title", "CLEARING MONSTERS"),
        (0, 11, 15, 4, 28, 0x010, "para", "Line up 3 or more across, down or diagonally, including at least "
                                          "one bomb."),
        (0, 21, 25, 4, 28, 0x010, "para", "These clear diagonally only. Across or down they do not clear."),
        (1, 7, 13, 4, 28, 0x010, "para", "One hit makes it flash. Blow it up again while it is flashing to "
                                         "clear it."),
        (1, 19, 25, 4, 28, 0x010, "para", "One hit changes its colour. Blow it up once more to clear it."),
    ],
}


def _wrap_words(text, width):
    lines, cur = [], ""
    for w in text.split():
        c = (cur + " " + w) if cur else w
        if len(c) <= width:
            cur = c
        else:
            lines.append(cur)
            cur = w
    return lines + [cur]


def build_regions(rom):
    out = {}
    for (toff, moff, screens, bpp), regions in REGION_TEXT.items():
        ts = 8 * bpp
        tiles_data, tused = wlz.decompress(rom, toff)
        tiles_data = bytearray(tiles_data)
        m, mused = wlz.decompress(rom, moff)
        m = bytearray(m)
        ntiles = len(tiles_data) // ts

        def cell(s, r, c):
            return s * 2048 + 2 * (r * 32 + c)
        inside = set()
        for s, r0, r1, c0, c1, *_ in regions:
            inside |= {cell(s, r, c) for r in range(r0, r1) for c in range(c0, c1)}
        refs = {}
        for o in range(0, len(m), 2):
            refs.setdefault((m[o] | m[o + 1] << 8) & 0x3FF, set()).add(o)
        blanks = {reg[5] for reg in regions}
        pool = sorted(t for t in range(ntiles) if t not in blanks and refs.get(t, set()) <= inside)
        newtiles = {}
        for s, r0, r1, c0, c1, blank, kind, text in regions:
            W_, H_ = (c1 - c0) * 8, (r1 - r0) * 8
            if kind == "title":
                img = biglabel.render(text, W_, height=H_, colours=(4, 1, 3), font="narrow", gap=1, style="outline")
                bgc = 4
            else:
                bgc = 2
                img = [[bgc] * W_ for _ in range(H_)]
                lines = _wrap_words(text, W_ // 6)
                if 2 + 10 * len(lines) > H_ + 1:
                    raise SystemExit(f"region text too long: {text!r}")
                for i, line in enumerate(lines):
                    for k, ch in enumerate(line):
                        for y, row in enumerate(latin5x9.glyph(ch)):
                            for x, c in enumerate(row):
                                if c == "#":
                                    img[2 + 10 * i + y][1 + 6 * k + x] = 4
            for r in range(r0, r1):
                for c in range(c0, c1):
                    px = [row[(c - c0) * 8:(c - c0) * 8 + 8] for row in img[(r - r0) * 8:(r - r0) * 8 + 8]]
                    tile = biglabel.to_tiles(px, bpp)[0]
                    if all(p == bgc for row in px for p in row):
                        t = blank
                    elif tile in newtiles:
                        t = newtiles[tile]
                    else:
                        if not pool:
                            raise SystemExit(f"region tiles exhausted at {text!r}")
                        t = pool.pop(0)
                        newtiles[tile] = t
                        tiles_data[t * ts:(t + 1) * ts] = tile
                    o = cell(s, r, c)
                    old = m[o] | m[o + 1] << 8
                    m[o:o + 2] = ((old & 0xFC00) | t).to_bytes(2, "little")
        for t in pool:  # leftover tiles that only the old text used
            tiles_data[t * ts:(t + 1) * ts] = bytes(ts)
        for off, data, used in ((toff, tiles_data, tused), (moff, m, mused)):
            enc = wlz.compress(bytes(data))
            assert wlz.decompress(enc + b"\xff" * 4, 0)[0] == bytes(data)
            out[off] = (enc, used)
    return out
# labels whose tiles sit uncompressed in the ROM: (file offset of tile 0, bpp, [(text, cells, width, colours, opts)])
RAW_LABELS = [
    (0x33400, 4, [  # match result plates (sprites): win / lose, the "!" tile is kept
        ("WIN", _cells(0x67, 0x77, 4), 32, (0xF, 8, 0xF), {"gap": 2}),
        ("LOSE", _cells(0x6B, 0x7B, 4), 32, (0xF, 8, 0xF), {"gap": 1}),
    ]),
]
# small text written over a row of 8x8 tiles: stream -> [(first tile, n tiles, bpp, text, ink, outline)]; the old
# ink is replaced by the dithered background of the HUD panels
TILE_TEXT = {
    # 0x88CB8: [(0x0C, 4, 4, "COIN", 4, 0xA)],  # HUD coin label: left out, it would put the whole 12 KB in-game
    # graphics stream (re-encoded) into the patch for four tiles
}


def build_tile_text(rom):
    out = {}
    for off, edits in TILE_TEXT.items():
        data, used = wlz.decompress(rom, off)
        data = bytearray(data)
        for first, n, bpp, text, ink, outline in edits:
            ts = 8 * bpp
            img = [[0] * (8 * n) for _ in range(8)]
            for k in range(n):
                b = data[(first + k) * ts:(first + k + 1) * ts]
                for y in range(8):
                    for x in range(8):
                        img[y][k * 8 + x] = sum(((b[(p // 2) * 16 + y * 2 + (p & 1)] >> (7 - x)) & 1) << p
                                                for p in range(bpp))
            for y in range(8):
                for x in range(8 * n):
                    if img[y][x] in (ink, outline):
                        img[y][x] = outline if (x + y) & 1 else 0
            mask = [[0] * (8 * n) for _ in range(8)]
            w = 8 * n // len(text)
            for i, ch in enumerate(text):
                for y, r in enumerate(latin5x9.glyph(ch)[:7]):
                    for x, c in enumerate(r):
                        if c == "#":
                            mask[y][i * w + (w - 5) // 2 + x] = 1
            for y in range(8):
                for x in range(8 * n):
                    if mask[y][x]:
                        img[y][x] = ink
                    elif any(0 <= y + dy < 8 and 0 <= x + dx < 8 * n and mask[y + dy][x + dx]
                             for dy in (-1, 0, 1) for dx in (-1, 0, 1)):
                        img[y][x] = outline
            for k in range(n):
                b = bytearray(ts)
                for y in range(8):
                    for x in range(8):
                        for p in range(bpp):
                            if img[y][k * 8 + x] >> p & 1:
                                b[(p // 2) * 16 + y * 2 + (p & 1)] |= 0x80 >> x
                data[(first + k) * ts:(first + k + 1) * ts] = b
        enc = wlz.compress(bytes(data))
        assert wlz.decompress(enc + b"\xff" * 4, 0)[0] == bytes(data)
        out[off] = (enc, used)
    return out
KANJI_ROW = 12
_FW = {" ": 0x8140, ".": 0x8144, ",": 0x8143, "!": 0x8149, "?": 0x8148, "~": 0x8160, "'": 0x8166, ":": 0x8146,
       ";": 0x8147, "-": 0x817C}


def FULLWIDTH_SJIS(ch):
    if "A" <= ch <= "Z":
        return 0x8260 + ord(ch) - 65
    if "a" <= ch <= "z":
        return 0x8281 + ord(ch) - 97
    if "0" <= ch <= "9":
        return 0x824F + ord(ch) - 48
    return _FW[ch]
TABLE_OLD = 0xC472  # u16 per SJIS code - 0x8140
NAMES_OFF, NAME_STRIDE, NAME_LEN = 0xC290, 20, 10
ENDING_OFF, ENDING_END = 0xC390, 0xC472
BOX_WIDTH = {"wrap": 13}
PTR_TABLES = [(0xD0B8, 0xD0E0), (0xD6AB, 0xD6C7), (0xD8A5, 0xD8C1), (0xDD95, 0xDE13)]
CTRL = {"{FD}": 0xFD, "{FE}": 0xFE, "{FF}": 0xFF, "{A1}": 0x01, "{A2}": 0x02, "{A3}": 0x03}
ICON_SJIS = {0x01: 0x8470, 0x02: 0x818F, 0x03: 0x81F2}  # placeholders, replaced below by table lookup

# renderer windows: (file offset of the code that loads a character, original bytes); see NOTES.md
RENDERERS = [
    # (window start, window bytes hex, table operand offset, offset of the source index INC/INX pair, opcode pair)
    (0xD06A, "c220b10ceb c9a083 b01f 38 e94081 f019", 0xD07D, 0xD097, "e60ee60e"),
    (0xD65B, "c220b10ceb c9a083 b01f 38 e94081 f019", 0xD66E, 0xD688, "e60ee60e"),
    (0xD85F, "c220b10ceb c9a083 b01f 38 e94081 f019", 0xD872, 0xD88C, "e60ee60e"),
    (0xDD35, "c220b10ceb c9a083 b01f 38 e94081 f019", 0xDD48, 0xDD62, "e60ee60e"),
    (0xC349, "c220b990c3eb c9a083 b01f 38 e94081 f019", 0xC35D, 0xC377, "e60ee60e"),
    (0xC253, "bf90c281eb c9a083 b01d 38 e94081", 0xC264, 0xC280, "e8e8"),
]
LINE_FEEDS = [(0xD89A, 0x80, 0x40), (0xDD6E, 0x80, 0x40), (0xC385, 0xC0, 0x80)]  # (ADC opcode offset, old, new)

FULLWIDTH = {".": 0x8144, ",": 0x8141, "!": 0x8149, "?": 0x8148, "-": 0x817C, "/": 0x815E, "'": 0x8166,
             '"': 0x8168, "+": 0x817B, "=": 0x8181, "&": 0x8195}
EXTRA_SLOTS = [0xC0, 0xC2, 0xC4, 0xC6, 0xC8]  # kana slots reused for characters without a fullwidth glyph
EXTRA_CHARS = [":", "(", ")", ";", "%"]


def u16(d, o):
    return d[o] | d[o + 1] << 8


def sjis_slot(rom, code):
    return u16(rom, TABLE_OLD + 2 * (code - 0x8140))


def char_slots(rom):
    slots = {}
    for i in range(26):
        slots[chr(65 + i)] = sjis_slot(rom, 0x8260 + i)
        slots[chr(97 + i)] = sjis_slot(rom, 0x8281 + i)
    for i in range(10):
        slots[chr(48 + i)] = sjis_slot(rom, 0x824F + i)
    for ch, code in FULLWIDTH.items():
        slots[ch] = sjis_slot(rom, code)
    for ch, s in zip(EXTRA_CHARS, EXTRA_SLOTS):
        slots[ch] = s
    for ch, s in slots.items():
        assert s and (s & 0x10) == 0, (ch, hex(s))
    return slots


MORE_GLYPHS = {
    "/": ["....#", "....#", "...#.", "..#..", ".#...", "#....", "#...."],
    "+": [".....", "..#..", "..#..", "#####", "..#..", "..#..", "....."],
    "=": [".....", ".....", "#####", ".....", "#####", ".....", "....."],
    "(": ["...#.", "..#..", ".#...", ".#...", ".#...", "..#..", "...#."],
    ")": [".#...", "..#..", "...#.", "...#.", "...#.", "..#..", ".#..."],
    ";": [".....", ".##..", ".##..", ".....", ".##..", ".##..", "..#..", ".#..."],
    "%": ["##..#", "##..#", "...#.", "..#..", ".#...", "#..##", "#..##"],
}


def glyph8(ch):
    """latin5x9 glyph squeezed to 8 rows: rows 0-6 as drawn, the two descender rows merged into row 7."""
    rows = MORE_GLYPHS.get(ch)
    rows = (rows + ["....."] * (9 - len(rows))) if rows else latin5x9.glyph(ch)
    d7, d8 = rows[7], rows[8]
    merged = "".join("#" if (a == "#" and b == ".") or b == "#" else "." for a, b in zip(d7, d8))
    if ch in "pq":
        merged = d7
    return rows[:7] + [merged]


def tile2bpp(rows, ink=3, bg=1):
    b = bytearray(16)
    for y in range(8):
        for x in range(8):
            ch = rows[y][x - 1] if 1 <= x <= len(rows[y]) else "."
            c = ink if ch == "#" else bg
            b[2 * y] |= (c & 1) << (7 - x)
            b[2 * y + 1] |= ((c >> 1) & 1) << (7 - x)
    return bytes(b)


BLANK = tile2bpp(["........"] * 8)


TITLE_FONT = (0x98D4C, 0x853)  # 2bpp 16x16 title font (slot s: top tile s, bottom s + 0x10; map tile = s + 0x100)
TITLE_BLANK = 0xAE
# title banners: map stream -> [(row, first col, end col, English text)]
TITLE_MAPS = {
    0x8366B: [(2, 4, 27, "GAME SELECT")],
    0x83A02: [(2, 4, 27, "LEVEL SELECT")],
    0x8395E: [(2, 4, 27, "COURSE SELECT")],
    0x83CDC: [(2, 7, 26, "ROUND SELECT")],
    0x83C56: [(2, 10, 22, "TARGET TIMES")],
    0x83BBA: [(2, 7, 25, "PLAYER TIMES")],
    0xE2EE9: [(2, 4, 28, "EVENT GAME SELECT")],
    0x83E6D: [(2, 4, 27, "SOUND TEST"), (7, 10, 18, "SOUND"), (11, 10, 18, "SOUND"), (15, 10, 18, "SOUND")],
}


def title_glyph(ch):
    """latin5x9 capital, rows doubled to 13, 1-px outline (colour 3) around ink (colour 1); 8x16 cell."""
    g = latin5x9.glyph(ch)[:7]
    tall = []
    for i, r in enumerate(g):
        tall.append(r)
        if i < 6:
            tall.append(r)
    ink = [[0] * 8 for _ in range(16)]
    for y, r in enumerate(tall):
        for x, c in enumerate(r):
            if c == "#":
                ink[1 + y][1 + x] = 1
    out = [[0] * 8 for _ in range(16)]
    for y in range(16):
        for x in range(8):
            if ink[y][x]:
                out[y][x] = 1
            elif any(0 <= y + dy < 16 and 0 <= x + dx < 8 and ink[y + dy][x + dx]
                     for dy in (-1, 0, 1) for dx in (-1, 0, 1)):
                out[y][x] = 3
    return out


def build_titles(rom):
    """Title banners in English: our letters go into katakana slots of the title font that only these banners used,
    and the banner cells of every map that uses the font are rewritten. Returns {stream: (data, old size)}."""
    font = bytearray(wlz.decompress(rom, TITLE_FONT[0])[0])
    maps = {}
    used = set()
    for mo, regions in TITLE_MAPS.items():
        m = bytearray(wlz.decompress(rom, mo)[0])
        maps[mo] = m
        for r, c0, c1, _ in regions:
            for c in range(c0, c1):
                for rr in (r, r + 1):
                    t = (m[2 * (rr * 32 + c)] | m[2 * (rr * 32 + c) + 1] << 8) & 0x3FF
                    if 0x100 <= t < 0x260:
                        used.add((t - 0x100) & ~0x10)
    chars = sorted({ch for regions in TITLE_MAPS.values() for *_, text in regions for ch in text if ch != " "})
    free = sorted(s for s in used if s not in (TITLE_BLANK, TITLE_BLANK + 1))
    if len(free) < len(chars):
        raise SystemExit(f"title font: {len(chars)} letters, {len(free)} slots")
    slot = dict(zip(chars, free))
    # every map that loads this font is listed here: check no cell outside the banners uses it, then keep only our
    # letters (and the blank) in the font
    for mo, regions in TITLE_MAPS.items():
        m = maps[mo]
        inside = {(rr, c) for r, c0, c1, _ in regions for c in range(c0, c1) for rr in (r, r + 1)}
        for i in range(len(m) // 2):
            t = (m[2 * i] | m[2 * i + 1] << 8) & 0x3FF
            if 0x100 <= t < 0x260 and (i // 32, i % 32) not in inside and (t - 0x100) & ~0x10 != TITLE_BLANK:
                raise SystemExit(f"map {mo:#x} uses title font tile {t:#x} at {i // 32},{i % 32} outside a banner")
    keep = set(slot.values()) | {TITLE_BLANK}
    for s in range(len(font) // 16):
        if (s & ~0x10) not in keep:
            font[s * 16:(s + 1) * 16] = bytes(16)
    for ch, s in slot.items():
        px = title_glyph(ch)
        for half in (0, 1):
            t = biglabel.to_tiles([row for row in px[half * 8:half * 8 + 8]], 2)[0]
            font[(s + 16 * half) * 16:(s + 16 * half + 1) * 16] = t
    out = {}
    for mo, regions in TITLE_MAPS.items():
        m = maps[mo]
        if mo == 0xE2EE9:
            for r, c, t in EVENT_BUTTON_CELLS:
                o = 2 * (r * 32 + c)
                old = m[o] | m[o + 1] << 8
                assert 0x260 <= old & 0x3FF < 0x2A0, (r, c, hex(old))
                m[o:o + 2] = ((old & 0xFC00) | t).to_bytes(2, "little")
        for r, c0, c1, text in regions:
            attr = m[2 * (r * 32 + c0) + 1] & 0xFC
            width = c1 - c0
            assert len(text) <= width, text
            x0 = c0 + (width - len(text)) // 2
            for c in range(c0, c1):
                k = c - x0
                ch = text[k] if 0 <= k < len(text) else " "
                s = TITLE_BLANK if ch == " " else slot[ch]
                for rr, t in ((r, s), (r + 1, s + 0x10)):
                    v = (t + 0x100) | attr << 8
                    m[2 * (rr * 32 + c):2 * (rr * 32 + c) + 2] = v.to_bytes(2, "little")
        enc = wlz.compress(bytes(m))
        assert wlz.decompress(enc + b"\xff" * 4, 0)[0] == bytes(m)
        out[mo] = (enc, wlz.decompress(rom, mo)[1])
    enc = wlz.compress(bytes(font))
    out[TITLE_FONT[0]] = (enc, TITLE_FONT[1])
    return out


def _bitmap(data, bpp=4, cols=16):
    ts = 8 * bpp
    n = len(data) // ts
    img = [[0] * (cols * 8) for _ in range(((n + cols - 1) // cols) * 8)]
    for t in range(n):
        for y in range(8):
            for x in range(8):
                p = 0
                for pl in range(bpp):
                    p |= ((data[t * ts + (pl // 2) * 16 + y * 2 + (pl & 1)] >> (7 - x)) & 1) << pl
                img[(t // cols) * 8 + y][(t % cols) * 8 + x] = p
    return img


def _unbitmap(img, n, bpp=4, cols=16):
    out = bytearray(n * 8 * bpp)
    for t in range(n):
        for y in range(8):
            for x in range(8):
                p = img[(t // cols) * 8 + y][(t % cols) * 8 + x]
                for pl in range(bpp):
                    if p >> pl & 1:
                        out[t * 8 * bpp + (pl // 2) * 16 + y * 2 + (pl & 1)] |= 0x80 >> x
    return bytes(out)


def build_bitmaps(rom):
    out = {}
    for off, edits in BITMAP_EDITS.items():
        data, used = wlz.decompress(rom, off)
        img = _bitmap(data)
        for (x0, y0, x1, y1), bg, text, style in edits:
            for y in range(y0, y1):
                for x in range(x0, x1):
                    img[y][x] = bg
            if style == "big":
                rows = biglabel.render(text, x1 - x0, height=y1 - y0, colours=(bg, INK, SHADOW))
                for y, r in enumerate(rows):
                    for x, c in enumerate(r):
                        img[y0 + y][x0 + x] = c
            else:
                x = x0 + 1
                for ch in text:
                    g = latin5x9.glyph(ch)[:7]
                    for yy, r in enumerate(g):
                        for xx, c in enumerate(r):
                            if c == "#":
                                img[y0 + yy][x + xx] = INK
                    x += len(g[0]) + 1
                mask = [[img[y][x] == INK for x in range(x0, x1)] for y in range(y0, y1)]
                for y in range(1, y1 - y0):
                    for x in range(1, x1 - x0):
                        if not mask[y][x] and mask[y - 1][x - 1] or not mask[y][x] and mask[y][x - 1] and \
                                img[y0 + y][x0 + x] == bg:
                            img[y0 + y][x0 + x] = SHADOW
        new = _unbitmap(img, len(data) // 32)
        enc = wlz.compress(new)
        assert wlz.decompress(enc + b"\xff" * 4, 0)[0] == new
        out[off] = (enc, used)
    return out


def build_labels(rom):
    """Graphic labels: (stream, bpp, size) -> recompressed stream with our English labels drawn in place."""
    out = {}
    for off, size, bpp, labels in LABEL_STREAMS:
        data, used = wlz.decompress(rom, off)
        data = bytearray(data)
        size = size or used
        ts = 8 * bpp
        for lab in labels:
            text, cells, width, colours = lab[:4]
            opts = lab[4] if len(lab) > 4 else {}
            rows = biglabel.render(text, width, colours=colours, **opts)
            tiles = biglabel.to_tiles(rows, bpp)
            assert len(tiles) == len(cells), (text, len(tiles), len(cells))
            for t, c in zip(tiles, cells):
                data[c * ts:(c + 1) * ts] = t
        enc = wlz.compress(bytes(data))
        assert wlz.decompress(enc + b"\xff" * 4, 0)[0] == bytes(data)
        out[off] = (enc, size)
    return out


FREE_AREA = [0x14684, 0x14FCC]  # unused character-dialogue block (never read, see NOTES.md)


def load_sites(rom, off):
    """Code sites `LDA #bank; STA $F6; LDX #addr` that load the compressed stream at file offset off."""
    bank, addr = 0x80 | (off >> 15), 0x8000 | (off & 0x7FFF)
    sites = []
    for b in (bank, bank & 0x7F):
        pat = bytes([0xA9, b, 0x85, 0xF6, 0xA2, addr & 0xFF, addr >> 8])
        i = rom.find(pat)
        while i >= 0:
            sites.append(i)
            i = rom.find(pat, i + 1)
    return sorted(sites)


def place_streams(rom, src, streams):
    """Write each stream in place, or, when it grew past its old size, into FREE_AREA with its loaders repointed."""
    for off, (data, size) in streams.items():
        if len(data) <= size:
            rom[off:off + size] = data + b"\xff" * (size - len(data))
            continue
        sites = load_sites(src, off)
        assert sites, f"no loader found for stream {off:#x}"
        a = FREE_AREA[0]
        if a + len(data) > FREE_AREA[1]:
            raise SystemExit(f"free area full for stream {off:#x}")
        if (a >> 15) != ((a + len(data)) >> 15):
            raise SystemExit("stream would cross a bank")
        FREE_AREA[0] += len(data)
        rom[a:a + len(data)] = data
        rom[off:off + size] = b"\xff" * size
        for s in sites:
            rom[s + 1] = 0x80 | (a >> 15)
            rom[s + 5:s + 7] = (0x8000 | (a & 0x7FFF)).to_bytes(2, "little")
        print(f"stream {off:#x} moved to {a:#x} ({len(data):#x} > {size:#x}), {len(sites)} loader(s)")


def build_font(rom, slots):
    """Both copies of the font: the 2bpp stream (speech bubbles, title menus) and the 4bpp one (lesson screen)."""
    out = {}
    for off, size, bpp in FONT_STREAMS:
        font, used = wlz.decompress(rom, off)
        assert used == size, hex(used)
        font = bytearray(font)
        ts = 8 * bpp
        for ch, s in slots.items():
            top = tile2bpp(glyph8(ch)) + bytes(ts - 16)
            font[s * ts:s * ts + ts] = top
            font[(s + 16) * ts:(s + 16) * ts + ts] = BLANK + bytes(ts - 16)
        # every other glyph slot of the old table (kana, kanji-like marks) is no longer drawn by any renderer:
        # blank it, so the patch carries no re-encoded original glyphs
        keep = set(slots.values())
        for i in range(0x260):
            s = u16(rom, TABLE_OLD + 2 * i)
            if s and s not in keep and s < 0x200:
                font[s * ts:s * ts + ts] = BLANK + bytes(ts - 16)
                font[(s + 16) * ts:(s + 16) * ts + ts] = BLANK + bytes(ts - 16)
        if bpp == 4:
            # button-letter glyphs (controller type A: lift column / lift one / kick); type B is greyed out in
            # this BS build
            for s, ch in ICONS.items():
                font[s * ts:s * ts + ts] = tile2bpp(glyph8(ch)) + bytes(ts - 16)
                font[(s + 16) * ts:(s + 16) * ts + ts] = BLANK + bytes(ts - 16)
        data = wlz.compress(bytes(font))
        assert wlz.decompress(data + b"\xff" * 4, 0)[0] == bytes(font)
        if len(data) > size:
            raise SystemExit(f"font stream {off:#x}: {len(data):#x} > {size:#x}")
        out[off] = (data, size)
    return out


def encode(text, slots):
    out = bytearray()
    i = 0
    while i < len(text):
        if text[i] == "{":
            j = text.index("}", i) + 1
            out.append(CTRL[text[i:j]])
            i = j
            continue
        ch = text[i]
        if ch != " " and ch not in slots:
            raise SystemExit(f"no glyph for {ch!r} in {text!r}")
        out.append(ord(ch))
        i += 1
    return bytes(out)


def visible_len(word):
    n, i = 0, 0
    while i < len(word):
        if word[i] == "{":
            i = word.index("}", i) + 1
        else:
            i += 1
        n += 1
    return n


def wrap(text, width):
    lines, cur = [], ""
    for w in text.split(" "):
        cand = (cur + " " + w) if cur else w
        if visible_len(cand) <= width:
            cur = cand
        else:
            if visible_len(w) > width:
                raise SystemExit(f"word too long: {w}")
            lines.append(cur)
            cur = w
    lines.append(cur)
    return lines


def strings_from_script(script):
    """-> {old_offset: text with control codes}"""
    out = {}
    for k, t in script["bubble"].items():
        out[int(k, 16)] = t
    for k, t in script["header"].items():
        out[int(k, 16)] = t
    for k, t in script["wrap"].items():
        out[int(k, 16)] = "{FF}".join(wrap(t, BOX_WIDTH["wrap"]))
    return out


def old_spans(rom, offsets):
    spans = []
    for o in offsets:
        e = o
        while rom[e] != 0:
            e += 1 if rom[e] >= 0xFD else 2
        spans.append((o, e + 1))
    return spans


def patch_renderers(rom, table_bus):
    for start, hexb, top, inc, incb in RENDERERS:
        old = bytes.fromhex(hexb.replace(" ", ""))
        assert rom[start:start + len(old)] == old, hex(start)
        load = old[:len(old) - (12 if old.endswith(bytes.fromhex("f019")) else 10)]
        # skip target of the original BEQ (or BCS when there is no BEQ)
        if old.endswith(bytes.fromhex("f019")):
            skip = start + len(old) + old[-1]
        else:
            skip = start + len(load) + 6 + old[len(load) + 5]
        new = bytearray(load + bytes.fromhex("29ff00c92000f0"))
        new.append((skip - (start + len(new) + 1)) & 0xFF)
        assert skip - (start + len(new) + 1) < 0x80
        new += b"\xea" * (len(old) - len(new))
        rom[start:start + len(old)] = new
        assert rom[top - 1] == 0xBF and u16(rom, top) == 0xC472 and rom[top + 2] == 0x81, hex(top)
        rom[top:top + 3] = table_bus.to_bytes(3, "little")
        ib = bytes.fromhex(incb)
        assert rom[inc:inc + len(ib)] == ib, hex(inc)
        rom[inc + len(ib) // 2:inc + len(ib)] = b"\xea" * (len(ib) // 2)
    for o, old, new in LINE_FEEDS:
        assert rom[o] == 0x69 and u16(rom, o + 1) == old, hex(o)
        rom[o + 1:o + 3] = new.to_bytes(2, "little")


def build(src):
    assert hashlib.sha256(src).hexdigest() == ROM_SHA, "unexpected ROM"
    script = json.load(open(os.path.join(HERE, "script.json")))
    rom = bytearray(src)
    slots = char_slots(src)

    # glyph table for one-byte codes
    t1 = bytearray(256)
    for ch, s in slots.items():
        t1[2 * ord(ch):2 * ord(ch) + 2] = s.to_bytes(2, "little")
    for code, sj in ((1, 0x8470), (2, 0x818F), (3, 0x81F2)):
        pass
    # the button glyphs: slots 0x200-0x202 (the SJIS codes the original text used for them)
    for code in (1, 2, 3):
        t1[2 * code:2 * code + 2] = (0x1FF + code).to_bytes(2, "little")

    texts = strings_from_script(script)
    spans = old_spans(src, sorted(texts))
    free = sorted(spans)
    # merge adjacent spans into extents
    ext = []
    for a, b in free:
        if ext and ext[-1][1] == a:
            ext[-1][1] = b
        else:
            ext.append([a, b])
    for a, b in ext:
        rom[a:b] = b"\x00" * (b - a)

    def alloc(n):
        for e in ext:
            if e[1] - e[0] >= n:
                a = e[0]
                e[0] += n
                return a
        raise SystemExit(f"out of string space for {n} bytes (left {[(hex(a), b - a) for a, b in ext]})")

    t1_off = alloc(len(t1))
    rom[t1_off:t1_off + len(t1)] = t1
    newpos = {}
    for old in sorted(texts, key=lambda o: -len(texts[o])):
        b = encode(texts[old], slots) + b"\x00"
        a = alloc(len(b))
        rom[a:a + len(b)] = b
        newpos[old] = a
    # pointers
    moved = 0
    for lo, hi in PTR_TABLES:
        for p in range(lo, hi, 2):
            v = u16(src, p)
            o = v - 0x8000 + 0x8000  # bank 81: bus 8000-FFFF = file 8000-FFFF
            if o in newpos:
                rom[p:p + 2] = (0x8000 + (newpos[o] & 0x7FFF)).to_bytes(2, "little")
                moved += 1
    missing = set(texts) - {u16(src, p) for lo, hi in PTR_TABLES for p in range(lo, hi, 2)}
    assert not missing, [hex(m) for m in missing]

    # names and ending (fixed addresses)
    for i, n in enumerate(script["names"]):
        b = encode(n, slots)
        assert len(b) <= NAME_LEN, n
        rom[NAMES_OFF + i * NAME_STRIDE:NAMES_OFF + (i + 1) * NAME_STRIDE] = (b + b" " * NAME_LEN)[:NAME_LEN] + \
            b" " * (NAME_STRIDE - NAME_LEN)
    end = b"{FD}".join(encode(l, slots) if l else b"" for l in script["ending"])
    end = b"\xfd".join(encode(l, slots) for l in script["ending"]) + b"\x00"
    assert len(end) <= ENDING_END - ENDING_OFF, len(end)
    rom[ENDING_OFF:ENDING_END] = end + b"\x00" * (ENDING_END - ENDING_OFF - len(end))

    patch_renderers(rom, 0x810000 | (0x8000 + (t1_off & 0x7FFF)))

    # BIOS-font messages (81:F0C4): fullwidth SJIS, rows padded to 12 cells; pointer table at 0xF1D6 (6 words)
    kpos = {}
    for k, rows in script["kanji"].items():
        if k.startswith("_"):
            continue
        b = bytearray()
        for r in rows:
            assert len(r) <= KANJI_ROW, r
            for ch in r.ljust(KANJI_ROW):
                b += FULLWIDTH_SJIS(ch).to_bytes(2, "big")
        b += b"\x00\x00"
        a = alloc(len(b))
        rom[a:a + len(b)] = b
        kpos[int(k, 16)] = a
    for p in range(0xF1D6, 0xF1E2, 2):
        v = u16(src, p)
        if v in kpos:
            rom[p:p + 2] = (0x8000 + (kpos[v] & 0x7FFF)).to_bytes(2, "little")
            moved += 1
    fonts = build_font(src, slots)
    fonts.update(build_labels(src))
    fonts.update(build_titles(src))
    fonts.update(build_bitmaps(src))
    fonts.update(build_tile_text(src))
    fonts.update(build_regions(src))
    for base, bpp, labels in RAW_LABELS:
        for text, cells, width, colours, opts in labels:
            tiles = biglabel.to_tiles(biglabel.render(text, width, colours=colours, **opts), bpp)
            for t, c in zip(tiles, cells):
                rom[base + c * 8 * bpp:base + (c + 1) * 8 * bpp] = t
    place_streams(rom, src, fonts)
    bs_checksum.fix(rom)
    left = sum(b - a for a, b in ext)
    print(f"strings {len(texts)}, pointers {moved}, table at {t1_off:#x}, string space left {left}, fonts "
          + ", ".join(f"{o:#x}: {len(d):#x}/{s:#x}" for o, (d, s) in fonts.items()))
    return bytes(rom)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("rom")
    ap.add_argument("out")
    ap.add_argument("--bps")
    a = ap.parse_args()
    src = open(a.rom, "rb").read()
    out = build(src)
    open(a.out, "wb").write(out)
    print("sha256", hashlib.sha256(out).hexdigest())
    if a.bps:
        p = bps.create(src, out)
        assert bps.apply(src, p) == out
        open(a.bps, "wb").write(p)
        print("bps", len(p))


if __name__ == "__main__":
    main()
