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
        if not hit:
            hit = _patch_source(manifest, f, local)
        if hit and (f.get("program_header") or f.get("program_blocks")):
            try:                                          # one programme of a pack dump: it must be there
                materialize({**f, **_where(hit)})
            except (ExportError, OSError, KeyError, ValueError, zipfile.BadZipFile):
                hit = None
        if hit:
            files.append({**f, **_where(hit)})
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


_WHERE = ("path", "member", "patch_sha256", "patch_format", "source_sha256")


def _where(hit: dict) -> dict:
    """Where a manifest file is: a local file (path, member) and, for a translation made from the user's original, the
    patch to apply (patch_sha256, patch_format) and the original's hash (source_sha256)."""
    return {k: hit[k] for k in _WHERE if k in hit}


def _patched_path(result: str) -> Path:
    return cache_dir() / "content" / result / "translated.sfc"


def _patch_source(manifest: dict, f: dict, local: dict[str, dict]) -> dict | None:
    """A translation (manifest `patches`) the user has only as the Japanese original: same rule as Go
    resolve.patchSource. Cheap: hash lookups and one stat; the patch is applied by materialize."""
    from . import fan_patch
    for p in manifest.get("patches", []):
        if p.get("result_sha256") != f["sha256"] or p["format"] not in ("bps", "ips") or not fan_patch.has(p["sha256"]):
            continue
        if _patched_path(f["sha256"]).is_file():
            return {"path": str(_patched_path(f["sha256"])), "member": None}
        src = local.get(p["applies_to_sha256"])
        if src:
            return {"path": src["path"], "member": src["member"], "patch_sha256": p["sha256"],
                    "patch_format": p["format"], "source_sha256": p["applies_to_sha256"]}
    return None


def _materialize_patched(file_info: dict) -> Path:
    import hashlib
    from . import fan_patch
    from .scan import normalize
    out = _patched_path(file_info["sha256"])
    if out.exists():
        return out
    src = {"path": file_info["path"], "member": file_info.get("member"), "sha256": file_info["source_sha256"]}
    data = normalize(materialize(src).read_bytes())
    if hashlib.sha256(data).hexdigest() != file_info["source_sha256"]:
        raise ValueError("the original ROM changed since it was scanned")
    patch = fan_patch.get(file_info["patch_sha256"])
    if patch is None:
        raise ValueError("translation patch not available in this launcher")
    try:
        res = fan_patch.apply(file_info["patch_format"], patch, data)
    except (RuntimeError, ValueError) as exc:          # BPS errors are TranslationError (RuntimeError)
        raise ValueError(f"translation patch failed: {exc}") from exc
    if hashlib.sha256(res).hexdigest() != file_info["sha256"]:
        raise ValueError("the translated ROM has an unexpected hash")
    out.parent.mkdir(parents=True, exist_ok=True)
    tmp = out.with_suffix(".part")
    tmp.write_bytes(res)
    tmp.replace(out)
    return out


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
    if file_info.get("patch_sha256"):
        return _materialize_patched(file_info)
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
