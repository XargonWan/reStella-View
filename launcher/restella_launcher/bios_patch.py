"""In-memory BIOS text fixes: the project's small IPS patches (bios_patches/, a copy of station/bios-patches/).

A patch is applied only when the BIOS's SHA-256 equals its target_sha256 and the result equals result_sha256; the
user's own file is never written, only the copy booted as content. Same rules as the Go client's biospatch package.
"""
from __future__ import annotations

import hashlib
import json
from importlib import resources


class IPSError(ValueError):
    pass


def apply_ips(data: bytes, ips: bytes) -> bytes:
    """Return a patched copy of data (plain IPS: records, RLE records, optional truncation size after EOF)."""
    if len(ips) < 8 or ips[:5] != b"PATCH":
        raise IPSError("not an IPS patch")
    out = bytearray(data)
    i = 5
    while True:
        if i + 3 > len(ips):
            raise IPSError("IPS patch ends without EOF")
        if ips[i:i + 3] == b"EOF":
            i += 3
            break
        if i + 5 > len(ips):
            raise IPSError("truncated IPS record")
        off = int.from_bytes(ips[i:i + 3], "big")
        n = int.from_bytes(ips[i + 3:i + 5], "big")
        i += 5
        if n == 0:
            if i + 3 > len(ips):
                raise IPSError("truncated IPS RLE record")
            chunk = ips[i + 2:i + 3] * int.from_bytes(ips[i:i + 2], "big")
            i += 3
        else:
            if i + n > len(ips):
                raise IPSError("truncated IPS record data")
            chunk = ips[i:i + n]
            i += n
        if off + len(chunk) > len(out):
            raise IPSError(f"IPS record at 0x{off:X} runs past the end of the file")
        out[off:off + len(chunk)] = chunk
    if len(ips) == i + 3:
        size = int.from_bytes(ips[i:i + 3], "big")
        if size <= len(out):
            del out[size:]
    return bytes(out)


def _files():
    return resources.files("restella_launcher").joinpath("bios_patches")


def manifest() -> list[dict]:
    return json.loads(_files().joinpath("patches.json").read_text(encoding="utf-8"))["patches"]


def _sha(b: bytes) -> str:
    return hashlib.sha256(b).hexdigest()


def apply(bios: bytes) -> tuple[bytes, list[str]]:
    """Patch bios with every patch whose target hash matches; returns (bytes to boot, ids applied)."""
    cur, applied = bios, []
    for p in manifest():
        if _sha(cur) != p["target_sha256"]:
            continue
        ips = _files().joinpath(p["file"]).read_bytes()
        if _sha(ips) != p["patch_sha256"]:
            continue
        try:
            out = apply_ips(cur, ips)
        except IPSError:
            continue
        if _sha(out) == p["result_sha256"]:
            cur, applied = out, applied + [p["id"]]
    return cur, applied
