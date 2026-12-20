"""Which schedule variant (world / jp) to follow.

Rule (same in every reStella client):
  1. an explicit setting ("world" or "jp") always wins;
  2. otherwise ("auto") Japan is chosen when the user's language is Japanese OR the BS-X BIOS found is a known
     non-English one; in every other case World.
Only hashes decide what a BIOS is; a file with an unknown hash says nothing about language.
"""
from __future__ import annotations

import hashlib
import os
from pathlib import Path

from .scan import normalize

SETTINGS = ("auto", "world", "jp")
BIOS_SIZE = 1024 * 1024


def system_language(env: dict | None = None) -> str:
    """Two-letter language of the environment (LC_ALL, LC_MESSAGES, LANGUAGE, LANG), "" when unknown."""
    e = os.environ if env is None else env
    for k in ("LC_ALL", "LC_MESSAGES", "LANGUAGE", "LANG"):
        v = (e.get(k) or "").strip()
        if v and v not in ("C", "POSIX"):
            return v.replace("-", "_").split("_")[0].split(".")[0].split(":")[0].lower()
    return ""


def detect_bios(system_dir: str, known: list[dict]) -> dict | None:
    """The known BIOS (a `station.bios` row) found in `system_dir`, or None. The first match in table order."""
    if not system_dir or not known:
        return None
    d = Path(system_dir)
    if not d.is_dir():
        return None
    by_sha = {b["sha256"]: b for b in known}
    names = {b["name"] for b in known} | {"BS-X.bin", "bs-x.sfc", "BS-X.sfc"}
    found: dict[str, dict] = {}
    for p in sorted(d.iterdir()):
        if not p.is_file() or p.name not in names and p.name.lower() not in {n.lower() for n in names}:
            continue
        try:
            if p.stat().st_size not in (BIOS_SIZE, BIOS_SIZE + 512):
                continue
            sha = hashlib.sha256(normalize(p.read_bytes())).hexdigest()
        except OSError:
            continue
        if sha in by_sha:
            found[sha] = by_sha[sha]
    for b in known:
        if b["sha256"] in found:
            return b
    return None


def choose(setting: str, language: str, bios_language: str | None) -> tuple[str, str]:
    """(variant id, reason). `reason` is shown to the user: forced / language / bios / default."""
    if setting in ("world", "jp"):
        return setting, "forced"
    if language == "ja":
        return "jp", "language"
    if bios_language == "ja":
        return "jp", "bios"
    return "world", "default"
