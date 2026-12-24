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
    pytest.importorskip("tkinter")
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
    pytest.importorskip("tkinter")
    from restella_launcher.gui import requirement_text
    row = {"title": "T", "requirements": {"status": "missing_rom", "files": [], "missing": [
        {"kind": "rom", "title": "T", "region": "NTSC-J", "revision": "1", "sha256": "a" * 64, "sha1": "b" * 40, "crc32": "c" * 8}]}}
    t = requirement_text(row)
    assert "a" * 64 in t and "http" not in t
    assert "English: patch by K" in requirement_text({**row, "english": "English: patch by K"})


def test_english_credit_names_the_translation_origin():
    from restella_launcher.cli import english_credit
    assert "machine translation" in english_credit({"translation_origin": {"origin": "restella", "credits": "reStella View"}})
    assert english_credit({"translation_origin": {"origin": "third_party", "credits": "Krokodyl"}}) == "English: patch by Krokodyl"
    assert "adapted by reStella" in english_credit({"translation_origin": {"origin": "third_party_derived", "credits": "Gan"}})
    assert english_credit({}) == english_credit(None) == ""


# ---------- BS-X export / SatellaWave ----------
import re
from restella_launcher import bsx_export as bx, satellawave, dialogue, town

BROADCAST_RE = re.compile(r"^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$")


def _bs_rom(size=0x100000):
    """Synthetic 'BS content' image with a valid-looking header at 0x7FB0 (LoROM)."""
    b = bytearray(size)
    h = 0x7FB0
    b[h + 0x2A] = 0x33
    b[h + 0x2C], b[h + 0x2E] = 0x12, 0xED
    b[h + 0x2D], b[h + 0x2F] = 0x34, 0xCB
    b[h + 0x20] = 0x0F            # size bit field -> 4 * 128 KiB = 0x80000
    return bytes(b)


def test_next_lci_matches_satellawave_sequence_and_avoids_map_lci():
    used = set(); seq = []
    for _ in range(40):
        v = bx.next_lci(used); used.add(v); seq.append(v)
    assert seq[:3] == [0x0120, 0x0125, 0x0126] and 0x0124 not in seq and len(set(seq)) == 40


def test_save_channel_file_layout(tmp_path):
    data = bytes(range(256)) * 200            # 51200 bytes -> 2 fragments
    files = bx.save_channel_file(data, 0x0127, tmp_path)
    assert [f.name for f in files] == ["BSX0127-0.bin", "BSX0127-1.bin"]
    f0, f1 = (f.read_bytes() for f in files)
    assert f0[:10] == bytes([0, 0, 0x00, 0x80, 0x05, 1, 2, 0, 0, 0]) and len(f0) == 10 + 32768
    n = len(data) - 32768
    assert f1[:10] == bytes([0, 1, (n + 5) >> 16, ((n + 5) >> 8) & 0xFF, (n + 5) & 0xFF, 1, 2, 0, 0x80, 0]) and f1[10:] == data[32768:]


