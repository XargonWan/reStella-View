"""Match schedule entries against local files, and prepare launchable content."""
from __future__ import annotations

import os
import zipfile
from pathlib import Path

from .bsx_export import ExportError, select_program
from .config import Config, cache_dir
from .data import FMT, parse_utc

READY, MISSING_ROM, MISSING_BIOS, UNSUPPORTED = "ready", "missing_rom", "missing_bios", "unsupported_content"


def _bios_present(cfg: Config, system_dir: str, name: str) -> bool:
    return bool(system_dir) and (Path(system_dir) / name).is_file()


def requirements(manifest: dict, local: dict[str, dict], cfg: Config, system_dir: str) -> dict:
    """Return {status, missing:[...], files:[...]} for one manifest. Never says where to get files."""
    if manifest.get("load_mode") == "placeholder":
        return {"status": UNSUPPORTED, "missing": [], "files": []}
    if manifest.get("core", {}).get("id") != "snes9x":
        return {"status": UNSUPPORTED, "missing": [], "files": []}
    missing, files = [], []
    for f in manifest.get("files", []):
        if f["source"] != "user_provided":
            missing.append({"kind": "download", "name": f["name"]})   # authorised download: resolver, not yet implemented
            continue
        hit = local.get(f["sha256"])
        if hit and (f.get("program_header") or f.get("program_blocks")):
            try:                                          # one programme of a pack dump: it must be there
                materialize({**f, "path": hit["path"], "member": hit["member"]})
            except (ExportError, OSError, KeyError, zipfile.BadZipFile):
                hit = None
        if hit:
            files.append({**f, "path": hit["path"], "member": hit["member"]})
        else:
            missing.append({"kind": "rom", "name": f["name"], "title": manifest["title"], "region": manifest.get("region"),
                            "revision": manifest.get("revision"), "sha256": f["sha256"], "sha1": f.get("sha1"),
                            "crc32": f.get("crc32"), "size": f.get("size")})
    bios = manifest.get("bios_required")
    if bios and not _bios_present(cfg, system_dir, bios["name"]):
        missing.append({"kind": "bios", "name": bios["name"], "region": bios.get("region")})
    status = READY
    if any(m["kind"] == "rom" for m in missing):
        status = MISSING_ROM
    elif any(m["kind"] == "bios" for m in missing):
        status = MISSING_BIOS
    elif missing:
        status = "download_required"
    return {"status": status, "missing": missing, "files": files}


def materialize(file_info: dict) -> Path:
    """Return a path the frontend can open. Zip members are extracted to the cache; originals are never modified.

    A file with `program_header` / `program_blocks` (one programme of a Memory Pack dump) becomes that programme
    alone, cached as content/<sha256>/program-<off>-<blocks>.bs: same rule as Go resolve.SelectProgram.
    """
    off, blocks = file_info.get("program_header") or 0, file_info.get("program_blocks") or 0
    if off or blocks:
        out = cache_dir() / "content" / file_info["sha256"] / f"program-{off:x}-{blocks:02x}.bs"
        if not out.exists():
            plain = {k: v for k, v in file_info.items() if k not in ("program_header", "program_blocks")}
            data = materialize(plain).read_bytes()
            if len(data) % 1024 == 512:
                data = data[512:]                         # copier header: the offset counts in the content
            prog = select_program(data, off, blocks)
            out.parent.mkdir(parents=True, exist_ok=True)
            tmp = out.with_suffix(".part")
            tmp.write_bytes(prog)
            tmp.replace(out)
        return out
    if not file_info.get("member"):
        return Path(file_info["path"])
    safe = os.path.basename(file_info["member"].replace("\\", "/"))
    if not safe or safe in (".", ".."):
        raise ValueError("unsafe archive member name")
    out = cache_dir() / "content" / file_info["sha256"] / safe
    if not out.exists():
        out.parent.mkdir(parents=True, exist_ok=True)
        tmp = out.with_suffix(out.suffix + ".part")
        with zipfile.ZipFile(file_info["path"]) as z, z.open(file_info["member"]) as src, open(tmp, "wb") as dst:
            dst.write(src.read(16 * 1024 * 1024 + 1)[: 16 * 1024 * 1024])
        tmp.replace(out)                                  # atomic
    return out


def seconds(entry: dict, now) -> dict:
    s, e = parse_utc(entry["start"]), parse_utc(entry["end"])
    return {"starts_in": int((s - now).total_seconds()), "ends_in": int((e - now).total_seconds())}
