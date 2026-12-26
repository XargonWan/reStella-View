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
import bs_checksum, bps, latin5x9, wlz  # noqa: E402

ROM_SHA = "aa0335af75bedb508998314651ab9cd112b9ffc8e1f0bbdf6d9dd744b59bfa54"
FONT_STREAMS = [(0x9A652, 0xD34, 2), (0x9959F, 0xFA6, 4)]  # (offset, compressed size, bpp)
ICONS = {0x200: "A", 0x201: "B", 0x202: "Y"}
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
    for off, (data, size) in fonts.items():
        rom[off:off + size] = data + b"\xff" * (size - len(data))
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