def test_export_writes_map_message_town_directory(tmp_path):
    rom = tmp_path / "p.sfc"; rom.write_bytes(_bs_rom())
    used = set()
    lci = lambda: (lambda v: (used.add(v), v)[1])(bx.next_lci(used))  # noqa: E731
    f = bx.File(0x0103, 0x0000, "Prog", lci(), file_id=0, desc="Now on air: Prog!", path=str(rom), month=12, day=19, start=(10, 30), end=(11, 0))
    d = bx.Directory(0x0101, 0x0006, "Directory", lci(), folders=[bx.Folder("Broadcast Station", "Hi!", id=2, files=[f])])
    chans = [bx.Message(0x0101, 0x0004, "Welcome", lci(), text="Welcome!"), bx.Town(0x0101, 0x0005, "Town", lci()), d,
             bx.Channel(0x0101, 0x0008, "Time", 0), bx.Channel(0x0102, 0x0030, "TimeG", 0)]
    out = tmp_path / "sat"
    paths = bx.export(chans, out)
    names = {p.name for p in paths}
    assert "BSX0124-0.bin" in names and f"BSX{chans[0].lci:04X}-0.bin" in names and f"BSX{d.lci:04X}-0.bin" in names
    # message: header(10) + "Welcome!\0"
    assert (out / f"BSX{chans[0].lci:04X}-0.bin").read_bytes()[10:] == b"Welcome!\x00"
    # data file is size-limited by the BS header (0x80000) and its header made flash friendly
    data = b"".join((out / f"BSX{f.lci:04X}-{i}.bin").read_bytes()[10:] for i in range(16))
    assert len(data) == 0x80000 and data[0x7FD0:0x7FD4] == b"\xff\xff\xff\xff"
    # directory: id, 1 folder, ...
    dirfile = (out / f"BSX{d.lci:04X}-0.bin").read_bytes()[10:]
    assert dirfile[:5] == bytes([0, 1, 0, 0, 0]) and dirfile[5:7] == bytes([0, 1]) and dirfile[7:24] == b"Broadcast Station"
    # channel map: size prefix, 'SF', service count 3 (0101, 0103, 0102)
    m = (out / "BSX0124-0.bin").read_bytes()
    assert m[5:7] == b"SF" and m[11] == 3 and ((m[2] << 16) | (m[3] << 8) | m[4]) == len(m) - 5
    assert sum(m[5:12]) & 0xFF == m[12]


def _pack_dump() -> bytes:
    """1 MiB Memory Pack dump: block i filled with 0x10 + i, a HiROM BS header in block 0 allocating blocks 0, 1, 2, 7
    (the shape of Tamori no Picross 8-13 sharing the pack with another programme). Same bytes as Go packDump()."""
    d = bytearray(b"".join(bytes([0x10 + i]) * 0x20000 for i in range(8)))
    h = 0xFFB0
    d[h + 0x20:h + 0x24] = b"\x87\x00\x00\x00"
    d[h + 0x2A] = 0x33
    d[h + 0x2C:h + 0x30] = b"\x34\x12\xcb\xed"
    return bytes(d)


PACK_DUMP_EXPORT_SHA256 = "568ec7c7d45412a10ed5efa29d1b6a53774845803379792bc84d7a97d90ba6f5"  # also Go


def test_export_gathers_the_blocks_of_a_pack_dump(tmp_path):
    rom = tmp_path / "dump.sfc"; rom.write_bytes(_pack_dump())
    f = bx.File(0x0103, 0x0100, "Picross", 0x0123, path=str(rom), dest=bx.destination(0x100000))
    d = bx.Directory(0x0101, 0x0006, "D", 0x0122, folders=[bx.Folder("F", "m", files=[f])])
    out = tmp_path / "o"
    bx.export([d], out)
    data = b"".join((out / f"BSX0123-{i}.bin").read_bytes()[10:] for i in range(16))
    assert not (out / "BSX0123-16.bin").exists() and len(data) == 0x80000
    assert [data[i * 0x20000 + 0x100] for i in range(4)] == [0x10, 0x11, 0x12, 0x17], "block 3 must be pack block 7"
    assert data[0xFFD0:0xFFD4] == b"\xff\xff\xff\xff"
    assert hashlib.sha256(data).hexdigest() == PACK_DUMP_EXPORT_SHA256


def test_program_blocks_keeps_contiguous_and_extracted_files():
    d = bytearray(_pack_dump())
    assert bx.program_blocks(bytes(d), 0xFFB0) is not None
    d[0xFFD0] = 0x0F                                  # contiguous: the linear read already is the program
    assert bx.program_blocks(bytes(d), 0xFFB0) is None
    d[0xFFD0] = 0xF0                                  # extracted file keeping its old pack position
    assert bx.program_blocks(bytes(d), 0xFFB0) is None
    assert bx.program_blocks(_pack_dump()[:0x80000], 0xFFB0) is None   # block 7 not in the file


