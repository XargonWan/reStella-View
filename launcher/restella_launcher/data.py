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


class _Loader:
    """Reads one load's files from ONE source: the network (net) or the cache, never a mix (same as the Go client's
    station.loader). A network load keeps its files in memory and writes them to the cache only when the whole set is
    complete and consistent (commit), so the cache is always the last good snapshot: a half-done Pages deploy (some
    files 404, others already the new generation) once emptied the town."""

    def __init__(self, base: str, net: bool):
        self.base, self.net = base, net
        self.got: dict[str, bytes] = {}
        self.failed: list[str] = []

    def get(self, rel: str, optional: bool = False) -> dict:
        cp = cache_dir() / "api" / rel
        if not self.net:
            if cp.exists():
                return json.loads(cp.read_text())
            raise DataUnavailable(f"{rel}: unavailable and not cached")
        try:
            raw = _fetch(self.base, rel)
            doc = json.loads(raw)
            self.got[rel] = raw
            return doc
        except (DataUnavailable, json.JSONDecodeError) as e:
            if optional and str(e).endswith("not found"):
                if cp.exists():  # a separate file (next week, plaza index): no generation to mix
                    return json.loads(cp.read_text())
                raise
            self.failed.append(rel)
            raise DataUnavailable(str(e)) from e

    def commit(self) -> None:
        tmps = []
        try:
            for rel, raw in self.got.items():
                cp = cache_dir() / "api" / rel
                cp.parent.mkdir(parents=True, exist_ok=True)
                tmp = cp.with_suffix(cp.suffix + ".tmp")
                tmp.write_bytes(raw)
                tmps.append((tmp, cp))
        except OSError:
            for tmp, _ in tmps:
                tmp.unlink(missing_ok=True)
            return
        for tmp, cp in tmps:
            tmp.replace(cp)


