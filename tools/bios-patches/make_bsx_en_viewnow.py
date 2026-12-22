#!/usr/bin/env python3
"""Write station/bios-patches/bsx-en-drmfree-viewnow.ips: our English for text the
'BS-X (En) (DRM-Free)' fan translation left unreadable.

Records (each holds ONLY our own English text, never a BIOS byte):
- the dialog left in Japanese after a download ("すぐにご覧になりますか？ はい / いいえ"), written in the
  translation's own encoding (plain ASCII with literal "\\n" / "\\x04" / "\\x12" control escapes, as its
  "Receive program?" dialog uses);
- the descriptions of Dr. Hiroshi's two ROM items (Sprint Shoes, Soap Shoes), which the translation
  kept as five 0xF0 0x43 placeholder characters its font draws as "?????" in the shop and inventory.

Every string ends early with 0x00 bytes up to its original budget (trailing spaces would wrap and
push the next line out of the box). No BIOS byte is read or copied: run it with no arguments.
With --check BIOS it also prints what the patched regions look like in that file.
The file name and id keep 'viewnow' (its first record) so client copies and ports stay stable.
"""
import argparse
import pathlib
import sys

TARGET_SHA256 = "35a2a8620c63019bde530c24603431e851185248a93d1b92e23fb5f8c869a88e"

# (file offset, budget in bytes before the BIOS's own 0x00 terminator, our text)
RECORDS = [
    # LoROM $88:AC48: the post-download "view it now?" dialog
    (0x42C48, 46, b"View it now?\\n\\n\\x04Yes\\x12No"),
    # ROM item records are name 20+1, size byte, description 36+1, ...: description = record + 22.
    # Sprint Shoes record $88:C8DD (B dash for a limited time, SRAM $095A)
    (0x448DD + 22, 36, b"Hold B to dash a while."),
    # Soap Shoes record $88:C96C (its use message is about smelly feet)
    (0x4496C + 22, 36, b"Keeps your feet fresh."),
]
DESC_COLS = 25  # the shop box beside the mugshot wraps at 25 columns: keep descriptions on one line

OUT = pathlib.Path(__file__).resolve().parents[2] / "station" / "bios-patches" / "bsx-en-drmfree-viewnow.ips"


def payloads():
    for off, budget, text in RECORDS:
        if len(text) > budget:
            raise SystemExit(f"text at 0x{off:X} longer than the original budget")
        if budget == 36 and len(text) > DESC_COLS:
            raise SystemExit(f"description at 0x{off:X} wider than {DESC_COLS} columns")
        yield off, text + b"\x00" * (budget - len(text))  # end early: trailing spaces wrap


def ips(records) -> bytes:
    out = bytearray(b"PATCH")
    for off, data in records:
        out += off.to_bytes(3, "big") + len(data).to_bytes(2, "big") + data
    return bytes(out + b"EOF")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--check", help="BS-X.bin to show the regions of (read only)")
    a = ap.parse_args()
    data = ips(list(payloads()))
    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_bytes(data)
    print(f"{OUT} {len(data)} bytes")
    if a.check:
        b = pathlib.Path(a.check).read_bytes()
        for off, budget, _ in RECORDS:
            print(f"0x{off:X} before:", b[off:off + budget].decode("shift_jis", "replace"),
                  "terminator ok:", b[off + budget] == 0)
    return 0


if __name__ == "__main__":
    sys.exit(main())
