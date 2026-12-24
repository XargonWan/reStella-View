"""restella-launcher command line.

Designed for humans *and* for other frontends (RetroXR, RetroDECK, scripts):
every command accepts --json and uses stable exit codes. `prepare` resolves
everything a frontend needs and does NOT start anything; `launch` does.

Exit codes: 0 ok | 2 usage/config | 3 content not ready | 4 data unavailable | 5 nothing on air
"""
from __future__ import annotations

import argparse
import json
import os
import shlex
import subprocess
import sys
import time
from datetime import datetime, timezone

from . import __version__
from .config import Config, cache_dir, config_dir
from .data import DataUnavailable, FMT, Station, parse_utc
from .resolve import READY, materialize, requirements, seconds
from .scan import Index

OK, E_USAGE, E_NOT_READY, E_DATA, E_NOTHING = 0, 2, 3, 4, 5
LABEL = {"ready": "Ready", "missing_rom": "Missing ROM", "missing_bios": "Missing BIOS", "download_required": "Download required",
         "unsupported_content": "Unsupported content"}


def _now(a) -> datetime:
    return parse_utc(a.now) if getattr(a, "now", None) else datetime.now(timezone.utc)


def _out(a, obj, text: str) -> None:
    print(json.dumps(obj, indent=2, ensure_ascii=False) if a.json else text)


def _station(a, cfg: Config) -> Station:
    return Station(cfg, _now(a), refresh=not a.offline, variant=getattr(a, "variant", None))


def _status(st: Station, cfg: Config, entry: dict, local: dict, system_dir: str) -> dict:
    m = st.catalog.get(entry["content_id"])
    if m is None:
        return {"status": "unsupported_content", "missing": [], "files": []}
    return requirements(m, local, cfg, system_dir)


def _local(cfg: Config, scan: bool = True) -> dict:
    idx = Index()
    if scan and cfg.rom_dirs:
        idx.scan(cfg.rom_dirs)
    return idx.lookup()


def _local_time(iso: str) -> str:
    return parse_utc(iso).astimezone().strftime("%a %d %b %H:%M")


# ---------- commands ----------
def cmd_config(a, cfg: Config) -> int:
    changed = False
    for attr, val in (("base_url", a.base_url), ("system_dir", a.system_dir), ("core_path", a.core)):
        if val:
            setattr(cfg, attr, val); changed = True
    if a.rom_dir:
        cfg.rom_dirs = list(dict.fromkeys(cfg.rom_dirs + [os.path.abspath(d) for d in a.rom_dir])); changed = True
    if a.frontend:
        cfg.frontend_command = shlex.split(a.frontend); changed = True
    if changed:
        cfg.save()
    d = {k: getattr(cfg, k) for k in cfg.__dataclass_fields__}
    d["config_file"] = str(config_dir() / "config.json")
    _out(a, d, "\n".join(f"{k}: {v}" for k, v in d.items()))
    return OK


def cmd_update(a, cfg: Config) -> int:
    st = Station(cfg, _now(a), refresh=True, variant=getattr(a, "variant", None))
    _out(a, {"entries": len(st.entries), "offline": st.offline, "fallback": st.fallback},
         f"{len(st.entries)} schedule entries loaded" + (" (offline cache)" if st.offline else "") + (" [fallback schedule]" if st.fallback else ""))
    return OK


def cmd_scan(a, cfg: Config) -> int:
    dirs = [os.path.abspath(d) for d in (a.dirs or cfg.rom_dirs)]
    if not dirs:
        print("no directories: pass them or run `config --rom-dir DIR`", file=sys.stderr); return E_USAGE
    stats = Index().scan(dirs)
    _out(a, stats, f"scanned {stats['files']} files ({stats['hashed']} hashed, {stats['cached']} from cache). Local only; nothing was uploaded.")
    return OK


def english_credit(m: dict | None) -> str:
    """Short line naming where a translation's English comes from (manifest translation_origin), '' if unknown."""
    o = (m or {}).get("translation_origin") or {}
    return {"restella": "English: reStella View machine translation (AI, unreviewed)",
            "third_party": f"English: patch by {o.get('credits', '')}",
            "third_party_derived": f"English: patch by {o.get('credits', '')}, adapted by reStella View",
            "already_english": "English: original release"}.get(o.get("origin"), "")


def _rows(a, cfg: Config, st: Station, count: int, until=None):
    local = _local(cfg, scan=not a.no_scan)
    sd = a.system_dir or cfg.system_dir
    rows = []
    curs = st.currents()
    for e in curs + st.upcoming(count, until):
        r = _status(st, cfg, e, local, sd)
        rows.append({**e, "slot": st.slot_of(e), **seconds(e, st.now), "on_air": any(e is c for c in curs), "requirements": r,
                     "english": english_credit(st.catalog.get(e["content_id"]))})
    return rows