class Station:
    """Catalog + schedule window around `now`, with fallback loop when weekly data is missing.

    With refresh the whole set comes from the network and replaces the cache only when complete and consistent;
    otherwise the previous good snapshot is loaded from the cache and marked offline."""

    def __init__(self, cfg: Config, now: datetime, refresh: bool = True, variant: str | None = None):
        self.cfg, self.now = cfg, now
        if not refresh:
            self._load(_Loader(cfg.base_url, False), variant)
            self.offline = False
            return
        net = _Loader(cfg.base_url, True)
        err: DataUnavailable | None = None
        try:
            self._load(net, variant)
            if not net.failed and self._consistent():
                net.commit()
                self.offline = False
                return
        except DataUnavailable as e:
            err = e
        partial = None if err else dict(self.__dict__)
        try:
            self._load(_Loader(cfg.base_url, False), variant)
        except DataUnavailable:
            if partial is None:
                raise err  # noqa: B904
            self.__dict__.update(partial)  # no snapshot yet: what the network gave is all there is
        self.offline = True

    def _consistent(self) -> bool:
        """Every programme on air now is known to the catalog (a catalog and a schedule of different generations
        drop entries from the town)."""
        return all(e.get("content_id", "") in self.catalog for e in self.entries
                   if e.get("content_id") and parse_utc(e["start"]) <= self.now < parse_utc(e["end"]))

    def _load(self, l: _Loader, variant: str | None) -> None:  # noqa: E741
        self._l = l
        self.catalog = {m["id"]: m for m in l.get("catalog.json")["items"]}
        try:
            self.station = l.get("station.json", optional=True)
        except DataUnavailable:
            self.station = {}
        self.variant, self.variant_reason, self.bios = self._pick_variant(variant)
        self._prefix = f"schedules/{self.variant}/" if self.variant else "schedules/"
        from . import season as S
        self.climate = S.resolve_climate(self.cfg.climate, self.variant, S.local_zone())
        slots = self.station.get("slots") or [{"id": "main"}]
        self.slot_order = [x["id"] for x in slots]
        self.entries: list[dict] = []
        self.fallback = False
        self.town = []
        now = self.now
        for k in (0, 1):
            wk = week_id(now + timedelta(weeks=k))
            try:  # a week the index lists must load; one it does not list is simply not published yet
                doc = l.get(f"{self._prefix}{wk}.json", optional=wk not in self._listed)
                self.entries += doc["entries"]
                self.town += doc.get("town", [])
            except DataUnavailable:
                pass
        if not any(parse_utc(e["end"]) > now for e in self.entries):
            self._load_fallback()
        self.entries.sort(key=lambda e: e["start"])
        self.plazas = self._load_plazas()

    def _load_plazas(self) -> list[dict]:
        """Event Plaza buildings on air now or within 8 days (plaza/index.json, optional), same rules as the Go
        client: a file is kept only if its SHA-256 matches, and is shown only inside its window (plaza_on_air)."""
        import hashlib
        import re
        try:
            ix = self._l.get("plaza/index.json", optional=True)
        except DataUnavailable:
            return []
        out = []
        for p in ix.get("plazas", []):
            try:
                start, end = parse_utc(p["start"]), parse_utc(p["end"])
            except (KeyError, ValueError):
                continue
            if (end <= start or not re.fullmatch(r"plaza/[a-z0-9][a-z0-9_]{1,63}\.xml", p.get("url", ""))
                    or p.get("reconstructed") is not True or start > self.now + timedelta(days=8)):
                continue
            if end <= self.now:   # kept only while its run's after-run line still shows (town.plaza_line)
                try:
                    if parse_utc(p["run_end"]) + timedelta(days=1) <= self.now:
                        continue
                except (KeyError, ValueError):
                    continue
            ok = lambda b: hashlib.sha256(b).hexdigest() == p.get("sha256")
            cp = cache_dir() / "api" / p["url"]
            raw = cp.read_bytes() if cp.exists() else None
            if raw is None or not ok(raw):
                raw = None
                if self._l.net:
                    try:
                        raw = _fetch(self.cfg.base_url, p["url"])
                    except DataUnavailable:
                        raw = None
                    if raw is not None and ok(raw):
                        cp.parent.mkdir(parents=True, exist_ok=True)
                        tmp = cp.with_suffix(".tmp")
                        tmp.write_bytes(raw)
                        tmp.replace(cp)
                    else:
                        raw = None
            out.append({**p, "_start": start, "_end": end, "xml": raw.decode("utf-8") if raw else None})
        return out

    def plaza_on_air(self, at: datetime | None = None) -> dict | None:
        at = at or self.now
        return next((p for p in self.plazas if p["xml"] and p["_start"] <= at < p["_end"]), None)

    def _pick_variant(self, forced: str | None) -> tuple[str | None, str, dict | None]:
        """(variant id or None for a station without variants, why, the BIOS found). Never raises."""
        from . import variant as V
        self._listed: set[str] = set()
        try:
            index = self._l.get("schedules/index.json", optional=True)
        except DataUnavailable:
            index = {}
        offered = index.get("variants") or {}
        if not offered:
            return None, "legacy", None
        bios = V.detect_bios(self.cfg.system_dir, self.station.get("bios", []))
        setting = forced or self.cfg.schedule_variant
        lang = self.cfg.language or V.system_language()
        from . import bios_patch
        vid, why = V.choose(setting, lang, bios_patch.bios_language(bios, self.cfg.bios_translation))
        if vid not in offered:
            vid, why = index.get("default") or next(iter(offered)), "default"
        if isinstance(offered.get(vid), dict):
            self._listed = set(offered[vid].get("weeks") or [])
        return vid, why, bios

    def _load_fallback(self) -> None:
        fb = self._l.get(f"{self._prefix}fallback.json")
        anchor = parse_utc(fb["start"]); loop = timedelta(days=7)
        base = anchor + ((self.now - anchor) // loop) * loop
        self.entries = []
        self.town = []
        for k in (0, 1):
            for state in fb.get("town", []):
                a = parse_utc(state["start"]) - anchor + base + k * loop
                z = parse_utc(state["end"]) - anchor + base + k * loop
                self.town.append({**state, "start": a.strftime(FMT), "end": z.strftime(FMT), "fountain": a.month})
            for e in fb["entries"]:
                s = parse_utc(e["start"]) - anchor + base + k * loop
                t = parse_utc(e["end"]) - anchor + base + k * loop
                self.entries.append({**e, "start": s.strftime(FMT), "end": t.strftime(FMT),
                                     "id": f"{s.strftime('%Y%m%dT%H%M')}-{e['content_id']}"})
        self.fallback = True

    def current_town(self):
        """Town status on air now; the season is chosen here from the player's climate (the published one is global):
        Japan by the JST month, the others by the local month."""
        from . import season as S
        if self.variant == "jp":
            month = self.now.astimezone(timezone(timedelta(hours=9))).month
        else:
            month = self.now.astimezone().month
        season = S.season_for(month, getattr(self, "climate", "northern"))
        for state in self.town:
            if parse_utc(state["start"]) <= self.now < parse_utc(state["end"]):
                return {**state, "season": season}
        m = self.now.astimezone(timezone.utc).month
        return {"fountain": m, "season": season, "npcs": [1, 6]}

    def slot_of(self, e: dict) -> str:
        return e.get("slot") or self.slot_order[0]

    def currents(self) -> list[dict]:
        """Everything on air right now, one entry per slot, in slot order."""
        cur = [e for e in self.entries if parse_utc(e["start"]) <= self.now < parse_utc(e["end"])]
        key = lambda e: self.slot_order.index(self.slot_of(e)) if self.slot_of(e) in self.slot_order else 99  # noqa: E731
        return sorted(cur, key=key)

    def current(self, slot: str | None = None) -> dict | None:
        c = [e for e in self.currents() if slot is None or self.slot_of(e) == slot]
        return c[0] if c else None

    def upcoming(self, limit: int = 10, until: datetime | None = None, slot: str | None = None) -> list[dict]:
        out = [e for e in self.entries if parse_utc(e["start"]) > self.now and (until is None or parse_utc(e["start"]) < until)
               and (slot is None or self.slot_of(e) == slot)]
        return out[:limit]

    def find(self, ref: str, slot: str | None = None) -> dict | None:
        if ref == "now":
            return self.current(slot)
        if ref == "next":
            u = self.upcoming(1, slot=slot)
            return u[0] if u else None
        return next((e for e in self.entries if e["id"] == ref or e["content_id"] == ref), None)
