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
    return Station(cfg, _now(a), refresh=not a.offline)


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
    st = Station(cfg, _now(a), refresh=True)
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


def _rows(a, cfg: Config, st: Station, count: int, until=None):
    local = _local(cfg, scan=not a.no_scan)
    sd = a.system_dir or cfg.system_dir
    rows = []
    cur = st.current()
    for e in ([cur] if cur else []) + st.upcoming(count, until):
        r = _status(st, cfg, e, local, sd)
        rows.append({**e, **seconds(e, st.now), "on_air": e is cur, "requirements": r})
    return rows


def cmd_schedule(a, cfg: Config) -> int:
    st = _station(a, cfg)
    rows = _rows(a, cfg, st, a.count)
    def text():
        out = [("[offline cache] " if st.offline else "") + ("[fallback schedule]" if st.fallback else "")]
        for r in rows:
            mark = "ON AIR" if r["on_air"] else _local_time(r["start"])
            out.append(f"{mark:<16} {r['title'][:52]:<52} {LABEL.get(r['requirements']['status'], '?')}")
        return "\n".join(out)
    _out(a, {"offline": st.offline, "fallback": st.fallback, "entries": rows}, text())
    return OK if rows else E_NOTHING


def cmd_status(a, cfg: Config) -> int:
    st = _station(a, cfg)
    e = st.find(a.entry)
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
    e = st.find(a.entry)
    if not e:
        return E_NOTHING, {"error": "nothing on air" if a.entry == "now" else "no such entry"}
    sd = a.system_dir or cfg.system_dir
    r = _status(st, cfg, e, _local(cfg, not a.no_scan), sd)
    info = {"entry_id": e["id"], "content_id": e["content_id"], "title": e["title"], "start": e["start"], "end": e["end"],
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
        cur = next((r for r in rows if r["on_air"]), None)
        out.append("")
        if cur:
            out.append(f"ON AIR   {cur['title']}   ends in {max(cur['ends_in'], 0) // 60} min   [{LABEL.get(cur['requirements']['status'])}]")
        else:
            out.append("ON AIR   (nothing)")
        nxt = [r for r in rows if not r["on_air"]]
        if nxt:
            s = max(nxt[0]["starts_in"], 0)
            out.append(f"NEXT     {nxt[0]['title']}   in {s // 3600:02d}:{s % 3600 // 60:02d}:{s % 60:02d}")
        out.append("")
        for r in nxt:
            out.append(f"  {_local_time(r['start']):<16} {r['title'][:50]:<50} {LABEL.get(r['requirements']['status'], '?')}")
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
    common.add_argument("--system-dir"); common.add_argument("--core")
    sub = ap.add_subparsers(dest="cmd", required=True)
    c = sub.add_parser("config", parents=[common], help="show/set configuration")
    c.add_argument("--base-url"); c.add_argument("--rom-dir", action="append"); c.add_argument("--frontend", help='e.g. "flatpak run org.libretro.RetroArch"')
    c.set_defaults(fn=cmd_config)
    s = sub.add_parser("gui", parents=[common], help="graphical launcher (default when started without arguments)"); s.add_argument("--auto-close", type=int, help=argparse.SUPPRESS); s.set_defaults(fn=cmd_gui)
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
    try:
        return a.fn(a, cfg)
    except DataUnavailable as exc:
        print(f"data unavailable: {exc}", file=sys.stderr); return E_DATA


if __name__ == "__main__":
    sys.exit(main())
