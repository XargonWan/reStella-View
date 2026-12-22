"""`restella sw-import`: an edited SatellaWave snapshot becomes override events only after an explicit approval."""
import hashlib
import json
import shutil
from pathlib import Path

import pytest
from restella_launcher import bsx_export as bx
from restella_launcher import satellawave as sw
from restella_scheduler import cli
from restella_scheduler import loader as L
from restella_scheduler import sw_import

FIXTURE = Path(__file__).resolve().parents[1] / "scheduler" / "tests" / "fixtures"
PAYLOAD = b"synthetic orbit racer payload" * 40


@pytest.fixture
def setup(tmp_path):
    root = tmp_path / "repo"
    shutil.copytree(FIXTURE, root)
    for p in (root / "station" / "events").glob("*"):
        p.unlink()                                      # keep the preview about our import only
    m = root / "station" / "catalog" / "demo_orbit_racer.json"
    doc = json.loads(m.read_text())
    doc["files"] = [{"role": "rom", "name": "orbit.sfc", "size": len(PAYLOAD), "sha256": hashlib.sha256(PAYLOAD).hexdigest(),
                     "source": "user_provided"}]
    m.write_text(json.dumps(doc))
    private = tmp_path / "home" / "secret-user" / "roms"
    private.mkdir(parents=True)
    (private / "orbit.sfc").write_bytes(PAYLOAD)
    (private / "other.sfc").write_bytes(b"not in the catalog")
    game = private / "game.sfc"
    game.write_bytes(b"x" * 64)
    channels = [bx.Message(0x0101, 4, "Welcome Message", 0x120, text="Hi"),
                bx.Town(0x0101, 5, "Town Status", 0x121),
                bx.Directory(0x0101, 6, "Directory", 0x122, folders=[
                    bx.Folder("Main", "Hello", id=2, files=[
                        bx.File(0x0103, 0x100, "Gazette", 0x123, file_id=0, path=str(game), month=12, day=22,
                                start=(10, 0), end=(10, 20))])]),
                bx.Channel(0x0101, 8, "Time Channel [BS-X]", 0)]
    side = {"format": sw.SIDECAR_FORMAT, "variant": None, "exported_at": "2026-12-22T09:30:00Z", "tz_offset_minutes": 60,
            "slots": {"0.2": "main"}, "xml": sw.to_xml(channels),
            "files": {"0123": {"content_id": "demo_gazette_ep3", "sha256": "0" * 64, "slot": "main",
                               "start": "2026-12-22T09:00:00Z", "end": "2026-12-22T09:20:00Z", "title": "Gazette"}}}
    xml = tmp_path / "snap.xml"
    xml.write_text(side["xml"], encoding="utf-8")
    Path(str(xml) + ".restella.json").write_text(json.dumps(side))
    return root, xml, private


def edit(xml, *pairs):
    text = xml.read_text(encoding="utf-8")
    for old, new in pairs:
        assert old in text, old
        text = text.replace(old, new)
    xml.write_text(text, encoding="utf-8")


def run(root, *args):
    return cli.main(["--root", str(root), "sw-import", *map(str, args)])


def test_unchanged_snapshot_proposes_nothing(setup, capsys):
    root, xml, _ = setup
    assert run(root, xml) == 0
    out = capsys.readouterr().out
    assert "0 field change(s)" in out and "0 schedule override" in out


