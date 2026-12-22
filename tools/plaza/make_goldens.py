#!/usr/bin/env python3
"""Regenerate the Event Plaza golden fixtures from SatellaWave itself (tools/sw-harness).

    git submodule update --init tools/satellawave
    dotnet build tools/sw-harness -c Release -o /tmp/swh
    uv run python tools/plaza/make_goldens.py [--harness /tmp/swh/SwHarness.dll]

Writes client/internal/bsx/testdata/plaza/<case>/{repo.xml,BSX*.bin}: the repository XML and SatellaWave's export
of it (export ID 0). Python (tests/test_event_plaza.py) and Go (internal/bsx plaza_test.go) must reproduce every
.bin byte for byte; RetroXR copies the same folder. Cases:
  basic   message + town + directory (one folder) + the synthetic plaza
  padded  folder text sized so the animation block hits SatellaWave's tile-copy padding (chunk offset & 0xFF in 0..1)
  still   the synthetic plaza with no animation frames
"""
from __future__ import annotations

import argparse
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "launcher"))
from restella_launcher import bsx_export as bx  # noqa: E402
from restella_launcher.satellawave import to_xml  # noqa: E402

OUT = ROOT / "client/internal/bsx/testdata/plaza"
PLAZA = (OUT / "plaza.xml").read_text(encoding="utf-8").strip()


def channels(plaza: str, message: str) -> list:
    """The launcher's channel layout (town.py): welcome, town status, directory, both time channels."""
    return [bx.Message(0x0101, 0x0004, "Welcome Message", 0x120, text="Plaza test"),
            bx.Town(0x0101, 0x0005, "Town Status", 0x121, npc=[False] * 64),
            bx.Directory(0x0101, 0x0006, "Directory", 0x122, plazas=[plaza],
                         folders=[bx.Folder("Event Plaza", message, id=15, mugshot=16)]),
            bx.Channel(0x0101, 0x0008, "Time Channel [BS-X]", 0x0000),
            bx.Channel(0x0102, 0x0030, "Time Channel [Game]", 0x0000)]


def padded_message() -> str:
    """Shortest one-word-per-line folder text that makes the plaza chunk need SatellaWave's padding."""
    for n in range(1, 250):
        text = ("Fest\n" * n)[:n].strip()
        with_pad = bx.expansion_packet([], True, [PLAZA], 0)
        d = channels(PLAZA, text)[2]
        with tempfile.TemporaryDirectory() as tmp:
            bx.export([d], Path(tmp))
            raw = (Path(tmp) / "BSX0122-0.bin").read_bytes()[10:]
        start = raw.index(b"reStella Fest") + 105   # animation size word, relative to the chunk payload
        size = int.from_bytes(raw[start:start + 2], "little")
        if size != int.from_bytes(with_pad[8 + 105:8 + 107], "little"):
            return text
    raise SystemExit("no padded case found")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--harness", default="/tmp/swh/SwHarness.dll")
    ap.add_argument("--dotnet", default=shutil.which("dotnet") or "/home/linuxbrew/.linuxbrew/bin/dotnet")
    a = ap.parse_args()
    still = re.sub(r"<animation>.*?</animation>", "<animation />", PLAZA, flags=re.S)
    for case, plaza, message in [("basic", PLAZA, "A synthetic reStella plaza."),
                                 ("padded", PLAZA, padded_message()),
                                 ("still", still, "A synthetic reStella plaza.")]:
        d = OUT / case
        shutil.rmtree(d, ignore_errors=True)
        d.mkdir(parents=True)
        (d / "repo.xml").write_text(to_xml(channels(plaza, message)), encoding="utf-8")
        subprocess.run([a.dotnet, a.harness, str(d / "repo.xml"), str(d), "0"], check=True)
        for p in d.glob("*.bin"):          # *.bin is blocked in the repo (check_no_roms.py): keep goldens as .bin.golden
            p.rename(p.with_name(p.name + ".golden"))
        print(case, sorted(p.name for p in d.glob("*.bin.golden")))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
