#!/usr/bin/env python3
"""Regenerate the SatellaWave interoperability fixtures from SatellaWave itself (tools/sw-harness).

    git submodule update --init tools/satellawave
    dotnet build tools/sw-harness -c Release -o /tmp/swh
    uv run python tools/sw-harness/make_fixtures.py [--harness /tmp/swh/SwHarness.dll]

Synthetic content only (no ROM, no BIOS): payloads are deterministic pseudo-random bytes. For each case in
tests/fixtures/satellawave/<case>/ it writes
  repo.xml          the input repository (written here, in SatellaWave's own format)
  saved.xml         what SatellaWave's LoadBSXRepository + SaveBSXRepository make of it (UTF-8 BOM kept)
  BSX*.bin.golden   SatellaWave's ExportBSX of it, export ID 0 (only for cases reStella can export)
Cases:
  full    every structure SatellaWave saves: message (also empty), town, shop items, download file with an include,
          Event Plaza, script expansion, patch channels (file and latest-update), time channel. Paths are never
          opened when saving, so the script/patch files do not exist.
  native  the subset the reStella exporters encode (no patch, no script), with payload files: binary goldens.
"""
from __future__ import annotations

import argparse
import hashlib
import shutil
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "tests/fixtures/satellawave"
PLAZA = (ROOT / "client/internal/bsx/testdata/plaza/plaza.xml").read_text(encoding="utf-8").strip()

NPC = "1" + "0" * 39 + "1" + "0" * 22 + "1"


def payload(seed: str, size: int) -> bytes:
    out = b""
    while len(out) < size:
        out += hashlib.sha256((seed + str(len(out))).encode()).digest()
    return out[:size]


def file_attrs(name, fid, broadcast, lci, desc, path, *, usage="", price="000000000000", oneuse="false", autostart=1,
               dest=1, home="true", streamed="false", month=12, day=24, start="10:30", end="23:59"):
    return (f'name="{name}" id="{fid}" broadcast="{broadcast}" lci="{lci}" timeout="10" type="5" description="{desc}" '
            f'usage="{usage}" price="{price}" oneuse="{oneuse}" path="{path}" autostart="{autostart}" '
            f'destination="{dest}" home="{home}" streamed="{streamed}" month="{month}" day="{day}" '
            f'starttime="{start}" endtime="{end}"')


def repo(full: bool) -> str:
    inc_usage = "include's own usage" if full else ""
    plaza = "\n".join("\t\t\t" + line for line in PLAZA.splitlines())
    lines = [
        '<?xml version="1.0" encoding="utf-8"?>',
        '<bsx version="0.1">',
        '\t<channel name="Welcome Message" broadcast="1.1.0.4" lci="0120" timeout="10" type="1">',
        '\t\t<message>Welcome &amp; "hello" &lt;reStella&gt;\nsecond line</message>',
        '\t</channel>',
        '\t<channel name="Town Status" broadcast="1.1.0.5" lci="0121" timeout="10" type="2">',
        f'\t\t<town apu="3" radio="1" npc="{NPC}" fountain="12" season="4" />',
        '\t</channel>',
        '\t<channel name="Directory" broadcast="1.1.0.6" lci="0122" timeout="10" type="3">',
        '\t\t<directory>',
        '\t\t\t<folder name="Shop" message="Buy&#xA;something" purpose="1" type="1" id="40" mugshot="3">',
        f'\t\t\t\t<file {file_attrs("Lucky charm", 7, "1.3.0.0", "0000", "A synthetic item", "", usage="Hold it", price="000000001234", oneuse="true", autostart=0, dest=0, home="false", month=1, day=1, start="00:00")} />',
        f'\t\t\t\t<file {file_attrs("Map", 8, "1.3.0.0", "0000", "Another item", "", usage="Read it", price="999999999999", autostart=0, dest=0, home="false", month=1, day=1, start="00:00")} />',
        '\t\t\t</folder>',
        '\t\t\t<folder name="Game Factory" message="New games every day." purpose="0" type="0" id="10" mugshot="16">',
        f'\t\t\t\t<file {file_attrs("Test Game", 1, "1.3.1.0", "0123", "A synthetic download", "payload/game.dat", autostart=2)}>',
        f'\t\t\t\t\t<file {file_attrs("Test Data", 2, "1.3.2.0", "0125", "Included data", "payload/data.dat", usage=inc_usage, home="false", streamed="true", month=1, day=2, start="00:00", end="01:00")} />',
        '\t\t\t\t</file>',
        f'\t\t\t\t<file {file_attrs("Second", 3, "1.3.3.0", "0126", "", "payload/second.dat", dest=2, home="false", month=6, day=1, start="23:00")} />',
        '\t\t\t</folder>',
        plaza,
    ]
    if full:
        lines.append('\t\t\t<script fileType="1" filePath="payload/script.dat" />')
    lines += ['\t\t</directory>', '\t</channel>']
    if full:
        lines += ['\t<channel name="Patch (file)" broadcast="1.1.0.7" lci="0127" timeout="10" type="4">',
                  '\t\t<patch patchType="1" fileType="1" filePath="payload/patch.dat" />', '\t</channel>',
                  '\t<channel name="Patch (latest BS-X update)" broadcast="1.1.0.9" lci="0128" timeout="10" type="4">',
                  '\t\t<patch patchType="0" />', '\t</channel>',
                  '\t<channel name="Empty" broadcast="1.1.0.10" lci="0129" timeout="10" type="1">',
                  '\t\t<message></message>', '\t</channel>']
    lines += ['\t<channel name="Time Channel [BS-X]" broadcast="1.1.0.8" lci="0000" timeout="10" type="0" />',
              '\t<channel name="Time Channel [Game]" broadcast="1.2.0.48" lci="0000" timeout="10" type="0" />',
              '</bsx>']
    return "\n".join(lines) + "\n"


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--harness", default="/tmp/swh/SwHarness.dll")
    ap.add_argument("--dotnet", default=shutil.which("dotnet") or "/home/linuxbrew/.linuxbrew/bin/dotnet")
    a = ap.parse_args()
    for case in ("full", "native"):
        d = OUT / case
        shutil.rmtree(d, ignore_errors=True)
        (d / "payload").mkdir(parents=True)
        (d / "repo.xml").write_text(repo(case == "full"), encoding="utf-8")
        if case == "native":
            for name, size in (("game", 3000), ("data", 700), ("second", 40000)):
                (d / "payload" / f"{name}.dat").write_bytes(payload(name, size))
        run = lambda *args: subprocess.run([a.dotnet, a.harness, *args], cwd=d, check=True)  # noqa: E731
        run("repo.xml", "saved.xml")
        if case == "native":
            run("repo.xml", "export", "0")
            for p in (d / "export").glob("*.bin"):     # *.bin is blocked in the repo (check_no_roms.py)
                p.rename(d / (p.name + ".golden"))
            (d / "export").rmdir()
        if not any((d / "payload").iterdir()):
            (d / "payload").rmdir()
        print(case, sorted(p.name for p in d.iterdir()))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
