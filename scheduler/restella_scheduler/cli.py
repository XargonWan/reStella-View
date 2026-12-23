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
from . import plaza as P
from . import textbox as T
from . import variants as V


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


def _sched_dir(root: Path, vid: str | None = None) -> Path:
    base = root / "station" / "schedules"
    return base / vid if vid else base


def _variants(station: dict) -> list[dict]:
    return V.variants_of(station)


def _base_variant(station: dict) -> str | None:
    """The variant whose files are the full, unlocalised timeline (the one that accepts every language)."""
    vs = _variants(station)
    for v in vs:
        if v.get("legacy"):
            return v["id"]
    return vs[0]["id"] if vs else None


def _all_dirs(root: Path, station: dict) -> list[tuple[str | None, Path]]:
    vs = _variants(station)
    return [(v["id"], _sched_dir(root, v["id"])) for v in vs] if vs else [(None, _sched_dir(root))]


def parse_end(doc: dict) -> datetime:
    return L.parse_utc(doc["end"])


def cmd_validate(root: Path, _a) -> int:
    station, catalog, events = _load_all(root)
    seasonal = L.load_seasonal(root)
    y = datetime.now(timezone.utc).year
    g.seasonal_events(seasonal, catalog, datetime(y, 1, 1, tzinfo=timezone.utc), datetime(y + 1, 12, 31, tzinfo=timezone.utc))
    bad = 0
    try:
        plazas = P.check_plazas(root, events, seasonal)
    except L.DataError as exc:
        print(f"ERROR {exc}"); bad += 1; plazas = 0
    # Every greeting, idle line and description must fit the BIOS box that shows it (no paging on the town map).
    for prob in T.problems(station):
        print(f"ERROR station.yml {prob}"); bad += 1
    try:
        for prob in T.airing_problems(P.load_airings(root)):
            print(f"ERROR {prob}"); bad += 1
    except L.DataError as exc:
        print(f"ERROR {exc}"); bad += 1
    try:
        tp = L.load_translation_patches(root, catalog)
    except L.DataError as exc:
        print(f"ERROR {exc}"); bad += 1; tp = None
    if tp:
        patched = {t for x in tp["patches"] for t in x["targets"]}
        ours = sum(1 for u in tp["untranslated"].values() if u.get("status") == "to_translate_ours")
        kept = sum(len(x["bundle"]["files"]) for x in tp["patches"] if x.get("bundle", {}).get("status") == "included")
        print(f"translation patches: {len(tp['patches'])} patch(es) covering {len(patched)} title(s), {kept} patch file(s) "
              f"kept, {len(tp['untranslated']) - ours} title(s) with none found, {ours} to translate (ours)")
    files = 0
    base = _base_variant(station)
    base_docs: dict[str, dict] = {}
    # The base timeline first: the other variants are checked against it.
    for vid, d in sorted(_all_dirs(root, station), key=lambda x: x[0] != base):
        for p in sorted(d.glob("*.json")):
            if p.name == "index.json":
                continue
            files += 1
            doc = json.loads(p.read_text())
            try:
                L.validate(doc, "schedule", f"{vid}/{p.name}")
            except L.DataError as exc:
                print(f"ERROR {exc}"); bad += 1; continue
            for prob in g.check_schedule(doc, catalog):
                print(f"ERROR {vid}/{p.name}: {prob}"); bad += 1
            if vid in ("world", "jp") and station.get("slots") and parse_end(doc) > datetime.now(timezone.utc):
                for prob in g.coverage_problems(doc, catalog, 2 if vid == "world" else 1):
                    print(f"ERROR {vid}/{p.name}: {prob}"); bad += 1
            if vid == base:
                base_docs[p.name] = doc
            elif vid is not None and p.name in base_docs and parse_end(doc) > datetime.now(timezone.utc):
                # A variant is a pure function of the base timeline and the catalog: any drift in a week that is not
                # over yet is a bug, a hand edit, or a catalog change that `generate` has not re-derived.
                want = V.localize(base_docs[p.name], catalog, station, V.variant(station, vid))
                want["revision"] = doc["revision"]
                if want != doc:
                    print(f"ERROR {vid}/{p.name}: differs from the localisation of {base}/{p.name}"); bad += 1
    print(f"validated: {len(catalog)} catalog items, {len(events)} manual events, {len(seasonal)} seasonal rules, "
          f"{plazas} plaza(s), {files} schedule files, {bad} problem(s)")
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