def test_new_file_previews_then_needs_approval(setup, capsys, monkeypatch):
    root, xml, private = setup
    new = (' />\n\t\t\t\t<file name="Orbit" id="1" broadcast="1.3.2.0" lci="0125" timeout="10" type="5" description="Race" '
           f'usage="" price="000000000000" oneuse="false" path="{private / "orbit.sfc"}" autostart="1" destination="1" '
           'home="true" streamed="false" month="12" day="26" starttime="21:00" endtime="21:30" />')
    edit(xml, ('endtime="10:20" />', 'endtime="10:20"' + new), ('<message>Hi</message>', '<message>Hello there</message>'))
    assert run(root, xml) == 0                                       # preview only
    out = capsys.readouterr().out
    assert "1 schedule override event(s)" in out and "sw_20261226t2000_main_demo_orbit_racer" in out
    assert "+ 2026-12-26T20:00:00Z main Orbit Racer (demo)" in out   # 21:00 at UTC+1, diffed against the published week
    assert "- 2026-12-26T20:" in out
    assert "Hello there" in out and "snapshot-only" in out           # message edit reported, not dropped
    assert "secret-user" not in out                                  # private paths never printed
    assert not list((root / "station" / "events").glob("*"))         # nothing written without --apply

    monkeypatch.setattr("sys.stdin.isatty", lambda: False)
    assert run(root, xml, "--apply") == 1                            # no terminal, no --yes: refused
    assert not list((root / "station" / "events").glob("*"))
    monkeypatch.setattr("sys.stdin.isatty", lambda: True)
    monkeypatch.setattr("builtins.input", lambda _: "no")
    assert run(root, xml, "--apply") == 1
    monkeypatch.setattr("builtins.input", lambda _: "apply")
    assert run(root, xml, "--apply") == 0
    written = list((root / "station" / "events").glob("*.yml"))
    assert [p.name for p in written] == ["sw_20261226t2000_main_demo_orbit_racer.yml"]
    text = written[0].read_text()
    assert "secret-user" not in text and 'start: "2026-12-26T20:00:00Z"' in text
    ev = L.load_events(root)[0]
    assert ev["override"] is True and ev["content"] == ["demo_orbit_racer"] and ev["duration_minutes"] == 30
    assert cli.main(["--root", str(root), "apply-overrides", "--week", "2026-W52"]) == 0
    week = json.loads((root / "station" / "schedules" / "2026-W52.json").read_text())
    assert any(e.get("event_id") == ev["id"] and e["start"] == "2026-12-26T20:00:00Z" for e in week["entries"])
    assert run(root, xml, "--apply", "--yes") == 2                   # re-import never overwrites the event file
    assert len(list((root / "station" / "events").glob("*.yml"))) == 1


def test_unknown_hash_blocks_apply(setup, capsys):
    root, xml, private = setup
    edit(xml, (str(private / "game.sfc"), str(private / "other.sfc")))
    assert run(root, xml, "--apply", "--yes") == 1
    out = capsys.readouterr().out
    assert "is not in the catalog" in out and not list((root / "station" / "events").glob("*"))


def test_time_change_keeps_content_and_reports_other_fields(setup, capsys):
    root, xml, _ = setup
    edit(xml, ('starttime="10:00" endtime="10:20"', 'starttime="11:00" endtime="11:40"'),
         ('home="false"', 'home="true"'), ('<folder name="Main" message="Hello"', '<folder name="Main" message="Hi all"'))
    assert run(root, xml) == 0
    out = capsys.readouterr().out
    assert "sw_20261222t1000_main_demo_gazette_ep3" in out           # identity from the sidecar, not rehashed
    assert "home 'false' -> 'true': snapshot-only" in out and "message 'Hello' -> 'Hi all'" in out


def test_removed_file_and_invalid_xml(setup, capsys):
    root, xml, _ = setup
    text = xml.read_text()
    start = text.index('\t\t\t\t<file name="Gazette"')
    xml.write_text(text[:start] + text[text.index("/>", start) + 3:])
    assert run(root, xml) == 0
    assert "an event cannot delete a published entry" in capsys.readouterr().out
    edit(xml, ('timeout="10"', 'timeout="99999"'))
    assert run(root, xml, "--apply", "--yes") == 1
    assert "timeout" in capsys.readouterr().out


def test_launcher_sidecar_maps_files_to_schedule_entries(tmp_path):
    game = tmp_path / "g.sfc"
    game.write_bytes(b"x")
    channels = [bx.Directory(0x0101, 6, "Directory", 0x122, folders=[bx.Folder("Game Factory", "", id=10, files=[
        bx.File(0x0103, 0x100, "G", 0x123, path=str(game))])])]
    rows = [{"content_id": "demo_orbit_racer", "slot": "game_factory", "start": "2026-12-22T09:00:00Z",
             "end": "2026-12-22T09:20:00Z", "title": "G", "id": "e1",
             "requirements": {"files": [{"path": str(game), "member": None, "sha256": "ab" * 32}]}}]
    side = sw.build_sidecar(channels, rows, {"slots": [{"id": "game_factory", "building_id": 10}]}, "world", 60,
                            "2026-12-22T09:05:00Z")
    assert side["files"] == {"0123": {"content_id": "demo_orbit_racer", "sha256": "ab" * 32, "slot": "game_factory",
                                      "start": "2026-12-22T09:00:00Z", "end": "2026-12-22T09:20:00Z", "title": "G",
                                      "entry_id": "e1"}}
    assert side["slots"] == {"0.10": "game_factory"} and sw.parse_repository(side["xml"]).issues == []
