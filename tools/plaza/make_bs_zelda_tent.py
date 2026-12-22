#!/usr/bin/env python3
"""Build the "BS Zelda tent" Event Plaza from the fan-made recreation sheet (not committed: path argument).

Source: "Story (Recreations)", BS The Legend of Zelda (JPN), The Spriters Resource
https://www.spriters-resource.com/snes/bszelda/asset/159496/ (retrieved 2026-12-22). A FAN-MADE recreation of the
1995 broadcast screens; the page states no author or licence (uploader account: Mica). Used with the project owner's
approval, published as reconstructed, and removed or re-credited if the author asks (docs/wiki/Town-buildings.md).

Steps: crop the tent from the "Boy" town screen (sheet x 16, y 320; tent at 92-168 x 27-105 of that screen), paint
the mascot and player out of the doorway, drop the grass (flood fill from the edges, the tent has a dark outline),
scale to the 64 px plaza width, quantise to 15 colours + transparent (one 4bpp palette), cut into the fixed 4x7
metatiles of SatellaWave's <eventplaza>, door metatiles 25-26 walkable, two-frame brazier flames (metatiles 20, 23, 24, 27).

    uv run --with pillow python tools/plaza/make_bs_zelda_tent.py SHEET.png station/plazas/bs_zelda_tent.xml
"""
from __future__ import annotations

import base64
import sys
from collections import deque

from PIL import Image

W, H = 64, 112
SCREEN = (16, 320)                 # "Boy" town screen in the sheet
TENT = (92, 27, 168, 105)          # tent incl. braziers, in screen coordinates
DOOR = (27, 45, 51, 70)            # doorway, in tent-crop coordinates (mascot + player stand here)
FLAMES = ((3, 50, 17, 66), (60, 50, 76, 66))   # brazier flame boxes, tent-crop coordinates
DOORS = (25, 26)
ANIM = (20, 23, 24, 27)
DOOR_COLOUR = (40, 24, 40)


# the town's grass and flower colours (exact, sampled from the screen); the flood fill clears only these
GRASS = {(152, 208, 128), (88, 168, 56), (64, 192, 168), (40, 168, 80), (240, 224, 224), (224, 104, 96),
         (248, 248, 160)}


def tent_frames(sheet: Image.Image) -> list[Image.Image]:
    sx, sy = SCREEN
    x0, y0, x1, y1 = TENT
    base = sheet.convert("RGB").crop((sx + x0, sy + y0, sx + x1, sy + y1)).convert("RGBA")
    px = base.load()
    w, h = base.size
    dx0, dy0, dx1, dy1 = DOOR
    for y in range(dy0, dy1):           # the open doorway: dark interior with a black frame
        for x in range(dx0, dx1):
            px[x, y] = (0, 0, 0, 255) if x in (dx0, dx1 - 1) else DOOR_COLOUR + (255,)
    for y in range(dy0, dy1):           # the speech pointer left of the mascot: mirror the symmetric right side
        for x in range(dx0 - 9, dx0):
            px[x, y] = px[w - 1 - x, y]
    for y in range(dy1, h):             # below the doorway (player's legs, grass): background
        for x in range(dx0, dx1):
            px[x, y] = (0, 0, 0, 0)
    seen, q = set(), deque((x, y) for x in range(w) for y in (0, h - 1))
    q.extend((x, y) for y in range(h) for x in (0, w - 1))
    while q:                            # grass flood fill from the edges
        x, y = q.popleft()
        if (x, y) in seen or not (0 <= x < w and 0 <= y < h) or px[x, y][3] and px[x, y][:3] not in GRASS:
            continue
        seen.add((x, y))
        px[x, y] = (0, 0, 0, 0)
        q.extend(((x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)))
    alt = base.copy()                   # second flame frame: each flame mirrored in its box
    for box in FLAMES:
        alt.paste(base.crop(box).transpose(Image.FLIP_LEFT_RIGHT), box[:2])
    out = []
    for im in (base, alt):
        nh = round(h * W / w)
        small = im.resize((W, nh), Image.LANCZOS)
        canvas = Image.new("RGBA", (W, H), (0, 0, 0, 0))
        canvas.paste(small, (0, H - nh))
        out.append(canvas)
    return out


def quantise(frames: list[Image.Image]):
    both = Image.new("RGBA", (W * 2, H))
    for i, f in enumerate(frames):
        both.paste(f, (W * i, 0))
    rgb = Image.new("RGB", both.size, (0, 0, 0))
    rgb.paste(both, mask=both.split()[3].point(lambda a: 255 if a >= 128 else 0))
    q = rgb.quantize(15, method=Image.MEDIANCUT, dither=Image.NONE)
    pal = q.getpalette()[:45]
    snes = [(c >> 3) << 3 for c in pal]          # BGR555 precision
    palette = [(0, 0, 0)] + [tuple(snes[i:i + 3]) for i in range(0, 45, 3)]
    alpha = both.split()[3].load()
    qp = q.load()
    grids = []
    for i in range(2):
        grids.append([[qp[W * i + x, y] + 1 if alpha[W * i + x, y] >= 128 else 0 for x in range(W)] for y in range(H)])
    return palette, grids


