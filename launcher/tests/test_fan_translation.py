"""English BIOS (fan translation): BPS, hash chain, fallback, cache, no write to the user's file, variant rule."""
import hashlib
import io
import random
import zipfile
import zlib
from pathlib import Path

import pytest

from restella_launcher import bios_patch as bp
from test_launcher import env  # noqa: F401  (fixture)

ROOT = Path(__file__).resolve().parents[2]


def _num(n):
    out = bytearray()
    while True:
        x = n & 0x7F; n >>= 7
        if n == 0:
            return bytes(out + bytes([x | 0x80]))
        out.append(x); n -= 1


def _bps(src, at, repl):
    tgt = bytearray(src); tgt[at:at + len(repl)] = repl
    p = b"BPS1" + _num(len(src)) * 2 + _num(0) + _num((at - 1) << 2) + _num(((len(repl) - 1) << 2) | 1) + repl
    p += _num((len(src) - at - len(repl) - 1) << 2)
    p += zlib.crc32(src).to_bytes(4, "little") + zlib.crc32(bytes(tgt)).to_bytes(4, "little")
    return p + zlib.crc32(p).to_bytes(4, "little")


def _sha(b):
    return hashlib.sha256(b).hexdigest()


@pytest.fixture
def fan(monkeypatch):
    """A synthetic 1 MiB 'Japanese BIOS' with a stand-in fan translation (no real BIOS bytes)."""
    src = random.Random(7).randbytes(1 << 20)
    patch = _bps(src, 0x40000, b"Welcome to the town!")
    zb = io.BytesIO()
    with zipfile.ZipFile(zb, "w") as z:
        z.writestr("readme.txt", "by the author"); z.writestr("Patch.bps", patch)
    zb = zb.getvalue()
    out = bp.apply_bps(src, patch); want = bp.fix_checksum(out)
    t = {"id": "t", "name": "T", "credit": "by Someone", "url": "https://example.invalid/p.zip",
         "archive_sha256": _sha(zb), "member": "Patch.bps", "patch_sha256": _sha(patch), "source_sha256": _sha(src),
         "output_sha256": _sha(out), "checksum_fixed_sha256": _sha(want)}
    hits = []
    monkeypatch.setattr(bp, "translations", lambda: [t])
    monkeypatch.setattr(bp, "fetch", lambda url: hits.append(url) or zb)
    return {"src": src, "want": want, "t": t, "hits": hits}


def test_translate_chains_by_hash_and_caches(fan, tmp_path, monkeypatch):
    out, t, err = bp.translate(fan["src"], str(tmp_path))
    assert err is None and out == fan["want"] and t["id"] == "t"
    assert (tmp_path / "fan-patches" / (fan["t"]["patch_sha256"] + ".bps")).is_file()
    monkeypatch.setattr(bp, "fetch", lambda url: (_ for _ in ()).throw(OSError("offline")))
    out, _, err = bp.translate(fan["src"], str(tmp_path))
    assert err is None and out == fan["want"] and len(fan["hits"]) == 1


@pytest.mark.parametrize("field", ["archive_sha256", "patch_sha256", "output_sha256", "checksum_fixed_sha256", "member"])
def test_translate_falls_back_on_any_mismatch(fan, tmp_path, field):
    fan["t"][field] = "x"
    out, _, err = bp.translate(fan["src"], str(tmp_path))
    assert err and out is fan["src"]


def test_translate_falls_back_when_offline(fan, tmp_path, monkeypatch):
    monkeypatch.setattr(bp, "fetch", lambda url: (_ for _ in ()).throw(OSError("down")))
    out, _, err = bp.translate(fan["src"], str(tmp_path))
    assert "download failed" in err and out is fan["src"]


def test_unknown_bios_is_left_alone(tmp_path):
    other = bytes(1 << 20)
    out, t, err = bp.translate(other, str(tmp_path))
    assert out is other and t is None and err


def test_variant_rule_and_auto_setting():
    jp = {"language": "ja", "sha256": "3ce321496edc5d77038de2034eb3fb354d7724afd0bc7fd0319f3eb5d57b984d"}
    assert bp.bios_language(jp, "auto") == "en" and bp.bios_language(jp, "on") == "en"
    assert bp.bios_language(jp, "off") == "ja" and bp.bios_language(None, "auto") is None
    assert bp.translation_on("auto", "world") and not bp.translation_on("auto", "jp")
    assert bp.translation_on("on", "jp") and not bp.translation_on("off", "world")


def test_table_chains_into_the_text_fixes():
    (t,) = bp.translations()
    assert t["checksum_fixed_sha256"] == bp.manifest()[0]["target_sha256"]
    assert "project.satellaview.org" in t["url"]


def test_no_third_party_patch_in_the_repo():
    for d in (ROOT / "station" / "bios-patches", ROOT / "launcher" / "restella_launcher" / "bios_patches",
              ROOT / "client" / "internal" / "biospatch" / "patches"):
        assert not [f for f in d.iterdir() if f.suffix.lower() in (".bps", ".zip", ".ups")], d


def test_town_boots_translated_copy_and_keeps_user_file(fan, env, tmp_path, capsys):
    """cmd_town: on -> the booted copy is the translation, the user's BS-X.bin is untouched; off -> as dumped."""
    from restella_launcher import cli
    from restella_launcher.config import Config
    from test_launcher import FMT, NOW
    (env["system"] / "BS-X.bin").write_bytes(fan["src"])
    args = type("A", (), dict(json=True, offline=False, no_scan=True, now=NOW.strftime(FMT), system_dir=None, core=None,
                               lang="en", out=str(tmp_path / "t1"), xml=None, launch=False, dry_run=False, variant=None))()
    cfg = Config.load(); cfg.bios_translation = "on"
    assert cli.cmd_town(args, cfg) == cli.OK
    assert (tmp_path / "t1" / "BS-X Town.sfc").read_bytes() == fan["want"]
    assert (env["system"] / "BS-X.bin").read_bytes() == fan["src"]
    assert "English BIOS: T, by Someone" in capsys.readouterr().err
    cfg.bios_translation = "off"; args.out = str(tmp_path / "t2")
    assert cli.cmd_town(args, cfg) == cli.OK
    assert (tmp_path / "t2" / "BS-X Town.sfc").read_bytes() == fan["src"]
