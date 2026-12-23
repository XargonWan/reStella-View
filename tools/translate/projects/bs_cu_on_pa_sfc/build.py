#!/usr/bin/env python3
"""Port Aeon Genesis' Cu-On-Pa SFC English patch (cartridge IPS, headered) to the Satellaview dump.

    uv run python build.py ROM OUT_ROM [--bps OUT.bps]

ROM is the catalog dump `bs_cu_on_pa_sfc`. The author's patch is read unchanged from
station/translation-patches/sfc_cu_on_pa_aeon_genesis/cuonpa.ips. Every record is written at offset - 512 (the patch
targets a copier-headered dump) except the eight records listed in SKIP, which do not fit the BS build (NOTES.md).
Then the BS header block is restored from the dump and the BS checksum recomputed.
"""
import argparse, hashlib, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, "..", ".."))
import bps, bs_checksum  # noqa: E402

REPO = os.path.abspath(os.path.join(HERE, "..", "..", "..", ".."))
IPS = os.path.join(REPO, "station", "translation-patches", "sfc_cu_on_pa_aeon_genesis", "cuonpa.ips")
HEADER = (0x7FB0, 0x7FE0)
# The BS build already names the practice lessons in English ("TECHNIC 1".."TECHNIC 3^5" at 0x1CEE-0x1D74): the
# cartridge's seven records there would cut those strings. 0x20240 is code in the BS build (the cartridge has text
# there; writing 'UNUSED ' over it blacks the screen after the mode menu).
SKIP = {0x1CED, 0x1D01, 0x1D15, 0x1D2B, 0x1D3F, 0x1D53, 0x1D67, 0x20240}


def records(ips):
    assert ips[:5] == b"PATCH"
    p = 5
    while ips[p:p + 3] != b"EOF":
        off = int.from_bytes(ips[p:p + 3], "big")
        n = int.from_bytes(ips[p + 3:p + 5], "big")
        p += 5
        if n == 0:
            val = ips[p + 2:p + 3] * int.from_bytes(ips[p:p + 2], "big")
            p += 3
        else:
            val = ips[p:p + n]
            p += n
        yield off - 512, val


def build(src):
    out = bytearray(src)
    used = 0
    for off, val in records(open(IPS, "rb").read()):
        if off in SKIP:
            continue
        out[off:off + len(val)] = val
        used += 1
    out[HEADER[0]:HEADER[1]] = src[HEADER[0]:HEADER[1]]
    bs_checksum.fix(out)
    return bytes(out), used


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("rom")
    ap.add_argument("out")
    ap.add_argument("--bps")
    a = ap.parse_args()
    src = open(a.rom, "rb").read()
    out, used = build(src)
    open(a.out, "wb").write(out)
    print("records applied", used, "output sha256", hashlib.sha256(out).hexdigest())
    if a.bps:
        p = bps.create(src, out)
        assert bps.apply(src, p) == out
        open(a.bps, "wb").write(p)
        print("bps", len(p), hashlib.sha256(p).hexdigest())


if __name__ == "__main__":
    main()
