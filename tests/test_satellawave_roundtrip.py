import pytest
from restella_launcher import bsx_export as bx
from restella_launcher.satellawave import from_xml, to_xml


def test_snapshot_roundtrip():
    channels = [
        bx.Message(1, 0, "Welcome", 0x120, text="Hello & welcome"),
        bx.Town(1, 1, "Town", 0x121, npc=[True] + [False]*63, fountain=2, season=3),
        bx.Directory(1, 2, "Directory", 0x122, folders=[
            bx.Folder("Resident", "こんにちは", type=1, id=2, mugshot=4),
            bx.Folder("Shop", "Welcome", purpose=1, items=[
                bx.Item(7, "Item", "Description", "Usage", 1234, True)]),
            bx.Folder("Games", "Play", files=[
                bx.File(1, 3, "Game", 0x123, file_id=8, path="/not/read.sfc",
                        start=(10, 30), end=(11, 0), at_home=True)])
        ])
    ]
    xml = to_xml(channels)
    assert from_xml(xml) == channels
    assert to_xml(from_xml(xml)) == xml


def test_unsupported_xml_rejected():
    with pytest.raises(ValueError):
        from_xml('<bsx version="0.1"><unknown /></bsx>')
    with pytest.raises(ValueError):
        from_xml('<!DOCTYPE bsx><bsx version="0.1"/>')


def test_editor_preserves_extensions():
    from restella_launcher.satellawave import read_editor_snapshot, write_editor_snapshot
    xml = """<bsx version="0.1"><channel name="Directory" broadcast="0.1.0.2" lci="0122" timeout="10" type="3"><directory><eventplaza name="Festival"><palette>AAAA</palette><animation><frame duration="2"><tile x="1" y="2" bg1tile="0001" bg2tile="0002"/></frame></animation></eventplaza><script fileType="1" filePath="/not/read.bin"/></directory></channel></bsx>"""
    root = read_editor_snapshot(xml)
    saved = write_editor_snapshot(root)
    assert write_editor_snapshot(read_editor_snapshot(saved)) == saved
    assert root.find(".//tile").get("bg2tile") == "0002"
    assert root.find(".//script").get("filePath") == "/not/read.bin"
    with pytest.raises(ValueError):
        from_xml(saved)


def test_include_roundtrip(tmp_path):
    included = bx.File(1, 4, "Included", 0x125, file_id=9, path="/not/read.bin")
    parent = bx.File(1, 3, "Main", 0x123, file_id=8, includes=[included])
    channels = [bx.Directory(1, 2, "Directory", 0x122,
                             folders=[bx.Folder("Games", "Play", files=[parent])])]
    assert from_xml(to_xml(channels)) == channels
    out = tmp_path / "output"
    payload = tmp_path / "payload.bin"
    payload.write_bytes(b"synthetic")
    parent.path = included.path = str(payload)
    bx.export(channels, out)
    directory = (out / "BSX0122-0.bin").read_bytes()[10:]
    assert directory[1] == 2
    assert b"Include Files\x00" in directory
    assert bytes([0, 1, 0, 4, 0, 0]) in directory
    assert (out / "BSX0125-0.bin").read_bytes()[10:] == b"synthetic"
    channel_map = (out / "BSX0124-0.bin").read_bytes()
    assert [int.from_bytes(channel_map[i+1:i+3], "big")
            for i in range(16, 16+3*13, 13)] == [4, 3, 2]
