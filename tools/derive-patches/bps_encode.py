"""Minimal BPS (beat) encoder: SourceRead for unchanged bytes, SourceCopy for original data that moved, TargetCopy for
data repeated inside the new ROM, TargetRead only for bytes that exist in neither. Every run of K or more bytes that
also occurs in the source becomes a SourceCopy, so a TargetRead never carries a chunk of original game data of K bytes
or longer (the derived patches stay free of original data). Pure Python, stdlib only.
"""
from __future__ import annotations

import zlib

K = 8           # minimum match length for SourceCopy / TargetCopy
MAX_CAND = 32   # candidate positions tried per k-mer


def _num(n: int) -> bytes:
    out = bytearray()
    while True:
        x = n & 0x7F
        n >>= 7
        if n == 0:
            out.append(0x80 | x)
            return bytes(out)
        out.append(x)
        n -= 1


def _signed(v: int) -> bytes:
    return _num((abs(v) << 1) | (1 if v < 0 else 0))


def _index(data: bytes, step: int = 1) -> dict:
    ix: dict[bytes, list[int]] = {}
    for i in range(0, len(data) - K + 1, step):
        lst = ix.setdefault(data[i:i + K], [])
        if len(lst) < MAX_CAND:
            lst.append(i)
    return ix


def _extend(a: bytes, i: int, b: bytes, j: int, limit: int) -> int:
    n = 0
    while n < limit and i + n < len(a) and j + n < len(b) and a[i + n] == b[j + n]:
        n += 1
    return n


def create(src: bytes, dst: bytes, metadata: bytes = b"") -> tuple[bytes, dict]:
    """Return (patch, stats). stats counts the target bytes produced by each action."""
    six = _index(src)
    tix: dict[bytes, list[int]] = {}
    out = bytearray(b"BPS1" + _num(len(src)) + _num(len(dst)) + _num(len(metadata)) + metadata)
    stats = {"source_read": 0, "source_copy": 0, "target_copy": 0, "target_read": 0}
    lit = bytearray()
    srel = trel = 0
    o = 0

    def flush():
        nonlocal lit
        if lit:
            out.extend(_num(((len(lit) - 1) << 2) | 1))
            out.extend(lit)
            stats["target_read"] += len(lit)
            lit = bytearray()

    indexed = 0

    def note_target(start: int, end: int):
        # index every k-mer of the target already produced (positions p with p + K <= end)
        nonlocal indexed
        while indexed + K <= end:
            lst = tix.setdefault(dst[indexed:indexed + K], [])
            if len(lst) < MAX_CAND:
                lst.append(indexed)
            indexed += 1

    n = len(dst)
    while o < n:
        # 1. same offset, unchanged
        sr = _extend(src, o, dst, o, n - o) if o < len(src) else 0
        if sr >= K:
            flush()
            out.extend(_num(((sr - 1) << 2) | 0))
            stats["source_read"] += sr
            note_target(o, o + sr)
            o += sr
            continue
        best, kind, at = 0, 0, 0
        key = dst[o:o + K]
        if len(key) == K:
            for p in six.get(key, ()):
                ln = _extend(src, p, dst, o, n - o)
                if ln > best:
                    best, kind, at = ln, 2, p
            for p in tix.get(key, ()):
                ln = _extend(dst, p, dst, o, n - o)
                if ln > best:
                    best, kind, at = ln, 3, p
        if sr and sr >= best:
            # short unchanged run (< K): still SourceRead, never a literal copy of original bytes
            flush()
            out.extend(_num(((sr - 1) << 2) | 0))
            stats["source_read"] += sr
            note_target(o, o + sr)
            o += sr
            continue
        if best >= K:
            flush()
            out.extend(_num(((best - 1) << 2) | kind))
            if kind == 2:
                out.extend(_signed(at - srel)); srel = at + best
                stats["source_copy"] += best
            else:
                out.extend(_signed(at - trel)); trel = at + best
                stats["target_copy"] += best
            note_target(o, o + best)
            o += best
            continue
        lit.append(dst[o])
        note_target(o, o + 1)
        o += 1
    flush()
    out.extend(zlib.crc32(src).to_bytes(4, "little"))
    out.extend(zlib.crc32(dst).to_bytes(4, "little"))
    out.extend(zlib.crc32(bytes(out)).to_bytes(4, "little"))
    return bytes(out), stats
