"""Writes BS-X satellite stream files (BSXxxxx-n.bin) like SatellaWave's "Export BS-X".

Port of the relevant subset of LuigiBlood/sat_wave (MIT, SatellaWave/Program.cs ExportBSX / SaveChannelFile):
welcome message, town status, directory (folders + download files) and the channel map.
Shop items and include files are supported; Event Plaza encoding and patches remain incomplete.
Snes9x reads these files from the directory of the loaded content (see docs/satellawave.md).
"""
from __future__ import annotations

import math
from dataclasses import dataclass, field
from pathlib import Path

TYPE_NONE, TYPE_MESSAGE, TYPE_TOWN, TYPE_DIRECTORY, TYPE_PATCH, TYPE_FILE, TYPE_DATA = range(7)


def sjis(text: str) -> bytes:
    """UTF-8 text -> Shift-JIS bytes, newlines as CR (what BS-X expects)."""
    return text.replace("\r\n", "\r").replace("\n", "\r").encode("cp932", errors="replace")


def sjis_nonl(text: str) -> bytes:
    return text.replace("\r\n", " ").replace("\n", " ").replace("\r", " ").encode("cp932", errors="replace")


# Text box geometry of the BS-X BIOS in Shift-JIS cells, measured with the real BIOS (mirror of the Go constants in
# client/internal/bsx/export.go, which document each box): building message in the door box 32x3 with no paging
# (a person's dialogue is 32 wide and pages), file description beside the mugshot 25x3, folder name label 20.
LINE_WIDTH = 32
DESC_WIDTH = 25
NAME_WIDTH = 20
BOX_LINES = 3


def dialogue(text: str, limit: int) -> str:
    """Wrap words at 32 Shift-JIS cells and enforce the encoded byte budget. Leading spaces of a paragraph (ASCII or
    full-width, e.g. a margin indent) are kept and count toward the width. Mirror of Go bsx.Dialogue."""
    return _wrap(text, limit, "", True, LINE_WIDTH)


def _wide(text: str) -> bool:
    return any(len(sjis(ch)) > 1 for ch in text)


def margin_indent(text: str) -> str:
    """Full-width space for text with Japanese glyphs, else one space (Go bsx.MarginIndent)."""
    return "\u3000" if _wide(text) else " "


def margin(text: str, limit: int) -> str:
    """Wrap like dialogue() and start every line with margin_indent(text): the BIOS boxes have no inner padding."""
    return margin_box(text, limit, LINE_WIDTH, 0)


def margin_box(text: str, limit: int, width: int, lines: int) -> str:
    """margin() for a box `width` columns wide showing `lines` lines (0 = pages); overflow is cut at the last whole
    word that fits and ends with an ellipsis (Go bsx.MarginBox)."""
    if not text.strip():
        return ""
    ind = margin_indent(text)
    out = _wrap(text, limit, ind, False, width)
    ls = out.split("\n")
    if lines <= 0 or len(ls) <= lines:
        return out
    ls = ls[:lines]
    last = ls[-1][len(ind):] if ls[-1].startswith(ind) else ls[-1]
    ls[-1] = ind + _shorten(last, lambda v: len(sjis(ind + v)) <= width, True)
    return "\n".join(ls)


def _squeeze(text: str) -> str:
    return "".join(ch for ch in text if ch not in " \u3000\n\r\t")


def fits(text: str, width: int, lines: int) -> bool:
    """Whether margin_box() shows all of text in a width x lines box (Go bsx.Fits)."""
    if not text.strip():
        return True
    out = _wrap(text, 1 << 20, margin_indent(text), False, width)
    return (out.count("\n") < lines and _squeeze(out) == _squeeze(text)
            and all(len(sjis(line)) <= width for line in out.split("\n")))


def elide(value: str, ok) -> str:
    """Shorten value a whole word at a time (a glyph at a time for Japanese) plus an ellipsis until ok accepts it;
    value itself when ok accepts it, "" when nothing does (Go bsx.Elide)."""
    return value if ok(value) else _shorten(value, ok, False)


