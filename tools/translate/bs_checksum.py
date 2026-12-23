#!/usr/bin/env python3
"""Fix the BS header checksum of a Satellaview ROM in place (BS-X BIOS checks it at load: Error 09 otherwise).

Checksum = 16-bit sum of every byte except the header block 0x?FB0-0x?FDF; stored little-endian at +0x2E, its
complement at +0x2C. The header is at 0x7FB0 (LoROM) or 0xFFB0 (HiROM); pass --base or let it guess.
"""
import sys


def header_base(d: bytes | bytearray) -> int:
    for base in (0x7FB0, 0xFFB0):
        comp = int.from_bytes(d[base + 0x2C:base + 0x2E], "little")
        ck = int.from_bytes(d[base + 0x2E:base + 0x30], "little")
        if comp ^ ck == 0xFFFF:
            return base
    raise SystemExit("no BS header with a valid checksum/complement pair")


def fix(d: bytearray, base: int | None = None) -> int:
    base = header_base(d) if base is None else base
    s = (sum(d) - sum(d[base:base + 0x30])) & 0xFFFF
    d[base + 0x2C:base + 0x2E] = (s ^ 0xFFFF).to_bytes(2, "little")
    d[base + 0x2E:base + 0x30] = s.to_bytes(2, "little")
    return s


if __name__ == "__main__":
    p = sys.argv[1]
    d = bytearray(open(p, "rb").read())
    print(hex(fix(d, int(sys.argv[2], 16) if len(sys.argv) > 2 else None)))
    open(p, "wb").write(d)