def _combined_dump() -> bytes:
    """_pack_dump() plus a second programme: LoROM header at 0x67FB0 allocating blocks 3-6. Same bytes as Go
    combinedDump()."""
    d = bytearray(_pack_dump())
    h = 0x67FB0
    d[h + 0x20:h + 0x24] = b"\x78\x00\x00\x00"
    d[h + 0x2A] = 0x33
    d[h + 0x2C:h + 0x30] = b"\x78\x56\x87\xa9"
    return bytes(d)


SECOND_PROGRAM_EXPORT_SHA256 = "11cb6d61016912786c1312386d68ec70fa4627ab47a4cc1f7aebcbdd3c7e7b10"  # also Go


def test_select_program_gives_the_second_programme_alone(tmp_path):
    p = bx.select_program(_combined_dump(), 0x67FB0)
    assert len(p) == 0x80000 and [p[i * 0x20000 + 0x100] for i in range(4)] == [0x13, 0x14, 0x15, 0x16]
    assert bx.find_bs_header(p) == 0x7FB0
    rom = tmp_path / "prog.bs"; rom.write_bytes(p)
    f = bx.File(0x0103, 0x0100, "Bakushow", 0x0123, path=str(rom), dest=bx.destination(len(p)))
    d = bx.Directory(0x0101, 0x0006, "D", 0x0122, folders=[bx.Folder("F", "m", files=[f])])
    out = tmp_path / "o"
    bx.export([d], out)
    data = b"".join((out / f"BSX0123-{i}.bin").read_bytes()[10:] for i in range(16))
    assert hashlib.sha256(data).hexdigest() == SECOND_PROGRAM_EXPORT_SHA256


def test_select_program_refuses_a_wrong_selector():
    d = _combined_dump()
    for off in (0x7FB0, len(d)):
        with pytest.raises(bx.ExportError):
            bx.select_program(d, off)
    w = bytearray(d); w[0x67FD0] = 0x70               # blocks 4-6: the header's own block 3 is not allocated
    with pytest.raises(bx.ExportError):
        bx.select_program(bytes(w), 0x67FB0)
    with pytest.raises(bx.ExportError):
        bx.select_program(d[:0xC0000], 0x67FB0)
    assert bx.select_program(d, 0xFFB0)


def test_select_program_blocks_override_a_stale_bitmap():
    p = bx.select_program(_pack_dump(), 0, 0xFF)                # Gekkan Coin Toss: 0x21 on a full 1 MiB programme
    assert len(p) == 0x100000 and p[7 * 0x20000 + 0x100] == 0x17 and p[0xFFD0] == 0xFF
    p = bx.select_program(_pack_dump(), 0, 0x05)
    assert len(p) == 0x40000 and p[0x20100] == 0x12 and p[0xFFD0] == 0x03
    with pytest.raises(bx.ExportError):
        bx.select_program(_pack_dump(), 0, 0x06)              # leaves out the header's block


def test_requirements_hand_out_the_selected_programme(tmp_path, monkeypatch):
    from restella_launcher import resolve as rs
    monkeypatch.setattr(rs, "cache_dir", lambda: tmp_path / "cache")
    zp = tmp_path / "dump.zip"
    with zipfile.ZipFile(zp, "w") as z:
        z.writestr("dump.sfc", _combined_dump())
    sha = hashlib.sha256(_combined_dump()).hexdigest()
    m = {"id": "x", "title": "X", "core": {"id": "snes9x"}, "load_mode": "bsx_rom",
         "files": [{"role": "rom", "name": "dump.sfc", "sha256": sha, "source": "user_provided", "program_header": 0x67FB0}]}
    local = {sha: {"path": str(zp), "member": "dump.sfc"}}
    r = rs.requirements(m, local, None, "")
    assert r["status"] == rs.READY
    p = rs.materialize(r["files"][0]).read_bytes()
    assert len(p) == 0x80000 and p[0x100] == 0x13 and p[3 * 0x20000 + 0x100] == 0x16
    m["files"][0]["program_header"] = 0x47FB0         # no header there
    assert rs.requirements(m, local, None, "")["status"] == rs.MISSING_ROM