def _shorten(value: str, ok, whole: bool) -> str:
    ell = "\u2026" if _wide(value) else "..."
    if whole and ok(value + ell):
        return value + ell
    v = value
    while v:
        i = v.rfind(" ")
        if i > 0 and not _wide(v[i:]):
            v = v[:i]
        else:
            v = v[:-1]
        v = v.rstrip(" ,:;-\u3000\u3001")
        if v and ok(v + ell):
            return v + ell
    return ""


def center_name(name: str) -> str:
    """Leading spaces that centre a folder name in its 20-column label (Go bsx.CenterName)."""
    n = len(sjis(name))
    return name if n >= NAME_WIDTH - 1 else " " * ((NAME_WIDTH - n) // 2) + name


def _wrap(text: str, limit: int, indent: str, keep_leading: bool, width: int) -> str:
    out, line, fresh = "", "", True
    def add(token, space):
        nonlocal out, line, fresh
        sep = ""
        if not fresh:
            if len(sjis(line)) + len(sjis(token)) + (1 if space else 0) > width:
                sep = "\n" + indent
            elif space:
                sep = " "
        if len(sjis(out + sep + token)) > limit:
            return False
        out += sep + token
        line = indent + token if sep.startswith("\n") else line + sep + token
        fresh = False
        return True
    for i, paragraph in enumerate(text.replace("\r\n", "\n").replace("\r", "\n").split("\n")):
        if i:
            if len(sjis(out)) + 1 > limit:
                break
            out += "\n"
        if keep_leading:
            indent = paragraph[:len(paragraph) - len(paragraph.lstrip(" \u3000"))]
        start = indent if paragraph.strip() else ""
        if len(sjis(out + start)) > limit:
            break
        out += start
        line, fresh = start, True
        for word in paragraph.split():
            token, space = "", True
            for ch in word:
                if len(sjis(ch)) > 1:
                    if token:
                        if not add(token, space):
                            return out
                        token, space = "", False
                    if not add(ch, space):
                        return out
                    space = False
                else:
                    token += ch
            if token and (len(sjis(token)) > width or not add(token, space)):
                return out
    return out


@dataclass
class Channel:
    service: int
    program: int
    name: str
    lci: int
    timeout: int = 10
    type: int = TYPE_NONE

    def number(self) -> str:
        return f"{self.service >> 8}.{self.service & 0xFF}.{self.program >> 8}.{self.program & 0xFF}"


@dataclass
class Message(Channel):
    text: str = ""

    def __post_init__(self):
        self.type = TYPE_MESSAGE


@dataclass
class Town(Channel):
    apu: int = 3
    radio: int = 0
    npc: list = field(default_factory=lambda: [False] * 64)
    fountain: int = 0
    season: int = 0

    def __post_init__(self):
        self.type = TYPE_TOWN


def destination(size: int) -> int:
    """Download destination for a broadcast ROM of `size` bytes, as SatellaWave picks it by default.

    3 = Memory Pack free space for files up to 512 KiB, 2 = whole Memory Pack above. Never 1 (PSRAM):
    with Snes9x (stock and RetroXR fork) every PSRAM download fails on "view now" with Error 09,
    native Arkanoid and F-Zero included (real BIOS, client/cmd/probe, wiki PSRAM-downloads.md).
    """
    return 3 if size <= 0x80000 else 2


@dataclass
class File(Channel):
    file_id: int = 0
    desc: str = ""
    path: str = ""
    autostart: int = 1          # 0 no, 1 optional, 2 yes
    dest: int = 1               # 0 WRAM, 1 PSRAM, 2 FLASH (all), 3 FLASH (free space)
    month: int = 1
    day: int = 1
    start: tuple = (0, 0)
    end: tuple = (23, 59)
    at_home: bool = False
    streamed: bool = False
    includes: list[File] = field(default_factory=list)

    def __post_init__(self):
        self.type = TYPE_FILE


@dataclass
class Item:
    file_id: int
    name: str
    desc: str
    usage: str
    price: int
    oneuse: bool = False
    # SatellaWave lists shop items in the channel map too (type 5, usually 1.3.0.0, LCI 0000, autostart/dest 0)
    service: int = 0x0103
    program: int = 0
    lci: int = 0
    timeout: int = 10
    autostart: int = 0
    dest: int = 0
    type: int = TYPE_FILE


@dataclass
class Folder:
    name: str
    message: str
    type: int = 0               # 0 building, 1 NPC
    id: int = 0
    mugshot: int = 16
    purpose: int = 0            # 0 files, 1 shop
    files: list = field(default_factory=list)
    items: list[Item] = field(default_factory=list)


@dataclass
class Directory(Channel):
    folders: list = field(default_factory=list)
    expansions: list[tuple[int, bytes]] = field(default_factory=list)
    plazas: list[str] = field(default_factory=list)

    def __post_init__(self):
        self.type = TYPE_DIRECTORY


class ExportError(Exception):
    pass


def next_lci(used: set[int]) -> int:
    """SatellaWave's Program.GetNextLCI()."""
    n = 0x0120
    while n in used or n == 0x0124:
        n = (n & 0x1F) | (n >> 3)
        n += 1
        n = (n | ((n & 0x3E0) << 3) | 0x0020) & 0xFFFF
    return n


def bit_count(i: int) -> int:
    return bin(i & 0xFFFFFFFF).count("1")


def find_bs_header(data: bytes) -> int:
    for i in range(len(data) // 0x20000):
        for base in (0x7FB0, 0xFFB0):
            off = base + i * 0x20000
            h = data[off:off + 48]
            if len(h) < 48:
                continue
            if (h[0x2C] ^ h[0x2E]) == 0xFF and (h[0x2D] ^ h[0x2F]) == 0xFF and h[0x2A] in (0x33, 0xFF):
                return off
    return -1


def program_blocks(data: bytes, off: int) -> bytes | None:
    """The program's own 128 KiB blocks of a Memory Pack dump, in pack order, or None to keep the linear read.

    A dump of a whole pack that held several programmes keeps each one in the blocks the BIOS allocated, listed by the
    header bitmap at 0x7FD0 (e.g. Tamori no Picross 8-13: 0x87 = blocks 0, 1, 2, 7; blocks 3-6 are another programme).
    Reading the size linearly from the header block sends a foreign block, and the BIOS refuses the download at launch
    (Error 09). Only a non-contiguous bitmap whose lowest block holds the header and whose blocks all lie inside the
    file is gathered: a contiguous one is the linear read already, and extracted files keep their old bitmap.
    """
    h = data[off:off + 48]
    bm = h[0x20]
    if not bm or h[0x21:0x24] != b"\x00\x00\x00":
        return None
    blocks = [i for i in range(8) if bm >> i & 1]
    if blocks == list(range(blocks[0], blocks[0] + len(blocks))):
        return None
    if blocks[0] != off >> 17 or (blocks[-1] + 1) * 0x20000 > len(data):
        return None
    return b"".join(data[i * 0x20000:(i + 1) * 0x20000] for i in blocks)


def select_program(data: bytes, off: int = 0, blocks: int = 0) -> bytes:
    """One programme of a Memory Pack dump as a file of its own (Go bsx.SelectProgram, same rule).

    Gathers the 128 KiB blocks of `blocks` (bit i = block i), or of the header bitmap when 0, in pack order; `off` is
    the programme's BS header (0 = the first one find_bs_header sees). A manifest selects a second programme (e.g.
    Bakushow Mondai at 0x67FB0 in the Tamori no Picross 8-13 dump) with files[].program_header, and overrides a stale
    bitmap (Gekkan Coin Toss: 0x21 on a full 1 MiB programme) with files[].program_blocks; the copy's bitmap then names
    its blocks contiguously. The lowest block must hold the header. Raises ExportError otherwise.
    """
    if not off:
        off = find_bs_header(data)
        if off == -1:
            raise ExportError("no BS header in the file")
    if off < 0 or off + 48 > len(data):
        raise ExportError(f"program header {off:#x} lies outside the {len(data):#x}-byte file")
    h = data[off:off + 48]
    if h[0x2C] ^ h[0x2E] != 0xFF or h[0x2D] ^ h[0x2F] != 0xFF or h[0x2A] not in (0x33, 0xFF):
        raise ExportError(f"no BS header at {off:#x}")
    if not 0 <= blocks <= 0xFF:
        raise ExportError(f"program_blocks {blocks:#x} is not a block bitmap")
    bm = blocks
    if not bm:
        bm = h[0x20]
        if not bm or h[0x21:0x24] != b"\x00\x00\x00":
            raise ExportError(f"BS header at {off:#x} has no block bitmap")
    sel = [i for i in range(8) if bm >> i & 1]
    if (sel[-1] + 1) * 0x20000 > len(data):
        raise ExportError(f"program block {sel[-1]} lies beyond the file")
    if sel[0] != off >> 17:
        raise ExportError(f"BS header at {off:#x} is not in the first program block {sel[0]}")
    out = bytearray(b"".join(data[i * 0x20000:(i + 1) * 0x20000] for i in sel))
    if blocks:
        rel = off - sel[0] * 0x20000
        out[rel + 0x20:rel + 0x24] = bytes([(1 << len(sel)) - 1, 0, 0, 0])
    return bytes(out)


def save_channel_file(data: bytes, lci: int, folder: Path) -> list[Path]:
    n = math.ceil(len(data) / 32768) or 1
    out = []
    for i in range(n):
        chunk = data[i * 32768:(i + 1) * 32768]
        size = len(chunk) + 5
        b = bytearray([0, i & 0xFF, (size >> 16) & 0xFF, (size >> 8) & 0xFF, size & 0xFF, 1, n & 0xFF,
                       ((i * 32768) >> 16) & 0xFF, ((i * 32768) >> 8) & 0xFF, (i * 32768) & 0xFF])
        b += chunk
        p = folder / f"BSX{lci:04X}-{i}.bin"
        p.write_bytes(bytes(b))
        out.append(p)
    return out


def _fixed(b: bytes, n: int) -> bytes:
    return (b[:n] + b"\x00" * n)[:n]


def _item_entry(i: Item) -> bytes:
    if not 0 <= i.price <= 999999999999:
        raise ExportError('item price exceeds 12 digits')
    def safe(b, n):
        return _fixed(b[:n].decode('cp932', errors='ignore').encode('cp932'), n)
    return (bytes([i.file_id, 0]) + safe(sjis(i.name), 20) + b'\x00\x79'
            + safe(sjis_nonl(i.desc), 36) + b'\x00'
            + safe(sjis(dialogue(i.usage, 70)), 70) + b'\x00'
            + f'{i.price:012d}'.encode('ascii') + bytes([not i.oneuse]) + bytes(26))


def _file_entry(f: File, data_size: int, next_file: File | None = None, included: bool = False) -> bytearray:
    c = bytearray([1 if included else f.file_id, 0])
    c += _fixed(sjis(f.name), 20) + b"\x00"
    d = sjis(dialogue(f.desc, 254))
    c.append(len(d) + 1); c += d; c.append(0)
    c += bytes([f.service >> 8, f.service & 0xFF, f.program >> 8, f.program & 0xFF])
    c += bytes([(data_size >> 16) & 0xFF, (data_size >> 8) & 0xFF, data_size & 0xFF, 0, 0, 0])
    c.append(((0 if f.at_home else 1) << 2) | ((1 if f.streamed else 0) << 3))
    c.append(0)
    c.append((f.autostart | (f.dest << 2)) & 0xFF)
    c += bytes([0, 0])
    c.append((f.month << 4) & 0xFF); c.append((f.day << 3) & 0xFF)
    (sh, sm), (eh, em) = f.start, f.end
    c.append(((sh << 3) | (sm >> 3)) & 0xFF)
    c.append(((sm << 5) | eh) & 0xFF)
    c.append((em << 2) & 0xFF)
    if next_file is not None:
        c += next_file.service.to_bytes(2, "big") + next_file.program.to_bytes(2, "big")
    else:
        c += bytes(4)
    c += bytes(2)
    return c


def expansion_packet(chunks: list[tuple[int, bytes]], has_folders: bool, plazas=(), offset: int = 0) -> bytes:
    """Encode native directory expansion framing (SatellaWave ExportBSX).

    Chunk payloads must already be encoded; this function never opens paths.
    """
    if not chunks and not plazas:
        return b"\x00"
    if not has_folders:
        raise ExportError("Directory expansions require at least one folder")
    body = bytearray()
    if plazas:
        from .event_plaza import encode_plaza
        from .satellawave import read_editor_snapshot
        for xml in plazas:
            root = read_editor_snapshot('<bsx version="0.1">' + xml + '</bsx>')
            if len(root) != 1 or root[0].tag != 'eventplaza':
                raise ExportError('Invalid plaza XML')
            payload = encode_plaza(root[0], offset + 5 + len(body) + 3)
            if len(payload) > 0xFFFF:
                raise ExportError('Plaza chunk too large')
            body += bytes([1]) + len(payload).to_bytes(2, 'little') + payload
    for kind, payload in sorted(chunks, key=lambda chunk: chunk[0]):
        if kind not in (1, 2) or len(payload) > 0xFFFF:
            raise ExportError("Invalid expansion chunk")
        body += bytes([kind]) + len(payload).to_bytes(2, "little") + payload
    body.append(0)
    if len(body) > 0xFFFF:
        raise ExportError("Expansion entry too large")
    return bytes([1, 0, 0]) + len(body).to_bytes(2, "big") + body


def export(channels: list[Channel], out_dir: Path, export_id: int = 0) -> list[Path]:
    """Write all BSX files for `channels` into out_dir; returns the written paths."""
    if any(i.includes for ch in channels if isinstance(ch, Directory) for fo in ch.folders for f in fo.files for i in f.includes):
        raise ExportError('Nested include-file chains are unsupported')
    out_dir.mkdir(parents=True, exist_ok=True)
    written: list[Path] = []
    files: list[File] = []
    file_ids: list[int] = []
    for ch in channels:
        if isinstance(ch, Directory):
            for fo in ch.folders:
                files += fo.files
    for ch in channels:
        if isinstance(ch, Directory):
            chains = [f.includes for fo in ch.folders for f in fo.files if f.includes]
            count = sum(map(len, chains))
            if count > 255 or len(ch.folders) + bool(count) > 255:
                raise ExportError('Too many include files or folders')
            c = bytearray([export_id, len(ch.folders) + bool(count), 0, 0, 0])
            for fo in ch.folders:
                if (fo.purpose == 1 and fo.files) or (fo.purpose != 1 and fo.items):
                    raise ExportError('folder mixes shop and download entries')
                if len(fo.files) + len(fo.items) >= 256:
                    raise ExportError(f"folder {fo.name!r} has more than 255 files")
                c += bytes([0, len(fo.files) + len(fo.items)])
                c += _fixed(sjis(fo.name), 20) + b"\x00"
                msg = sjis(dialogue(fo.message, 254))
                c.append(len(msg) + 1); c += msg; c.append(0)
                c.append((fo.purpose | (fo.type << 1)) & 0xFF); c.append(fo.id & 0xFF)
                c += bytes([0, 0, fo.mugshot & 0xFF, 0, 0, 0])
                for item in fo.items:
                    c += _item_entry(item)
                for f in fo.files:
                    raw = Path(f.path).read_bytes()
                    off = find_bs_header(raw)
                    size = len(raw)
                    check = 2
                    if off != -1:
                        h = raw[off:off + 48]
                        check = 0 if (off & 0xFFFF) == 0x7FB0 else 1
                        if h[0x20] != 0 and h[0x21] == 0 and h[0x22] == 0 and h[0x23] == 0:
                            size = 0x20000 * bit_count(h[0x20])
                    limits = {1: 0x80000, 2: 0x100000, 3: 0x80000}
                    if f.dest in limits and size > limits[f.dest]:
                        raise ExportError(f"file {f.name!r} ({size:#x} bytes) does not fit destination {f.dest}")
                    start = off & 0xFF0000 if off != -1 else 0
                    gathered = program_blocks(raw, off) if off != -1 else None
                    if gathered is not None:
                        raw, start = gathered, 0
                    arr = bytearray(raw[start:start + size])
                    arr += b"\x00" * (size - len(arr))
                    if check < 2 and f.dest >= 1:             # FLASH/PSRAM friendly header
                        o = 0x7FD0 | (0x8000 * check)
                        arr[o:o + 4] = b"\xff\xff\xff\xff"
                        if arr[o + 5] == 0x80 and arr[o + 4] == 0:
                            arr[o + 4] = 0x01
                        arr[o + 6] = 0xFF; arr[o + 7] = 0xFF; arr[o + 0x0A] = 0xFF
                    written += save_channel_file(bytes(arr), f.lci, out_dir)
                    file_ids.append(f.file_id)
                    c += _file_entry(f, size, f.includes[0] if f.includes else None)
            if count:
                c += bytes([0, count]) + _fixed(b'Include', 20) + b'\x00'
                c += bytes([14]) + b'Include Files\x00'
                c += bytes([4, 0x15, 0, 0, 16, 0, 0, 0])
                for chain in chains:
                    for index, included in enumerate(chain):
                        raw = Path(included.path).read_bytes()
                        limits = {1: 0x80000, 2: 0x100000, 3: 0x80000}
                        if len(raw) > limits.get(included.dest, 0xFFFFFF):
                            raise ExportError('Include file exceeds destination capacity')
                        written += save_channel_file(raw, included.lci, out_dir)
                        following = chain[index + 1] if index + 1 < len(chain) else None
                        c += _file_entry(included, len(raw), following, included=True)
            c += expansion_packet(ch.expansions, bool(ch.folders), ch.plazas, len(c))
            if len(c) > 0x4000:
                raise ExportError("directory too big (max 16 KiB); reduce files or text")
            written += save_channel_file(bytes(c), ch.lci, out_dir)
    for ch in channels:
        if isinstance(ch, Message):
            written += save_channel_file(sjis(dialogue(ch.text, 99)) + b"\x00", ch.lci, out_dir)
        elif isinstance(ch, Town):
            c = bytearray([0, export_id, export_id, 0, 0, 0, 0, ((ch.radio << 6) | (ch.apu << 4)) & 0xFF, 0])
            for x in range(8):
                flag = 0
                for y in range(8):
                    if ch.npc[x * 8 + y]:
                        flag |= 1 << y
                c.append(flag)
            fountain = (1 << (ch.fountain - 1)) & 0xFFFF if ch.fountain > 0 else 0
            season = ((1 << (ch.season - 1)) << 12) & 0xFFFF if ch.season > 0 else 0
            setup = fountain | season
            c += bytes([setup & 0xFF, (setup >> 8) & 0xFF, 0, 0, 0, 0, len(file_ids) & 0xFF]) + bytes(file_ids)
            if len(c) > 256:
                raise ExportError("town status > 256 bytes (too many files)")
            written += save_channel_file(bytes(c), ch.lci, out_dir)
    # channel map (BSX0124-0.bin)
    ordered: list[Channel] = []
    for ch in channels:
        if isinstance(ch, Directory):
            for fo in ch.folders:
                ordered.extend(fo.items)
                for f in fo.files:
                    ordered.extend(f.includes)
                    ordered.append(f)
        ordered.append(ch)
    services: list[int] = []
    for ch in ordered:
        if ch.service not in services:
            services.append(ch.service)
    m = bytearray(b"SF\x00\x00\x00\x00") + bytes([len(services)])
    m.append(sum(m) & 0xFF)
    for svc in services:
        m += bytes([svc >> 8, svc & 0xFF])
        m.append(sum(1 for ch in ordered if ch.service == svc) & 0xFF)
        for ch in ordered:
            if ch.service == svc:
                m += bytes([ch.type, ch.program >> 8, ch.program & 0xFF, 0, 0, 0, 0, 0, ch.timeout >> 8, ch.timeout & 0xFF])
                m.append(((ch.autostart | (ch.dest << 2)) & 0xFF) if isinstance(ch, (File, Item)) else 0)
                m += bytes([ch.lci & 0xFF, ch.lci >> 8])
    if len(m) > 1485:
        raise ExportError("channel map too big")
    size = len(m)
    full = bytes([0, 0, (size >> 16) & 0xFF, (size >> 8) & 0xFF, size & 0xFF]) + bytes(m)
    p = out_dir / "BSX0124-0.bin"
    p.write_bytes(full)
    written.append(p)
    return written