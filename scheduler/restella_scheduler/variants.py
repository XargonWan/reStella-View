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


def _pool(v: dict, catalog: dict) -> list[str]:
    """Programmes a variant can air as replacements: playable, schedulable, not interludes, not series parts."""
    out = []
    for cid in sorted(catalog):
        m = catalog[cid]
        if m.get("category") == "interlude" or not accepts(v, m) or ANY in languages_of(m):
            continue
        if not m.get("scheduling", {}).get("auto", True) or m.get("series") or m.get("episode"):
            continue
        out.append(cid)
    return out


def _rng(seed: str, vid: str, slot: str) -> random.Random:
    return random.Random(int(hashlib.sha256(f"{seed}|{vid}|{slot}".encode()).hexdigest(), 16))


def localize(doc: dict, catalog: dict, station: dict, v: dict) -> dict:
    """The variant's version of a full timeline. Entries already playable are untouched.

    A replacement is drawn by the seeded RNG from the pool minus the programmes the slot aired most recently (half of
    the pool, at least one), so blocks vary from slot to slot and day to day without a fixed cycle, and a title is
    never repeated back to back unless it is the only one. With an empty pool the station filler (language
    independent) is used.
    """
    pool = _pool(v, catalog)
    filler = station["filler_content"]
    recent: dict[str, list[str]] = {}
    keep = max(1, len(pool) // 2)
    rngs: dict[str, random.Random] = {}
    out = []
    for i, e in enumerate(sorted(doc["entries"], key=lambda x: (x["slot"] if "slot" in x else "", x["start"]))):
        m = catalog.get(e["content_id"])
        if m is None or accepts(v, m):
            out.append(dict(e))
            continue
        slot = e.get("slot", "")
        rng = rngs.setdefault(slot, _rng(doc["seed"], v["id"], slot))
        if pool:
            seen = recent.setdefault(slot, [])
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