def test_export_rejects_oversized_destination(tmp_path):
    rom = tmp_path / "big.sfc"; rom.write_bytes(bytes(0x180000))
    f = bx.File(0x0103, 0, "Big", 0x0127, path=str(rom), dest=1)
    d = bx.Directory(0x0101, 0x0006, "D", 0x0126, folders=[bx.Folder("F", "m", files=[f])])
    with pytest.raises(bx.ExportError):
        bx.export([d], tmp_path / "o")


def test_satellawave_xml_matches_loader_rules(tmp_path):
    import xml.etree.ElementTree as ET
    rom = tmp_path / "p.sfc"; rom.write_bytes(_bs_rom(0x40000))
    f = bx.File(0x0103, 0x0100, "A & B <x>", 0x0127, file_id=3, desc='say "hi" & <wave>', path=str(rom), month=12, day=19, start=(9, 5), end=(9, 35))
    chans = [bx.Message(0x0101, 0x0004, "Welcome", 0x0120, text="Hi & bye"), bx.Town(0x0101, 0x0005, "Town", 0x0125),
             bx.Directory(0x0101, 0x0006, "Directory", 0x0126, folders=[bx.Folder("Broadcast Station", "msg", id=2, mugshot=8, files=[f])])]
    root = ET.fromstring(satellawave.to_xml(chans))         # also proves it is well formed
    assert root.tag == "bsx" and root.get("version") == "0.1"
    for ch in root.iter("channel"):
        assert BROADCAST_RE.match(ch.get("broadcast")) and re.match(r"^[0-9A-F]{4}$", ch.get("lci")) and ch.get("timeout").isdigit()
    town_el = root.find(".//town")
    assert re.match(r"^[0-1]{64}$", town_el.get("npc")) and re.match(r"^[0-3]$", town_el.get("apu"))
    fo = root.find(".//folder")
    assert fo.get("purpose") in "01" and fo.get("type") in "01" and fo.get("id").isdigit() and fo.get("mugshot").isdigit()
    fe = root.find(".//file")
    assert fe.get("broadcast") == "1.3.1.0" and re.match(r"^[0-9]{12}$", fe.get("price")) and fe.get("oneuse") in ("true", "false")
    assert re.match(r"^(2[0-3]|[0-1][0-9]):[0-5][0-9]$", fe.get("starttime")) and fe.get("starttime") == "09:05"
    assert fe.get("name") == "A & B <x>" and fe.get("description") == 'say "hi" & <wave>'


def test_dialogue_templates_and_custom_line():
    st = {"dialogue": {"program_start": {"en": "Now: {title}!", "it": "Ora: {title}!"}, "event_start": {"en": "Special: {event_title}"}}}
    e = {"title": "A {braces} show", "event_title": "Big Event", "say": "program_start", "host": "stella"}
    assert dialogue.render(st, "program_start", e, "it") == "Ora: A {braces} show!"
    assert dialogue.render(st, "program_start", e, "ja") == "Now: A {braces} show!"          # falls back to English
    assert dialogue.render(st, "event_start", e) == "Special: Big Event"
    assert dialogue.entry_line(st, e, {"dialogue": {"character": "x", "text": {"en": "custom"}}}, "en") == {"character": "x", "text": "custom"}


