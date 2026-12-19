"""Command line entry point: `restella <command>`."""
from __future__ import annotations

import argparse
import json
import shutil
import sys
from datetime import datetime, timedelta, timezone
from pathlib import Path

from . import generator as g
from . import loader as L


def _dump(path: Path, doc: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    tmp = path.with_suffix(path.suffix + ".tmp")  # atomic write
    tmp.write_text(json.dumps(doc, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    tmp.replace(path)


def _load_all(root: Path):
    station = L.load_station(root)
    catalog = L.load_catalog(root)
    events = L.load_events(root)
    L.check_references(station, catalog, events)
    return station, catalog, events


def _sched_dir(root: Path) -> Path:
    return root / "station" / "schedules"


def cmd_validate(root: Path, _a) -> int:
    station, catalog, events = _load_all(root)
    seasonal = L.load_seasonal(root)
    y = datetime.now(timezone.utc).year
    g.seasonal_events(seasonal, catalog, datetime(y, 1, 1, tzinfo=timezone.utc), datetime(y + 1, 12, 31, tzinfo=timezone.utc))
    bad = 0
    for p in sorted(_sched_dir(root).glob("*.json")):
        if p.name == "index.json":
            continue
        doc = json.loads(p.read_text())
        try:
            L.validate(doc, "schedule", p.name)
        except L.DataError as exc:
            print(f"ERROR {exc}"); bad += 1; continue
        for prob in g.check_schedule(doc, catalog):
            print(f"ERROR {p.name}: {prob}"); bad += 1
    print(f"validated: {len(catalog)} catalog items, {len(events)} manual events, {len(seasonal)} seasonal rules, "
          f"{len(list(_sched_dir(root).glob('*.json')))} schedule files, {bad} problem(s)")
    return 1 if bad else 0


def weeks_to_publish(now: datetime, lead_days: int, ahead: int | None = None) -> list[str]:
    """The current week plus any week starting within `lead_days` (so schedules are never published far in advance)."""
    if ahead is not None:
        return [g.week_id_of(now + timedelta(weeks=i)) for i in range(ahead + 1)]
    out = [g.week_id_of(now)]
    for i in (1, 2):
        nxt = now + timedelta(weeks=i)
        start, _ = g.week_bounds(g.week_id_of(nxt))
        if start - now <= timedelta(days=lead_days):
            out.append(g.week_id_of(nxt))
    return out


def _weeks(args, station: dict, now: datetime | None = None) -> list[str]:
    if args.week:
        return [args.week]
    return weeks_to_publish(now or datetime.now(timezone.utc), station.get("publish_lead_days", 3), args.ahead)


def cmd_generate(root: Path, args) -> int:
    station, catalog, events = _load_all(root)
    seasonal = L.load_seasonal(root)
    sd = _sched_dir(root)
    fb = sd / "fallback.json"
    if args.refresh_fallback or not fb.exists():
        _dump(fb, g.generate_fallback(station, catalog)); print("wrote fallback.json")
    for wk in _weeks(args, station):
        path = sd / f"{wk}.json"
        if path.exists():
            print(f"{wk}: already published, left untouched"); continue
        lo, hi = g.week_bounds(wk)
        doc, warns = g.generate_week(station, catalog, events + g.seasonal_events(seasonal, catalog, lo, hi), wk)
        probs = g.check_schedule(doc, catalog)
        L.validate(doc, "schedule", wk)
        if probs:
            print("\n".join(f"ERROR {wk}: {p}" for p in probs)); return 1
        for wmsg in warns:
            print(f"warning {wk}: {wmsg}")
        _dump(path, doc); print(f"{wk}: published ({len(doc['entries'])} entries, seed {doc['seed'][:12]})")
    return 0


def cmd_overrides(root: Path, args) -> int:
    station, catalog, events = _load_all(root)
    targets = [_sched_dir(root) / f"{args.week}.json"] if args.week else sorted(
        p for p in _sched_dir(root).glob("????-W??.json"))
    for path in targets:
        if not path.exists():
            print(f"{path.name}: not published"); continue
        doc = json.loads(path.read_text())
        new, applied = g.splice_overrides(doc, catalog, events)
        if not applied:
            continue
        probs = g.check_schedule(new, catalog)
        if probs:
            print("\n".join(f"ERROR {path.name}: {p}" for p in probs)); return 1
        L.validate(new, "schedule", path.name)
        _dump(path, new); print(f"{path.name}: applied overrides {applied} (revision {new['revision']})")
    return 0


def cmd_build(root: Path, args) -> int:
    station, catalog, _ = _load_all(root)
    out = Path(args.out)
    if out.exists():
        if any(out.iterdir()) and not (out / ".nojekyll").exists():
            raise L.DataError(f"{out} exists and is not a previous site build; refusing to delete it")
        shutil.rmtree(out)
    api = out / "api" / "v1"
    web = root / "website"
    if web.exists():
        shutil.copytree(web, out)
    sched = api / "schedules"
    sched.mkdir(parents=True, exist_ok=True)
    weeks = []
    for p in sorted(_sched_dir(root).glob("*.json")):
        shutil.copy(p, sched / p.name)
        if p.name != "fallback.json":
            weeks.append(p.stem)
    _dump(sched / "index.json", {"protocol_version": 1, "weeks": weeks, "fallback": "fallback.json"})
    _dump(api / "station.json", station)
    _dump(api / "catalog.json", {"protocol_version": 1, "catalog_version": L.catalog_version(catalog),
                                 "items": [catalog[k] for k in sorted(catalog)]})
    accepted = [
        {"content_id": m["id"], "title": m["title"], "region": m.get("region", "any"), "revision": m.get("revision", ""),
         "role": f["role"], "name": f["name"], "size": f.get("size"), "sha256": f["sha256"],
         "sha1": f.get("sha1"), "crc32": f.get("crc32")}
        for m in (catalog[k] for k in sorted(catalog)) for f in m.get("files", []) if f["source"] == "user_provided"]
    _dump(api / "accepted-files.json", {"protocol_version": 1, "note": "Hashes of files the user must supply. "
          "reStella View does not distribute or link to these files.", "files": accepted})
    shutil.copytree(root / "protocol" / "schemas", api / "schemas")
    (out / ".nojekyll").write_text("")
    print(f"built {out} ({len(weeks)} weekly schedules)")
    return 0


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(prog="restella")
    ap.add_argument("--root", default=".", help="repository root")
    sub = ap.add_subparsers(dest="cmd", required=True)
    sub.add_parser("validate")
    gp = sub.add_parser("generate")
    gp.add_argument("--week"); gp.add_argument("--ahead", type=int)
    gp.add_argument("--refresh-fallback", action="store_true")
    op = sub.add_parser("apply-overrides"); op.add_argument("--week")
    bp = sub.add_parser("build"); bp.add_argument("--out", default="dist")
    args = ap.parse_args(argv)
    root = Path(args.root).resolve()
    try:
        fn = {"validate": cmd_validate, "generate": cmd_generate,
              "apply-overrides": cmd_overrides, "build": cmd_build}[args.cmd]
        return fn(root, args)
    except (L.DataError, g.ScheduleError) as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
