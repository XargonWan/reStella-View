"""Big menu labels for Wario no Mori - Futatabi: our bold capitals (tools/translate/boldfont.py, rows doubled to a
13-pixel cap height, 2-pixel strokes like the game's own VS COM / EXIT labels) with the game's one-pixel drop shadow.

    render(text, width, height=16, colours=(bg, ink, shadow), top=1, gap=2) -> rows of colour indices
    to_tiles(rows, bpp) -> list of 8x8 tiles (bytes), row-major
"""
import os
import sys

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", ".."))
import boldfont  # noqa: E402

EXTRA = {
    "2": [".#####.", "##...##", ".....##", "...###.", ".###...", "##.....", "#######"],
    "1": ["..##...", ".###...", "..##...", "..##...", "..##...", "..##...", ".####.."],
    "3": ["######.", ".....##", ".....##", "..####.", ".....##", ".....##", "######."],
    "&": [".###...", "##.##..", ".###...", ".###.##", "##.###.", "##..##.", ".###.##"],
    " ": ["...."] * 7,
}


def glyph(ch):
    g = EXTRA.get(ch) or boldfont.GLYPHS[ch]
    w = max(len(r) for r in g)
    while w > 1 and all(r[w - 1] == "." for r in g) and ch != " ":
        w -= 1
    g = [r[:w].ljust(w, ".") for r in g]
    tall = []
    for i, r in enumerate(g):
        tall.append(r)
        if i < 6:
            tall.append(r)
    return tall  # 13 rows


def narrow_glyph(ch):
    """latin5x9 capital (5 px wide), rows doubled to 13."""
    import latin5x9
    g = latin5x9.glyph(ch)[:7] if ch != " " else ["..."] * 7
    tall = []
    for i, r in enumerate(g):
        tall.append(r)
        if i < 6:
            tall.append(r)
    return tall


def render(text, width, height=16, colours=(2, 1, 3), top=1, gap=2, align="center", font="bold", style="shadow"):
    """style 'shadow': one-pixel drop shadow (the menu buttons); 'outline': one-pixel outline all round (titles)."""
    bg, ink, sh = colours
    glyphs = [(glyph if font == "bold" else narrow_glyph)(c) for c in text]
    tw = sum(len(g[0]) for g in glyphs) + gap * (len(glyphs) - 1)
    pad = 1 if style == "shadow" else 2
    if tw + pad > width:
        raise ValueError(f"label {text!r} is {tw + pad} px wide, room {width}")
    x0 = (width - tw - pad) // 2 + (1 if style == "outline" else 0) if align == "center" else 1
    mask = [[0] * width for _ in range(height)]
    x = x0
    for g in glyphs:
        for y, r in enumerate(g):
            for i, c in enumerate(r):
                if c == "#":
                    mask[top + y][x + i] = 1
        x += len(g[0]) + gap
    rows = [[bg] * width for _ in range(height)]
    for y in range(height):
        for x in range(width):
            if mask[y][x]:
                rows[y][x] = ink
            elif style == "shadow" and y and x and mask[y - 1][x - 1]:
                rows[y][x] = sh
            elif style == "outline" and any(0 <= y + dy < height and 0 <= x + dx < width and mask[y + dy][x + dx]
                                            for dy in (-1, 0, 1) for dx in (-1, 0, 1)):
                rows[y][x] = sh
    return rows


def to_tiles(rows, bpp):
    h, w = len(rows), len(rows[0])
    out = []
    for ty in range(0, h, 8):
        for tx in range(0, w, 8):
            b = bytearray(8 * bpp)
            for y in range(8):
                for x in range(8):
                    c = rows[ty + y][tx + x]
                    for pl in range(bpp):
                        if c >> pl & 1:
                            b[(pl // 2) * 16 + y * 2 + (pl & 1)] |= 0x80 >> x
            out.append(bytes(b))
    return out
