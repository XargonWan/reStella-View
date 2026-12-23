"""Translations made from the user's own original with a bundled patch (manifest `patches`): parity with Go resolve."""
import hashlib
import json
import zipfile
import zlib
from pathlib import Path

import pytest

from restella_launcher import fan_patch
from restella_launcher import resolve as R
from restella_launcher.config import Config
from restella_launcher.scan import Index

ROOT = Path(__file__).resolve().parents[2]


def sha(b: bytes) -> str:
    return hashlib.sha256(b).hexdigest()


def bps_whole(src: bytes, dst: bytes) -> bytes:
    def num(v):
        out = bytearray()
        while True:
            x = v & 0x7F
            v >>= 7
            if v == 0:
                return bytes(out + bytes([x | 0x80]))
            out.append(x)
            v -= 1
    p = b"BPS1" + num(len(src)) + num(len(dst)) + num(0) + num(((len(dst) - 1) << 2) | 1) + dst
    p += zlib.crc32(src).to_bytes(4, "little") + zlib.crc32(dst).to_bytes(4, "little")
    return p + zlib.crc32(p).to_bytes(4, "little")


def manifest(result: str, patch: dict | None = None) -> dict:
    m = {"id": "tr_x", "title": "X (English)", "core": {"id": "snes9x"}, "load_mode": "bsx_rom",
         "files": [{"role": "rom", "name": "x.sfc", "sha256": result, "source": "user_provided"}]}
    if patch:
        m["patches"] = [patch]
    return m


@pytest.fixture
def fake(monkeypatch, tmp_path):
    monkeypatch.setenv("RESTELLA_CACHE_DIR", str(tmp_path / "cache"))
    store = {}
    monkeypatch.setattr(fan_patch, "get", lambda s: store.get(s))
    monkeypatch.setattr(fan_patch, "has", lambda s: s in store)
    return store


def local_with(tmp_path, data: bytes) -> dict:
    d = tmp_path / "roms"
    d.mkdir()
    with zipfile.ZipFile(d / "orig.zip", "w") as z:
        z.writestr("orig.sfc", data)
    ix = Index(tmp_path / "scan.sqlite")
    ix.scan([str(d)])
    return ix.lookup()


def test_a_translation_is_made_from_the_original_by_hash(fake, tmp_path):
    orig, tr = b"J" * 4096, b"E" * 4096
    p = bps_whole(orig, tr)
    fake[sha(p)] = p
    m = manifest(sha(tr), {"id": "p", "format": "bps", "sha256": sha(p), "applies_to_sha256": sha(orig),
                           "result_sha256": sha(tr), "url": "https://x/p", "license": "No licence found"})
    local = local_with(tmp_path, orig)
    r = R.requirements(m, local, Config(), "")
    assert r["status"] == R.READY and r["files"][0]["patch_sha256"] == sha(p)
    assert not R._patched_path(sha(tr)).exists()            # requirements never patches
    out = R.materialize(r["files"][0])
    assert out.read_bytes() == tr
    again = R.requirements(m, local, Config(), "")["files"][0]
    assert "patch_sha256" not in again and Path(again["path"]) == out


def test_a_wrong_result_is_refused_and_an_unknown_patch_leaves_the_rom_missing(fake, tmp_path):
    orig, want = b"J" * 4096, sha(b"E" * 4096)
    p = bps_whole(orig, b"W" * 4096)
    fake[sha(p)] = p
    m = manifest(want, {"id": "p", "format": "bps", "sha256": sha(p), "applies_to_sha256": sha(orig),
                        "result_sha256": want, "url": "https://x/p", "license": "-"})
    local = local_with(tmp_path, orig)
    f = R.requirements(m, local, Config(), "")["files"][0]
    with pytest.raises(ValueError):
        R.materialize(f)
    assert not R._patched_path(want).exists()
    fake.clear()
    assert R.requirements(m, local, Config(), "")["status"] == R.MISSING_ROM


def test_bundled_patches_are_copies_of_the_station_files():
    station = {sha(p.read_bytes()) for p in (ROOT / "station" / "translation-patches").glob("*/*")
               if p.suffix.lower() in (".bps", ".ips")}
    mine = list((ROOT / "launcher" / "restella_launcher" / "fan_patches").iterdir())
    go = {p.name for p in (ROOT / "client" / "internal" / "fanpatch" / "patches").iterdir()}
    assert mine and {p.name for p in mine} == go                        # same set as the Go client
    for p in mine:
        assert p.stem in station and sha(p.read_bytes()) == p.stem and fan_patch.get(p.stem)


def test_every_patch_a_manifest_needs_is_bundled():
    for f in (ROOT / "station" / "catalog").glob("tr_*.json"):
        for p in json.loads(f.read_text()).get("patches", []):
            assert fan_patch.has(p["sha256"]), f.name


def test_real_patch_translations_on_the_users_dumps(monkeypatch, tmp_path):
    roms = Path.home() / ".local" / "share" / "restella-view" / "local-content"
    if not roms.is_dir():
        pytest.skip("no local collection")
    monkeypatch.setenv("RESTELLA_CACHE_DIR", str(tmp_path / "cache"))
    ix = Index(tmp_path / "scan.sqlite")
    ix.scan([str(roms)])
    local = ix.lookup()
    done = 0
    for f in (ROOT / "station" / "catalog").glob("tr_*.json"):
        m = json.loads(f.read_text())
        if not m.get("patches"):
            continue
        hit = R._patch_source(m, m["files"][0], local)
        if not hit:
            continue
        whole = {k: v for k, v in m["files"][0].items() if k not in ("program_header", "program_blocks")}
        out = R.materialize({**whole, **hit})
        assert sha(out.read_bytes()) == m["files"][0]["sha256"], m["id"]
        done += 1
    if not done:
        pytest.skip("no original of a patch translation found locally")
