#!/usr/bin/env python3
"""Assemble a portable LOCAL bundle in dist/ (git-ignored): launcher + your ROMs + BIOS + core.

    scripts/make_local_bundle.py --roms "DIR_WITH_ZIPS" --bios /path/BS-X.bin [--core snes9x_libretro.so] [--out dist]

Nothing here is ever committed; dist/ and build/ are in .gitignore and CI rejects ROM-like tracked files.
"""
import argparse
import os
import shutil
import stat
import subprocess
import sys
from pathlib import Path

REPO = Path(__file__).resolve().parents[1]
RUN_SH = """#!/bin/sh
# Portable reStella View launcher: everything (config, cache, ROMs, BIOS, core) lives next to this script.
HERE="$(cd "$(dirname "$0")" && pwd)"
export RESTELLA_CONFIG_DIR="$HERE/data/config" RESTELLA_CACHE_DIR="$HERE/data/cache"
export RESTELLA_ROM_DIRS="$HERE/roms" RESTELLA_SYSTEM_DIR="$HERE/system" RESTELLA_CORE="$HERE/cores/snes9x_libretro.so"
[ -n "$RESTELLA_FRONTEND" ] || export RESTELLA_FRONTEND="retroarch"
[ $# -gt 0 ] || set -- gui
# prefer a Python that has Tk (graphical mode); otherwise any python3 (the launcher then falls back to the text screen)
PY=python3
for c in python3 /usr/bin/python3 python3.12 python3.13 python3.11; do
  if command -v "$c" >/dev/null 2>&1 && "$c" -c "import tkinter" >/dev/null 2>&1; then PY="$c"; break; fi
done
exec "$PY" "$HERE/restella-launcher.pyz" "$@"
"""
RUN_BAT = """@echo off
set HERE=%~dp0
set RESTELLA_CONFIG_DIR=%HERE%data\\config
set RESTELLA_CACHE_DIR=%HERE%data\\cache
set RESTELLA_ROM_DIRS=%HERE%roms
set RESTELLA_SYSTEM_DIR=%HERE%system
set RESTELLA_CORE=%HERE%cores\\snes9x_libretro.dll
if "%RESTELLA_FRONTEND%"=="" set RESTELLA_FRONTEND=retroarch
if "%~1"=="" (python "%HERE%restella-launcher.pyz" gui) else (python "%HERE%restella-launcher.pyz" %*)
"""
README = """reStella View - local portable bundle (private, not for redistribution)

  ./run.sh                 graphical launcher (falls back to the text screen without Tk)\n  ./run.sh watch --launch  text screen that auto-starts shows whose files you have (Ctrl-C to quit)
  ./run.sh schedule        what is on now / next
  ./run.sh status next     what is missing, if anything
  ./run.sh launch now      start RetroArch with the current show\n  ./run.sh town --launch   enter the BS-X town; the buildings list what is on air (needs your BS-X.bin)
  ./run.sh prepare now --json    resolved paths for another frontend

roms/    your own ROM archives (matched by hash, names do not matter)
system/  BS-X.bin (your BIOS)
cores/   Libretro core (Snes9x)
Needs Python 3.11+ and RetroArch ('retroarch' in PATH, or set RESTELLA_FRONTEND, e.g. "flatpak run org.libretro.RetroArch").
On Windows use run.bat and put snes9x_libretro.dll in cores/.
"""

ap = argparse.ArgumentParser()
ap.add_argument("--roms", required=True); ap.add_argument("--bios", required=True)
ap.add_argument("--core"); ap.add_argument("--out", default="dist")
a = ap.parse_args()
out = (REPO / a.out) if not os.path.isabs(a.out) else Path(a.out)
out.mkdir(parents=True, exist_ok=True)
subprocess.run([str(REPO / "scripts" / "build_launcher.sh")], cwd=REPO, check=True)   # writes dist/restella-launcher.pyz
if out.resolve() != (REPO / "dist").resolve():
    shutil.copy(REPO / "dist" / "restella-launcher.pyz", out)
(out / "roms").mkdir(exist_ok=True); (out / "system").mkdir(exist_ok=True); (out / "cores").mkdir(exist_ok=True)
n = 0
for z in sorted(Path(a.roms).glob("*.zip")):
    shutil.copy2(z, out / "roms" / z.name); n += 1
shutil.copy2(a.bios, out / "system" / "BS-X.bin")
if a.core:
    shutil.copy2(a.core, out / "cores" / Path(a.core).name)
(out / "run.sh").write_text(RUN_SH); (out / "run.sh").chmod(0o755)
(out / "run.bat").write_text(RUN_BAT); (out / "README.txt").write_text(README)
print(f"bundle ready in {out}: {n} ROM archives")
