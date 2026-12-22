#!/usr/bin/env python3
"""Write station/bios-patches/bsx-en-drmfree-viewnow.ips: our English for the one dialog the
'BS-X (En) (DRM-Free)' fan translation left in Japanese ("すぐにご覧になりますか？ はい / いいえ").

The patch holds ONLY our own English text, written in the translation's own encoding (plain ASCII
with literal "\\n" / "\\x04" / "\\x12" control escapes, as its "Receive program?" dialog uses) and
ended early with 0x00 bytes up to the original budget (trailing spaces would wrap
and push the Yes/No line out of the box). No BIOS byte is read or copied: run it with no
arguments. With --check BIOS it also prints what the patched region looks like in that file.
"""
import argparse
import pathlib
import sys

OFFSET = 0x42C48  # file offset of the Japanese string (LoROM $88:AC48)
BUDGET = 46       # bytes up to (not including) the 0x00 terminator
TEXT = b"View it now?\\n\\n\\x04Yes\\x12No"
TARGET_SHA256 = "35a2a8620c63019bde530c24603431e851185248a93d1b92e23fb5f8c869a88e"

OUT = pathlib.Path(__file__).resolve().parents[2] / "station" / "bios-patches" / "bsx-en-drmfree-viewnow.ips"


def payload() -> bytes:
    if len(TEXT) > BUDGET:
        raise SystemExit("text longer than the original budget")
    return TEXT + b"\x00" * (BUDGET - len(TEXT))  # end early: trailing spaces wrap and push the line out of the box


def ips(records) -> bytes:
    out = bytearray(b"PATCH")
    for off, data in records:
        out += off.to_bytes(3, "big") + len(data).to_bytes(2, "big") + data
    return bytes(out + b"EOF")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--check", help="BS-X.bin to show the region of (read only)")
    a = ap.parse_args()
    data = ips([(OFFSET, payload())])
    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_bytes(data)
    print(f"{OUT} {len(data)} bytes")
    if a.check:
        b = pathlib.Path(a.check).read_bytes()
        print("before:", b[OFFSET:OFFSET + BUDGET + 1].decode("shift_jis", "replace"))
        print("terminator ok:", b[OFFSET + BUDGET] == 0)
    return 0


if __name__ == "__main__":
    sys.exit(main())
