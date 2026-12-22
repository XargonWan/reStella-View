"""Event Plaza assets: validation of station/plazas/<id>.xml and the published api/v1/plaza/index.json.

A plaza is a SatellaWave <eventplaza> element (original community art only, never extracted Nintendo graphics) that
an event or seasonal rule references with {id, sha256, reconstructed: true}. Clients fetch it by hash and export it
as the Event Plaza expansion only while that event is on air (window = its entries in the published schedule).
"""
from __future__ import annotations

import hashlib
import xml.etree.ElementTree as ET
from datetime import datetime, timedelta
from pathlib import Path

from restella_launcher.bsx_export import ExportError, sjis
from restella_launcher.event_plaza import encode_plaza

from .loader import DataError, fmt_utc, parse_utc

MAX_FILE = 16 * 1024     # the XML as published
MAX_PAYLOAD = 0x2000     # the encoded chunk: half of the 16 KiB BS-X directory
MAX_TILES = 0xE00        # custom tile VRAM (SatellaWave easy import limit)
MAX_METATILES = 0x30     # custom metatiles 0x3D0-0x3FF, one collision byte each


def plaza_path(root: Path, pid: str) -> Path:
    return root / "station" / "plazas" / f"{pid}.xml"


def check_plaza(root: Path, ref: dict, where: str) -> bytes:
    """Return the plaza file after checking hash, size and that it encodes like SatellaWave would."""
    p = plaza_path(root, ref["id"])
    if not p.is_file():
        raise DataError(f"{where}: plaza file {p.relative_to(root)} missing")
    raw = p.read_bytes()
    if len(raw) > MAX_FILE:
        raise DataError(f"{where}: plaza {ref['id']} is larger than {MAX_FILE} bytes")
    if hashlib.sha256(raw).hexdigest() != ref["sha256"]:
        raise DataError(f"{where}: plaza {ref['id']} sha256 does not match the file")
    text = raw.decode("utf-8")
    if "<!DOCTYPE" in text.upper() or "<!ENTITY" in text.upper():
        raise DataError(f"{where}: plaza {ref['id']}: DTD and entities are not allowed")
    node = ET.fromstring(text)
    if node.tag != "eventplaza":
        raise DataError(f"{where}: plaza {ref['id']}: root must be <eventplaza>")
    if len(sjis(node.get("name", ""))) > 16 or not node.get("name"):
        raise DataError(f"{where}: plaza {ref['id']}: name must be 1-16 Shift-JIS bytes")
    try:
        payload = encode_plaza(node, 0)
    except (ExportError, ValueError, KeyError) as exc:
        raise DataError(f"{where}: plaza {ref['id']}: {exc}") from None
    import base64
    tiles = base64.b64decode(node.findtext("tiles", ""))
    tileset = base64.b64decode(node.findtext("tileset", ""))
    collisions = base64.b64decode(node.findtext("collisions", ""))
    if len(tiles) > MAX_TILES or len(tileset) > MAX_METATILES * 8 or len(collisions) > MAX_METATILES:
        raise DataError(f"{where}: plaza {ref['id']}: more tiles or metatiles than the custom VRAM holds")
    if len(payload) > MAX_PAYLOAD:
        raise DataError(f"{where}: plaza {ref['id']}: encoded chunk larger than {MAX_PAYLOAD} bytes")
    return raw


def check_plazas(root: Path, events: list[dict], seasonal: list[dict]) -> int:
    n = 0
    for e in events:
        if "plaza" in e:
            check_plaza(root, e["plaza"], f"event {e['id']}"); n += 1
    for r in seasonal:
        if "plaza" in r:
            check_plaza(root, r["plaza"], f"seasonal {r['id']}"); n += 1
    for r in load_airings(root):
        check_plaza(root, r["plaza"], f"plaza airing {r['id']}"); n += 1
    return n


def plaza_windows(schedule_docs: list[dict], refs: dict[str, dict]) -> list[dict]:
    """On-air windows of every plaza: the span of the entries of its event in the published schedule.

    refs maps an event id (manual id, or seasonal rule id + "_<year>") to {event, plaza}. Replays do not carry the
    plaza (their source is "replay").
    """
    spans: dict[str, list[datetime]] = {}
    for doc in schedule_docs:
        for e in doc.get("entries", []):
            eid = e.get("event_id")
            if e.get("source") != "event" or eid not in refs:
                continue
            s, t = parse_utc(e["start"]), parse_utc(e["end"])
            lo, hi = spans.get(eid, [s, t])
            spans[eid] = [min(lo, s), max(hi, t)]
    out = []
    for eid in sorted(spans, key=lambda k: (spans[k][0], k)):
        r = refs[eid]
        out.append({"id": r["plaza"]["id"], "event_id": eid, "title": r["title"],
                    "start": fmt_utc(spans[eid][0]), "end": fmt_utc(spans[eid][1]),
                    "sha256": r["plaza"]["sha256"], "url": f"plaza/{r['plaza']['id']}.xml",
                    "reconstructed": True, "credit": r["plaza"].get("credit", "")})
    return out


