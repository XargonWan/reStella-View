import pytest
from pathlib import Path
import base64
import struct
import xml.etree.ElementTree as ET

from restella_launcher import bsx_export as bx
from restella_launcher.event_plaza import encode_plaza
from restella_launcher.satellawave import from_xml, to_xml


def fixture():
    node = ET.Element("eventplaza", name="Festival")
    for tag, data in [
        ("palette", bytes([255, 0, 0]) + bytes(45)),
        ("tiles", bytes(4)),
        ("tileset", bytes(8)),
        ("collisions", bytes([0x20]) + bytes(47)),
    ]:
        ET.SubElement(node, tag).text = base64.b64encode(data).decode()
    ET.SubElement(node, "map").text = "0000" * 28
    ET.SubElement(node, "door").text = "1" + "0" * 27
    return node


def test_plaza_binary():
    node = fixture()
    payload = encode_plaza(node, 0)
    assert payload[:17] == b"Festival" + bytes(9)
    assert payload[17:19] == b"\x1f\x00"
    assert payload[49:51] == b"\x00\x80"
    assert payload[105:109] == b"\x02\x00\xff\xff"
    assert payload[117:125] == b"\x00\x20" * 4
    assert payload[-6:] == b"\x04\x00\x06\x0d\xff\xff"


def test_plaza_roundtrip_and_export(tmp_path):
    xml = ET.tostring(fixture(), encoding="unicode")
    channels = [bx.Directory(1, 2, "Directory", 0x122,
                             folders=[bx.Folder("Games", "Play")], plazas=[xml])]
    assert from_xml(to_xml(channels)) == channels
    bx.export(channels, tmp_path)
    raw = (tmp_path / "BSX0122-0.bin").read_bytes()[10:]
    pos = raw.index(b"Festival") - 8
    assert raw[pos:pos+3] == b"\x01\x00\x00"
    size = int.from_bytes(raw[pos+3:pos+5], "big")
    assert pos + 5 + size == len(raw)
    assert raw[pos+5] == 1
    assert raw[-1] == 0


def test_animation_pointer():
    node = fixture()
    animation = ET.SubElement(node, "animation")
    frame = ET.SubElement(animation, "frame", duration="2")
    ET.SubElement(frame, "tile", x="6", y="13", bg1tile="0001", bg2tile="FFFF")
    payload = encode_plaza(node, 0)
    pointer, duration = struct.unpack_from("<HH", payload, 111)
    assert duration == 2
    assert payload[pointer:pointer+10] == bytes.fromhex("06000d000100ffff0080")


GOLDEN = Path(__file__).resolve().parents[1] / "client/internal/bsx/testdata/plaza"


@pytest.mark.parametrize("case", ["basic", "padded", "still"])
def test_matches_satellawave_golden(case, tmp_path):
    """The SatellaWave export (tools/plaza/make_goldens.py) of the synthetic plaza, byte for byte."""
    channels = from_xml((GOLDEN / case / "repo.xml").read_text(encoding="utf-8"))
    bx.export(channels, tmp_path)
    # Goldens are stored as *.bin.golden: *.bin is reserved for ROM-like data and blocked by check_no_roms.py.
    want = sorted(p.name.removesuffix(".golden") for p in (GOLDEN / case).glob("*.bin.golden"))
    assert want and sorted(p.name for p in tmp_path.glob("*.bin")) == want
    for name in want:
        assert (tmp_path / name).read_bytes() == (GOLDEN / case / (name + ".golden")).read_bytes(), name


def test_published_plaza_is_the_golden_art():
    station = Path(__file__).resolve().parents[1] / "station/plazas/restella_fest.xml"
    assert station.read_bytes() == (GOLDEN / "plaza.xml").read_bytes()


def test_name_cut_like_satellawave():
    node = fixture()
    node.set("name", "aリステラ・フェスティバル")
    assert encode_plaza(node, 0)[:17] == bx.sjis("aリステラ・フェスティバル")[:16] + b"\x00"