def cmd_schedule(a, cfg: Config) -> int:
    st = _station(a, cfg)
    rows = _rows(a, cfg, st, a.count)
    def text():
        out = [("[offline cache] " if st.offline else "") + ("[fallback schedule] " if st.fallback else "")
               + (f"[schedule: {st.variant} ({st.variant_reason})]" if st.variant else "")]
        for r in rows:
            mark = "ON AIR" if r["on_air"] else _local_time(r["start"])
            out.append(f"{mark:<16} {r['slot'][:10]:<10} {r['title'][:44]:<44} {LABEL.get(r['requirements']['status'], '?')}")
        return "\n".join(out)
    _out(a, {"offline": st.offline, "fallback": st.fallback, "variant": st.variant, "variant_reason": st.variant_reason, "entries": rows}, text())
    return OK if rows else E_NOTHING


def cmd_status(a, cfg: Config) -> int:
    st = _station(a, cfg)
    e = st.find(a.entry, getattr(a, "slot", None))
    if not e:
        print("no such entry", file=sys.stderr); return E_NOTHING
    r = _status(st, cfg, e, _local(cfg, not a.no_scan), a.system_dir or cfg.system_dir)
    lines = [f"{e['title']}: {LABEL.get(r['status'])}"]
    for m in r["missing"]:
        if m["kind"] == "rom":
            lines.append(f"  need ROM: {m['title']} | region {m['region']} | rev {m['revision']} | SHA-256 {m['sha256']} | SHA-1 {m['sha1']} | CRC32 {m['crc32']}")
        elif m["kind"] == "bios":
            lines.append(f"  need BIOS: {m['name']} ({m.get('region')}) in the frontend system directory")
    _out(a, {"entry": e, **r}, "\n".join(lines))
    return OK if r["status"] == READY else E_NOT_READY


def _prepare(a, cfg: Config, st: Station) -> tuple[int, dict]:
    e = st.find(a.entry, getattr(a, "slot", None))
    if not e:
        return E_NOTHING, {"error": "nothing on air" if a.entry == "now" else "no such entry"}
    sd = a.system_dir or cfg.system_dir
    r = _status(st, cfg, e, _local(cfg, not a.no_scan), sd)
    info = {"entry_id": e["id"], "slot": st.slot_of(e), "content_id": e["content_id"], "title": e["title"], "start": e["start"], "end": e["end"],
            **seconds(e, st.now), "status": r["status"], "missing": r["missing"]}
    if r["status"] != READY:
        return E_NOT_READY, info
    m = st.catalog[e["content_id"]]
    content = materialize(r["files"][0])
    core = a.core or cfg.core_path
    info.update({"core_id": m["core"]["id"], "core_path": core or None, "content_path": str(content),
                 "system_dir": sd or None, "bios": (m.get("bios_required") or {}).get("name"), "load_mode": m["load_mode"],
                 "region": m.get("region"), "offline": st.offline})
    return OK, info


def cmd_prepare(a, cfg: Config) -> int:
    code, info = _prepare(a, cfg, _station(a, cfg))
    _out(a, info, json.dumps(info, indent=2, ensure_ascii=False))
    return code


def _command(a, cfg: Config, info: dict) -> list[str]:
    core = info.get("core_path")
    if not core:
        raise ValueError("no core configured: use --core or `config --core PATH`")
    cmd = [*cfg.frontend_command, *cfg.frontend_args, "-L", core]
    if info.get("system_dir"):
        # RetroArch reads `system_directory` from an appended config file.
        cfgfile = cache_dir() / "retroarch-append.cfg"
        cfgfile.parent.mkdir(parents=True, exist_ok=True)
        cfgfile.write_text(f'system_directory = "{info["system_dir"]}"\n')
        cmd += ["--appendconfig", str(cfgfile)]
    return cmd + [info["content_path"]]


def cmd_launch(a, cfg: Config) -> int:
    code, info = _prepare(a, cfg, _station(a, cfg))
    if code != OK:
        _out(a, info, f"cannot launch: {info.get('error') or LABEL.get(info.get('status'))}")
        return code
    try:
        cmd = _command(a, cfg, info)
    except ValueError as exc:
        print(exc, file=sys.stderr); return E_USAGE
    if a.dry_run:
        _out(a, {**info, "command": cmd}, shlex.join(cmd)); return OK
    print(f"Starting: {info['title']}")
    return subprocess.call(cmd)


