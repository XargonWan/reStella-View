#!/usr/bin/env python3
"""Minimal reStella View client (stdlib only): shows what is on air in every slot and which programmes you can play.

    python3 minimal_client.py [--base URL] [--rom-dir DIR ...] [--at 2026-12-24T18:05:00Z]

It implements the protocol rules of the wiki page "Protocol": fetch, cache, pick the schedule of the right ISO week,
fall back to the looping schedule, render dialogue, and match local files by hash (nothing is ever uploaded).
"""
import argparse, hashlib, json, os, sys, urllib.request, zipfile
from datetime import datetime, timedelta, timezone

BASE = "https://xargonwan.github.io/reStella-View/api/v1"
FMT = "%Y-%m-%dT%H:%M:%SZ"
CACHE = os.path.join(os.environ.get("XDG_CACHE_HOME", os.path.expanduser("~/.cache")), "restella-minimal")


def fetch(base, rel):
    """HTTPS GET with a disk cache fallback (offline use)."""
    path = os.path.join(CACHE, rel.replace("/", "_"))
    try:
        if not base.startswith("https://") and not base.startswith("http://localhost"):
            raise ValueError("refusing non-HTTPS station URL")
        with urllib.request.urlopen(urllib.request.Request(f"{base}/{rel}", headers={"User-Agent": "minimal-client"}), timeout=15) as r:
            data = r.read()
        os.makedirs(CACHE, exist_ok=True)
        open(path, "wb").write(data)
    except Exception:
        if not os.path.exists(path):
            raise
        data = open(path, "rb").read()
    return json.loads(data)


def parse(ts):
    return datetime.strptime(ts, FMT).replace(tzinfo=timezone.utc)


def iso_week(t):
    y, w, _ = t.isocalendar()
    return f"{y}-W{w:02d}"


def entries_at(base, now):
    """Entries of the current and next ISO week; the looping fallback if neither exists."""
    out = []
    for k in (0, 1):
        week = iso_week(now + timedelta(days=7 * k))
        try:
            out += fetch(base, f"schedules/{week}.json")["entries"]
        except Exception:
            pass
    if any(parse(e["end"]) > now for e in out):
        return out, False
    fb = fetch(base, "schedules/fallback.json")  # kind=fallback, loop=true, 7 days
    anchor = parse(fb["start"])
    loop = timedelta(days=7)
    start = anchor + ((now - anchor) // loop) * loop
    return [dict(e, start=(start + (parse(e["start"]) - anchor)).strftime(FMT), end=(start + (parse(e["end"]) - anchor)).strftime(FMT)) for e in fb["entries"]], True


def normalize(b):
    """Strip a 512-byte copier header (size % 1024 == 512) before hashing."""
    return b[512:] if len(b) % 1024 == 512 else b


def scan(dirs):
    """sha256 -> path, recursive, name independent, ZIP aware. Local only."""
    found = {}
    for d in dirs:
        for root, _, files in os.walk(d):
            for f in files:
                p = os.path.join(root, f)
                low = f.lower()
                try:
                    if low.endswith((".sfc", ".smc", ".swc", ".fig", ".bs", ".bsx", ".st")) and os.path.getsize(p) <= 16 << 20:
                        found.setdefault(hashlib.sha256(normalize(open(p, "rb").read())).hexdigest(), p)
                    elif low.endswith(".zip"):
                        with zipfile.ZipFile(p) as z:
                            for n in z.namelist()[:64]:
                                if n.lower().endswith((".sfc", ".smc", ".bs", ".bsx")):
                                    b = z.read(n)
                                    if len(b) <= 16 << 20:
                                        found.setdefault(hashlib.sha256(normalize(b)).hexdigest(), f"{p}!{n}")
                except Exception:
                    pass
    return found


def say(station, entry, lang="en"):
    tpl = station.get("dialogue", {}).get(entry.get("say", "program_start"), {})
    text = tpl.get(lang) or tpl.get("en", "")
    ev = entry.get("event_title") or entry["title"]
    return text.replace("{title}", entry["title"]).replace("{event_title}", ev)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--base", default=os.environ.get("RESTELLA_BASE_URL", BASE))
    ap.add_argument("--rom-dir", action="append", default=[])
    ap.add_argument("--at", help="pretend it is this UTC time")
    ap.add_argument("--lang", default="en")
    a = ap.parse_args()
    now = parse(a.at) if a.at else datetime.now(timezone.utc)
    index = fetch(a.base, "schedules/index.json")
    if index["protocol_version"] != 1:
        sys.exit("unsupported protocol version")
    station = fetch(a.base, "station.json")
    catalog = {m["id"]: m for m in fetch(a.base, "catalog.json")["items"]}
    entries, fallback = entries_at(a.base, now)
    local = scan(a.rom_dir)
    print(f"{station['name']} - {now.strftime(FMT)}" + ("  [fallback schedule]" if fallback else ""))
    slots = sorted({e.get("slot", "main") for e in entries})
    for slot in slots:
        mine = sorted((e for e in entries if e.get("slot", "main") == slot), key=lambda e: e["start"])
        cur = next((e for e in mine if parse(e["start"]) <= now < parse(e["end"])), None)
        nxt = next((e for e in mine if parse(e["start"]) > now), None)
        print(f"\n== {slot}")
        for label, e in (("on air", cur), ("next  ", nxt)):
            if not e:
                continue
            files = catalog.get(e["content_id"], {}).get("files", [])
            need = [f for f in files if f.get("source") == "user_provided"]
            ready = bool(need) and all(f["sha256"] in local for f in need)
            state = "READY" if ready else ("missing " + ", ".join(f["name"] for f in need if f["sha256"] not in local) if need else "no game (interlude)")
            print(f"  {label} {e['start'][11:16]}Z  {e['title']}  [{state}]")
            if label == "on air":
                print(f"          {station.get('characters', [{}])[0].get('name', 'Host')}: {say(station, e, a.lang)}")


if __name__ == "__main__":
    main()