def test_town_build_limits_and_ready_only(env, capsys):
    (env["system"] / "BS-X.bin").write_bytes(b"bios"); (env["roms"] / "a.sfc").write_bytes(env["rom"])
    from restella_launcher.config import Config
    from restella_launcher.data import Station
    cfg = Config.load()
    st = Station(cfg, NOW, refresh=True)
    rows = cli._rows(type("A", (), dict(no_scan=False, system_dir=None))(), cfg, st, 40)
    chans = town.build({"slots": [{"id": "main", "name": "A very long building name that exceeds 20", "building_id": 2, "mugshot": 16}],
                        "dialogue": {"welcome": {"en": "W" * 200}, "program_start": {"en": "Now: {title}"}}}, st.catalog, rows, "en", tz=timezone.utc)
    welcome, _, directory, *_ = chans
    assert len(bx.sjis(welcome.text)) <= 99
    folder = directory.folders[0]
    assert len(bx.sjis(folder.name)) <= 20 and len(folder.files) == 1 and folder.files[0].desc == " Now: Show A"   # interlude not ready -> skipped
    # The real BS-X BIOS never lists a file whose program number is 0 (checked in Snes9x with the real BIOS).
    assert folder.files[0].program != 0


# ---- schedule variants ----

from restella_launcher import variant as V  # noqa: E402

BIOS_JP = b"JP" + b"\x00" * (1024 * 1024 - 2)
BIOS_EN = b"EN" + b"\x00" * (1024 * 1024 - 2)


def _bios_table():
    return [{"id": "jp", "name": "BS-X.bin", "language": "ja", "sha256": hashlib.sha256(BIOS_JP).hexdigest()},
            {"id": "en", "name": "BS-X (En).bin", "language": "en", "sha256": hashlib.sha256(BIOS_EN).hexdigest()}]


def test_choose_rules():
    assert V.choose("world", "ja", "ja") == ("world", "forced")
    assert V.choose("jp", "en", None) == ("jp", "forced")
    assert V.choose("auto", "ja", None) == ("jp", "language")
    assert V.choose("auto", "en", "ja") == ("jp", "bios")
    assert V.choose("auto", "ja", "en") == ("jp", "language")     # either one is enough
    assert V.choose("auto", "en", "en") == ("world", "default")
    assert V.choose("auto", "", None) == ("world", "default")
    assert V.choose("auto", "it", None) == ("world", "default")


def test_system_language_reads_the_locale_variables_in_order():
    assert V.system_language({"LANG": "ja_JP.UTF-8"}) == "ja"
    assert V.system_language({"LC_ALL": "en_US.UTF-8", "LANG": "ja_JP.UTF-8"}) == "en"
    assert V.system_language({"LANGUAGE": "ja:en"}) == "ja"
    assert V.system_language({"LANG": "C"}) == ""
    assert V.system_language({}) == ""


def test_detect_bios_by_hash_not_by_name(tmp_path):
    (tmp_path / "BS-X.bin").write_bytes(BIOS_EN)            # right name, English content
    assert V.detect_bios(str(tmp_path), _bios_table())["id"] == "en"
    (tmp_path / "BS-X.bin").write_bytes(b"\x00" * 1024 * 1024)
    assert V.detect_bios(str(tmp_path), _bios_table()) is None, "an unknown hash says nothing about language"
    (tmp_path / "BS-X.bin").write_bytes(b"\x00" * 512 + BIOS_JP)   # copier header is ignored
    assert V.detect_bios(str(tmp_path), _bios_table())["language"] == "ja"
    assert V.detect_bios(str(tmp_path / "nope"), _bios_table()) is None
    assert V.detect_bios("", _bios_table()) is None


