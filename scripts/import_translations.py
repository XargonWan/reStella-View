#!/usr/bin/env python3
"""Import the user's fan-translated (T-En) and MSU-1 Satellaview content as manifests (hashes only, never the files).

    scripts/import_translations.py "/path/to/satellaview"          # writes station/catalog/tr_*.json
    scripts/import_translations.py "/path/to/satellaview" --dry-run

What it reads: loose ROMs tagged `[T-En]` / `(En)`, and one folder per MSU-1 pack (ROM + .msu + .pcm tracks).
What it writes: one manifest per programme with `languages: ["en"]`, `translation_of` taken from station/translations.yml
(an editorial, reviewable map), and every file (ROM, .msu data, .pcm audio) as a `user_provided` hash entry.
A 512-byte copier header is removed before hashing, as every client does. Bad dumps ([b]) are skipped.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import re
import sys
import unicodedata
import zlib
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]
ROM_EXT = {".sfc", ".smc", ".bs", ".bsx", ".st"}
# Content the smoke test showed to be a complete game on its own (not a BS data pack received through the BS-X town).
STANDALONE_HINTS = ("super aleste", "kaizou choujin", "ancient stone tablets", "zelda no densetsu - map", "radical dreamers", "f-zero deluxe")
CHUNK = 8 << 20


def slug(s: str) -> str:
    s = unicodedata.normalize("NFKD", s).encode("ascii", "ignore").decode().lower()
    return re.sub(r"[^a-z0-9]+", "_", s).strip("_")


def hash_file(path: Path, strip_header: bool) -> dict:
    """sha256/sha1/crc32/size of the content; for a ROM a 512-byte copier header (size % 1024 == 512) is skipped."""
    size = path.stat().st_size
    skip = 512 if strip_header and size % 1024 == 512 else 0
    s256, s1, crc = hashlib.sha256(), hashlib.sha1(), 0
    with path.open("rb") as f:
        if skip:
            f.seek(skip)
        while chunk := f.read(CHUNK):
            s256.update(chunk); s1.update(chunk); crc = zlib.crc32(chunk, crc)
    return {"size": size - skip, "sha256": s256.hexdigest(), "sha1": s1.hexdigest(), "crc32": f"{crc & 0xffffffff:08x}"}


def revision(name: str) -> str:
    m = re.search(r"\(rev-([0-9.a-z]+)\)", name)
    return m.group(1) if m else "1"


def title_of(stem: str) -> str:
    t = re.split(r" \(|\[", stem, maxsplit=1)[0].strip()
    return re.sub(r"\s+", " ", t)


def file_entry(role: str, path: Path, name: str | None = None, rom: bool = False) -> dict:
    return {"role": role, "name": name or path.name, **hash_file(path, rom), "source": "user_provided"}


def build(rom: Path, extra: list[Path], translations: dict, catalog: dict) -> dict:
    n = rom.name
    tl = title_of(rom.stem)
    standalone = bool(extra) or any(h in n.lower() for h in STANDALONE_HINTS)
    original = translations.get(n)
    base = catalog.get(original, {}) if original else {}
    usa = "(USA)" in n
    files = [file_entry("rom", rom, rom=True)]
    for p in sorted(extra):
        files.append(file_entry("data" if p.suffix.lower() == ".msu" else "audio", p))
    sched = dict(base.get("scheduling", {"slot": "game_museum", "weight": 1.0, "min_repeat_hours": 3}))
    if original:
        # Only where and how often it airs. Series, episodic, premiere... belong to the original: the translation is
        # shown in its place by the World variant, never as a programme of its own (auto: false).
        sched = {k: v for k, v in sched.items() if k in ("slot", "weight", "min_repeat_hours", "daypart")}
        sched["auto"] = False
        sched["fallback_eligible"] = False
    else:
        sched.setdefault("slot", "stadium" if "f-zero" in n.lower() else "broadcast_station" if "zelda" in n.lower() else "game_museum")
        sched["fallback_eligible"] = False
    sched.setdefault("weight", 1.0); sched.setdefault("min_repeat_hours", 3)
    m = {
        "protocol_version": 1, "id": ("tr_" + slug(title_of(rom.stem)))[:60].rstrip("_"),
        "title": f"{tl} (English)" if not re.search(r"english", tl, re.I) else tl,
        "description": ("Fan English translation" if "[T-En]" in n else "English version")
                       + (" with MSU-1 audio" if extra else "") + ". Supplied by the user: reStella View does not distribute it.",
        "category": "rom_hack" if "f-zero deluxe" in n.lower() else base.get("category", "satellaview_original"),
        "genres": ["satellaview", "translation"] if "[T-En]" in n else ["satellaview"],
        "duration_minutes": base.get("duration_minutes", 20), "region": "NTSC-U" if usa else "NTSC-J", "revision": revision(n),
        "availability": "user_provided", "languages": ["en"], "files": files,
        "core": {"id": "snes9x"}, "load_mode": "rom" if standalone else "bsx_rom", "license": "user-owned",
        "provenance": "Fan translation / MSU-1 pack from the user's own collection; matched by hash only.",
        "scheduling": sched,
    }
    if not standalone:
        m["bios_required"] = {"name": "BS-X.bin", "region": "NTSC-J"}
    if original:
        m["translation_of"] = original
    return m


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("package", type=Path)
    ap.add_argument("--dry-run", action="store_true")
    a = ap.parse_args()
    if not a.package.is_dir():
        print(f"not a folder: {a.package}", file=sys.stderr); return 2
    translations = (yaml.safe_load((ROOT / "station/translations.yml").read_text()) or {}).get("translations", {})
    catalog = {}
    for f in (ROOT / "station/catalog").glob("bs_*.json"):
        m = json.loads(f.read_text()); catalog[m["id"]] = m
    jobs: list[tuple[Path, list[Path]]] = []
    for p in sorted(a.package.iterdir()):
        if p.is_file() and p.suffix.lower() in ROM_EXT and ("[T-En]" in p.name or "(En)" in p.name) and "[b]" not in p.name:
            jobs.append((p, []))
        elif p.is_dir():
            roms = [x for x in p.iterdir() if x.is_file() and x.suffix.lower() in {".sfc", ".smc"}]
            if len(roms) == 1 and "[b]" not in roms[0].name:
                companions = [x for x in p.iterdir() if x.suffix.lower() in {".msu", ".pcm"}]
                jobs.append((roms[0], companions))
    out_dir = ROOT / "station/catalog"
    known_en = {json.loads(f.read_text())["files"][0]["sha256"] for f in out_dir.glob("bs_*.json") if "en" in json.loads(f.read_text()).get("languages", [])}
    written = skipped = 0
    seen_ids: set[str] = set()
    for rom, extra in jobs:
        m = build(rom, extra, translations, catalog)
        if m["files"][0]["sha256"] in known_en:
            print(f"skip (already in the catalog as English): {rom.name}"); skipped += 1; continue
        if m["id"] in seen_ids:
            print(f"duplicate id {m['id']}", file=sys.stderr); return 1
        seen_ids.add(m["id"])
        if m.get("translation_of") and m["translation_of"] not in catalog:
            print(f"ERROR {rom.name}: translation_of {m['translation_of']!r} is not in the catalog", file=sys.stderr); return 1
        tag = "->" + m["translation_of"] if m.get("translation_of") else "(unlinked)"
        print(f"{'would write' if a.dry_run else 'wrote'} {m['id']:60.60} {m['load_mode']:7} {len(m['files']):3} files {tag}")
        if not a.dry_run:
            (out_dir / f"{m['id']}.json").write_text(json.dumps(m, indent=2, ensure_ascii=False) + "\n")
        written += 1
    print(f"{written} manifests, {skipped} skipped")
    return 0


if __name__ == "__main__":
    sys.exit(main())
