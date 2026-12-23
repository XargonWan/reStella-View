"""Deterministic weekly schedule generation.

All times are UTC. The same (week, catalog, station config, events) always yields
byte-identical output.

A station has one or more *slots* (BS-X "buildings"): independent, parallel timelines.
Entries never overlap inside a slot; different slots run at the same time.
"""
from __future__ import annotations

import hashlib
import math
import random
from datetime import datetime, timedelta, timezone

from .loader import canonical_hash, catalog_version, fmt_utc, parse_utc, series_parts

REFERENCE_MONDAY = datetime(2001, 1, 1, tzinfo=timezone.utc)  # fallback loop anchor
MIN = timedelta(minutes=1)
DEFAULT_SLOT = {"id": "main", "name": "Main"}


class ScheduleError(Exception):
    pass


def _mins(hhmm: str) -> int:
    h, m = hhmm.split(":")
    return int(h) * 60 + int(m)


def dayparts_of(station: dict) -> list[dict]:
    """Daily windows (UTC) like the original Super Famicom Hour layout. `exclusive` windows only air items bound to them."""
    out = []
    for d in station.get("dayparts", []):
        out.append({**d, "_from": _mins(d["from"]), "_to": _mins(d["to"])})
    return out


def daypart_at(dps: list[dict], t: datetime) -> tuple[dict | None, datetime]:
    """(daypart containing t or None, end of the current segment: next daypart boundary or midnight)."""
    m = t.hour * 60 + t.minute
    bounds = sorted({0, 1440} | {d["_from"] for d in dps} | {d["_to"] for d in dps})
    nxt = next(b for b in bounds if b > m)
    dp = next((d for d in dps if d["_from"] <= m < d["_to"]), None)
    return dp, t.replace(hour=0, minute=0, second=0, microsecond=0) + nxt * MIN


def slots_of(station: dict) -> list[dict]:
    return station.get("slots") or [DEFAULT_SLOT]


def week_bounds(week_id: str) -> tuple[datetime, datetime]:
    try:
        y, w = week_id.split("-W")
        start = datetime.fromisocalendar(int(y), int(w), 1).replace(tzinfo=timezone.utc)
    except Exception as exc:  # noqa: BLE001
        raise ScheduleError(f"invalid week id {week_id!r} (expected YYYY-Www)") from exc
    return start, start + timedelta(days=7)


def seasonal_events(rules: list[dict], catalog: dict, lo: datetime, hi: datetime) -> list[dict]:
    """Expand recurring rules (Christmas, New Year, ...) into concrete events for the week [lo, hi)."""
    sp = series_parts(catalog)
    out = []
    for r in rules:
        for year in sorted({lo.year, (hi - MIN).year}):
            mm, dd = (int(x) for x in r["month_day"].split("-"))
            hh, mi = (int(x) for x in r["time"].split(":"))
            try:
                start = datetime(year, mm, dd, hh, mi, tzinfo=timezone.utc)
            except ValueError:
                continue
            if "content" in r:
                content = list(r["content"])
            elif "series" in r:
                if r["series"] not in sp:
                    raise ScheduleError(f"seasonal {r['id']}: unknown series {r['series']!r}")
                content = [m["id"] for m in sp[r["series"]]]
            else:   # deterministic pick from a pool, different each year
                rng = random.Random(int(hashlib.sha256(f"{r['id']}|{year}".encode()).hexdigest(), 16))
                content = rng.sample(sorted(r["pool"]), min(r["count"], len(r["pool"])))
            for cid in content:
                if cid not in catalog:
                    raise ScheduleError(f"seasonal {r['id']}: unknown content {cid!r}")
            dur = r.get("duration_minutes") or sum(catalog[c]["duration_minutes"] for c in content)
            end = start + dur * MIN
            if start < hi and end > lo:
                ev = {"id": f"{r['id']}_{year}", "title": r["title"], "start": fmt_utc(start), "duration_minutes": dur,
                      "priority": r.get("priority", 80), "content": content, "announcement": r.get("announcement", True),
                      "replay": r.get("replay", False), "override": False}
                if "slot" in r:
                    ev["slot"] = r["slot"]
                out.append(ev)
    return out


