#!/usr/bin/env python3
"""Generate catalog manifests from a LOCAL romset directory of .zip files.

Only hashes and metadata are written to the repository. The ROM files are
only read, never copied. Usage:

    scripts/import_romset.py "/path/to/Nintendo - Satellaview" [--out station/catalog]

Naming follows No-Intro style: `Title (Region) (flags) [b].zip`. Entries tagged
[b] (bad dump) are skipped and reported. SNES copier headers (size % 1024 == 512)
are stripped before hashing so hashes are header independent.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import re
import sys
import unicodedata
import zipfile
import zlib
from pathlib import Path

# Historical pacing (docs/history.md): data slots were 20 min of game + 10 min of magazine (from 17 July 1995),
# SoundLink games ran in a fixed one-hour window.
GAME_MIN, MAGAZINE_MIN, SOUNDLINK_MIN = 20, 10, 60

# Titles listed as magazines / data broadcasts in Wikipedia's "List of Satellaview broadcasts".
MAGAZINE_RE = re.compile(r"magazine|goodspress|wide shou|bakushow|b dash|cheap de gorgeous|columbus|dandan|do-re-mi|famitsu|fenek|"
                         r"game tora|freud|media strawberry|coin toss|nintendo hp|nintendo power|pokekame|sousa sentai|st\. ?giga pg|"
                         r"tora maga|waiwai check|satespo|yung hakase|digital magazine", re.I)
DATA_RE = re.compile(r"chrono trigger|sd gundam|same game|ryouma de yuku|data pack", re.I)
TOURNAMENT_RE = re.compile(r"excitebike|f-zero grand prix|mahjong taikai|bass|derby|bombliss|sumo", re.I)
SPORT_RE = re.compile(r"formation soccer|volley|fire pro|golf|waialae|tee shot|^f-zero$|baseball", re.I)
PUZZLE_RE = re.compile(r"picross|puyo|panepon|panel de pon|lemmings|shanghai|dr\. mario|wario no mori|hakkun|hoshi kuzushi|arkanoid|"
                       r"mario paint|dezaemon|tsumeshougi|undake|pinball|guruguru", re.I)


# Wikipedia's "Original game for Satellaview" column (hand-matched keywords).
ORIGINAL_RE = re.compile(r"radical dreamers|treasure conflix|dynami tracer|hakkun|special tee shot|konae|r no shosai|pico pico|"
                         r"kodomo chousadan|satella walker|spriggan|yatterman|maria|kikikai|jewel of live|cock-a-doodle|"
                         r"logos panic|gal kan|koi wa balance|ryouma|dokapon gaiden|nintama|yuuki nae|daibakushou", re.I)


def classify(title: str, soundlink: bool) -> dict:
    """Editorial building assignment (not recorded history; see docs/history.md)."""
    if MAGAZINE_RE.search(title):
        return {"slot": "news_wall", "category": "magazine", "minutes": MAGAZINE_MIN}
    if DATA_RE.search(title):
        return {"slot": "game_museum", "category": "data_broadcast", "minutes": MAGAZINE_MIN}
    if soundlink:
        slot = "stadium" if TOURNAMENT_RE.search(title) else "broadcast_station"
        return {"slot": slot, "category": "satellaview_original", "minutes": SOUNDLINK_MIN, "daypart": "soundlink"}
    if SPORT_RE.search(title) or TOURNAMENT_RE.search(title):
        return {"slot": "stadium", "category": "satellaview_original", "minutes": GAME_MIN}
    if PUZZLE_RE.search(title):
        return {"slot": "game_factory", "category": "satellaview_original", "minutes": GAME_MIN}
    if title.startswith("BS ") or ORIGINAL_RE.search(title):
        return {"slot": "broadcast_station", "category": "satellaview_original", "minutes": GAME_MIN}
    return {"slot": "game_museum", "category": "satellaview_original", "minutes": GAME_MIN}


def slug(s: str) -> str:
    s = unicodedata.normalize("NFKD", s).encode("ascii", "ignore").decode().lower()
    return re.sub(r"[^a-z0-9]+", "_", s).strip("_")


def parse_name(stem: str) -> dict:
    tags = re.findall(r"\(([^)]*)\)|\[([^\]]*)\]", stem)
    flat = [a or b for a, b in tags]
    title = re.split(r" \(|\[", stem, maxsplit=1)[0].strip()
    bad = any(b == "b" for _, b in tags)
    extra = [t for t in flat if t not in ("Japan", "En", "BS", "BS SoundLink", "b")]
    return {"title": title, "bad": bad, "soundlink": "BS SoundLink" in flat,
            "english": any(t in ("En", "En,Ja") for t in flat), "langs": next((t for t in flat if t in ("En", "En,Ja")), ""), "extra": extra}


PART_WORDS = {"zenpen": 1, "chuuhen": 2, "kouhen": 3}
PART_RE = re.compile(r"Dai-(\d+)-(?:wa|shuu|kai|gou|kan)|Chousa (\d+)|Mission (\d+)|Stadium (\d+)|Gindama (\d+)|\b(Zenpen|Chuuhen|Kouhen)\b", re.I)


def series_key(title: str) -> tuple[str, int] | None:
    """(series name, part number) when the title names a numbered part, else None."""
    m = PART_RE.search(title)
    if not m:
        return None
    num = next((g for g in m.groups() if g and g.isdigit()), None)
    part = int(num) if num else PART_WORDS.get((m.group(6) or "").lower())
    if not part:
        return None
    key = title[:m.start()].rstrip(" -")
    if not key:
        return None
    return key, part


def hash_rom(data: bytes) -> tuple[bytes, dict]:
    stripped = len(data) % 1024 == 512
    if stripped:
        data = data[512:]
    return data, {"size": len(data), "sha256": hashlib.sha256(data).hexdigest(),
                  "sha1": hashlib.sha1(data).hexdigest(), "crc32": f"{zlib.crc32(data) & 0xffffffff:08x}"}


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("src"); ap.add_argument("--out", default="station/catalog")
    a = ap.parse_args()
    out = Path(a.out); out.mkdir(parents=True, exist_ok=True)
    ids: dict[str, str] = {}
    skipped, written, seen_hash, manifests = [], 0, {}, []
    for z in sorted(Path(a.src).glob("*.zip")):
        info = parse_name(z.stem)
        if info["bad"]:
            skipped.append(z.stem); continue
        with zipfile.ZipFile(z) as zf:
            roms = [n for n in zf.namelist() if n.lower().endswith((".sfc", ".smc", ".bs", ".bsx"))]
            if len(roms) != 1:
                print(f"skip {z.name}: expected 1 ROM, found {roms}", file=sys.stderr); continue
            data, h = hash_rom(zf.read(roms[0]))
        if h["sha256"] in seen_hash:
            print(f"duplicate content: {z.stem} == {seen_hash[h['sha256']]}", file=sys.stderr); continue
        seen_hash[h["sha256"]] = z.stem
        idsrc = re.sub(r"\((Japan|BS|BS SoundLink|En)\)", "", z.stem)
        base = ("bs_" + slug(idsrc))[:60].rstrip("_")
        cid, n = base, 2
        while cid in ids:
            cid = f"{base[:56]}_{n}"; n += 1
        ids[cid] = z.stem
        cl = classify(info["title"], info["soundlink"])
        sc = {"slot": cl["slot"], "weight": 1.0, "min_repeat_hours": 24 if cl.get("daypart") else 3, "fallback_eligible": not info["soundlink"]}
        if cl.get("daypart"):
            sc["daypart"] = cl["daypart"]
        m = {
            "protocol_version": 1, "id": cid, "title": info["title"] + (f" ({', '.join(info['extra'])})" if info["extra"] else ""),
            "description": "Satellaview broadcast content." + (" Originally accompanied by SoundLink audio, which is not part of the ROM." if info["soundlink"] else ""),
            "category": cl["category"],
            "genres": ["satellaview"], "duration_minutes": cl["minutes"],
            "languages": (["en", "ja"] if "Ja" in info.get("langs", "") else ["en"]) if info["english"] else ["ja"],
            "region": "NTSC-J", "revision": "1", "availability": "user_provided",
            "files": [{"role": "rom", "name": Path(roms[0]).name, **h, "source": "user_provided"}],
            "bios_required": {"name": "BS-X.bin", "region": "NTSC-J"},
            "core": {"id": "snes9x"}, "load_mode": "bsx_rom", "license": "user-owned",
            "provenance": "Original Satellaview broadcast content. Not distributed by reStella View: the user must supply their own copy; matched by hash only.",
            "scheduling": sc,
        }
        manifests.append((cid, m, info["title"]))
    # multi-part series: only when parts are exactly 1..N (N >= 2) so they can be aired in order
    groups: dict[str, dict[int, str]] = {}
    for cid, m, title in manifests:
        sk = series_key(title)
        if sk:
            groups.setdefault(sk[0], {}).setdefault(sk[1], cid)
    nseries = 0
    for name, parts in groups.items():
        if len(parts) >= 2 and sorted(parts) == list(range(1, len(parts) + 1)):
            sid = ("series_" + slug(name))[:60].rstrip("_")
            for cid, m, title in manifests:
                sk = series_key(title)
                if sk and sk[0] == name and parts.get(sk[1]) == cid:
                    m["scheduling"]["series"] = {"id": sid, "part": sk[1]}
            nseries += 1
    for cid, m, _ in manifests:
        (out / f"{cid}.json").write_text(json.dumps(m, indent=2, ensure_ascii=False) + "\n")
        written += 1
    print(f"{nseries} multi-part series detected")
    print(f"wrote {written} manifests; skipped {len(skipped)} bad dumps:")
    for s in skipped:
        print("  -", s)
    return 0


if __name__ == "__main__":
    sys.exit(main())