def test_station_follows_the_variant_the_rules_pick(tmp_path, monkeypatch):
    from restella_launcher.config import Config
    from restella_launcher.data import Station
    api = tmp_path / "api"; (api / "schedules" / "world").mkdir(parents=True); (api / "schedules" / "jp").mkdir()
    (api / "catalog.json").write_text(json.dumps({"items": []}))
    (api / "station.json").write_text(json.dumps({"bios": _bios_table(), "slots": [{"id": "main"}]}))
    (api / "schedules" / "index.json").write_text(json.dumps({"default": "world", "variants": {"world": {}, "jp": {}}}))
    for vid in ("world", "jp"):
        (api / "schedules" / vid / "2026-W52.json").write_text(json.dumps({"entries": [
            {"id": vid, "start": "2026-12-21T00:00:00Z", "end": "2026-12-22T00:00:00Z", "content_id": "x", "title": vid, "category": "c", "source": "auto"}]}))
    sysdir = tmp_path / "sys"; sysdir.mkdir()
    monkeypatch.setenv("RESTELLA_CACHE_DIR", str(tmp_path / "cache"))
    for k in ("LC_ALL", "LC_MESSAGES", "LANGUAGE"):
        monkeypatch.delenv(k, raising=False)
    monkeypatch.setenv("LANG", "en_US.UTF-8")
    cfg = Config(base_url=str(api), system_dir=str(sysdir))
    assert Station(cfg, NOW, refresh=True).variant == "world"
    (sysdir / "BS-X.bin").write_bytes(BIOS_JP)
    st = Station(cfg, NOW, refresh=True)
    assert (st.variant, st.variant_reason, st.entries[0]["title"]) == ("jp", "bios", "jp")
    assert Station(cfg, NOW, refresh=True, variant="world").entries[0]["title"] == "world"
    monkeypatch.setenv("LANG", "ja_JP.UTF-8")
    (sysdir / "BS-X.bin").write_bytes(BIOS_EN)
    assert Station(cfg, NOW, refresh=True).variant == "jp"
    cfg.schedule_variant = "world"
    assert Station(cfg, NOW, refresh=True).variant == "world"


def test_soundlink_games_are_not_offered_from_home():
    sl = {"description": "Satellaview broadcast content. Originally accompanied by SoundLink audio, which is not part of the ROM.", "files": []}
    by_name = {"description": "x", "files": [{"name": "Bokujou Monogatari (Japan) (BS SoundLink).sfc"}]}
    plain = {"description": "Satellaview broadcast content.", "files": [{"name": "Dr. Mario (Japan) (BS).sfc"}]}
    assert town._soundlink(sl) and town._soundlink(by_name) and not town._soundlink(plain) and not town._soundlink({})


def test_at_home_is_one_bit_of_the_file_flags():
    on = bx._file_entry(bx.File(0x0103, 0, "P", 0x0127, file_id=1, desc="d", at_home=True), 0x80000)
    off = bx._file_entry(bx.File(0x0103, 0, "P", 0x0127, file_id=1, desc="d", at_home=False), 0x80000)
    diff = [(a, b) for a, b in zip(on, off) if a != b]
    assert len(on) == len(off) and diff == [(0x00, 0x04)], "the bit means NOT at home: set for off"


# ---- Event Plaza ----

def test_town_carries_the_plaza_only_while_its_event_is_on_air(env, capsys):
    art = (Path(__file__).resolve().parents[2] / "client/internal/bsx/testdata/plaza/plaza.xml").read_bytes()
    api = env["tmp"] / "api"
    (api / "plaza").mkdir()
    (api / "plaza" / "fest.xml").write_bytes(art)
    (api / "plaza" / "bad.xml").write_bytes(art + b" ")
    good = hashlib.sha256(art).hexdigest()
    row = lambda pid, s, e: {"id": pid, "event_id": pid, "title": "T", "start": s.strftime(FMT), "end": e.strftime(FMT),
                             "sha256": good, "url": f"plaza/{pid}.xml", "reconstructed": True}
    (api / "plaza" / "index.json").write_text(json.dumps({"protocol_version": 1, "plazas": [
        row("fest", NOW - timedelta(minutes=5), NOW + timedelta(hours=1)),
        row("bad", NOW + timedelta(hours=1), NOW + timedelta(hours=2))]}))
    from restella_launcher.config import Config
    from restella_launcher.data import Station
    st = Station(Config.load(), NOW, refresh=True)
    assert st.plaza_on_air()["id"] == "fest"
    assert st.plaza_on_air(NOW + timedelta(minutes=90)) is None          # hash mismatch: never shown
    assert st.plaza_on_air(NOW - timedelta(minutes=10)) is None          # before the window
    slots = {"slots": [{"id": "main", "name": "Main", "building_id": 2}, {"id": "event_plaza", "name": "Event Plaza", "building_id": 15}]}
    for plaza, want in ((st.plaza_on_air()["xml"], True), (None, False)):
        _, _, directory, *_ = town.build(slots, st.catalog, [], "en", tz=timezone.utc, plaza=plaza)
        assert bool(directory.plazas) is want
        assert any(f.id == 15 for f in directory.folders) is want
        out = env["tmp"] / f"out{want}"
        bx.export(town.build(slots, st.catalog, [], "en", tz=timezone.utc, plaza=plaza), out)
        assert (b"reStella Fest" in (out / f"BSX{directory.lci:04X}-0.bin").read_bytes()) is want