def week_id_of(d: datetime) -> str:
    y, w, _ = d.astimezone(timezone.utc).isocalendar()
    return f"{y}-W{w:02d}"


def make_seed(week_id: str, cat_version: str, config_hash: str) -> str:
    return hashlib.sha256(f"{week_id}|{cat_version}|{config_hash}".encode()).hexdigest()


def item_slot(m: dict, default: str) -> str:
    return m.get("scheduling", {}).get("slot", default)


def _entry(m: dict, start: datetime, end: datetime, source: str, slot: str, **extra) -> dict:
    e = {
        "id": f"{start.strftime('%Y%m%dT%H%M')}-{slot}-{m['id']}",
        "start": fmt_utc(start), "end": fmt_utc(end), "slot": slot,
        "content_id": m["id"], "title": m["title"], "category": m["category"], "source": source,
    }
    e.update(extra)
    return e


def event_entries(ev: dict, catalog: dict, slot: str, source: str = "event", shift: timedelta = timedelta(0),
                  replay_of: str | None = None) -> list[dict]:
    """Split an event into one entry per content item (equal durations, remainder to the last)."""
    start = parse_utc(ev["start"]) + shift
    total = ev["duration_minutes"]
    n = len(ev["content"])
    base = total // n
    out, cur = [], start
    for i, cid in enumerate(ev["content"]):
        dur = base if i < n - 1 else total - base * (n - 1)
        if dur <= 0:
            raise ScheduleError(f"event {ev['id']}: duration too short for {n} content items")
        extra = {"event_id": ev["id"], "event_title": ev["title"]}
        if replay_of:
            extra["replay_of"] = replay_of
        if ev.get("announcement") and i == 0 and not replay_of:
            extra["announcement"] = True
        out.append(_entry(catalog[cid], cur, cur + dur * MIN, source, slot, **extra))
        cur += dur * MIN
    return out


def _overlaps(a0, a1, b0, b1) -> bool:
    return a0 < b1 and b0 < a1


def _clip(entries: list[dict], lo: datetime, hi: datetime) -> list[dict]:
    out = []
    for e in entries:
        s, t = parse_utc(e["start"]), parse_utc(e["end"])
        if t <= lo or s >= hi:
            continue
        if s < lo or t > hi:
            e = {**e, "start": fmt_utc(max(s, lo)), "end": fmt_utc(min(t, hi)), "truncated": True}
        out.append(e)
    return out


def _in_season(m: dict, d: datetime) -> bool:
    s = m.get("scheduling", {}).get("seasonal")
    if not s:
        return True
    md = d.strftime("%m-%d")
    return s["from"] <= md <= s["to"] if s["from"] <= s["to"] else (md >= s["from"] or md <= s["to"])


def _select_events(events: list[dict], lo: datetime, hi: datetime) -> tuple[list[dict], list[str]]:
    """Resolve conflicts inside ONE slot: higher priority wins; equal priority overlap is an error."""
    warnings: list[str] = []
    cand = []
    for e in events:
        s = parse_utc(e["start"])
        t = s + e["duration_minutes"] * MIN
        if _overlaps(s, t, lo, hi):
            cand.append((e, s, t))
    cand.sort(key=lambda x: (-x[0].get("priority", 50), x[1], x[0]["id"]))
    kept: list[tuple[dict, datetime, datetime]] = []
    for e, s, t in cand:
        clash = [k for k in kept if _overlaps(s, t, k[1], k[2])]
        for k in clash:
            if k[0].get("priority", 50) == e.get("priority", 50):
                raise ScheduleError(f"events {k[0]['id']!r} and {e['id']!r} overlap with equal priority in the same slot")
        if clash:
            warnings.append(f"event {e['id']!r} dropped: overlaps higher-priority {clash[0][0]['id']!r}")
            continue
        kept.append((e, s, t))
    return [k[0] for k in sorted(kept, key=lambda k: k[1])], warnings


def _episode_allowed(m: dict, catalog: dict, week_start: datetime) -> bool:
    ep = m.get("scheduling", {}).get("episodic")
    if not ep:
        return True
    n = sum(1 for x in catalog.values() if x.get("scheduling", {}).get("episodic", {}).get("series") == ep["series"])
    ordinal = (week_start - REFERENCE_MONDAY).days // 7
    return ep["episode"] == ordinal % n + 1


