"""Deterministic weekly schedule generation.

All times are UTC. The same (week, catalog, station config, events) always
yields byte-identical output.
"""
from __future__ import annotations

import hashlib
import random
from datetime import datetime, timedelta, timezone

from .loader import canonical_hash, catalog_version, fmt_utc, parse_utc

REFERENCE_MONDAY = datetime(2001, 1, 1, tzinfo=timezone.utc)  # fallback loop anchor
MIN = timedelta(minutes=1)


class ScheduleError(Exception):
    pass


def week_bounds(week_id: str) -> tuple[datetime, datetime]:
    try:
        y, w = week_id.split("-W")
        start = datetime.fromisocalendar(int(y), int(w), 1).replace(tzinfo=timezone.utc)
    except Exception as exc:  # noqa: BLE001
        raise ScheduleError(f"invalid week id {week_id!r} (expected YYYY-Www)") from exc
    return start, start + timedelta(days=7)


def week_id_of(d: datetime) -> str:
    y, w, _ = d.astimezone(timezone.utc).isocalendar()
    return f"{y}-W{w:02d}"


def make_seed(week_id: str, cat_version: str, config_hash: str) -> str:
    return hashlib.sha256(f"{week_id}|{cat_version}|{config_hash}".encode()).hexdigest()


def _entry(m: dict, start: datetime, end: datetime, source: str, **extra) -> dict:
    e = {
        "id": f"{start.strftime('%Y%m%dT%H%M')}-{m['id']}",
        "start": fmt_utc(start), "end": fmt_utc(end),
        "content_id": m["id"], "title": m["title"], "category": m["category"], "source": source,
    }
    e.update(extra)
    return e


