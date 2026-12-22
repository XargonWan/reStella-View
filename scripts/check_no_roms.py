#!/usr/bin/env python3
"""Fail if tracked files look like commercial ROM/BIOS/archive payloads (see docs/copyright.md)."""
import subprocess
import sys

BANNED = (".sfc", ".smc", ".swc", ".fig", ".bs", ".bsx", ".st", ".rom", ".rar", ".7z", ".zip", ".srm", ".sav", ".bin")
files = subprocess.run(["git", "ls-files"], capture_output=True, text=True, check=True).stdout.split("\n")
bad = [f for f in files if f.lower().endswith(BANNED)]
if bad:
    print("Forbidden file types tracked (see docs/copyright.md):")
    print("\n".join(f"  {f}" for f in bad))
    sys.exit(1)
# BIOS text patches may hold only our own short text (docs/wiki/BIOS-patches.md): a large .ips would carry copied data.
big = [f for f in files if f.lower().endswith(".ips") and __import__("os").path.getsize(f) > 4096]
if big:
    print("IPS patches over 4 KiB (only our own short text may be patched in):")
    print("\n".join(f"  {f}" for f in big))
    sys.exit(1)
print("no forbidden file types tracked")
