"""Unit tests for the translation pipeline helpers in tools/translate (synthetic data only, no ROMs)."""
import os
import random
import sys

sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "tools", "translate"))

import bps  # noqa: E402
import bs_checksum  # noqa: E402


def test_bps_roundtrip_and_only_changed_bytes_are_stored():
    rnd = random.Random(7)
    src = bytes(rnd.randrange(256) for _ in range(65536))
    dst = bytearray(src)
    dst[100:110] = b"HELLO WORLD"[:10]
    dst[40000:40004] = b"\x00\x01\x02\x03"
    p = bps.create(src, bytes(dst))
    assert bps.apply(src, p) == bytes(dst)
    assert len(p) < 100  # the unchanged 64 KiB never enter the patch


def test_bps_rejects_another_source():
    src = bytes(range(256)) * 16
    dst = bytearray(src)
    dst[5] ^= 0xFF
    p = bps.create(src, bytes(dst))
    other = bytearray(src)
    other[9] ^= 1
    try:
        bps.apply(bytes(other), p)
    except bps.BPSError:
        pass
    else:
        raise AssertionError("a patch for another file was applied")
    trace = []
    bps.apply(bytes(other), p, lenient=True, trace=trace)
    assert {c for c, _, _ in trace} <= {0, 1}


def test_bs_checksum_excludes_the_header_block():
    rom = bytearray(0x20000)
    rom[0x10] = 5
    rom[0xFFB0:0xFFE0] = bytes(range(0x30))  # header bytes never count
    rom[0xFFDC:0xFFE0] = b"\xff\xff\x00\x00"
    s = bs_checksum.fix(rom, 0xFFB0)
    assert s == 5
    assert rom[0xFFDE:0xFFE0] == (5).to_bytes(2, "little")
    assert rom[0xFFDC:0xFFDE] == (5 ^ 0xFFFF).to_bytes(2, "little")
    assert bs_checksum.header_base(rom) == 0xFFB0
