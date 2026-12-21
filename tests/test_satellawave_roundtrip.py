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
