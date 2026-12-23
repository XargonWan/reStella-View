"""Inspect what the TargetRead (new data) of derived BPS patches is made of.

usage: uv run python tools/derive-patches/analyze.py PATCH_DIR ROM_DIR [ROM_DIR ...]

For every <id>.bps in PATCH_DIR (with report.json from derive.py) prints: new bytes, how many of them occur
(16-byte windows) in ANY other ROM of the given dirs except translated ones ([T-En], (En)), the share of 0x00/0xFF
fill and the Shannon entropy. A high "found elsewhere" share means the patch carries data of another game.
"""
from __future__ import annotations

import json
import math
import sys
from collections import Counter
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from derive import index  # noqa: E402

W = 32


def _num(p, i):
    r, s = 0, 1
    while True:
        x = p[i]; i += 1
        r += (x & 0x7F) * s
        if x & 0x80:
            return r, i
        s <<= 7; r += s


def literals(p: bytes) -> bytes:
    i = 4
    _, i = _num(p, i); _, i = _num(p, i); ms, i = _num(p, i); i += ms
    out = bytearray(); foot = len(p) - 12
    while i < foot:
        n, i = _num(p, i)
        a, ln = n & 3, (n >> 2) + 1
        if a == 1:
            out += p[i:i + ln]; i += ln
        elif a in (2, 3):
            _, i = _num(p, i)
    return bytes(out)


def main(argv):
    d = Path(argv[0])
    report = {r["id"]: r for r in json.loads((d / "report.json").read_text())}
    have = index(argv[1:])
    others = [(n, b) for n, b in have.values() if "[T-En]" not in n and "(En)" not in n]
    kmers = set()
    for _, b in others:
        for k in range(0, len(b) - W + 1, W):       # stride W: any shared run >= 2*W bytes is caught
            w = b[k:k + W]
            if w.count(w[0]) != W:                  # skip pure fill
                kmers.add(hash(w))
    for pid, r in sorted(report.items()):
        if r.get("status") != "derived":
            continue
        lit = literals((d / f"{pid}.bps").read_bytes())
        if not lit:
            continue
        hit = bytearray(len(lit))
        for k in range(0, len(lit) - W + 1):
            if hash(lit[k:k + W]) in kmers:
                hit[k:k + W] = b"\x01" * W
        c = Counter(lit)
        ent = -sum(v / len(lit) * math.log2(v / len(lit)) for v in c.values())
        print(json.dumps({"id": pid, "patch": r["patch_size"], "new_bytes": len(lit),
                          "found_in_other_roms": sum(hit), "fill_00_ff": c[0] + c[255],
                          "entropy_bits": round(ent, 2)}), flush=True)


if __name__ == "__main__":
    main(sys.argv[1:])