def _idle_fixture():
    """Mirror of idleFixture in client/internal/town/idle_test.go (same slots, rows and expected lines)."""
    slots = [{"id": "robot", "name": "Robot Tower", "short": {"en": "Robot Tower", "ja": "ロボットビル"},
              "idle": {"en": ["Robot Tower: no programme now. {on_air}"], "ja": ["ロボットビル：いまは放送なし。{on_air}"]}},
             {"id": "temple", "name": "Bagpotamia Temple", "short": {"en": "Temple", "ja": "神殿"}},
             {"id": "stadium", "name": "Stadium"}]
    rows = [{"slot": "temple", "title": "Panel de Pon - Event '98", "on_air": True},
            {"slot": "temple", "title": "Second at temple", "on_air": True},
            {"slot": "stadium", "title": "Interlude", "on_air": True, "source": "filler"},
            {"slot": "robot", "title": "Own", "on_air": True},
            {"slot": "stadium", "title": "Later", "on_air": False},
            {"slot": "stadium", "title": "Excitebike", "on_air": True}]
    return slots, rows


IDLE_CASES = [  # (lang, rows kept, title of the first row, expected line)
    ("en", 6, None, "Robot Tower: no programme now. Try Panel de Pon - Event '98 at the Temple."),
    ("en", 6, "Tetris", "Robot Tower: no programme now. Try Tetris at the Temple or Excitebike at the Stadium."),
    ("en", 0, None, "Robot Tower: no programme now. Nothing is on air anywhere now."),
    ("ja", 1, None, "ロボットビル：いまは放送なし。Panel de Pon - Event '98は神殿で放送中！"),
    ("ja", 6, "Tetris", "ロボットビル：いまは放送なし。Tetrisは神殿、ExcitebikeはStadiumで放送中！"),
    ("ja", 0, None, "ロボットビル：いまは放送なし。いまはどこも放送していません。"),
]


@pytest.mark.parametrize("lang,n,first,want", IDLE_CASES)
def test_empty_building_says_no_programme_here_and_where_to_go(lang, n, first, want):
    from restella_launcher import town as T
    slots, rows = _idle_fixture()
    rows = rows[:n]
    if first:
        rows[0] = dict(rows[0], title=first)
    assert T.idle_message(slots[0], rows, lang, "temple", slots=slots) == want
    assert T.idle_message({"id": "x"}, rows, "en", "temple", slots=slots) == ""


def test_idle_pointer_elides_a_long_title_but_keeps_the_building():
    from restella_launcher import town as T
    slots, _ = _idle_fixture()
    got = T.idle_message(slots[0], [{"slot": "temple", "title": "Very " * 20 + "Long", "on_air": True}], "en", "temple", slots=slots)
    assert got.endswith("... at the Temple.") and bx_fits(got)


