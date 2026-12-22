"""Import a SatellaWave repository XML edited by a human scheduler back into reStella, as override events.

Workflow (docs/wiki/SatellaWave-interoperability.md):
  restella-launcher town --xml snap.xml        # writes snap.xml + snap.xml.restella.json (local, private paths)
  ... open snap.xml in SatellaWave, edit, save ...
  restella sw-import snap.xml                  # preview: validation, field diff, schedule diff; writes nothing
  restella sw-import snap.xml --apply          # asks for confirmation, then writes station/events/sw_*.yml

A snapshot is not a calendar: only download files in building folders map to the schedule (content by SHA-256 of
the referenced local file, building by folder, time by the reception window). Every other edit is listed as not
representable instead of being dropped silently. Referenced files are read only to hash them; nothing is executed
and no local path reaches a written file.
"""
from __future__ import annotations

import hashlib
import json
import os
import re
import sys
from dataclasses import dataclass, field
from datetime import datetime, timedelta, timezone
from pathlib import Path

import yaml

from restella_launcher import satellawave as sw
from restella_launcher.scan import _scan_file, normalize

from . import generator as g
from . import loader as L
from . import variants as V

PRIORITY = 60
_SCHEDULE_FIELDS = {"path", "month", "day", "starttime", "endtime"}


@dataclass
class Plan:
    issues: list = field(default_factory=list)
    changes: list = field(default_factory=list)
    events: list = field(default_factory=list)            # proposed event dicts
    not_representable: list = field(default_factory=list)
    unresolved: list = field(default_factory=list)
    schedule_diff: list = field(default_factory=list)
    private: list = field(default_factory=list)            # local paths of both XML files (never printed or written)

    @property
    def blocked(self) -> bool:
        return bool([i for i in self.issues if i.level == "error"] or self.unresolved)


def _redact(text: str, private: list) -> str:
    for p in sorted(set(private), key=len, reverse=True):
        if p:
            text = text.replace(p, f"<local:{os.path.basename(p)}>")
    return text


def _hash_index(catalog: dict) -> dict:
    idx: dict[str, list[str]] = {}
    for cid, m in catalog.items():
        for f in m.get("files", []):
            if f.get("role", "rom") == "rom" and f.get("sha256"):
                idx.setdefault(f["sha256"], []).append(cid)
    return idx


def _content_hashes(path: Path) -> list[str]:
    """Identity is the content inside: ZIP members are hashed decompressed, a copier header is stripped (scan rules)."""
    if path.suffix.lower() == ".zip":
        return [d["sha256"] for d in _scan_file(path)]
    return [hashlib.sha256(normalize(path.read_bytes())).hexdigest()]


def _utc_window(f, offset_min: int, near: datetime) -> tuple[datetime, datetime]:
    """SatellaWave windows are local month/day/HH:MM without a year: pick the year closest to the export."""
    tz = timezone(timedelta(minutes=offset_min))
    sh, sm = map(int, f.get("starttime").split(":"))
    eh, em = map(int, f.get("endtime").split(":"))
    best = None
    for year in (near.year - 1, near.year, near.year + 1):
        try:
            s = datetime(year, int(f.get("month")), int(f.get("day")), sh, sm, tzinfo=tz)
        except ValueError:
            continue
        if best is None or abs(s - near) < abs(best - near):
            best = s
    if best is None:
        raise ValueError(f"no such date {f.get('month')}/{f.get('day')}")
    e = best.replace(hour=eh, minute=em)
    if e <= best:
        e += timedelta(days=1)
    return best.astimezone(timezone.utc), e.astimezone(timezone.utc)


def _event_id(start: datetime, slot: str, cid: str) -> str:
    raw = f"sw_{start.strftime('%Y%m%dt%H%M')}_{slot}_{cid}".lower()
    return re.sub(r"[^a-z0-9_]", "_", raw)[:64]


