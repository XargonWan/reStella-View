#!/usr/bin/env python3
"""Fail if tracked files look like commercial ROM/BIOS/archive payloads (see docs/copyright.md).

Patch files are the one binary exception, and only where they belong:
- our own BIOS text patches (station/bios-patches and the client copies): IPS of at most 4 KiB;
- third-party English translation patches (station/translation-patches/<id>/ and the client copies, see
  docs/wiki/Translation-patches.md): BPS/IPS/UPS/xdelta within a size limit, and an IPS may not hold a record over
  64 KiB (a large literal record is copied game data, not a translation).
"""
from __future__ import annotations

import os
import subprocess
import sys

BANNED = (".sfc", ".smc", ".swc", ".fig", ".bs", ".bsx", ".st", ".rom", ".rar", ".7z", ".zip", ".srm", ".sav", ".bin")
PATCH_EXTS = (".ips", ".bps", ".ups", ".xdelta", ".vcdiff")
BIOS_TEXT_DIRS = ("station/bios-patches/", "client/internal/biospatch/patches/", "launcher/restella_launcher/bios_patches/")
TRANSLATION_DIRS = ("station/translation-patches/", "client/internal/fanpatch/patches/", "launcher/restella_launcher/fan_patches/")
# Largest third-party patch per format. Translation patches are tens of KiB; these limits leave room without letting a
# patch that is really a ROM in disguise through (our ROMs are 256 KiB - 4 MiB).
LIMITS = {".bps": 512 << 10, ".ips": 256 << 10, ".ups": 256 << 10, ".xdelta": 256 << 10, ".vcdiff": 256 << 10}
BIOS_TEXT_LIMIT = 4096
MAX_IPS_RECORD = 64 << 10


def largest_ips_record(data: bytes) -> int:
    """Largest literal record of an IPS patch (RLE records hold one byte); raises ValueError if it is not an IPS."""
    if data[:5] != b"PATCH":
        raise ValueError("not an IPS patch")
    i, big = 5, 0
    while data[i:i + 3] != b"EOF":
        if i + 5 > len(data):
            raise ValueError("truncated IPS patch")
        n = int.from_bytes(data[i + 3:i + 5], "big")
        i += 5
        if n == 0:
            i += 3
        else:
            big = max(big, n)
            i += n
    return big


def problems(files: list[str], read=lambda f: open(f, "rb").read()) -> list[str]:
    out = []
    for f in files:
        low = f.lower()
        if low.endswith(BANNED):
            out.append(f"{f}: forbidden file type (ROM, BIOS, save or archive)")
            continue
        if not low.endswith(PATCH_EXTS):
            continue
        data = read(f)
        if f.startswith(BIOS_TEXT_DIRS):
            if not low.endswith(".ips") or len(data) > BIOS_TEXT_LIMIT:
                out.append(f"{f}: BIOS text patches are IPS of at most {BIOS_TEXT_LIMIT} bytes (only our own short text)")
            continue
        if not f.startswith(TRANSLATION_DIRS):
            out.append(f"{f}: patch files belong in station/translation-patches/<id>/ (or a client copy of it)")
            continue
        ext = os.path.splitext(low)[1]
        if len(data) > LIMITS[ext]:
            out.append(f"{f}: {len(data)} bytes, over the {LIMITS[ext]} limit for {ext} translation patches")
        if ext == ".ips":
            try:
                if largest_ips_record(data) > MAX_IPS_RECORD:
                    out.append(f"{f}: an IPS record over {MAX_IPS_RECORD} bytes carries copied game data")
            except ValueError as e:
                out.append(f"{f}: {e}")
    return out


def main() -> int:
    files = [f for f in subprocess.run(["git", "ls-files"], capture_output=True, text=True, check=True).stdout.split("\n") if f]
    bad = problems([f for f in files if os.path.exists(f)])
    if bad:
        print("Tracked files that must not be in the repository (see docs/copyright.md):")
        print("\n".join(f"  {b}" for b in bad))
        return 1
    print("no forbidden file types tracked")
    return 0


if __name__ == "__main__":
    sys.exit(main())
