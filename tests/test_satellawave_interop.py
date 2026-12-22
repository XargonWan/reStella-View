"""SatellaWave interoperability against fixtures produced by the real SatellaWave (tools/sw-harness/make_fixtures.py)."""
from pathlib import Path

import pytest
from restella_launcher import bsx_export as bx
from restella_launcher import satellawave as sw

FIX = Path(__file__).resolve().parent / "fixtures" / "satellawave"


def saved(case):
    return (FIX / case / "saved.xml").read_bytes()


@pytest.mark.parametrize("case", ["full", "native"])
def test_writer_reproduces_satellawave_save_byte_for_byte(case):
    raw = saved(case)
    repo = sw.parse_repository(raw.decode("utf-8"))
    assert repo.issues == []
    assert sw.write_repository(repo.root, upstream_bytes=True) == raw
    again = sw.parse_repository(sw.write_repository(repo.root))
    assert sw.diff_repositories(repo.root, again.root) == []


def test_full_repository_keeps_every_structure():
    root = sw.parse_repository(saved("full").decode()).root
    kinds = [sw.channel_kind(ch) for ch in root]
    assert kinds == ["message", "town", "directory", "patch", "patch", "message", "", ""]
    assert root.find(".//patch[@patchType='1']").get("filePath") == "payload/patch.dat"
    assert root.find(".//script").get("filePath") == "payload/script.dat"
    assert root.find(".//eventplaza/door") is not None
    items = root.findall(".//folder[@purpose='1']/file")
    assert [(i.get("id"), i.get("price"), i.get("oneuse"), i.get("usage")) for i in items] == [
        ("7", "000000001234", "true", "Hold it"), ("8", "999999999999", "false", "Read it")]
    assert root.find(".//file[@lci='0123']/file").get("streamed") == "true"
    assert not (FIX / "full" / "payload").exists()          # referenced paths are never opened


def test_upstream_include_quirk_is_the_only_save_difference():
    """SatellaWave saves an include file with its PARENT's usage/price/oneuse (Program.cs SaveBSXRepository)."""
    ours = sw.parse_repository((FIX / "full" / "repo.xml").read_text(encoding="utf-8")).root
    theirs = sw.parse_repository(saved("full").decode()).root
    changes = sw.diff_repositories(ours, theirs)
    assert [(c.key, c.field, c.old, c.new) for c in changes] == [("file:0125", "usage", "include's own usage", "")]


def test_patch_and_script_are_reported_not_exported():
    with pytest.raises(ValueError) as exc:
        sw.to_channels(sw.parse_repository(saved("full").decode()))
    text = str(exc.value)
    assert text.count("patch channels are preserved") == 2 and "script expansions are preserved" in text


def test_native_binary_export_matches_satellawave(tmp_path):
    d = FIX / "native"
    channels = sw.to_channels(sw.parse_repository(saved("native").decode()), str(d))
    bx.export(channels, tmp_path)
    got = {p.name: p.read_bytes() for p in tmp_path.iterdir()}
    want = {p.name[: -len(".golden")]: p.read_bytes() for p in d.glob("*.bin.golden")}
    assert sorted(got) == sorted(want)
    for name in want:
        assert got[name] == want[name], name
    # and the native model writes the same repository back (paths aside)
    rewritten = sw.parse_repository(sw.to_xml(channels)).root
    changes = sw.diff_repositories(sw.parse_repository(saved("native").decode()).root, rewritten)
    assert {c.field for c in changes} == {"path"}


BAD = [
    ('timeout="10"', 'timeout="70000"', "timeout"),
    ('lci="0121"', 'lci="zz21"', "lci"),
    ('lci="0121"', 'lci="0124"', "channel map"),
    ('lci="0121"', 'lci="0120"', "already used"),
    ('broadcast="1.1.0.5"', 'broadcast="1.256.0.5"', "broadcast"),
    ('apu="3"', 'apu="4"', "apu"),
    ('fountain="12"', 'fountain="13"', "fountain"),
    ('season="4"', 'season="5"', "season"),
    ('name="Test Game" id="1"', 'name="Test Game" id="256"', "id="),
    ('price="000000001234"', 'price="1234"', "price"),
    ('oneuse="true"', 'oneuse="yes"', "oneuse"),
    ('month="12"', 'month="13"', "month"),
    ('day="24"', 'day="32"', "day"),
    ('starttime="10:30"', 'starttime="24:00"', "starttime"),
    ('purpose="0"', 'purpose="2"', "purpose"),
    ('mugshot="16"', 'mugshot="300"', "mugshot"),
    ('destination="2"', 'destination="4"', "destination"),
]


@pytest.mark.parametrize("old,new,what", BAD)
def test_numeric_ranges_and_channel_ids(old, new, what):
    xml = saved("native").decode()
    assert old in xml
    repo = sw.parse_repository(xml.replace(old, new, 1))
    assert any(what in i.message for i in repo.errors), repo.issues
    with pytest.raises(ValueError):
        sw.to_channels(repo)


def test_patch_validation():
    xml = saved("full").decode().replace('patchType="0"', 'patchType="2"')
    assert any("patchType" in i.message for i in sw.parse_repository(xml).errors)


def test_unknown_fields_are_reported_and_kept():
    xml = saved("native").decode()
    xml = xml.replace('<folder name="Shop"', '<folder future="x" name="Shop"', 1)
    xml = xml.replace("</directory>", "<widget a=\"1\" />\n\t\t</directory>", 1)
    xml = xml.replace('<channel name="Time Channel [BS-X]" broadcast="1.1.0.8" lci="0000" timeout="10" type="0" />',
                      '<channel name="Odd" broadcast="1.1.0.8" lci="0000" timeout="10" type="0"><radio /></channel>\n\t<!-- note -->')
    repo = sw.parse_repository(xml)
    unsupported = [i for i in repo.issues if i.level == "unsupported"]
    assert len(unsupported) == 4, repo.issues
    out = sw.write_repository(repo.root)
    assert 'future="x"' in out and "<widget" in out and "<radio />" in out and "<!-- note -->" in out
    with pytest.raises(ValueError, match="not exportable"):
        sw.to_channels(repo)


def test_warnings_do_not_block():
    xml = saved("native").decode().replace('broadcast="1.3.1.0"', 'broadcast="1.3.0.0"', 1)
    repo = sw.parse_repository(xml)
    assert not repo.errors and any("program number 0" in i.message for i in repo.issues)


def test_unsafe_xml_rejected():
    with pytest.raises(ValueError):
        sw.parse_repository('<!DOCTYPE bsx [<!ENTITY x SYSTEM "file:///etc/passwd">]><bsx version="0.1">&x;</bsx>')
    with pytest.raises(ValueError):
        sw.parse_repository('<bsx version="0.2" />')


def test_redaction_removes_private_paths():
    root = sw.parse_repository(saved("full").decode()).root
    assert set(sw.local_paths(root)) >= {"payload/game.dat", "payload/patch.dat", "payload/script.dat"}
    clean = sw.redact_paths(root)
    assert sw.local_paths(clean) == [] and "payload/" not in sw.write_repository(clean)
    assert sw.local_paths(root)                                # original untouched