def plan(root: Path, xml_path: Path, sidecar_path: Path | None = None) -> Plan:
    station = L.load_station(root)
    catalog = L.load_catalog(root)
    events = L.load_events(root)
    sidecar_path = sidecar_path or Path(str(xml_path) + ".restella.json")
    side = json.loads(sidecar_path.read_text(encoding="utf-8"))
    if side.get("format") != sw.SIDECAR_FORMAT:
        raise L.DataError(f"{sidecar_path.name}: not a reStella SatellaWave sidecar")
    out = Plan()
    edited = sw.parse_repository(xml_path.read_bytes().decode("utf-8"))
    base = sw.parse_repository(side["xml"])
    out.private = sw.local_paths(edited.root) + sw.local_paths(base.root)
    out.issues = edited.issues
    if edited.errors:
        return out
    out.changes = sw.diff_repositories(base.root, edited.root)
    slots = side.get("slots") or {f"{0 if s.get('kind', 'building') == 'building' else 1}.{s.get('building_id', 2)}": s["id"]
                                   for s in station.get("slots", [])}
    near = L.parse_utc(side["exported_at"])
    index = _hash_index(catalog)
    ents_b, ents_e = sw.entities(base.root), sw.entities(edited.root)

    def folder_of(root_, lci):
        for fo in root_.iter("folder"):
            for f in fo:
                if f.get("lci", "").upper() == lci:
                    return fo
        return None

    handled: set[tuple[str, str]] = set()
    for key, (f, label) in ents_e.items():
        if not key.startswith("file:"):
            continue
        lci = key[5:]
        fo = folder_of(edited.root, lci)
        if fo is None or fo.get("purpose") != "0":
            continue
        was = side["files"].get(lci)
        old = ents_b.get(key, (None,))[0]
        folder_key = f"{fo.get('type')}.{fo.get('id')}"
        slot = slots.get(folder_key)
        old_fo = folder_of(base.root, lci)
        moved = old_fo is not None and (old_fo.get("type"), old_fo.get("id")) != (fo.get("type"), fo.get("id"))
        changed = {c.field for c in out.changes if c.key == key}
        if old is not None and not (changed & _SCHEDULE_FIELDS) and not moved:
            continue
        if slot is None:
            out.unresolved.append(f"{label}: folder {fo.get('name')!r} (type {fo.get('type')}, id {fo.get('id')}) is not a station building")
            handled |= {(key, x) for x in changed | {"added"}}
            continue
        if old is not None and was and "path" not in changed:
            cid = was["content_id"]
        else:
            p = f.get("path", "")
            full = p if os.path.isabs(p) else str(xml_path.parent / p)
            if not p or not os.path.isfile(full):
                out.unresolved.append(f"{label}: referenced file not found ({_redact(full, [full])})")
                handled |= {(key, x) for x in changed | {"added"}}
                continue
            digests = _content_hashes(Path(full))
            cids = sorted({c for d in digests for c in index.get(d, [])})
            if len(cids) != 1:
                shown = ", ".join(d[:12] + "..." for d in digests) or "no ROM inside"
                out.unresolved.append(f"{label}: SHA-256 {shown} matches catalog entries {cids}" if cids
                                      else f"{label}: SHA-256 {shown} is not in the catalog")
                handled |= {(key, x) for x in changed | {"added"}}
                continue
            cid = cids[0]
        if "month" in changed or "day" in changed or "starttime" in changed or "endtime" in changed or old is None or not was:
            try:
                start, end = _utc_window(f, side.get("tz_offset_minutes", 0), near)
            except ValueError as exc:
                out.unresolved.append(f"{label}: {exc}"); continue
        else:
            start, end = L.parse_utc(was["start"]), L.parse_utc(was["end"])
        ev = {"id": _event_id(start, slot, cid), "title": f.get("name") or catalog[cid].get("title", cid),
              "start": start.strftime("%Y-%m-%dT%H:%M:%SZ"), "duration_minutes": int((end - start).total_seconds() // 60),
              "slot": slot, "priority": PRIORITY, "content": [cid], "announcement": False, "replay": False, "override": True}
        if ev["duration_minutes"] < 1:
            out.unresolved.append(f"{label}: empty reception window"); continue
        out.events.append(ev)
        handled |= {(key, x) for x in (changed & (_SCHEDULE_FIELDS | {"name"})) | {"added"}}  # name = event title
        if moved:
            out.not_representable.append(f"{label}: moved to {fo.get('name')!r}; the published entry in the old "
                                         "building stays (an event can add or replace, not delete)")
    for c in out.changes:
        if (c.key, c.field) in handled:
            continue
        if c.field == "removed" and c.key.startswith("file:"):
            out.not_representable.append(f"removed {c.label}: an event cannot delete a published entry")
        else:
            out.not_representable.append(f"{c}: snapshot-only (no schedule field carries it)")
    out.not_representable = [_redact(x, out.private) for x in out.not_representable]
    for i in out.issues:
        if i.level == "unsupported":
            out.not_representable.append(_redact(str(i), out.private))
    out.schedule_diff = preview(root, station, catalog, events, out.events)
    return out


def preview(root: Path, station: dict, catalog: dict, events: list, proposed: list, limit: int = 12) -> list[str]:
    """What the published weeks would look like with the proposed overrides (nothing is written)."""
    from .cli import _all_dirs, _base_variant
    lines = []
    if not proposed:
        return lines
    known = {e["id"] for e in events}
    for e in proposed:
        if e["id"] in known:
            lines.append(f"event id {e['id']} already exists in station/events: it will not be overwritten")
    for vid, d in _all_dirs(root, station):
        for path in sorted(d.glob("????-W??.json")):
            doc = json.loads(path.read_text(encoding="utf-8"))
            try:
                new, applied = g.splice_overrides(doc, catalog, events + [e for e in proposed if e["id"] not in known])
            except g.ScheduleError as exc:
                lines.append(f"{vid or ''}/{path.name}: CONFLICT {exc}"); continue
            if not applied:
                continue
            if vid and vid != _base_variant(station):
                new = V.localize(new, catalog, station, V.variant(station, vid))
            old_ids = {(x["start"], x.get("slot"), x["content_id"]) for x in doc["entries"]}
            new_ids = {(x["start"], x.get("slot"), x["content_id"]) for x in new["entries"]}
            gone = [x for x in doc["entries"] if (x["start"], x.get("slot"), x["content_id"]) not in new_ids]
            came = [x for x in new["entries"] if (x["start"], x.get("slot"), x["content_id"]) not in old_ids]
            lines.append(f"{vid or 'schedule'}/{path.name} (revision {doc['revision']} -> {new['revision']}): "
                         f"{len(gone)} entries out, {len(came)} in")
            for sign, rows in (("-", gone), ("+", came)):
                for x in rows[:limit]:
                    lines.append(f"  {sign} {x['start']} {x.get('slot') or 'default'} {x['title']}")
                if len(rows) > limit:
                    lines.append(f"  {sign} ... {len(rows) - limit} more")
            for p in g.check_schedule(new, catalog):
                lines.append(f"  ERROR {p}")
    return lines


def render(p: Plan) -> str:
    out = []
    for i in p.issues:
        out.append(str(i))
    out.append(f"{len(p.changes)} field change(s) against the exported snapshot:")
    out += [f"  {_redact(str(c), p.private)}" for c in p.changes]
    out.append(f"{len(p.events)} schedule override event(s) proposed:")
    for e in p.events:
        out.append(f"  {e['id']}: {e['start']} +{e['duration_minutes']} min, {e['slot']}, {e['content'][0]}")
    if p.unresolved:
        out.append("unresolved (blocks --apply):")
        out += [f"  {x}" for x in p.unresolved]
    if p.not_representable:
        out.append("not representable in the schedule (left out, nothing is written for them):")
        out += [f"  {x}" for x in p.not_representable]
    if p.schedule_diff:
        out.append("published schedule after `restella apply-overrides`:")
        out += p.schedule_diff
    return _redact("\n".join(out), p.private)


def apply(root: Path, p: Plan) -> list[Path]:
    if p.blocked:
        raise L.DataError("the import has errors or unresolved entries; fix them first")
    written = []
    d = root / "station" / "events"
    d.mkdir(parents=True, exist_ok=True)
    for e in p.events:
        L.validate(e, "event", e["id"])
        path = d / f"{e['id']}.yml"
        if path.exists():
            raise L.DataError(f"{path.relative_to(root)} already exists")
        text = yaml.safe_dump(e, sort_keys=False, allow_unicode=True)
        text = text.replace(f"start: {e['start']}", f"start: \"{e['start']}\"").replace(f"start: '{e['start']}'", f"start: \"{e['start']}\"")
        if any(x and x in text for x in p.private):
            raise L.DataError("refusing to write a local path into station data")
        written.append((path, text))
    for path, text in written:
        path.write_text(text, encoding="utf-8")
    return [x[0] for x in written]


def main(root: Path, args) -> int:
    try:
        p = plan(root, Path(args.xml), Path(args.sidecar) if args.sidecar else None)
    except ValueError as exc:                      # not a SatellaWave repository at all (malformed, DTD, ...)
        print(f"ERROR: {exc}", file=sys.stderr)
        return 2
    print(render(p))
    if not args.apply:
        print("preview only: nothing written (use --apply to write the events)")
        return 1 if p.blocked else 0
    if p.blocked:
        print("not applied: resolve the errors above first", file=sys.stderr)
        return 1
    if not p.events:
        print("nothing to apply")
        return 0
    if not args.yes:
        if not sys.stdin.isatty():
            print("not applied: confirmation needs a terminal (or pass --yes after reading the preview)", file=sys.stderr)
            return 1
        if input(f"write {len(p.events)} event file(s) to station/events? type 'apply': ").strip() != "apply":
            print("not applied")
            return 1
    for path in apply(root, p):
        print(f"wrote {path.relative_to(root)}")
    print("next: restella validate && restella apply-overrides (review the diff before committing)")
    return 0
