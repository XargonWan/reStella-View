"""Event Plaza chunk encoder, ported from SatellaWave ChannelClass.cs (MIT)."""
import base64
import struct
from .bsx_export import sjis, ExportError


def words(values):
    return b"".join(struct.pack("<H", v) for v in values)


def sized(data):
    return words([len(data)]) + data


def encode_plaza(node, chunk_offset: int) -> bytes:
    """chunk_offset is the absolute directory offset of the chunk payload."""
    def decode(tag):
        return base64.b64decode(node.findtext(tag, ""), validate=True)

    palette = decode("palette")
    tilemap = node.findtext("map", "")
    doors = node.findtext("door", "")
    tiles = decode("tiles")
    tileset = decode("tileset")
    collision = decode("collisions")
    if len(palette) != 48 or len(tilemap) != 112 or len(doors) != 28 or set(doors) - {"0", "1"}:
        raise ExportError("Invalid Event Plaza dimensions")
    if len(tileset) % 8 or len(collision) < len(tileset) // 8:
        raise ExportError("Invalid Event Plaza tileset/collision dimensions")
    name = sjis(node.attrib["name"])
    # SatellaWave copies the first 16 Shift-JIS bytes as they are (a cut double-byte character included).
    out = bytearray(name[:16].ljust(16, b"\x00") + b"\x00")
    out += words([(palette[i] * 31 // 255) | ((palette[i+1] * 31 // 255) << 5) |
                  ((palette[i+2] * 31 // 255) << 10) for i in range(0, 48, 3)])
    out += words([int(tilemap[i*4:i*4+4], 16) | (0x8000 if doors[i] == "1" else 0)
                  for i in range(28)])
    frames = node.findall("animation/frame")
    if not frames:
        animation = bytearray(b"\xff\xff")
    else:
        animation = bytearray(4 + 4 * len(frames)) + b"\xfe\xff"
        for i, frame in enumerate(frames):
            struct.pack_into("<HH", animation, 4 + 4*i, len(out) + 2 + len(animation), int(frame.attrib["duration"]))
            for tile in frame.findall("tile"):
                animation += words([int(tile.attrib["x"]), int(tile.attrib["y"]),
                                    int(tile.attrib["bg1tile"], 16), int(tile.attrib["bg2tile"], 16)])
            animation += b"\x00\x80"
    padding_test = (chunk_offset + len(out) + 2 + len(animation) + 2) & 255
    if padding_test <= 1:
        animation += bytes(2 - padding_test)
    out += sized(animation)
    out += sized(tiles)
    entries = struct.unpack("<" + "H" * (len(tileset)//2), tileset)
    out += sized(words([(v & 0xDFFF) | (0x2000 if collision[i//4] & 0x20 else 0)
                        for i, v in enumerate(entries)]))
    out += sized(collision)
    locations = bytes(v for i, door in enumerate(doors) if door == "1" for v in (6+i%4, 13+i//4))
    out += sized(locations + b"\xff\xff")
    return bytes(out)
