"""Local content scanner. Runs entirely offline; nothing is ever sent anywhere.

Results are cached in SQLite keyed by (path, mtime, size) so rescans are incremental.
"""
from __future__ import annotations

import hashlib
import json
import os
import sqlite3
import zipfile
import zlib
from pathlib import Path

from .config import cache_dir

ROM_EXTS = (".sfc", ".smc", ".swc", ".fig", ".bs", ".bsx", ".st")
MAX_ROM_BYTES = 16 * 1024 * 1024      # decompression-bomb / junk guard
MAX_ZIP_MEMBERS = 64


def normalize(data: bytes) -> bytes:
    """Strip a 512-byte copier header so hashes do not depend on it."""
    return data[512:] if len(data) % 1024 == 512 else data


def digests(data: bytes) -> dict:
    d = normalize(data)
    return {"sha256": hashlib.sha256(d).hexdigest(), "sha1": hashlib.sha1(d).hexdigest(),
            "crc32": f"{zlib.crc32(d) & 0xffffffff:08x}", "size": len(d)}


def _scan_file(path: Path) -> list[dict]:
    found: list[dict] = []
    low = path.name.lower()
    if low.endswith(ROM_EXTS):
        if path.stat().st_size <= MAX_ROM_BYTES:
            found.append({**digests(path.read_bytes()), "member": None})
    elif low.endswith(".zip"):
        try:
            with zipfile.ZipFile(path) as z:
                infos = z.infolist()[:MAX_ZIP_MEMBERS]
                for i in infos:
                    if i.filename.lower().endswith(ROM_EXTS) and 0 < i.file_size <= MAX_ROM_BYTES:
                        with z.open(i) as f:
                            data = f.read(MAX_ROM_BYTES + 1)   # real size, not the declared one
                        if len(data) <= MAX_ROM_BYTES:
                            found.append({**digests(data), "member": i.filename})
        except (zipfile.BadZipFile, OSError):
            pass
    return found


class Index:
    def __init__(self, db: Path | None = None):
        db = db or cache_dir() / "scan.sqlite"
        db.parent.mkdir(parents=True, exist_ok=True)
        self.db = sqlite3.connect(db)
        self.db.execute("CREATE TABLE IF NOT EXISTS files(path TEXT PRIMARY KEY, mtime INTEGER, size INTEGER, hashes TEXT)")

    def scan(self, dirs: list[str]) -> dict:
        stats = {"files": 0, "hashed": 0, "cached": 0}
        for d in dirs:
            for root, _, names in os.walk(d, followlinks=False):
                for n in sorted(names):
                    if not n.lower().endswith(ROM_EXTS + (".zip",)):
                        continue
                    p = Path(root) / n
                    try:
                        st = p.stat()
                    except OSError:
                        continue
                    stats["files"] += 1
                    row = self.db.execute("SELECT mtime,size FROM files WHERE path=?", (str(p),)).fetchone()
                    if row == (st.st_mtime_ns, st.st_size):
                        stats["cached"] += 1; continue
                    self.db.execute("REPLACE INTO files VALUES(?,?,?,?)",
                                    (str(p), st.st_mtime_ns, st.st_size, json.dumps(_scan_file(p))))
                    stats["hashed"] += 1
        self.db.commit()
        return stats

    def lookup(self) -> dict[str, dict]:
        """sha256 -> {path, member, ...}, only for files that still exist."""
        out: dict[str, dict] = {}
        for path, hashes in self.db.execute("SELECT path,hashes FROM files"):
            if not os.path.exists(path):
                continue
            for h in json.loads(hashes):
                out.setdefault(h["sha256"], {**h, "path": path})
        return out