def cmd_watch(a, cfg: Config) -> int:
    launched: set[str] = set()
    while True:
        try:
            st = _station(a, cfg)
            rows = _rows(a, cfg, st, 8)
        except DataUnavailable as exc:
            print(exc, file=sys.stderr); return E_DATA
        out = ["\x1b[2J\x1b[H" if not a.once else "", "\x1b[1;33m*  reStella View  -  One station. One sky. One community.\x1b[0m"]
        if st.offline or st.fallback:
            out.append("   " + ("(offline cache) " if st.offline else "") + ("[fallback schedule]" if st.fallback else ""))
        on_air = [r for r in rows if r["on_air"]]
        cur = on_air[0] if on_air else None
        out.append("")
        for r in on_air or [None]:
            if r:
                out.append(f"ON AIR   [{r['slot']}] {r['title']}   ends in {max(r['ends_in'], 0) // 60} min   [{LABEL.get(r['requirements']['status'])}]")
            else:
                out.append("ON AIR   (nothing)")
        nxt = [r for r in rows if not r["on_air"]]
        if nxt:
            s = max(nxt[0]["starts_in"], 0)
            out.append(f"NEXT     {nxt[0]['title']}   in {s // 3600:02d}:{s % 3600 // 60:02d}:{s % 60:02d}")
        out.append("")
        for r in nxt:
            out.append(f"  {_local_time(r['start']):<16} {r['slot'][:10]:<10} {r['title'][:40]:<40} {LABEL.get(r['requirements']['status'], '?')}")
        for r in rows:
            for m in r["requirements"]["missing"]:
                if m["kind"] == "rom" and r["on_air"]:
                    out.append(f"\nMissing for the current show: {m['title']} (region {m['region']}, rev {m['revision']}) SHA-256 {m['sha256']}")
        print("\n".join(out))
        if a.once:
            return OK
        if a.launch and cur and cur["id"] not in launched and cur["requirements"]["status"] == READY:
            launched.add(cur["id"])
            a.entry, a.dry_run = "now", False
            cmd_launch(a, cfg)
        try:
            time.sleep(a.interval)
        except KeyboardInterrupt:
            return OK


