import hashlib
import json
import zipfile
from datetime import datetime, timedelta, timezone
from pathlib import Path

import pytest
from restella_launcher import cli
from restella_launcher.scan import normalize

NOW = datetime(2026, 12, 21, 10, 15, tzinfo=timezone.utc)
FMT = "%Y-%m-%dT%H:%M:%SZ"


@pytest.fixture
def env(tmp_path, monkeypatch):
    rom = b"\x01" * 1024 * 8
    sha = hashlib.sha256(rom).hexdigest()
    api = tmp_path / "api"; (api / "schedules").mkdir(parents=True)
    man = {"protocol_version": 1, "id": "show_a", "title": "Show A", "category": "satellaview_original", "duration_minutes": 30,
           "region": "NTSC-J", "revision": "1", "core": {"id": "snes9x"}, "load_mode": "bsx_rom",
           "bios_required": {"name": "BS-X.bin"}, "license": "user-owned", "provenance": "x",
           "files": [{"role": "rom", "name": "a.sfc", "sha256": sha, "sha1": "0" * 40, "crc32": "00000000", "size": len(rom), "source": "user_provided"}]}
    unsupported = {**man, "id": "interlude", "title": "Interlude", "load_mode": "placeholder", "files": [], "bios_required": None}
    unsupported.pop("bios_required")
    (api / "catalog.json").write_text(json.dumps({"items": [man, unsupported]}))
    start = NOW - timedelta(minutes=15)
    ent = [{"id": "e1", "start": start.strftime(FMT), "end": (start + timedelta(minutes=30)).strftime(FMT), "content_id": "show_a", "title": "Show A", "category": "x", "source": "auto"},
           {"id": "e2", "start": (start + timedelta(minutes=30)).strftime(FMT), "end": (start + timedelta(minutes=35)).strftime(FMT), "content_id": "interlude", "title": "Interlude", "category": "x", "source": "filler"}]
    (api / "schedules" / "2026-W52.json").write_text(json.dumps({"entries": ent}))
    roms, system = tmp_path / "roms", tmp_path / "system"; roms.mkdir(); system.mkdir()
    monkeypatch.setenv("RESTELLA_BASE_URL", str(api))
    monkeypatch.setenv("RESTELLA_CONFIG_DIR", str(tmp_path / "cfg"))
    monkeypatch.setenv("RESTELLA_CACHE_DIR", str(tmp_path / "cache"))
    monkeypatch.setenv("RESTELLA_ROM_DIRS", str(roms))
    monkeypatch.setenv("RESTELLA_SYSTEM_DIR", str(system))
    monkeypatch.setenv("RESTELLA_CORE", "/cores/snes9x_libretro.so")
    return {"rom": rom, "roms": roms, "system": system, "tmp": tmp_path}


def run(capsys, *args):
    code = cli.main([*args, "--now", NOW.strftime(FMT)])
    return code, capsys.readouterr().out


def test_missing_rom_reports_hashes_not_sources(env, capsys):
    code, out = run(capsys, "status", "now", "--json")
    d = json.loads(out)
    assert code == cli.E_NOT_READY and d["status"] == "missing_rom"
    m = d["missing"][0]
    assert m["sha256"] and m["region"] == "NTSC-J" and m["revision"] == "1" and "url" not in json.dumps(d)


def test_missing_bios_then_ready(env, capsys):
    (env["roms"] / "renamed anything.sfc").write_bytes(env["rom"])       # name independent
    code, out = run(capsys, "status", "now", "--json")
    assert json.loads(out)["status"] == "missing_bios" and code == cli.E_NOT_READY
    (env["system"] / "BS-X.bin").write_bytes(b"bios")
    code, out = run(capsys, "status", "now", "--json")
    assert code == 0 and json.loads(out)["status"] == "ready"


def test_zip_and_copier_header(env, capsys):
    (env["system"] / "BS-X.bin").write_bytes(b"bios")
    with zipfile.ZipFile(env["roms"] / "x.zip", "w") as z:
        z.writestr("whatever.smc", b"\x00" * 512 + env["rom"])          # headered dump
    code, out = run(capsys, "prepare", "now")
    d = json.loads(out)
    assert code == 0 and d["status"] == "ready"
    assert Path(d["content_path"]).read_bytes() == b"\x00" * 512 + env["rom"]   # original bytes, extracted to cache
    assert str(env["tmp"] / "cache") in d["content_path"]
    assert d["core_id"] == "snes9x" and d["system_dir"] == str(env["system"]) and 0 < d["ends_in"] <= 900