def _localised(station: dict, catalog: dict, base_doc: dict, vid: str) -> dict:
    return V.localize(base_doc, catalog, station, V.variant(station, vid))


def cmd_generate(root: Path, args) -> int:
    station, catalog, events = _load_all(root)
    seasonal = L.load_seasonal(root)
    base = _base_variant(station)
    base_dir = _sched_dir(root, base)
    fb = base_dir / "fallback.json"
    if args.refresh_fallback or not fb.exists():
        _dump(fb, g.generate_fallback(station, catalog)); print(f"wrote {base or ''}/fallback.json")
    for vid, d in _all_dirs(root, station):
        if vid and vid != base and (args.refresh_fallback or not (d / "fallback.json").exists()):
            _dump(d / "fallback.json", _localised(station, catalog, json.loads(fb.read_text()), vid)); print(f"wrote {vid}/fallback.json")
    weeks = set(_weeks(args, station))
    if not args.week:
        # Reconcile every still-active published week, including the current week.
        weeks.update(p.stem for p in base_dir.glob("????-W??.json")
                     if parse_end(json.loads(p.read_text())) > datetime.now(timezone.utc))
    for wk in sorted(weeks):
        path = base_dir / f"{wk}.json"
        if path.exists() and not args.regenerate:
            print(f"{wk}: already published, left untouched")
            doc = json.loads(path.read_text()); warns = []
        else:
            lo, hi = g.week_bounds(wk)
            doc, warns = g.generate_week(station, catalog, events + g.seasonal_events(seasonal, catalog, lo, hi), wk)
            probs = g.check_schedule(doc, catalog)
            L.validate(doc, "schedule", wk)
            if probs:
                print("\n".join(f"ERROR {wk}: {p}" for p in probs)); return 1
            for wmsg in warns:
                print(f"warning {wk}: {wmsg}")
            if path.exists():
                doc["revision"] = json.loads(path.read_text())["revision"] + 1
            _dump(path, doc); print(f"{wk}: published ({len(doc['entries'])} entries, seed {doc['seed'][:12]})")
        # Other variants are derived from the (possibly long published) base week; they are never regenerated.
        for vid, d in _all_dirs(root, station):
            if not vid or vid == base:
                continue
            vdoc = _localised(station, catalog, doc, vid)
            if (d / f"{wk}.json").exists():
                old = json.loads((d / f"{wk}.json").read_text())
                if not args.regenerate and (old["entries"] == vdoc["entries"] and old.get("town") == vdoc.get("town") or parse_end(old) <= datetime.now(timezone.utc)):
                    continue  # unchanged, or a week that is over: kept as it was published
                vdoc["revision"] = old["revision"] + 1  # clients take a higher revision of a file they already have
                probs = g.check_schedule(vdoc, catalog)
                L.validate(vdoc, "schedule", f"{vid}/{wk}")
                if probs:
                    print("\n".join(probs)); return 1
                _dump(d / f"{wk}.json", vdoc)
                print(f"{wk}: {vid} re-derived after a catalog change (revision {vdoc['revision']})")
                continue
            probs = g.check_schedule(vdoc, catalog)
            L.validate(vdoc, "schedule", f"{vid}/{wk}")
            if probs:
                print("\n".join(f"ERROR {vid}/{wk}: {p}" for p in probs)); return 1
            _dump(d / f"{wk}.json", vdoc)
            sub = sum(1 for e in vdoc["entries"] if "localized_from" in e)
            print(f"{wk}: {vid} derived ({sub} entries localised)")
    return 0


