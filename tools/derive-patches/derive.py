"""Derive BPS patches original -> translated for the tr_* manifests (hashes of the user's own files only).

usage: uv run python tools/derive-patches/derive.py OUT_DIR ROM_DIR [ROM_DIR ...]

Finds, by SHA-256 of the normalised content (copier header stripped, ZIP members read), the ROM of every tr_*
manifest with `translation_of` and the ROM of that original, writes OUT_DIR/<tr id>.bps, checks it with the
launcher's own applier and prints a JSON report (sizes, action byte counts). No ROM is written anywhere.
"""
from __future__ import annotations

import hashlib
import json
import sys
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "launcher"))
sys.path.insert(0, str(Path(__file__).resolve().parent))

from restella_launcher.bios_patch import apply_bps  # noqa: E402
from restella_launcher.scan import ROM_EXTS, normalize  # noqa: E402
import bps_encode  # noqa: E402


def index(dirs: list[str]) -> dict[str, tuple[str, bytes]]:
    found: dict[str, tuple[str, bytes]] = {}
    for d in dirs:
        for p in Path(d).rglob("*"):
            low = p.name.lower()
            try:
                if low.endswith(ROM_EXTS) and p.is_file() and p.stat().st_size <= 16 << 20:
                    blobs = [(str(p), p.read_bytes())]
                elif low.endswith(".zip") and p.is_file():
                    with zipfile.ZipFile(p) as z:
                        blobs = [(f"{p}!{i.filename}", z.read(i)) for i in z.infolist()
                                 if i.filename.lower().endswith(ROM_EXTS) and i.file_size <= 16 << 20]
                else:
                    continue
            except (OSError, zipfile.BadZipFile):
                continue
            for name, b in blobs:
                b = normalize(b)
                found.setdefault(hashlib.sha256(b).hexdigest(), (name, b))
    return found


def main(argv: list[str]) -> int:
    out = Path(argv[0]); out.mkdir(parents=True, exist_ok=True)
    have = index(argv[1:])
    cat = {json.loads(f.read_text())["id"]: json.loads(f.read_text()) for f in (ROOT / "station" / "catalog").glob("*.json")}
    report = []
    for m in sorted((m for m in cat.values() if m["id"].startswith("tr_")), key=lambda m: m["id"]):
        rom = next(f for f in m["files"] if f.get("role", "rom") == "rom")
        row = {"id": m["id"], "translation_of": m.get("translation_of"), "result_sha256": rom["sha256"]}
        if m.get("patches"):
            row["status"] = "already_patched"
        elif not m.get("translation_of"):
            row["status"] = "no_original_linked"
        elif rom["sha256"] not in have:
            row["status"] = "translated_rom_not_found"
        else:
            orig = cat.get(m["translation_of"], {})
            osha = next((f["sha256"] for f in orig.get("files", []) if f.get("role", "rom") == "rom"
                         and "program_header" not in f), None)
            if not osha or osha not in have:
                row["status"] = "original_rom_not_found"
                row["applies_to_sha256"] = osha
            else:
                src, dst = have[osha][1], have[rom["sha256"]][1]
                patch, stats = bps_encode.create(src, dst)
                assert hashlib.sha256(apply_bps(src, patch)).hexdigest() == rom["sha256"]
                p = out / f"{m['id']}.bps"
                p.write_bytes(patch)
                row.update(status="derived", applies_to_sha256=osha, source_size=len(src), target_size=len(dst),
                           patch_size=len(patch), patch_sha256=hashlib.sha256(patch).hexdigest(),
                           source_file=have[osha][0], target_file=have[rom["sha256"]][0], **stats)
        report.append(row)
        print(json.dumps(row), flush=True)
    (out / "report.json").write_text(json.dumps(report, indent=1))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