def event_entries(ev: dict, catalog: dict, source: str = "event", shift: timedelta = timedelta(0),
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
        out.append(_entry(catalog[cid], cur, cur + dur * MIN, source, **extra))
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
    """Resolve conflicts: higher priority wins; equal priority overlap is an error."""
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
                raise ScheduleError(f"events {k[0]['id']!r} and {e['id']!r} overlap with equal priority")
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


class _Filler:
    def __init__(self, station, catalog, rng, week_start, ignore_season=False, fallback_only=False):
        self.st, self.cat, self.rng, self.ws = station, catalog, rng, week_start
        self.ignore_season, self.fallback_only = ignore_season, fallback_only
        self.last_end: dict[str, datetime] = {}
        self.prev_category: str | None = None

    def note(self, e: dict) -> None:
        self.last_end[e["content_id"]] = parse_utc(e["end"])
        self.prev_category = e["category"]

    def _candidates(self, now: datetime, remaining: timedelta, strict: bool) -> list[dict]:
        out = []
        for cid in sorted(self.cat):
            m = self.cat[cid]
            sc = m.get("scheduling", {})
            if not _autoschedulable(m) or sc.get("weight", 1) <= 0:
                continue
            if self.fallback_only and not sc.get("fallback_eligible"):
                continue
            if m["duration_minutes"] * MIN > remaining:
                continue
            if not self.ignore_season and not _in_season(m, now):
                continue
            if "premiere_at" in sc and parse_utc(sc["premiere_at"]) > now:
                continue
            if not _episode_allowed(m, self.cat, self.ws):
                continue
            if strict:
                gap = timedelta(hours=sc.get("min_repeat_hours", self.st.get("default_min_repeat_hours", 6)))
                last = self.last_end.get(cid)
                if last and now - last < gap:
                    continue
            out.append(m)
        return out

    def pick(self, now: datetime, remaining: timedelta) -> dict | None:
        for strict in (True, False):
            c = self._candidates(now, remaining, strict)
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
                    weights.append(max(w, 1e-9))
                return self.rng.choices(c, weights=weights, k=1)[0]
        return None


def _fill(fl: _Filler, filler_item: dict, a: datetime, b: datetime) -> list[dict]:
    out, cur = [], a
    while cur < b:
        m = fl.pick(cur, b - cur)
        if m is None:
            e = _entry(filler_item, cur, b, "filler", truncated=True)
            out.append(e); fl.note(e)
            break
        end = cur + m["duration_minutes"] * MIN
        e = _entry(m, cur, end, "auto")
        out.append(e); fl.note(e)
        cur = end
    return out


def _base_doc(station, kind, week_id, start, end, seed, cat_version, config_hash, entries) -> dict:
    doc = {
        "protocol_version": 1, "station_id": station["id"], "kind": kind,
        "start": fmt_utc(start), "end": fmt_utc(end), "seed": seed,
        "catalog_version": cat_version, "config_hash": config_hash, "revision": 1,
        "entries": entries,
    }
    if week_id:
        doc["week"] = week_id
    return doc


def generate_week(station: dict, catalog: dict, events: list[dict], week_id: str) -> tuple[dict, list[str]]:
    lo, hi = week_bounds(week_id)
    cv, ch = catalog_version(catalog), canonical_hash(station)
    seed = make_seed(week_id, cv, ch)
    rng = random.Random(int(seed, 16))
    filler_item = catalog[station["filler_content"]]

    chosen, warnings = _select_events(events, lo, hi)
    fixed: list[dict] = []
    for ev in chosen:
        fixed += event_entries(ev, catalog)
    taken = [(parse_utc(e["start"]), parse_utc(e["end"])) for e in fixed]

    def free(s, t):
        return all(not _overlaps(s, t, a, b) for a, b in taken) and lo <= s and t <= hi

    # Premieres: reserved exactly at premiere_at when the slot is free.
    for cid in sorted(catalog):
        m = catalog[cid]
        pa = m.get("scheduling", {}).get("premiere_at")
        if pa:
            s = parse_utc(pa); t = s + m["duration_minutes"] * MIN
            if free(s, t):
                fixed.append(_entry(m, s, t, "premiere", premiere=True)); taken.append((s, t))
    # Replays of events, one per configured offset, only into free slots.
    for ev in chosen:
        if not ev.get("replay"):
            continue
        for off in station.get("replay_offsets_hours", []):
            shift = timedelta(hours=off)
            if off * 60 < ev["duration_minutes"]:
                warnings.append(f"replay of {ev['id']!r} at +{off}h skipped: offset shorter than event")
                continue
            ents = event_entries(ev, catalog, "replay", shift, replay_of=ev["id"])
            s, t = parse_utc(ents[0]["start"]), parse_utc(ents[-1]["end"])
            if free(s, t):
                fixed += ents; taken.append((s, t))
            else:
                warnings.append(f"replay of {ev['id']!r} at +{off}h skipped: slot not free")

    fixed.sort(key=lambda e: e["start"])
    fl = _Filler(station, catalog, rng, lo)
    entries: list[dict] = []
    cur = lo
    for f in fixed + [None]:
        gap_end = parse_utc(f["start"]) if f else hi
        if cur < gap_end:
            entries += _fill(fl, filler_item, cur, gap_end)
        if f:
            entries.append(f); fl.note(f)
            cur = parse_utc(f["end"])
    return _base_doc(station, "weekly", week_id, lo, hi, seed, cv, ch, entries), warnings


def generate_fallback(station: dict, catalog: dict) -> dict:
    """A 7-day loop built only from fallback_eligible items, anchored at a fixed Monday."""
    lo, hi = REFERENCE_MONDAY, REFERENCE_MONDAY + timedelta(days=7)
    cv, ch = catalog_version(catalog), canonical_hash(station)
    seed = make_seed("fallback", cv, ch)
    rng = random.Random(int(seed, 16))
    fl = _Filler(station, catalog, rng, lo, ignore_season=True, fallback_only=True)
    entries = _fill(fl, catalog[station["filler_content"]], lo, hi)
    doc = _base_doc(station, "fallback", None, lo, hi, seed, cv, ch, entries)
    doc["loop"] = True
    return doc


def splice_overrides(doc: dict, catalog: dict, events: list[dict]) -> tuple[dict, list[str]]:
    """Apply override events to an already published schedule, touching only overlapping slots."""
    lo, hi = parse_utc(doc["start"]), parse_utc(doc["end"])
    done = set(doc.get("overrides", []))
    todo = [e for e in events if e.get("override") and e["id"] not in done
            and _overlaps(parse_utc(e["start"]), parse_utc(e["start"]) + e["duration_minutes"] * MIN, lo, hi)]
    if not todo:
        return doc, []
    todo.sort(key=lambda e: (-e.get("priority", 50), e["start"]))
    entries = list(doc["entries"])
    applied: list[str] = []
    for ev in todo:
        s = parse_utc(ev["start"]); t = s + ev["duration_minutes"] * MIN
        new = _clip(event_entries(ev, catalog), lo, hi)
        kept: list[dict] = []
        for e in entries:
            es, et = parse_utc(e["start"]), parse_utc(e["end"])
            if not _overlaps(es, et, s, t):
                kept.append(e); continue
            if e.get("source") == "event" and e.get("event_id") != ev["id"] and (
                    next((x for x in events if x["id"] == e.get("event_id")), {}).get("priority", 50) >= ev.get("priority", 50)):
                raise ScheduleError(f"override {ev['id']!r} collides with event {e.get('event_id')!r} of >= priority")
            if es < s:
                kept.append({**e, "end": fmt_utc(s), "id": e["id"], "truncated": True})
            if et > t:
                kept.append({**e, "start": fmt_utc(t), "id": f"{t.strftime('%Y%m%dT%H%M')}-{e['content_id']}", "truncated": True})
        entries = sorted(kept + new, key=lambda e: e["start"])
        applied.append(ev["id"])
    out = {**doc, "entries": entries, "overrides": sorted(done | set(applied)), "revision": doc["revision"] + 1}
    return out, applied


def check_schedule(doc: dict, catalog: dict) -> list[str]:
    """Integrity: contiguous, non-overlapping, covering [start,end), known content."""
    problems: list[str] = []
    lo, hi = parse_utc(doc["start"]), parse_utc(doc["end"])
    cur = lo
    for e in doc["entries"]:
        s, t = parse_utc(e["start"]), parse_utc(e["end"])
        if s != cur:
            problems.append(f"{'gap' if s > cur else 'overlap'} at {fmt_utc(cur)} (entry {e['id']} starts {e['start']})")
        if t <= s:
            problems.append(f"entry {e['id']} has non-positive length")
        if e["content_id"] not in catalog:
            problems.append(f"entry {e['id']} references unknown content {e['content_id']!r}")
        cur = t
    if cur != hi:
        problems.append(f"schedule ends at {fmt_utc(cur)}, expected {fmt_utc(hi)}")
    return problems
