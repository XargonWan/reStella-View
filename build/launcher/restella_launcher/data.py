"""Fetching schedule/catalog with timeouts, retries, atomic cache writes and offline fallback."""
from __future__ import annotations

import json
import time
import urllib.error
import urllib.request
from datetime import datetime, timedelta, timezone
from pathlib import Path

from .config import Config, cache_dir

FMT = "%Y-%m-%dT%H:%M:%SZ"
MAX_BYTES = 32 * 1024 * 1024


class DataUnavailable(Exception):
    pass


def parse_utc(s: str) -> datetime:
    return datetime.strptime(s, FMT).replace(tzinfo=timezone.utc)


def week_id(d: datetime) -> str:
    y, w, _ = d.astimezone(timezone.utc).isocalendar()
    return f"{y}-W{w:02d}"


def _fetch(base: str, rel: str, retries: int = 3, timeout: float = 10) -> bytes:
    if base.startswith(("http://", "https://")):
        if base.startswith("http://") and "localhost" not in base and "127.0.0.1" not in base:
            raise DataUnavailable("refusing non-HTTPS base_url")
        err: Exception | None = None
        for i in range(retries):
            try:
                req = urllib.request.Request(f"{base.rstrip('/')}/{rel}", headers={"User-Agent": "restella-launcher"})
                with urllib.request.urlopen(req, timeout=timeout) as r:
                    data = r.read(MAX_BYTES + 1)
                if len(data) > MAX_BYTES:
                    raise DataUnavailable(f"{rel}: response too large")
                return data
            except urllib.error.HTTPError as e:
                if e.code == 404:
                    raise DataUnavailable(f"{rel}: not found") from e
                err = e
            except (urllib.error.URLError, TimeoutError, OSError) as e:
                err = e
            time.sleep(0.5 * (i + 1))
        raise DataUnavailable(f"{rel}: {err}")
    p = Path(base) / rel
    if not p.exists():
        raise DataUnavailable(f"{rel}: not found")
    return p.read_bytes()


def get_json(cfg: Config, rel: str, refresh: bool = True) -> tuple[dict, bool]:
    """Return (document, from_cache). Network first, cached copy on failure."""
    cp = cache_dir() / "api" / rel
    if refresh:
        try:
            raw = _fetch(cfg.base_url, rel)
            doc = json.loads(raw)
            cp.parent.mkdir(parents=True, exist_ok=True)
            tmp = cp.with_suffix(cp.suffix + ".tmp")
            tmp.write_bytes(raw)
            tmp.replace(cp)
            return doc, False
        except (DataUnavailable, json.JSONDecodeError):
            pass
    if cp.exists():
        return json.loads(cp.read_text()), True
    raise DataUnavailable(f"{rel}: unavailable and not cached")


class Station:
    """Catalog + schedule window around `now`, with fallback loop when weekly data is missing."""

    def __init__(self, cfg: Config, now: datetime, refresh: bool = True):
        self.cfg, self.now = cfg, now
        cat, c1 = get_json(cfg, "catalog.json", refresh)
        self.catalog = {m["id"]: m for m in cat["items"]}
        self.offline = c1
        self.entries: list[dict] = []
        self.fallback = False
        for k in (0, 1):
            wk = week_id(now + timedelta(weeks=k))
            try:
                doc, cached = get_json(cfg, f"schedules/{wk}.json", refresh)
                self.entries += doc["entries"]
                self.offline = self.offline or cached
            except DataUnavailable:
                if k == 0:
                    self.entries = []
        if not any(parse_utc(e["end"]) > now for e in self.entries):
            self._load_fallback(refresh)
        self.entries.sort(key=lambda e: e["start"])

    def _load_fallback(self, refresh: bool) -> None:
        fb, _ = get_json(self.cfg, "schedules/fallback.json", refresh)
        anchor = parse_utc(fb["start"]); loop = timedelta(days=7)
        base = anchor + ((self.now - anchor) // loop) * loop
        self.entries = []
        for k in (0, 1):
            for e in fb["entries"]:
                s = parse_utc(e["start"]) - anchor + base + k * loop
                t = parse_utc(e["end"]) - anchor + base + k * loop
                self.entries.append({**e, "start": s.strftime(FMT), "end": t.strftime(FMT),
                                     "id": f"{s.strftime('%Y%m%dT%H%M')}-{e['content_id']}"})
        self.fallback = True

    def current(self) -> dict | None:
        return next((e for e in self.entries if parse_utc(e["start"]) <= self.now < parse_utc(e["end"])), None)

    def upcoming(self, limit: int = 10, until: datetime | None = None) -> list[dict]:
        out = [e for e in self.entries if parse_utc(e["start"]) > self.now and (until is None or parse_utc(e["start"]) < until)]
        return out[:limit]

    def find(self, ref: str) -> dict | None:
        if ref == "now":
            return self.current()
        if ref == "next":
            u = self.upcoming(1)
            return u[0] if u else None
        return next((e for e in self.entries if e["id"] == ref or e["content_id"] == ref), None)