def _autoschedulable(m: dict) -> bool:
    return m.get("scheduling", {}).get("auto", True)


# World repeat cap for magazines (docs/wiki/Scheduler.md): while only a few are in English, the same issue would
# otherwise fill its building all week. Japan is unaffected.
WORLD_CAPPED_CATEGORIES = ("magazine",)
WORLD_MAGAZINE_GAP = timedelta(hours=8)
# World small-pool rule (docs/wiki/Scheduler.md): a building whose World pool has fewer than WORLD_SMALL_POOL titles
# would otherwise loop them every 10-20 minutes all week (Calculator Building: one title, 1008 entries). There every
# programme lasts at least WORLD_MIN_PROGRAMME and obeys the same 8 h gap as magazines (at most three a day); the rest
# of the day is station filler, so the building shows its idle text. Japan is unaffected.
WORLD_SMALL_POOL = 8
WORLD_MIN_PROGRAMME = timedelta(minutes=60)


class _Filler:
    def __init__(self, station, catalog, rng, week_start, slot, default_slot, ignore_season=False, fallback_only=False):
        self.st, self.cat, self.rng, self.ws = station, catalog, rng, week_start
        self.dps = dayparts_of(station)
        self.slot, self.default_slot = slot, default_slot
        self.ignore_season, self.fallback_only = ignore_season, fallback_only
        self.last_end: dict[str, datetime] = {}
        self.prev_category: str | None = None
        pool = [cid for cid, m in catalog.items() if item_slot(m, default_slot) == slot and _autoschedulable(m)
                and m.get("category") != "interlude" and m.get("scheduling", {}).get("weight", 1) > 0
                and "series" not in m.get("scheduling", {})]
        self.small = bool(station.get("_world")) and 0 < len(pool) < WORLD_SMALL_POOL

    def note(self, e: dict) -> None:
        self.last_end[e["content_id"]] = parse_utc(e["end"])
        self.prev_category = e["category"]

    def length(self, m: dict) -> timedelta:
        """Airing length: the programme's own duration, stretched to WORLD_MIN_PROGRAMME in a small World pool."""
        d = m["duration_minutes"] * MIN
        return max(d, WORLD_MIN_PROGRAMME) if self.small else d

    def _world_held(self, m: dict, now: datetime) -> bool:
        """World only: a magazine (or any title of a small-pool slot) may air again in its slot only WORLD_MAGAZINE_GAP
        after its last airing (at most three times a day, the World 8 h repeat). Unlike min_repeat_hours this is never
        relaxed: the slot airs the filler instead, so the building shows its idle text (News Wall: the news stand)."""
        if not self.st.get("_world") or not (self.small or m.get("category") in WORLD_CAPPED_CATEGORIES):
            return False
        last = self.last_end.get(m["id"])
        return last is not None and now - last < WORLD_MAGAZINE_GAP

    def next_release(self, now: datetime) -> datetime | None:
        """World only: the first instant after `now` when a held magazine of this slot may air again."""
        if not self.st.get("_world"):
            return None
        out = [self.last_end[cid] + WORLD_MAGAZINE_GAP for cid, m in self.cat.items()
               if cid in self.last_end and item_slot(m, self.default_slot) == self.slot and self._world_held(m, now)]
        return min(out) if out else None

    def _candidates(self, now: datetime, remaining: timedelta, strict: bool, dp: dict | None = None) -> list[dict]:
        out = []
        for cid in sorted(self.cat):
            m = self.cat[cid]
            sc = m.get("scheduling", {})
            if item_slot(m, self.default_slot) != self.slot:
                continue
            bound = sc.get("daypart")
            grp = (dp.get("group") or dp["id"]) if dp else None
            if bound and grp != bound and not self.st.get("_world"):
                continue                      # e.g. SoundLink items only air in their window(s)
            if dp is not None and dp.get("exclusive") and bound != grp and self.slot == self.default_slot:
                continue
            if not _autoschedulable(m) or sc.get("weight", 1) <= 0:
                continue
            if "series" in sc and not self.fallback_only:
                continue                      # series parts only air in their consecutive blocks
            if self.fallback_only and not sc.get("fallback_eligible"):
                continue
            if self.length(m) > remaining:
                continue
            if not self.ignore_season and not _in_season(m, now):
                continue
            if "premiere_at" in sc and parse_utc(sc["premiere_at"]) > now:
                continue
            if not _episode_allowed(m, self.cat, self.ws):
                continue
            if self._world_held(m, now):
                continue                      # World magazine repeat cap: never relaxed, the news stand fills in
            if strict:
                gap = timedelta(hours=sc.get("min_repeat_hours", self.st.get("default_min_repeat_hours", 6)))
                last = self.last_end.get(cid)
                if last and now - last < gap:
                    continue
            out.append(m)
        return out

    def pick(self, now: datetime, remaining: timedelta, dp: dict | None = None) -> dict | None:
        for strict in (True, False):
            c = self._candidates(now, remaining, strict, dp)
            if c and not strict:
                # Repeat window cannot be honoured: prefer the least recently aired half.
                epoch = datetime.min.replace(tzinfo=timezone.utc)
                c.sort(key=lambda m: (self.last_end.get(m["id"], epoch), m["id"]))
                c = c[: max(1, len(c) // 2)]
            if c:
                pen = self.st.get("same_category_penalty", 0.5)
                weights = []
                for m in c:
                    w = float(m.get("scheduling", {}).get("weight", 1))
                    if m.get("scheduling", {}).get("anniversary") == now.strftime("%m-%d"):
                        w *= 5
                    if m["category"] == self.prev_category:
                        w *= pen
                    if not self.st.get("_world") and (now.hour + 9) % 24 >= 20 or not self.st.get("_world") and (now.hour + 9) % 24 < 2:
                        if any(tag in (m.get("title", "") + " " + m.get("description", "")).lower() for tag in ("horror", "radical dreamers", "tsukikomori", "dynami tracer", "mystery", "adventure")):
                            w *= 3
                    weights.append(max(w, 1e-9))
                return self.rng.choices(c, weights=weights, k=1)[0]
        return None


def _series_blocks(catalog, slot, default, week_start, lo, hi, seed, free, station=None):
    """One episode per active week, six days of daily repeats, followed by an equally long hiatus."""
    station = station or {}
    out = []
    ordinal = (week_start - REFERENCE_MONDAY).days // 7
    for sid, parts in sorted(series_parts(catalog).items()):
        if item_slot(parts[0], default) != slot or not _autoschedulable(parts[0]):
            continue
        n = len(parts)
        pos = (ordinal - int(hashlib.sha256(sid.encode()).hexdigest()[:8], 16)) % (2*n)
        if pos >= n:
            continue
        m = parts[pos]
        dur = m["duration_minutes"] * MIN
        bound = m.get("scheduling", {}).get("daypart")
        dp = next((d for d in dayparts_of(station) if d["id"] == bound), None)
        world = station.get("_world", False)
        offsets = [0, 8, 16] if world else [0, 12]
        candidates = [dp["_from"]] if dp else list(range(0, 480 if world else 720, 30))
        rng = random.Random(f"{seed}|{slot}|{sid}")
        rng.shuffle(candidates)
        best = []
        for minute in candidates:
            starts = sorted({lo + timedelta(days=d, minutes=(minute + h*60)%1440)
                             for d in range(1, 7) for h in offsets})
            available = [t for t in starts if free(t, t+dur)]
            if len(available) > len(best):
                best = available
            if len(best) == len(starts):
                break
        for t in best:
            e = _entry(m, t, t+dur, "series", slot,
                       series={"id": sid, "part": m["scheduling"]["series"]["part"], "parts": n})
            out.append(e)
            free.taken.append((t,t+dur))
    return out


def _fill(fl: _Filler, filler_item: dict, a: datetime, b: datetime) -> list[dict]:
    out, cur = [], a
    while cur < b:
        dp, seg_end = daypart_at(fl.dps, cur)
        seg_b = min(b, seg_end)
        # Only the broadcast station observes exclusive radio/SoundLink windows.
        # Ordinary games in other buildings may continue across those boundaries.
        if fl.slot != fl.default_slot and fl.st.get("slots"):
            seg_b = b
        m = fl.pick(cur, seg_b - cur, dp)
        if m is None:
            rel = fl.next_release(cur)
            if rel is not None and cur < rel < seg_b:
                seg_b = rel               # World: filler only until a held magazine may air again
            extra = {"daypart": dp["id"]} if dp else {}
            e = _entry(filler_item, cur, seg_b, "filler", fl.slot, truncated=True, **extra)
            out.append(e); fl.note(e)
            cur = seg_b
            continue
        end = cur + fl.length(m)
        extra = {"daypart": dp["id"]} if dp else {}
        e = _entry(m, cur, end, "auto", fl.slot, **extra)
        out.append(e); fl.note(e)
        cur = end
    return out


def decorate(entries: list[dict], station: dict) -> list[dict]:
    """Attach the speaking character and dialogue template key to every entry."""
    chars = [c["id"] for c in station.get("characters", [])]
    hosts = {s["id"]: s.get("host") for s in station.get("slots", [])}
    out = []
    for e in entries:
        if e["source"] == "premiere":
            say = "premiere"
        elif e["source"] == "replay":
            say = "replay"
        elif e["source"] == "filler":
            dpc = next((d for d in station.get("dayparts", []) if d["id"] == e.get("daypart")), {})
            say = "interlude" if dpc.get("rebroadcast") else dpc.get("say", "interlude")
        elif e["source"] == "series":
            say = "series_part"
        elif e.get("daypart") and next((d for d in station.get("dayparts", []) if d["id"] == e["daypart"] and d.get("say")), None) and e["source"] == "auto":
            say = next(d["say"] for d in station["dayparts"] if d["id"] == e["daypart"])
        elif e.get("announcement"):
            say = "event_start"
        else:
            say = "program_start"
        host = hosts.get(e["slot"]) or (chars[0] if chars else None)
        out.append({**e, "say": say, **({"host": host} if host else {})})
    return out


# BS-X person ids of the street residents and the JST hours [from, to) when each may walk the town. The original
# appearance times are not documented: these windows are an editorial choice (docs/wiki/Original-town-story.md).
# Left out on purpose: 0 and 44-58 (coconut, scripts, gameplay flags, Fisher Take, Mr. Money), 3-4 (real
# performers), 1/6/17/18 (the guides, scheduled separately).
RESIDENT_HOURS = {
    2: (18, 6), 5: (22, 4), 7: (6, 20), 8: (12, 20), 9: (18, 24), 10: (10, 20), 11: (6, 18), 12: (8, 18),
    13: (18, 24), 14: (5, 12), 15: (15, 19), 16: (15, 19), 19: (15, 21), 20: (15, 21), 21: (15, 21), 22: (15, 21),
    23: (15, 21), 24: (15, 19), 25: (8, 22), 26: (9, 18), 27: (10, 20), 28: (10, 20), 29: (10, 20), 30: (18, 2),
    31: (10, 20), 32: (10, 18), 33: (8, 20), 34: (6, 17), 35: (6, 17), 36: (10, 18), 37: (12, 20), 38: (12, 20),
    39: (6, 20), 40: (0, 24), 41: (6, 18), 42: (9, 21), 43: (9, 21),
}


def _within(hour: int, window: tuple[int, int]) -> bool:
    lo, hi = window
    return lo <= hour < hi if lo < hi else hour >= lo or hour < hi


# Event people (editorial, docs/wiki/Original-town-story.md): flags that are not residents. Mr. Money (56/57/58 =
# 500/1000/5000G) re-pays on every new appearance (the BIOS clears $0970-2 when a status lacks his flag), so each
# amount appears ONCE per week for one 2-hour block; Fisher Take (46) fishes at dawn and dusk, four blocks a week.
EVENT_PEOPLE = {46: "Fisher Take", 56: "Mr. Money", 57: "Mr. Money", 58: "Mr. Money"}
MONEY_HOURS = (10, 22)          # JST window Mr. Money may appear in (Japan); World: any block, same UTC instant
FISHER_HOURS = ((4, 8), (16, 20))
FISHER_PER_WEEK = 4


def event_blocks(seed: str, world: bool) -> dict[int, int]:
    """Two-hour block index (0..83 from the week start, Monday 00 UTC) -> event person id, deterministic from the seed."""
    rng = random.Random(f"{seed}|events")
    taken: dict[int, int] = {}
    jst = lambda b: (b * 2 + 9) % 24
    def pick(ok, n, pid):
        pool = [b for b in range(84) if b not in taken and (world or ok(jst(b)))]
        for b in rng.sample(pool, n):
            taken[b] = pid
    days = list(range(7))
    rng.shuffle(days)
    for pid, day in zip((56, 57, 58), days):  # three different days, one block each
        pool = [b for b in range(day * 12, day * 12 + 12) if b not in taken and (world or _within(jst(b), MONEY_HOURS))]
        taken[rng.choice(pool)] = pid
    pick(lambda h: any(_within(h, w) for w in FISHER_HOURS), FISHER_PER_WEEK, 46)
    return taken


def residents_at(local: datetime, world: bool = False) -> list[int]:
    """Residents who may be out at this JST time. World players live in every timezone, so World ignores the hours."""
    return sorted(i for i, w in RESIDENT_HOURS.items() if world or _within(local.hour, w))


def mio_at(local: datetime) -> int:
    """MIO wears her school uniform (person 18) on JST weekdays 08-16, her idol outfit (17) otherwise (editorial)."""
    return 18 if local.weekday() < 5 and 8 <= local.hour < 16 else 17


def _base_doc(station, kind, week_id, start, end, seed, cat_version, config_hash, entries) -> dict:
    doc = {
        "protocol_version": 1, "station_id": station["id"], "kind": kind,
        "slots": [s["id"] for s in slots_of(station)],
        "start": fmt_utc(start), "end": fmt_utc(end), "seed": seed,
        "catalog_version": cat_version, "config_hash": config_hash, "revision": 1,
        "entries": sorted(decorate(entries, station), key=lambda e: (e["start"], e["slot"])),
    }
    # SatellaWave limits ordinary simultaneous NPC/event flags to five: one guide plus four residents.
    # Town time is JST for both variants, independent of the player's timezone.
    doc["town"] = []
    events = event_blocks(seed, bool(station.get("_world")))
    for hour in range(0, 168, 2):
        begin = start + timedelta(hours=hour)
        local = begin + timedelta(hours=9)
        month = local.month
        pool = residents_at(local, world=bool(station.get("_world")))
        residents = random.Random(f"{seed}|town|{hour}").sample(pool, min(4, len(pool)))
        if local.strftime("%m-%d") == "12-13" and 32 in pool and 32 not in residents:
            residents[-1] = 32
        guide = [mio_at(local), 6, 1][(hour // 2) % 3]
        if hour // 2 in events:  # an event person takes the last resident place (SatellaWave's five-flag limit)
            residents = residents[:3] + [events[hour // 2]]
        doc["town"].append({"start": fmt_utc(begin), "end": fmt_utc(begin + timedelta(hours=2)),
                            "fountain": month, "season": (month + 9) % 12 // 3 + 1,  # 4 = winter Dec-Feb (snow); clients re-pick per climate
                            "npcs": [guide] + residents})
    if week_id:
        doc["week"] = week_id
    return doc


def _slot_rng(seed: str, slot: str, first: bool) -> random.Random:
    # The first slot keeps the plain seed (stable output for single-slot stations).
    return random.Random(int(seed, 16) if first else int(hashlib.sha256(f"{seed}|{slot}".encode()).hexdigest(), 16))


def _schedule_config(station: dict) -> dict:
    """Resident dialogue is presentation metadata, not a scheduling input."""
    config = dict(station)
    if "dialogue" in config:
        config["dialogue"] = {key: value for key, value in config["dialogue"].items()
                              if not key.startswith("npc_")}
    return config


def generate_week(station: dict, catalog: dict, events: list[dict], week_id: str) -> tuple[dict, list[str]]:
    lo, hi = week_bounds(week_id)
    cv, ch = catalog_version(catalog), canonical_hash(_schedule_config(station))
    seed = make_seed(week_id, cv, ch)
    filler_item = catalog[station["filler_content"]]
    slots = [s["id"] for s in slots_of(station)]
    default = slots[0]
    all_entries: list[dict] = []
    warnings: list[str] = []

    for si, slot in enumerate(slots):
        rng = _slot_rng(seed, slot, si == 0)
        mine = [e for e in events if e.get("slot", default) == slot]
        chosen, w = _select_events(mine, lo, hi)
        warnings += [f"[{slot}] {x}" for x in w]
        fixed: list[dict] = []
        for ev in chosen:
            fixed += event_entries(ev, catalog, slot)
        taken = [(parse_utc(e["start"]), parse_utc(e["end"])) for e in fixed]

        class _Free:
            def __init__(self):
                self.taken = taken

            def __call__(self, s, t):
                return all(not _overlaps(s, t, a, b) for a, b in self.taken) and lo <= s and t <= hi

        free = _Free()

        # Premieres: reserved exactly at premiere_at when the slot is free.
        for cid in sorted(catalog):
            m = catalog[cid]
            pa = m.get("scheduling", {}).get("premiere_at")
            if pa and item_slot(m, default) == slot:
                s = parse_utc(pa); t = s + m["duration_minutes"] * MIN
                if free(s, t):
                    fixed.append(_entry(m, s, t, "premiere", slot, premiere=True)); taken.append((s, t))
        # Replays of events, one per configured offset, only into free slots.
        for ev in chosen:
            if not ev.get("replay"):
                continue
            for off in ([8, 16] if station.get("_world") else [12] if station.get("variants") else station.get("replay_offsets_hours", [])):
                if off * 60 < ev["duration_minutes"]:
                    warnings.append(f"[{slot}] replay of {ev['id']!r} at +{off}h skipped: offset shorter than event")
                    continue
                ents = event_entries(ev, catalog, slot, "replay", timedelta(hours=off), replay_of=ev["id"])
                s, t = parse_utc(ents[0]["start"]), parse_utc(ents[-1]["end"])
                if free(s, t):
                    fixed += ents; taken.append((s, t))
                else:
                    warnings.append(f"[{slot}] replay of {ev['id']!r} at +{off}h skipped: slot not free")

        fixed += _series_blocks(catalog, slot, default, lo, lo, hi, seed, free, station)
        fixed.sort(key=lambda e: e["start"])
        fl = _Filler(station, catalog, rng, lo, slot, default)
        cur = lo
        for f in fixed + [None]:
            gap_end = parse_utc(f["start"]) if f else hi
            if cur < gap_end:
                all_entries += _fill(fl, filler_item, cur, gap_end)
            if f:
                all_entries.append(f); fl.note(f)
                cur = parse_utc(f["end"])
    return _base_doc(station, "weekly", week_id, lo, hi, seed, cv, ch, all_entries), warnings


def generate_fallback(station: dict, catalog: dict) -> dict:
    """A 7-day loop per slot built only from fallback_eligible items, anchored at a fixed Monday."""
    lo, hi = REFERENCE_MONDAY, REFERENCE_MONDAY + timedelta(days=7)
    cv, ch = catalog_version(catalog), canonical_hash(_schedule_config(station))
    seed = make_seed("fallback", cv, ch)
    slots = [s["id"] for s in slots_of(station)]
    entries: list[dict] = []
    for si, slot in enumerate(slots):
        fl = _Filler(station, catalog, _slot_rng(seed, slot, si == 0), lo, slot, slots[0], ignore_season=True, fallback_only=True)
        entries += _fill(fl, catalog[station["filler_content"]], lo, hi)
    doc = _base_doc(station, "fallback", None, lo, hi, seed, cv, ch, entries)
    doc["loop"] = True
    return doc


def splice_window(entries: list[dict], new: list[dict], slot: str, s: datetime, t: datetime, default: str) -> list[dict]:
    """Put `new` into [s,t) of one slot: entries overlapping the window are truncated at its edges, the rest kept."""
    kept: list[dict] = []
    for e in entries:
        es, et = parse_utc(e["start"]), parse_utc(e["end"])
        if e.get("slot", default) != slot or not _overlaps(es, et, s, t):
            kept.append(e); continue
        if es < s:
            kept.append({**e, "end": fmt_utc(s), "truncated": True})
        if et > t:
            kept.append({**e, "start": fmt_utc(t), "id": f"{t.strftime('%Y%m%dT%H%M')}-{slot}-{e['content_id']}", "truncated": True})
    return sorted(kept + new, key=lambda e: (e["start"], e.get("slot", default)))


def splice_overrides(doc: dict, catalog: dict, events: list[dict]) -> tuple[dict, list[str]]:
    """Apply override events to an already published schedule, touching only overlapping slots/times."""
    lo, hi = parse_utc(doc["start"]), parse_utc(doc["end"])
    default = (doc.get("slots") or [DEFAULT_SLOT["id"]])[0]
    done = set(doc.get("overrides", []))
    todo = [e for e in events if e.get("override") and e["id"] not in done
            and _overlaps(parse_utc(e["start"]), parse_utc(e["start"]) + e["duration_minutes"] * MIN, lo, hi)]
    if not todo:
        return doc, []
    todo.sort(key=lambda e: (-e.get("priority", 50), e["start"]))
    entries = list(doc["entries"])
    applied: list[str] = []
    for ev in todo:
        slot = ev.get("slot", default)
        s = parse_utc(ev["start"]); t = s + ev["duration_minutes"] * MIN
        new = _clip(event_entries(ev, catalog, slot), lo, hi)
        for e in entries:
            if e.get("slot", default) == slot and _overlaps(parse_utc(e["start"]), parse_utc(e["end"]), s, t) and \
                    e.get("source") == "event" and e.get("event_id") != ev["id"] and (
                    next((x for x in events if x["id"] == e.get("event_id")), {}).get("priority", 50) >= ev.get("priority", 50)):
                raise ScheduleError(f"override {ev['id']!r} collides with event {e.get('event_id')!r} of >= priority")
        entries = splice_window(entries, new, slot, s, t, default)
        applied.append(ev["id"])
    out = {**doc, "entries": entries, "overrides": sorted(done | set(applied)), "revision": doc["revision"] + 1}
    return out, applied


def check_schedule(doc: dict, catalog: dict) -> list[str]:
    """Integrity per slot: contiguous, non-overlapping, covering [start,end), known content, known slots."""
    problems: list[str] = []
    lo, hi = parse_utc(doc["start"]), parse_utc(doc["end"])
    declared = doc.get("slots") or [DEFAULT_SLOT["id"]]
    by_slot: dict[str, list[dict]] = {s: [] for s in declared}
    for e in doc["entries"]:
        sl = e.get("slot", declared[0])
        if sl not in by_slot:
            problems.append(f"entry {e['id']} uses undeclared slot {sl!r}")
            by_slot[sl] = []
        by_slot[sl].append(e)
        if e["content_id"] not in catalog:
            problems.append(f"entry {e['id']} references unknown content {e['content_id']!r}")
    ids = [e["id"] for e in doc["entries"]]
    if len(ids) != len(set(ids)):
        problems.append("duplicate entry ids")
    for slot, ents in by_slot.items():
        cur = lo
        for e in sorted(ents, key=lambda x: x["start"]):
            s, t = parse_utc(e["start"]), parse_utc(e["end"])
            if s != cur:
                problems.append(f"[{slot}] {'gap' if s > cur else 'overlap'} at {fmt_utc(cur)} (entry {e['id']} starts {e['start']})")
            if t <= s:
                problems.append(f"[{slot}] entry {e['id']} has non-positive length")
            cur = t
        if cur != hi:
            problems.append(f"[{slot}] schedule ends at {fmt_utc(cur)}, expected {fmt_utc(hi)}")
    return problems


def coverage_problems(doc: dict, catalog: dict, minimum: int) -> list[str]:
    """Count distinct buildings with playable game content at every minute."""
    lo, hi = parse_utc(doc["start"]), parse_utc(doc["end"])
    changes = {}
    for e in doc["entries"]:
        m = catalog.get(e["content_id"], {})
        if e.get("source") == "filler" or m.get("category") in ("interlude", "magazine", "news", "radio", "data") or e.get("slot") == "news_wall":
            continue
        if not m.get("files"):
            continue
        slot = e.get("slot", "main")
        for t, delta in ((max(lo, parse_utc(e["start"])), 1), (min(hi, parse_utc(e["end"])), -1)):
            changes.setdefault(t, []).append((slot, delta))
    active = {}
    bad = 0
    prev = lo
    for t in sorted(set(changes) | {hi}):
        if sum(n > 0 for n in active.values()) < minimum:
            bad += int((t-prev).total_seconds()/60)
        for slot, delta in changes.get(t, []):
            active[slot] = active.get(slot, 0) + delta
        prev = t
    return [f"{bad} minutes below {minimum} active game buildings"] if bad else []
