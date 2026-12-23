#!/usr/bin/env python3
"""Minimal BPS (beat) reader/writer for reStella View translation projects.

    bps.py create SOURCE TARGET OUT.bps     write a BPS turning SOURCE into TARGET
    bps.py apply  SOURCE PATCH OUT [--lenient]
    bps.py info   PATCH

The writer is a simple, deterministic linear encoder (SourceRead for runs equal
to the source at the same offset, TargetCopy for runs repeating earlier output,
TargetRead otherwise). Only bytes that differ from the source enter the patch,
so a patch built with it never carries original game data.
"""
from __future__ import annotations

import sys
import zlib


class BPSError(Exception):
    pass


def _enc(n: int) -> bytes:
    out = bytearray()
    while True:
        x = n & 0x7F
        n >>= 7
        if n == 0:
            out.append(0x80 | x)
            return bytes(out)
        out.append(x)
        n -= 1


def _dec(p: bytes, i: int) -> tuple[int, int]:
    data, shift = 0, 1
    while True:
        if i >= len(p):
            raise BPSError("truncated number")
        x = p[i]
        i += 1
        data += (x & 0x7F) * shift
        if x & 0x80:
            return data, i
        shift <<= 7
        data += shift


def info(p: bytes) -> dict:
    if p[:4] != b"BPS1":
        raise BPSError("not a BPS patch")
    i = 4
    ss, i = _dec(p, i)
    ts, i = _dec(p, i)
    ms, i = _dec(p, i)
    meta = p[i:i + ms]
    i += ms
    s, t, c = (int.from_bytes(p[-12 + 4 * k:-8 + 4 * k or None], "little") for k in range(3))
    return {"source_size": ss, "target_size": ts, "metadata": meta, "body": i,
            "source_crc32": s, "target_crc32": t, "patch_crc32": c}


def apply(src: bytes, p: bytes, lenient: bool = False, trace: list | None = None) -> bytes:
    h = info(p)
    if zlib.crc32(p[:-4]) != h["patch_crc32"]:
        raise BPSError("patch damaged")
    if not lenient and (zlib.crc32(src) != h["source_crc32"] or len(src) != h["source_size"]):
        raise BPSError("patch is for another file")
    out = bytearray(h["target_size"])
    o = 0
    i = h["body"]
    end = len(p) - 12
    sr = tr = 0
    while i < end:
        d, i = _dec(p, i)
        cmd, n = d & 3, (d >> 2) + 1
        start = o
        if cmd == 0:
            out[o:o + n] = src[o:o + n]
            o += n
        elif cmd == 1:
            out[o:o + n] = p[i:i + n]
            i += n
            o += n
        else:
            v, i = _dec(p, i)
            off = (-1 if v & 1 else 1) * (v >> 1)
            if cmd == 2:
                sr += off
                out[o:o + n] = src[sr:sr + n]
                sr += n
                o += n
            else:
                tr += off
                for _ in range(n):
                    out[o] = out[tr]
                    o += 1
                    tr += 1
        if trace is not None:
            trace.append((cmd, start, n))
    if not lenient and zlib.crc32(bytes(out)) != h["target_crc32"]:
        raise BPSError("result does not match the patch target")
    return bytes(out)


def create(src: bytes, dst: bytes, metadata: bytes = b"") -> bytes:
    out = bytearray(b"BPS1" + _enc(len(src)) + _enc(len(dst)) + _enc(len(metadata)) + metadata)
    n = len(dst)
    o = 0
    pending = bytearray()

    def flush():
        if pending:
            out.extend(_enc(((len(pending) - 1) << 2) | 1))
            out.extend(pending)
            pending.clear()

    while o < n:
        # run equal to the source at the same offset
        k = o
        while k < n and k < len(src) and src[k] == dst[k]:
            k += 1
        if k - o >= 4 or (k == n and k > o):
            flush()
            out.extend(_enc(((k - o - 1) << 2) | 0))
            o = k
            continue
        pending.append(dst[o])
        o += 1
    flush()
    out.extend(zlib.crc32(src).to_bytes(4, "little"))
    out.extend(zlib.crc32(dst).to_bytes(4, "little"))
    out.extend(zlib.crc32(bytes(out)).to_bytes(4, "little"))
    return bytes(out)


def _main(argv: list[str]) -> int:
    if len(argv) >= 4 and argv[0] == "create":
        a, b = open(argv[1], "rb").read(), open(argv[2], "rb").read()
        p = create(a, b)
        assert apply(a, p) == b
        open(argv[3], "wb").write(p)
        print(f"{argv[3]}: {len(p)} bytes")
        return 0
    if len(argv) >= 4 and argv[0] == "apply":
        r = apply(open(argv[1], "rb").read(), open(argv[2], "rb").read(), lenient="--lenient" in argv)
        open(argv[3], "wb").write(r)
        return 0
    if len(argv) == 2 and argv[0] == "info":
        h = info(open(argv[1], "rb").read())
        print({k: (f"{v:08x}" if k.endswith("crc32") else v) for k, v in h.items()})
        return 0
    print(__doc__)
    return 2


if __name__ == "__main__":
    sys.exit(_main(sys.argv[1:]))