def cmd_overrides(root: Path, args) -> int:
    station, catalog, events = _load_all(root)
    base = _base_variant(station)
    based: dict[str, tuple[dict, list[str]]] = {}
    # The base first: another variant is re-derived from the spliced base week (never re-localised from its own,
    # already derived entries, which reshuffled every later programme of the building).
    for vid, d in sorted(_all_dirs(root, station), key=lambda x: x[0] != base):
        targets = [d / f"{args.week}.json"] if args.week else sorted(d.glob("????-W??.json"))
        for path in targets:
            if not path.exists():
                print(f"{path.name}: not published"); continue
            doc = json.loads(path.read_text())
            if vid and vid != base:
                if path.name not in based:
                    continue
                bdoc, applied = based[path.name]
                new = V.localize(bdoc, catalog, station, V.variant(station, vid))
                new["revision"] = doc["revision"] + 1
            else:
                new, applied = g.splice_overrides(doc, catalog, events)
                if not applied:
                    continue
                based[path.name] = (new, applied)
            probs = g.check_schedule(new, catalog)
            if probs:
                print("\n".join(f"ERROR {path.name}: {p}" for p in probs)); return 1
            L.validate(new, "schedule", path.name)
            _dump(path, new); print(f"{vid or ''}/{path.name}: applied overrides {applied} (revision {new['revision']})")
    return 0


def cmd_build(root: Path, args) -> int:
    station, catalog, events = _load_all(root)
    seasonal = L.load_seasonal(root)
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
    index: dict = {"protocol_version": 1}
    vs = _variants(station)
    base = _base_variant(station)
    if vs:
        index["default"] = next((v["id"] for v in vs if v.get("default")), vs[0]["id"])
        index["variants"] = {}
    for vid, d in _all_dirs(root, station):
        weeks = []
        for p in sorted(d.glob("*.json")):
            if vid:
                (sched / vid).mkdir(exist_ok=True)
                shutil.copy(p, sched / vid / p.name)
            if vid is None or vid == base:
                shutil.copy(p, sched / p.name)  # unprefixed paths: clients that predate variants read these
            if p.name != "fallback.json":
                weeks.append(p.stem)
        if vid:
            v = V.variant(station, vid)
            index["variants"][vid] = {"name": v["name"], "languages": v["languages"], "weeks": weeks, "fallback": "fallback.json"}
        if vid is None or vid == base:
            index["weeks"], index["fallback"] = weeks, "fallback.json"
    _dump(sched / "index.json", index)
    weeks = index.get("weeks", [])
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
    # Event Plaza: each referenced plaza file plus its on-air windows, taken from the event entries of the base timeline.
    P.check_plazas(root, events, seasonal)
    base_dir = dict(_all_dirs(root, station)).get(base)
    docs = [json.loads(p.read_text()) for p in sorted(base_dir.glob("*.json")) if p.name not in ("index.json", "fallback.json")]
    years = {int(w[:4]) + k for w in weeks for k in (-1, 0)}
    windows = P.all_windows(docs, events, seasonal, P.load_airings(root), years)
    for w in windows:
        (api / "plaza").mkdir(parents=True, exist_ok=True)
        shutil.copy(P.plaza_path(root, w["id"]), api / "plaza" / f"{w['id']}.xml")
    plaza_index = {"protocol_version": 1, "note": "Event Plaza buildings, reconstructed by reStella (the original "
                   "broadcast data was never recovered). Show one only between its start and end, after checking its "
                   "sha256.", "plazas": windows}
    L.validate(plaza_index, "plaza-index", "plaza/index.json")
    _dump(api / "plaza" / "index.json", plaza_index)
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
    gp.add_argument("--regenerate", action="store_true", help="Rewrite selected published weeks during development")
    op = sub.add_parser("apply-overrides"); op.add_argument("--week")
    bp = sub.add_parser("build"); bp.add_argument("--out", default="dist")
    ip = sub.add_parser("sw-import", help="preview (and with --apply write) override events from an edited SatellaWave XML")
    ip.add_argument("xml"); ip.add_argument("--sidecar", help="default: <xml>.restella.json written by restella-launcher town --xml")
    ip.add_argument("--apply", action="store_true", help="write station/events after confirmation")
    ip.add_argument("--yes", action="store_true", help="confirm without the prompt (after reading a preview)")
    args = ap.parse_args(argv)
    root = Path(args.root).resolve()
    from . import sw_import
    try:
        fn = {"validate": cmd_validate, "generate": cmd_generate,
              "apply-overrides": cmd_overrides, "build": cmd_build, "sw-import": sw_import.main}[args.cmd]
        return fn(root, args)
    except (L.DataError, g.ScheduleError) as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
