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
print("no forbidden file types tracked")
