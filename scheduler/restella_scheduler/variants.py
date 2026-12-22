"""Schedule variants (World, Japan): one full timeline, localised per variant.

The generator builds a single complete timeline (every programme, in its original language). A variant is that
timeline *localised* to the languages the variant accepts: an entry whose content is not playable in them is replaced
by a block of a playable programme, so a variant never has a hole. The replacement is a pure function of the base
document, the catalog and the seed: the same inputs give the same file, and a published base week can be localised
later without being rewritten.
"""
from __future__ import annotations

import hashlib
import random

ANY = "any"
DEFAULT_LANGUAGES = ["ja"]


def languages_of(m: dict) -> list[str]:
    return m.get("languages") or DEFAULT_LANGUAGES


def variants_of(station: dict) -> list[dict]:
    return station.get("variants") or []


def variant(station: dict, vid: str) -> dict:
    for v in variants_of(station):
        if v["id"] == vid:
            return v
    raise KeyError(vid)


def accepts(v: dict, m: dict) -> bool:
    langs = languages_of(m)
    return ANY in langs or bool(set(langs) & set(v["languages"]))


def translations_of(catalog: dict) -> dict[str, list[str]]:
    """{original id: [ids of its translations]}, in id order."""
    out: dict[str, list[str]] = {}
    for cid in sorted(catalog):
        orig = catalog[cid].get("translation_of")
        if orig:
            out.setdefault(orig, []).append(cid)
    return out


def _pool(v: dict, catalog: dict) -> list[str]:
    """Programmes a variant can air as replacement blocks: playable, not interludes, not series parts. A translation is
    in the pool even though it is kept out of the base timeline (`scheduling.auto: false`): it exists to be aired here."""
    out = []
    for cid in sorted(catalog):
        m = catalog[cid]
        if m.get("category") == "interlude" or not accepts(v, m):
            continue
        if m.get("series") or m.get("episode"):
            continue
        if not m.get("scheduling", {}).get("auto", True) and not m.get("translation_of"):
            continue
        out.append(cid)
    return out


def _rng(seed: str, vid: str, slot: str) -> random.Random:
    return random.Random(int(hashlib.sha256(f"{seed}|{vid}|{slot}".encode()).hexdigest(), 16))


def localize(doc: dict, catalog: dict, station: dict, v: dict) -> dict:
    """The variant's version of a full timeline. Entries already playable are untouched.

    First choice is the programme's own translation when the catalog has one that the variant can play: it is the same
    programme (same series part, premiere mark and daypart), only in another language. Only a programme with no such
    translation gets a block drawn from the pool.

    A pool replacement is drawn by the seeded RNG from the pool minus the programmes the slot aired most recently (half of
    the pool, at least one), so blocks vary from slot to slot and day to day without a fixed cycle, and a title is
    never repeated back to back unless it is the only one. With an empty pool the station filler (language
    independent) is used.
    """
    if v["id"] == "world" and doc.get("town"):
        doc = _world_timeline(doc, catalog, station, v)
    pool = _pool(v, catalog)
    own = translations_of(catalog)
    filler = station["filler_content"]
    recent: dict[tuple, list[str]] = {}
    keep = max(1, len(pool) // 2)
    rngs: dict[tuple, random.Random] = {}
    overrides = set(doc.get("overrides", []))
    out = []
    for i, e in enumerate(sorted(doc["entries"], key=lambda x: (x["slot"] if "slot" in x else "", x["start"]))):
        m = catalog.get(e["content_id"])
        if m is None or accepts(v, m):
            out.append(dict(e))
            continue
        slot = e.get("slot", "")
        tr = next((t for t in own.get(e["content_id"], []) if accepts(v, catalog[t])), None)
        if tr:
            rep = catalog[tr]
            stamp = e["start"].replace("-", "").replace(":", "")[:13]
            out.append({**e, "content_id": tr, "title": rep["title"], "category": rep["category"],
                        "localized_from": e["content_id"], "id": f"{stamp}-{slot}-{tr}"})
            continue
        # An override draws from its own stream, so splicing it in never shifts the other blocks of the slot.
        key = (slot, e["event_id"]) if e.get("event_id") in overrides else (slot,)
        rng = rngs.setdefault(key, _rng(doc["seed"], v["id"], "|".join(key)))
        if pool:
            seen = recent.setdefault(key, [])
            cands = [c for c in pool if c not in seen] or pool
            choice = rng.choice(cands)
            seen.append(choice)
            del seen[:-keep]
        else:
            choice = filler
        rep = catalog[choice]
        n = {k: val for k, val in e.items() if k not in ("series", "premiere", "replay_of", "localized_from")}
        stamp = e["start"].replace("-", "").replace(":", "")[:13]
        n.update({"content_id": choice, "title": rep["title"], "category": rep["category"],
                  "localized_from": e["content_id"], "id": f"{stamp}-{slot}-{choice}"})
        if n.get("source") == "series":
            n["source"] = "auto"
        out.append(n)
    out.sort(key=lambda x: (x["start"], x.get("slot", "")))
    return {**doc, "variant": v["id"], "entries": out}


def _world_timeline(doc, catalog, station, v):
    """Independent deterministic World rotation; preserve published special events."""
    from . import generator as g
    from .loader import parse_utc
    from datetime import timedelta
    from copy import deepcopy
    st = {**station, "_world": True, "dayparts": [], "replay_offsets_hours": [8, 16]}
    cat = deepcopy(catalog)
    for m in cat.values():
        sc = m.setdefault("scheduling", {})
        sc.pop("daypart", None)
        if not accepts(v, m):
            sc["auto"] = False
        elif m.get("translation_of"):
            sc["auto"] = True
    # Overrides are spliced in AFTER the rotation, exactly like `apply-overrides` does on the base week: as fixed
    # events they would move every later programme of the slot, so an override would rewrite the published World week.
    overrides = set(doc.get("overrides", []))
    events = {}
    for e in doc["entries"]:
        if e.get("source") != "event" or not e.get("event_id") or e["event_id"] in overrides:
            continue
        key = (e["event_id"], e.get("slot"))
        events.setdefault(key, []).append(e)
    fixed = []
    for (eid, slot), rows in events.items():
        rows.sort(key=lambda e: e["start"])
        fixed.append({"id": eid, "slot": slot, "title": rows[0].get("event_title", eid),
                      "start": rows[0]["start"], "duration_minutes": int((parse_utc(rows[-1]["end"])-parse_utc(rows[0]["start"])).total_seconds()/60),
                      "content": [e["content_id"] for e in rows], "priority": 50,
                      "announcement": rows[0].get("announcement", False), "replay": True})
    if doc["kind"] == "fallback":
        result = g.generate_fallback(st, cat)
    else:
        result, _ = g.generate_week(st, cat, fixed, doc["week"])
    entries = result["entries"]
    default = (result.get("slots") or [g.DEFAULT_SLOT["id"]])[0]
    spliced: dict[tuple, list[dict]] = {}
    for e in doc["entries"]:
        if e.get("source") == "event" and e.get("event_id") in overrides:
            spliced.setdefault((e["event_id"], e.get("slot", default)), []).append(dict(e))
    for (_, slot), rows in sorted(spliced.items()):
        rows.sort(key=lambda e: e["start"])
        entries = g.splice_window(entries, rows, slot, parse_utc(rows[0]["start"]), parse_utc(rows[-1]["end"]), default)
    return {**doc, "entries": entries, "town": result["town"], "slots": result["slots"]}
