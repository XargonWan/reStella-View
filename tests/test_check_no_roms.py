"""scripts/check_no_roms.py: ROMs stay out, translation patches are allowed only where and as large as they belong."""
import importlib.util
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location("check_no_roms", ROOT / "scripts" / "check_no_roms.py")
C = importlib.util.module_from_spec(spec)
spec.loader.exec_module(C)


def ips(*records: bytes) -> bytes:
    body = b"".join(b"\x00\x10\x00" + len(r).to_bytes(2, "big") + r for r in records)
    return b"PATCH" + body + b"EOF"


def check(files: dict[str, bytes]) -> list[str]:
    return C.problems(list(files), read=lambda f: files[f])


def test_roms_saves_and_archives_are_still_blocked_everywhere():
    for name in ("a.sfc", "station/translation-patches/x/game.smc", "x/BS-X.bin", "p.zip", "s.srm", "g.bs", "a.7z"):
        assert check({name: b"x"}), name


def test_translation_patches_are_allowed_in_their_folder_within_limits():
    ok = {"station/translation-patches/p/a.bps": b"BPS1" + bytes(100),
          "station/translation-patches/p/b.ips": ips(b"x" * 1000),
          "client/internal/fanpatch/patches/c.bps": b"BPS1",
          "station/bios-patches/fix.ips": ips(b"text")}
    assert check(ok) == []


def test_oversized_or_misplaced_patches_are_refused():
    assert check({"station/translation-patches/p/a.bps": bytes(C.LIMITS[".bps"] + 1)})
    assert check({"docs/a.ips": ips(b"x")})                                       # outside the patch folders
    assert check({"station/bios-patches/fix.ips": ips(b"x" * 5000)})              # BIOS text patch over 4 KiB
    assert check({"station/bios-patches/fan.bps": b"BPS1"})                       # BIOS text patches are IPS only


def test_ips_with_a_large_literal_record_counts_as_copied_game_data():
    big = b"PATCH" + b"\x00\x00\x00\xff\xff" + bytes(0xFFFF) + b"\x01\x00\x00\xff\xff" + bytes(0xFFFF) + b"EOF"
    assert C.largest_ips_record(big) == 0xFFFF                                    # 64 KiB - 1: still allowed
    assert C.largest_ips_record(ips(b"a", b"bbb")) == 3
    rle = b"PATCH" + b"\x00\x00\x00\x00\x00" + b"\xff\xff\x00" + b"EOF"            # RLE record: holds one byte
    assert C.largest_ips_record(rle) == 0
    assert check({"station/translation-patches/p/x.ips": b"not an ips"})


def test_the_repository_itself_passes():
    r = subprocess.run(["python3", "scripts/check_no_roms.py"], cwd=ROOT, capture_output=True, text=True)
    assert r.returncode == 0, r.stdout