def tile_bytes(px, tx, ty):
    lo, hi = bytearray(), bytearray()
    for y in range(8):
        row = [px[ty * 8 + y][tx * 8 + x] for x in range(8)]
        planes = [sum(((c >> p) & 1) << (7 - x) for x, c in enumerate(row)) for p in range(4)]
        lo += bytes(planes[:2])
        hi += bytes(planes[2:])
    return bytes(lo + hi)


def build(sheet_path: str) -> str:
    palette, (main, alt_px) = quantise(tent_frames(Image.open(sheet_path)))
    tiles: list[bytes] = []

    def tid(data):
        if data not in tiles:
            tiles.append(data)
        return tiles.index(data)
    tileset, collision = [], []

    def metatile(px, mx, my):
        for dx, dy in ((0, 0), (0, 1), (1, 0), (1, 1)):     # TL, BL, TR, BR
            tileset.append((tid(tile_bytes(px, mx * 2 + dx, my * 2 + dy)) + 0x390) | 0x3400)

    def empty(mx, my):
        return all(main[my * 16 + y][mx * 16 + x] == 0 for y in range(16) for x in range(16))
    for i in range(28):
        mx, my = i % 4, i // 4
        metatile(main, mx, my)
        # door metatiles must be walkable (else the player bumps into them); empty sky walkable and drawn over the
        # player like reStella Fest's top row; the rest is the solid tent
        collision.append(0x00 if i in DOORS else 0x20 if empty(mx, my) else 0x0F)
    alt = []
    for i in ANIM:
        alt.append(0x3D0 + len(tileset) // 4)
        metatile(alt_px, i % 4, i // 4)
        collision.append(0x0F)
    collision += [0] * (0x30 - len(collision))
    if len(tiles) * 32 > 0xE00:
        raise SystemExit(f"{len(tiles)} tiles do not fit the 0xE00 bytes of custom VRAM")
    b64 = lambda b: base64.b64encode(bytes(b)).decode()
    ts = b"".join(v.to_bytes(2, "little") for v in tileset)
    tile = '\t\t\t<tile x="{x}" y="{y}" bg1tile="{t:04X}" bg2tile="FFFF" />'
    pos = [(6 + i % 4, 13 + i // 4) for i in ANIM]
    anim = ['\t\t<frame duration="12">'] + [tile.format(x=x, y=y, t=0x3D0 + i) for (x, y), i in zip(pos, ANIM)]
    anim += ["\t\t</frame>", '\t\t<frame duration="12">']
    anim += [tile.format(x=x, y=y, t=t) for (x, y), t in zip(pos, alt)] + ["\t\t</frame>"]
    return "\n".join([
        '<eventplaza name="BS Zelda Tent">',
        f"\t<palette>{b64(v for c in palette for v in c)}</palette>",
        "\t<map>" + "".join(f"{0x3D0 + i:04X}" for i in range(28)) + "</map>",
        "\t<animation>\n" + "\n".join(anim) + "\n\t</animation>",
        f"\t<tiles>{b64(b''.join(tiles))}</tiles>",
        f"\t<tileset>{b64(ts)}</tileset>",
        f"\t<collisions>{b64(collision)}</collisions>",
        "\t<door>" + "".join("1" if i in DOORS else "0" for i in range(28)) + "</door>",
        "</eventplaza>",
    ]) + "\n"


def preview(xml_path: str, png_path: str) -> None:
    """Render frame 0 of a generated plaza at 4x (review aid)."""
    import xml.etree.ElementTree as ET
    node = ET.parse(xml_path).getroot()
    pal = base64.b64decode(node.findtext("palette"))
    tiles = base64.b64decode(node.findtext("tiles"))
    ts = base64.b64decode(node.findtext("tileset"))
    im = Image.new("RGB", (W, H), (96, 168, 96))
    for i in range(28):
        mx, my = i % 4, i // 4
        for k, (dx, dy) in enumerate(((0, 0), (0, 1), (1, 0), (1, 1))):
            t = (int.from_bytes(ts[(i * 4 + k) * 2:(i * 4 + k) * 2 + 2], "little") & 0x3FF) - 0x390
            d = tiles[t * 32:t * 32 + 32]
            for y in range(8):
                for x in range(8):
                    b = 7 - x
                    c = sum(((d[y * 2 + p] >> b) & 1) << p for p in (0, 1))
                    c |= sum(((d[16 + y * 2 + p] >> b) & 1) << (p + 2) for p in (0, 1))
                    if c:
                        im.putpixel((mx * 16 + dx * 8 + x, my * 16 + dy * 8 + y), tuple(pal[c * 3:c * 3 + 3]))
    im.resize((W * 4, H * 4), Image.NEAREST).save(png_path)


if __name__ == "__main__":
    if len(sys.argv) == 4 and sys.argv[1] == "--preview":
        preview(sys.argv[2], sys.argv[3])
        sys.exit(0)
    if len(sys.argv) < 2:
        sys.exit(__doc__)
    text = build(sys.argv[1])
    if len(sys.argv) > 2:
        open(sys.argv[2], "w", encoding="utf-8").write(text)
    else:
        sys.stdout.write(text)
