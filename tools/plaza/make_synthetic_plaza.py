#!/usr/bin/env python3
"""Draw reStella's own synthetic Event Plaza building and write it as a SatellaWave <eventplaza> element.

Original art made of simple shapes (no Nintendo graphics): a 64x112 px building, 4x7 metatiles of 16x16, with a
roof, a star sign, windows, a door and a two-frame waving flag. The layout follows SatellaWave's "easy graphics
import": custom tiles start at tile 0x390, palette 5, custom metatiles start at 0x3D0 (map entry = metatile id),
tileset entries are TL, BL, TR, BR, door metatiles are flagged in <door>.

    python3 tools/plaza/make_synthetic_plaza.py station/plazas/restella_festival.xml
"""
from __future__ import annotations

import base64
import sys

W, H = 64, 112
PALETTE = [
    (0, 0, 0), (0, 0, 0), (248, 248, 248), (248, 224, 168), (200, 160, 104), (216, 40, 40), (136, 16, 16),
    (40, 80, 216), (136, 200, 248), (120, 72, 24), (248, 216, 0), (40, 168, 64), (128, 128, 128), (248, 136, 0),
    (248, 120, 184), (16, 32, 120),
]
DOORS = (25, 26)
DOOR_COLLISION = 0x00
T, K, WH, CR, DC, RD, DR, BL, LB, BR, YE, GR, GY, OR, PK, DB = range(16)


def canvas():
    return [[T] * W for _ in range(H)]


def rect(px, x0, y0, x1, y1, c):
    for y in range(y0, y1):
        for x in range(x0, x1):
            px[y][x] = c


def outline(px, x0, y0, x1, y1):
    for x in range(x0, x1):
        px[y0][x] = px[y1 - 1][x] = K
    for y in range(y0, y1):
        px[y][x0] = px[y][x1 - 1] = K


def star(px, cx, cy, c):
    for dy in range(-3, 4):
        for dx in range(-3, 4):
            if abs(dx) + abs(dy) <= 3 or dx == 0 or dy == 0:
                if abs(dx) <= 3 and abs(dy) <= 3 and (abs(dx) + abs(dy) <= 3 or abs(dx) <= 0 or abs(dy) <= 0):
                    px[cy + dy][cx + dx] = c


def flag(px, wave):
    """Pole on the roof top and a pennant; wave 0/1 are the two animation frames (rows 0-15)."""
    rect(px, 30, 2, 32, 16, GY)
    for y in range(3, 11):
        length = 14 - abs(y - 7) * 2
        for x in range(32, 32 + max(length, 2)):
            off = ((x - 32) // 3 + wave) % 2 if wave is not None else 0
            px[y + off][x] = YE if (x + y) % 5 else OR
    px[1][30] = px[1][31] = YE


def building(wave=0):
    px = canvas()
    flag(px, wave)
    # roof: a red stepped trapezoid, rows 16-47
    for y in range(16, 48):
        inset = max(0, (47 - y) // 2) if y < 32 else 0
        for x in range(inset, W - inset):
            px[y][x] = RD if (y // 4) % 2 else DR
        px[y][inset] = px[y][W - inset - 1] = K
    # sign band with a star, rows 48-59
    rect(px, 2, 48, 62, 60, BL)
    outline(px, 2, 48, 62, 60)
    for cx in (16, 32, 48):
        star(px, cx, 54, YE)
    # walls
    rect(px, 2, 60, 62, 112, CR)
    for y in range(60, 112, 6):
        rect(px, 2, y, 62, y + 1, DC)
    outline(px, 2, 60, 62, 112)
    for x0 in (6, 46):
        for y0 in (66, 88):
            rect(px, x0, y0, x0 + 12, y0 + 12, LB)
            outline(px, x0, y0, x0 + 12, y0 + 12)
            rect(px, x0 + 5, y0, x0 + 7, y0 + 12, K)
    # door: metatiles (1,6) and (2,6) and the row above
    rect(px, 22, 84, 42, 112, BR)
    outline(px, 22, 84, 42, 112)
    rect(px, 31, 86, 33, 112, K)
    px[98][29] = px[98][34] = YE
    rect(px, 18, 80, 46, 84, GR)
    outline(px, 18, 80, 46, 84)
    return px


def tile_bytes(px, tx, ty):
    """One 8x8 SNES 4bpp planar tile."""
    lo, hi = bytearray(), bytearray()
    for y in range(8):
        row = [px[ty * 8 + y][tx * 8 + x] for x in range(8)]
        planes = [sum(((c >> p) & 1) << (7 - x) for x, c in enumerate(row)) for p in range(4)]
        lo += bytes(planes[:2])
        hi += bytes(planes[2:])
    return bytes(lo + hi)


def build():
    frames = [building(0), building(1)]
    tiles: list[bytes] = []
    def tid(data):
        if data not in tiles:
            tiles.append(data)
        return tiles.index(data)
    tileset, collision = [], []
    def metatile(px, mx, my):
        for dx, dy in ((0, 0), (0, 1), (1, 0), (1, 1)):     # TL, BL, TR, BR
            tileset.append((tid(tile_bytes(px, mx * 2 + dx, my * 2 + dy)) + 0x390) | 0x3400)
    for i in range(28):
        mx, my = i % 4, i // 4
        metatile(frames[0], mx, my)
        # row 0 is sky and flag: walkable and drawn over the player; the doorway is walkable (DOOR_COLLISION, the
        # BIOS enters the building when the player steps on a door metatile); the rest is solid building
        collision.append(0x20 if my == 0 else DOOR_COLLISION if i in DOORS else 0x0F)
    alt = []   # the flag's second frame: metatiles 28 and 29 replace map (7,13) and (8,13)
    for mx in (1, 2):
        alt.append(0x3D0 + len(tileset) // 4)
        metatile(frames[1], mx, 0)
        collision.append(0x20)
    collision += [0] * (0x30 - len(collision))
    if len(tiles) * 32 > 0xE00:
        raise SystemExit(f"{len(tiles)} tiles do not fit the 0xE00 bytes of custom VRAM")
    doors = ["1" if i in DOORS else "0" for i in range(28)]
    b64 = lambda b: base64.b64encode(bytes(b)).decode()
    ts = b"".join(v.to_bytes(2, "little") for v in tileset)
    tile = '\t\t\t<tile x="{x}" y="13" bg1tile="{t:04X}" bg2tile="FFFF" />'
    anim = "\n".join([
        '\t\t<frame duration="24">', tile.format(x=7, t=0x3D1), tile.format(x=8, t=0x3D2), "\t\t</frame>",
        '\t\t<frame duration="24">', tile.format(x=7, t=alt[0]), tile.format(x=8, t=alt[1]), "\t\t</frame>"])
    return "\n".join([
        '<eventplaza name="reStella Fest">',
        f"\t<palette>{b64(v for c in PALETTE for v in c)}</palette>",
        "\t<map>" + "".join(f"{0x3D0 + i:04X}" for i in range(28)) + "</map>",
        f"\t<animation>\n{anim}\n\t</animation>",
        f"\t<tiles>{b64(b''.join(tiles))}</tiles>",
        f"\t<tileset>{b64(ts)}</tileset>",
        f"\t<collisions>{b64(collision)}</collisions>",
        "\t<door>" + "".join(doors) + "</door>",
        "</eventplaza>",
    ]) + "\n"


if __name__ == "__main__":
    text = build()
    if len(sys.argv) > 1:
        open(sys.argv[1], "w", encoding="utf-8").write(text)
    else:
        sys.stdout.write(text)
