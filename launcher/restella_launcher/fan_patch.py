"""Third-party English translation patches carried by the launcher (fan_patches/, copies of files kept in
station/translation-patches with their licence notices; named <sha256>.bps). Same rules as the Go package fanpatch:
bytes are handed out only if their SHA-256 is the requested one; the appliers live in bios_patch.
"""
from __future__ import annotations

import hashlib
from importlib import resources


def _dir():
    return resources.files("restella_launcher").joinpath("fan_patches")


def get(sha: str) -> bytes | None:
    sha = sha.lower()
    for ext in (".bps", ".ips"):
        f = _dir().joinpath(sha + ext)
        if f.is_file():
            b = f.read_bytes()
            if hashlib.sha256(b).hexdigest() == sha:
                return b
    return None


def has(sha: str) -> bool:
    return any(_dir().joinpath(sha.lower() + ext).is_file() for ext in (".bps", ".ips"))


def apply(fmt: str, patch: bytes, src: bytes) -> bytes:
    from .bios_patch import apply_bps, apply_ips
    if fmt == "bps":
        return apply_bps(src, patch)
    if fmt == "ips":
        return apply_ips(src, patch)
    raise ValueError(f"unsupported patch format {fmt}")