def test_launch_dry_run_command(env, capsys):
    (env["system"] / "BS-X.bin").write_bytes(b"bios"); (env["roms"] / "a.sfc").write_bytes(env["rom"])
    code, out = run(capsys, "launch", "now", "--dry-run", "--json")
    cmd = json.loads(out)["command"]
    assert code == 0 and cmd[0] == "retroarch" and cmd[1:3] == ["-L", "/cores/snes9x_libretro.so"] and "--appendconfig" in cmd
    assert cmd[-1] == str(env["roms"] / "a.sfc")


def test_schedule_and_exit_codes(env, capsys):
    code, out = run(capsys, "schedule", "--json")
    d = json.loads(out)
    assert code == 0 and d["entries"][0]["on_air"] and d["entries"][1]["requirements"]["status"] == "unsupported_content"
    code, _ = run(capsys, "prepare", "interlude")
    assert code == cli.E_NOT_READY
    code, _ = run(capsys, "prepare", "nope")
    assert code == cli.E_NOTHING


def test_offline_uses_cache(env, capsys, monkeypatch):
    assert run(capsys, "update")[0] == 0
    monkeypatch.setenv("RESTELLA_BASE_URL", str(env["tmp"] / "gone"))
    code, out = run(capsys, "update", "--json")
    assert code == 0 and json.loads(out)["offline"] is True


def test_normalize_header():
    assert normalize(b"h" * 512 + b"d" * 1024) == b"d" * 1024
    assert normalize(b"d" * 1024) == b"d" * 1024


def test_unsafe_zip_member_name(tmp_path, monkeypatch):
    from restella_launcher.resolve import materialize
    monkeypatch.setenv("RESTELLA_CACHE_DIR", str(tmp_path / "c"))
    z = tmp_path / "e.zip"
    with zipfile.ZipFile(z, "w") as f:
        f.writestr("../../evil.sfc", b"x" * 1024)
    out = materialize({"path": str(z), "member": "../../evil.sfc", "sha256": "ab" * 32})
    assert out.parent == tmp_path / "c" / "content" / ("ab" * 32)


def test_watch_launch_starts_ready_show_once(env, capsys, monkeypatch):
    (env["system"] / "BS-X.bin").write_bytes(b"bios"); (env["roms"] / "a.sfc").write_bytes(env["rom"])
    monkeypatch.setenv("RESTELLA_FRONTEND", "true")           # stand-in frontend: exits 0 immediately
    calls = []
    real_sleep = cli.time.sleep
    def fake_sleep(_):
        calls.append(1)
        if len(calls) >= 2:
            raise KeyboardInterrupt
    monkeypatch.setattr(cli.time, "sleep", fake_sleep)
    seen = []
    real_call = cli.subprocess.call
    monkeypatch.setattr(cli.subprocess, "call", lambda cmd: seen.append(cmd) or real_call(cmd))
    code = cli.main(["watch", "--launch", "--now", NOW.strftime(FMT)])
    assert code == 0 and len(seen) == 1 and seen[0][0] == "true" and seen[0][-1] == str(env["roms"] / "a.sfc")


def _tk_or_skip():
    tk = pytest.importorskip("tkinter")
    try:
        root = tk.Tk()
    except tk.TclError:
        pytest.skip("no display")
    return root


def test_gui_populates_and_launches(env, monkeypatch):
    import time
    from restella_launcher import gui
    from restella_launcher.config import Config
    (env["system"] / "BS-X.bin").write_bytes(b"bios"); (env["roms"] / "a.sfc").write_bytes(env["rom"])
    root = _tk_or_skip()
    cfg = Config.load(); cfg.frontend_command = ["true"]
    app = gui.App(root, cfg, NOW.strftime(FMT))
    deadline = time.time() + 10
    while not app.rows and time.time() < deadline:
        root.update(); time.sleep(0.05)
    assert [r["id"] for r in app.rows] == ["e1", "e2"]
    assert app.btn_launch.instate(["!disabled"])
    assert "Show A" in app.now_title.cget("text")
    app.launch("now")
    deadline = time.time() + 10
    while "exited" not in app.status.cget("text") and time.time() < deadline:
        root.update(); time.sleep(0.05)
    assert "Frontend exited (0)" in app.status.cget("text")
    root.destroy()


def test_gui_requirement_text_has_hashes_only(env):
    from restella_launcher.gui import requirement_text
    row = {"title": "T", "requirements": {"status": "missing_rom", "files": [], "missing": [
        {"kind": "rom", "title": "T", "region": "NTSC-J", "revision": "1", "sha256": "a" * 64, "sha1": "b" * 40, "crc32": "c" * 8}]}}
    t = requirement_text(row)
    assert "a" * 64 in t and "http" not in t