def event_refs(events: list[dict], seasonal: list[dict], years: set[int]) -> dict[str, dict]:
    refs = {e["id"]: {"title": e["title"], "plaza": e["plaza"]} for e in events if "plaza" in e}
    for r in seasonal:
        if "plaza" in r:
            for y in years:
                refs[f"{r['id']}_{y}"] = {"title": r["title"], "plaza": r["plaza"]}
    return refs


def load_airings(root: Path) -> list[dict]:
    """station/plazas/airings.yml: plazas shown while matching programmes air (see the file header)."""
    import yaml
    p = root / "station" / "plazas" / "airings.yml"
    rules = (yaml.safe_load(p.read_text(encoding="utf-8")) or []) if p.is_file() else []
    for r in rules:
        where = f"plaza airing {r.get('id')}"
        if not isinstance(r, dict) or set(r) - {"id", "title", "content_prefixes", "slots", "message", "construction", "after", "plaza"}:
            raise DataError(f"{where}: unknown fields")
        if not r.get("content_prefixes") or not r.get("slots") or not isinstance(r.get("plaza"), dict):
            raise DataError(f"{where}: content_prefixes, slots and plaza are required")
        if r["plaza"].get("reconstructed") is not True:
            raise DataError(f"{where}: plaza must be reconstructed: true")
        msg = r.get("message", {})
        if set(msg) - {"en", "ja"} or any("{next}" not in v for v in msg.values()):
            raise DataError(f"{where}: message needs en/ja lines with {{next}}")
        for k in ("construction", "after"):
            if set(r.get(k, {})) - {"en", "ja"} or any("{" in v.replace("{next}", "") for v in r.get(k, {}).values()):
                raise DataError(f"{where}: {k} needs en/ja lines ({{next}} is the only placeholder)")
    return rules


RUN_GAP = timedelta(days=3)


def _cut(spans: list[list[datetime]], blocked: list[tuple[datetime, datetime]]) -> list[list[datetime]]:
    for bs, be in blocked:
        out = []
        for s, e in spans:
            if e <= bs or s >= be:
                out.append([s, e]); continue
            if s < bs:
                out.append([s, bs])
            if e > be:
                out.append([be, e])
        spans = out
    return spans


def airing_windows(schedule_docs: list[dict], rules: list[dict], blocked: list[dict]) -> list[dict]:
    """Windows of the airing plazas, cut around the event plaza windows (events take precedence)."""
    cut = [(parse_utc(w["start"]), parse_utc(w["end"])) for w in blocked]
    out = []
    for r in rules:
        spans: list[list[datetime]] = []
        for s, e in sorted((parse_utc(x["start"]), parse_utc(x["end"])) for doc in schedule_docs
                           for x in doc.get("entries", [])
                           if x.get("slot") in r["slots"] and x.get("content_id", "").startswith(tuple(r["content_prefixes"]))):
            if spans and s <= spans[-1][1]:
                spans[-1][1] = max(spans[-1][1], e)
            else:
                spans.append([s, e])
        spans = _cut(spans, cut)
        # A run = consecutive windows with gaps under RUN_GAP; its first start / last end drive the clients'
        # construction line (2 days before) and after-run line (1 day after).
        runs, k = [], 0
        for i in range(len(spans)):
            if i + 1 == len(spans) or spans[i + 1][0] - spans[i][1] > RUN_GAP:
                runs += [(spans[k][0], spans[i][1])] * (i + 1 - k)
                k = i + 1
        for i, (s, e) in enumerate(spans):
            w = {"id": r["plaza"]["id"], "event_id": f"{r['id']}_{s:%Y%m%dT%H%M}", "title": r["title"],
                 "start": fmt_utc(s), "end": fmt_utc(e), "sha256": r["plaza"]["sha256"],
                 "url": f"plaza/{r['plaza']['id']}.xml", "reconstructed": True, "credit": r["plaza"].get("credit", "")}
            if r.get("message") and i + 1 < len(spans):
                w["message"] = dict(r["message"])
                w["next"] = fmt_utc(spans[i + 1][0])
            if r.get("construction") or r.get("after"):
                w["run_start"], w["run_end"] = fmt_utc(runs[i][0]), fmt_utc(runs[i][1])
                for k in ("construction", "after"):
                    if r.get(k):
                        w[k] = dict(r[k])
            out.append(w)
    return out


def all_windows(schedule_docs: list[dict], events: list[dict], seasonal: list[dict], airings: list[dict],
                years: set[int]) -> list[dict]:
    ev = plaza_windows(schedule_docs, event_refs(events, seasonal, years))
    return sorted(ev + airing_windows(schedule_docs, airings, ev), key=lambda w: (w["start"], w["event_id"]))