def bx_fits(text):
    from restella_launcher import bsx_export as bx
    return bx.fits(text, bx.LINE_WIDTH, bx.BOX_LINES)

def test_end_clock_keeps_cross_midnight_end():
    tz = timezone(timedelta(hours=1))
    s = datetime(2026, 12, 22, 23, 30, tzinfo=tz)
    assert town.end_clock(s, s + timedelta(hours=1)) == (0, 30)
    assert town.end_clock(s, s + timedelta(minutes=29)) == (23, 59)
    assert town.end_clock(s, s + timedelta(hours=24)) == (23, 59)


def test_destination_never_psram():
    from restella_launcher import bsx_export
    assert [bsx_export.destination(s) for s in (0x40000, 0x80000, 0x80001, 0x100000)] == [3, 3, 2, 2]


def _plaza_line_fixture():
    """Mirror of plazaLineFixture in client/internal/town/plazaline_test.go (same windows, same lines)."""
    from restella_launcher.data import parse_utc
    lines = lambda en, ja: {"en": en, "ja": ja}
    p = {"_start": parse_utc("2026-12-15T12:00:00Z"), "_end": parse_utc("2026-12-15T12:20:00Z"), "xml": "<x/>",
         "next": "2026-12-15T18:00:00Z", "run_start": "2026-12-15T12:00:00Z", "run_end": "2026-12-16T00:20:00Z",
         "message": lines("Organiser: next episode {next}.", "かかりいん：つぎは{next}！"),
         "construction": lines("Organiser: tent going up, opens {next}.", "かかりいん：テントは{next}から！"),
         "after": lines("Organiser: thanks, heroes!", "かかりいん：ありがとう！")}
    last = {**p, "_start": parse_utc("2026-12-16T00:00:00Z"), "_end": parse_utc("2026-12-16T00:20:00Z")}
    del last["next"], last["message"]
    return [p, last]


@pytest.mark.parametrize("at,lang,zone,want", [
    ("2026-12-15T12:05:00Z", "en", "UTC", "Organiser: next episode Dec 15 18:00."),
    ("2026-12-15T12:05:00Z", "ja", "JST", "かかりいん：つぎは12/16 03:00！"),
    ("2026-12-15T14:00:00Z", "en", "UTC", ""),
    ("2026-12-13T11:59:00Z", "en", "UTC", ""),
    ("2026-12-13T12:00:00Z", "en", "UTC", "Organiser: tent going up, opens Dec 15 12:00."),
    ("2026-12-15T11:59:00Z", "ja", "JST", "かかりいん：テントは12/15 21:00から！"),
    ("2026-12-16T00:10:00Z", "en", "UTC", ""),
    ("2026-12-16T00:20:00Z", "en", "UTC", "Organiser: thanks, heroes!"),
    ("2026-12-17T00:19:00Z", "ja", "JST", "かかりいん：ありがとう！"),
    ("2026-12-17T00:20:00Z", "en", "UTC", ""),
])
def test_plaza_line_phases(at, lang, zone, want):
    from restella_launcher import town
    from restella_launcher.data import parse_utc
    tz = town.JST if zone == "JST" else timezone.utc
    assert town.plaza_line(_plaza_line_fixture(), parse_utc(at), lang, tz) == want


def test_event_plaza_folder_carries_the_organiser_line():
    from restella_launcher import town
    st = {"slots": [{"id": "main", "name": "Main", "building_id": 2},
                    {"id": "event_plaza", "name": "Event Plaza", "building_id": 15, "greeting": {"en": "Event Plaza greeting"}}]}
    for msg, present in (("Organiser: next episode Dec 15 18:00.", True), ("", False)):
        chans = town.build(st, {}, [], "en", tz=timezone.utc, plaza_message=msg)
        d = next(c for c in chans if c.name == "Directory")
        f = [fo for fo in d.folders if fo.id == 15 and fo.type == 0]
        assert bool(f) == present
        if present:
            assert " ".join(f[0].message.split()) == msg