def cmd_town(a, cfg: Config) -> int:
    """Export the BS-X broadcast (BSX*.bin) and prepare BS-X BIOS content so the town shows what is on air."""
    import shutil
    from datetime import datetime as _dt
    from . import bsx_export, satellawave, town
    st = _station(a, cfg)
    sd = a.system_dir or cfg.system_dir
    bios = os.path.join(sd, "BS-X.bin") if sd else ""
    if not os.path.isfile(bios):
        print("BS-X.bin not found in the system directory (use --system-dir / config).", file=sys.stderr); return E_NOT_READY
    rows = _rows(a, cfg, st, 80)
    tz = _dt.now().astimezone().tzinfo
    pl_tz, pl_lang = (town.JST, "ja") if st.variant == "jp" else (tz, a.lang)
    channels = town.build(st.station, st.catalog, rows, a.lang, tz=tz, town_state=st.current_town(), variant=st.variant,
                          plaza=(st.plaza_on_air() or {}).get("xml"),
                          plaza_message=town.plaza_line(st.plazas, st.now, pl_lang, pl_tz))
    out = os.path.abspath(a.out) if a.out else str(cache_dir() / "town")
    shutil.rmtree(out, ignore_errors=True)
    os.makedirs(out)
    try:
        written = bsx_export.export(channels, __import__("pathlib").Path(out))
    except bsx_export.ExportError as exc:
        print(f"export failed: {exc}", file=sys.stderr); return E_NOT_READY
    content = os.path.join(out, "BS-X Town.sfc")
    data = open(bios, "rb").read()                       # BIOS as content: the core boots the BS-X town
    from . import bios_patch
    if bios_patch.translation_on(cfg.bios_translation, st.variant) and bios_patch.translation_for(bios_patch._sha(data)):
        data, tr, err = bios_patch.translate(data, str(cache_dir()))   # in memory; never the user's file
        if err:
            print(f"English BIOS not applied ({err}): booting your Japanese BIOS as it is", file=sys.stderr)
        else:
            print(f"English BIOS: {tr['name']}, {tr['credit']}", file=sys.stderr)
    if cfg.bios_patches:                                 # in-memory text fixes; the user's BS-X.bin is never written
        data, _ = bios_patch.apply(data)
    open(content, "wb").write(data)
    if a.xml:
        open(a.xml, "w", encoding="utf-8").write(satellawave.to_xml(channels))
        # Local only (holds private paths): lets `restella sw-import` map the edited XML back to the schedule.
        now = _dt.now().astimezone()
        side = satellawave.build_sidecar(channels, rows, st.station, st.variant, int(now.utcoffset().total_seconds() // 60),
                                         now.astimezone(__import__("datetime").timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"))
        open(a.xml + ".restella.json", "w", encoding="utf-8").write(json.dumps(side, indent=2, ensure_ascii=False) + "\n")
    folders = {f.name: [x.name for x in f.files] for ch in channels if hasattr(ch, "folders") for f in ch.folders}
    info = {"content_path": content, "sat_dir": out, "system_dir": sd, "core_path": a.core or cfg.core_path or None,
            "files_written": len(written), "folders": folders, "xml": a.xml,
            "sidecar": a.xml + ".restella.json" if a.xml else None}
    if a.launch:
        cmd = _command(a, cfg, info)
        if a.dry_run:
            _out(a, {**info, "command": cmd}, shlex.join(cmd)); return OK
        print("Entering the BS-X town...")
        return subprocess.call(cmd)
    _out(a, info, json.dumps(info, indent=2, ensure_ascii=False))
    return OK


def cmd_gui(a, cfg: Config) -> int:
    try:
        from . import gui
    except ImportError:                                   # Python built without Tk
        print("Tk is not available in this Python; falling back to the text screen (try: python3 -m tkinter).", file=sys.stderr)
        a.once, a.launch, a.interval = False, True, 1.0
        return cmd_watch(a, cfg)
    return gui.run(cfg, a.now, getattr(a, "auto_close", None))


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(prog="restella-launcher", description=__doc__.split("\n\n")[0])
    ap.add_argument("--version", action="version", version=__version__)
    common = argparse.ArgumentParser(add_help=False)
    common.add_argument("--json", action="store_true", help="machine readable output")
    common.add_argument("--offline", action="store_true", help="do not touch the network, use cached data")
    common.add_argument("--no-scan", action="store_true", help="reuse the last scan instead of rescanning")
    common.add_argument("--now", help=argparse.SUPPRESS)
    common.add_argument("--system-dir"); common.add_argument("--core"); common.add_argument("--variant", choices=["auto", "world", "jp"], help="schedule variant (default: from the config; auto = Japan if language or BIOS is Japanese)"); common.add_argument("--slot", help="building/slot id for now/next")
    common.add_argument("--climate", choices=["auto", "northern", "southern", "tropical"], help="town seasons for the World schedule (default: config/RESTELLA_CLIMATE; auto = from the OS timezone, decided locally)")
    sub = ap.add_subparsers(dest="cmd", required=True)
    c = sub.add_parser("config", parents=[common], help="show/set configuration")
    c.add_argument("--base-url"); c.add_argument("--rom-dir", action="append"); c.add_argument("--frontend", help='e.g. "flatpak run org.libretro.RetroArch"')
    c.set_defaults(fn=cmd_config)
    s = sub.add_parser("gui", parents=[common], help="graphical launcher (default when started without arguments)"); s.add_argument("--auto-close", type=int, help=argparse.SUPPRESS); s.set_defaults(fn=cmd_gui)
    s = sub.add_parser("town", parents=[common], help="export the BS-X broadcast (BSX*.bin) and optionally enter the BS-X town")
    s.add_argument("--out"); s.add_argument("--xml", help="also write a SatellaWave repository XML"); s.add_argument("--lang", default="en")
    s.add_argument("--launch", action="store_true"); s.add_argument("--dry-run", action="store_true"); s.set_defaults(fn=cmd_town)
    sub.add_parser("update", parents=[common], help="download schedule and catalog").set_defaults(fn=cmd_update)
    s = sub.add_parser("scan", parents=[common], help="scan local folders (offline)"); s.add_argument("dirs", nargs="*"); s.set_defaults(fn=cmd_scan)
    s = sub.add_parser("schedule", parents=[common], help="what is on air and what is next"); s.add_argument("-n", "--count", type=int, default=12); s.set_defaults(fn=cmd_schedule)
    s = sub.add_parser("status", parents=[common], help="requirements for an entry"); s.add_argument("entry", nargs="?", default="now"); s.set_defaults(fn=cmd_status)
    s = sub.add_parser("prepare", parents=[common], help="resolve content for a frontend (JSON), launches nothing"); s.add_argument("entry", nargs="?", default="now"); s.set_defaults(fn=cmd_prepare)
    s = sub.add_parser("launch", parents=[common], help="start the Libretro frontend"); s.add_argument("entry", nargs="?", default="now"); s.add_argument("--dry-run", action="store_true"); s.set_defaults(fn=cmd_launch)
    s = sub.add_parser("watch", parents=[common], help="live schedule screen"); s.add_argument("--once", action="store_true"); s.add_argument("--launch", action="store_true", help="auto-start ready shows")
    s.add_argument("--interval", type=float, default=1.0); s.set_defaults(fn=cmd_watch)
    if argv is None and len(sys.argv) == 1:
        argv = ["gui"]                                    # double-click / plain run opens the window
    a = ap.parse_args(argv)
    cfg = Config.load()
    if getattr(a, "climate", None):
        cfg.climate = a.climate
    try:
        return a.fn(a, cfg)
    except DataUnavailable as exc:
        print(f"data unavailable: {exc}", file=sys.stderr); return E_DATA


if __name__ == "__main__":
    sys.exit(main())
