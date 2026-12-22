"""In-memory BIOS text fixes (bios_patch.py): IPS parser, hash gating, package copy in step with station/."""
import hashlib
import os
from pathlib import Path

import pytest

from restella_launcher import bios_patch as bp
from test_launcher import FMT, NOW, env  # noqa: F401  (fixture)

ROOT = Path(__file__).resolve().parents[2]


def test_apply_ips_records_and_rle():
    ips = b"PATCH" + b"\x00\x00\x02\x00\x03abc" + b"\x00\x00\x08\x00\x00\x00\x04\x11" + b"EOF"
    data = b"\xaa" * 16
    out = bp.apply_ips(data, ips)
    assert out == b"\xaa\xaaabc\xaa\xaa\xaa" + b"\x11" * 4 + b"\xaa" * 4
    assert data == b"\xaa" * 16


@pytest.mark.parametrize("ips", [b"NOPE00000", b"PATCH\x00\x00\x01\x00\x02a", b"PATCH\x00\x00\x07\x00\x02abEOF", b"PATCH\x00\x00\x01\x00\x01a"])
def test_apply_ips_rejects_bad_patches(ips):
    with pytest.raises(bp.IPSError):
        bp.apply_ips(bytes(8), ips)


def test_patch_applies_only_to_matching_hash():
    other = b"\xff" * 0x100000
    out, ids = bp.apply(other)
    assert out is other and ids == []


def test_package_copy_matches_station():
    station = ROOT / "station" / "bios-patches"
    for f in station.iterdir():
        assert (ROOT / "launcher" / "restella_launcher" / "bios_patches" / f.name).read_bytes() == f.read_bytes(), f.name


def test_patch_is_tiny_and_text_only():
    for p in bp.manifest():
        ips = (ROOT / "station" / "bios-patches" / p["file"]).read_bytes()
        assert hashlib.sha256(ips).hexdigest() == p["patch_sha256"]
        assert len(ips) <= 256
        i = 5
        while ips[i:i + 3] != b"EOF":                                  # every record: our English + 0x00, no BIOS data
            n = int.from_bytes(ips[i + 3:i + 5], "big")
            assert n > 0 and all(c == 0 or 0x20 <= c <= 0x7e for c in ips[i + 5:i + 5 + n])
            i += 5 + n


@pytest.mark.skipif(not os.environ.get("RESTELLA_TEST_BIOS"), reason="set RESTELLA_TEST_BIOS to a BS-X (En) (DRM-Free) dump")
def test_real_bios():
    bios = Path(os.environ["RESTELLA_TEST_BIOS"]).read_bytes()
    out, ids = bp.apply(bios)
    assert ids == ["bsx-en-drmfree-viewnow"]
    assert b"View it now?\\n\\n\\x04Yes\\x12No" in out
    assert b"Hold B to dash a while.\x00" in out and b"Keeps your feet fresh.\x00" in out
    assert b"\xf0C" not in out[0x44800:0x44A00]      # no '?????' item description placeholder left
    assert sum(a != b for a, b in zip(out, bios)) <= 46 + 36 + 36


def test_town_writes_patched_copy_and_keeps_user_file(env, monkeypatch, tmp_path):
    """cmd_town boots a patched copy when the hash matches; the user's BS-X.bin is untouched; off = as dumped."""
    from restella_launcher import cli
    from restella_launcher.config import Config
    calls = []
    monkeypatch.setattr(bp, "apply", lambda b: (calls.append(b) or (b"PATCHED" + b, ["x"])))
    (env["system"] / "BS-X.bin").write_bytes(b"bios")
    args = type("A", (), dict(json=True, offline=False, no_scan=True, now=NOW.strftime(FMT), system_dir=None, core=None,
                               lang="en", out=str(tmp_path / "t1"), xml=None, launch=False, dry_run=False, variant=None))()
    cfg = Config.load()
    assert cli.cmd_town(args, cfg) == cli.OK
    assert (tmp_path / "t1" / "BS-X Town.sfc").read_bytes() == b"PATCHEDbios"
    assert (env["system"] / "BS-X.bin").read_bytes() == b"bios"
    cfg.bios_patches = False
    args.out = str(tmp_path / "t2")
    assert cli.cmd_town(args, cfg) == cli.OK
    assert (tmp_path / "t2" / "BS-X Town.sfc").read_bytes() == b"bios" and len(calls) == 1
