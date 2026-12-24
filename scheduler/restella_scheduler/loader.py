"""Load and validate station data from the repository."""
from __future__ import annotations

import hashlib
import json
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

import yaml
from jsonschema import Draft202012Validator

SCHEMA_DIR = Path(__file__).resolve().parents[2] / "protocol" / "schemas"


class DataError(Exception):
    """Invalid station data."""


def _schema(name: str) -> Draft202012Validator:
    # Schemas live in /protocol; fall back to cwd-relative lookup (installed use).
    path = SCHEMA_DIR / f"{name}.schema.json"
    if not path.exists():
        path = Path("protocol/schemas") / f"{name}.schema.json"
    return Draft202012Validator(json.loads(path.read_text()))


def validate(instance: Any, schema_name: str, where: str) -> None:
    errors = sorted(_schema(schema_name).iter_errors(instance), key=lambda e: list(e.path))
    if errors:
        msg = "; ".join(f"{'/'.join(map(str, e.path)) or '<root>'}: {e.message}" for e in errors)
        raise DataError(f"{where}: {msg}")


def parse_utc(s: str) -> datetime:
    return datetime.strptime(s, "%Y-%m-%dT%H:%M:%SZ").replace(tzinfo=timezone.utc)


def fmt_utc(d: datetime) -> str:
    return d.astimezone(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def canonical_hash(obj: Any) -> str:
    raw = json.dumps(obj, sort_keys=True, separators=(",", ":"), ensure_ascii=False)
    return hashlib.sha256(raw.encode()).hexdigest()[:16]


def _read(path: Path) -> Any:
    text = path.read_text(encoding="utf-8")
    if path.suffix == ".json":
        return json.loads(text)
    # YAML 1.1 turns unquoted ISO timestamps into datetimes; schemas require strings,
    # so events must quote them (as the docs show).
    return yaml.safe_load(text)


def load_station(root: Path) -> dict:
    data = _read(root / "station" / "station.yml")
    validate(data, "station", "station.yml")
    return data


def load_catalog(root: Path) -> dict[str, dict]:
    items: dict[str, dict] = {}
    editorial = root / "station" / "language-independent.yml"
    independent = set(_read(editorial)["language_independent"]) if editorial.exists() else set()
    # Editorial building map (station/buildings.yml): which building a title airs in, from the historical
    # timetables where known. It overrides the importer's keyword rule at load time; files on disk stay as imported.
    bmap = root / "station" / "buildings.yml"
    buildings = ((_read(bmap) or {}).get("assign") or {}) if bmap.exists() else {}
    for p in sorted((root / "station" / "catalog").rglob("*.json")):
        m = _read(p)
        if m["id"] in independent:
            m["languages"] = sorted(set(m.get("languages", ["ja"])) | {"any"})
        if m["id"] in buildings:
            m.setdefault("scheduling", {})["slot"] = buildings[m["id"]]
        validate(m, "manifest", str(p.relative_to(root)))
        if m["id"] in items:
            raise DataError(f"duplicate content id {m['id']!r} ({p})")
        items[m["id"]] = m
    if independent - items.keys():
        raise DataError(f"Unknown language-independent IDs: {sorted(independent - items.keys())}")
    if set(buildings) - items.keys():
        raise DataError(f"buildings.yml: unknown content IDs: {sorted(set(buildings) - items.keys())}")
    check_patch_translations(root, items)
    return items


def check_patch_translations(root: Path, catalog: dict[str, dict]) -> None:
    """A manifest with `patches` is made by the clients from the original's ROM with a patch kept in
    station/translation-patches: the patch file must be there, its input must be the ROM of `translation_of` and its
    result the manifest's own ROM."""
    kept = {hashlib.sha256(p.read_bytes()).hexdigest()
            for p in (root / "station" / "translation-patches").glob("*/*")
            if p.suffix.lower() in (".ips", ".bps", ".ups", ".xdelta", ".vcdiff")}
    for m in catalog.values():
        for p in m.get("patches", []):
            orig = catalog.get(m.get("translation_of", ""), {})
            roms = [f for f in m.get("files", []) if f.get("role", "rom") == "rom"]
            if p["sha256"] not in kept:
                raise DataError(f"{m['id']}: patch {p['id']} ({p['sha256'][:12]}...) is not a file in station/translation-patches")
            if p["format"] not in ("bps", "ips"):
                raise DataError(f"{m['id']}: patch {p['id']}: clients apply only bps and ips")
            if not any(f.get("sha256") == p["applies_to_sha256"] for f in orig.get("files", [])):
                raise DataError(f"{m['id']}: patch {p['id']} must apply to the ROM of translation_of")
            if not roms or p.get("result_sha256") != roms[0]["sha256"]:
                raise DataError(f"{m['id']}: patch {p['id']} result_sha256 must be the manifest's ROM sha256")


def load_translation_patches(root: Path, catalog: dict[str, dict]) -> dict | None:
    """station/translation-patches.yml: third-party English patches; the kept files live in station/translation-patches."""
    p = root / "station" / "translation-patches.yml"
    if not p.exists():
        return None
    doc = _read(p)
    validate(doc, "translation-patches", "translation-patches.yml")
    ids = [x["id"] for x in doc["patches"]]
    if len(set(ids)) != len(ids):
        raise DataError("translation-patches.yml: duplicate patch ids")
    targets = {t for x in doc["patches"] for t in x["targets"]}
    unknown = sorted((targets | set(doc["untranslated"])) - catalog.keys())
    if unknown:
        raise DataError(f"translation-patches.yml: unknown content IDs: {unknown}")
    by_id = {x["id"]: x for x in doc["patches"]}
    ours = {}
    for t, u in doc["untranslated"].items():
        if u.get("status") != "to_translate_ours":
            continue
        x = by_id.get(u.get("excluded_patch", ""))
        if not x or x.get("bundle", {}).get("status") != "excluded" or t not in x["targets"]:
            raise DataError(f"translation-patches.yml: {t} is to translate (ours) but names no excluded patch of it")
        ours[t] = x["id"]
    if (targets & set(doc["untranslated"])) - ours.keys():
        raise DataError("translation-patches.yml: listed as patched and untranslated: "
                        f"{sorted((targets & set(doc['untranslated'])) - ours.keys())}")
    english = sorted(t for t in targets | set(doc["untranslated"]) if "en" in catalog[t].get("languages", ["ja"]))
    if english:
        raise DataError(f"translation-patches.yml: already English in the catalog: {english}")
    for x in doc["patches"]:
        b = x.get("bundle", {})
        if b.get("status") != "included":
            continue
        d = root / b["dir"]
        if d.name != x["id"] or not (d / "LICENSE-NOTICE.md").is_file():
            raise DataError(f"translation-patches.yml: {x['id']}: {b['dir']} needs to be named after the patch and hold LICENSE-NOTICE.md")
        listed = {f["name"] for f in b["files"]}
        on_disk = {q.name for q in d.iterdir() if q.suffix.lower() in (".ips", ".bps", ".ups", ".xdelta", ".vcdiff")}
        if listed != on_disk:
            raise DataError(f"translation-patches.yml: {x['id']}: patch files listed {sorted(listed)} but found {sorted(on_disk)}")
        for f in b["files"]:
            data = (d / f["name"]).read_bytes()
            if len(data) != f["size"] or hashlib.sha256(data).hexdigest() != f["sha256"]:
                raise DataError(f"translation-patches.yml: {x['id']}: {f['name']} does not match its recorded size/sha256")
            src = f.get("catalog_source")
            if src and not any(c.get("sha256") == f.get("source_sha256") for c in catalog.get(src, {}).get("files", [])):
                raise DataError(f"translation-patches.yml: {x['id']}: {f['name']} source_sha256 is not a file of {src}")
    for m in catalog.values():
        to = m.get("translation_origin") or {}
        if not to.get("patch"):
            continue
        x = by_id.get(to["patch"])
        if not x:
            raise DataError(f"{m['id']}: translation_origin.patch {to['patch']} is not in translation-patches.yml")
        if x.get("origin") and x["origin"] != to["origin"]:
            raise DataError(f"{m['id']}: translation_origin.origin {to['origin']} differs from {x['id']}'s origin {x['origin']}")
    return doc


def load_events(root: Path) -> list[dict]:
    events: list[dict] = []
    seen: set[str] = set()
    d = root / "station" / "events"
    for p in sorted(x for x in d.glob("*") if x.suffix in (".yml", ".yaml", ".json")):
        e = _read(p)
        validate(e, "event", str(p.relative_to(root)))
        if e["id"] in seen:
            raise DataError(f"duplicate event id {e['id']!r}")
        seen.add(e["id"])
        events.append(e)
    return events


def _sjis_len(text: str) -> int:
    return len(text.replace("\n", "\r").encode("cp932", errors="replace"))


def check_station(station: dict, catalog: dict[str, dict]) -> None:
    """Slots, characters and dialogue limits (BS-X strings are Shift-JIS with fixed maximum lengths)."""
    chars = {c["id"] for c in station.get("characters", [])}
    slots = [s["id"] for s in station.get("slots", [])]
    if len(set(slots)) != len(slots):
        raise DataError("duplicate slot ids in station.yml")
    for s in station.get("slots", []):
        if s.get("host") and s["host"] not in chars:
            raise DataError(f"slot {s['id']}: unknown host character {s['host']!r}")
        for lang, text in s.get("greeting", {}).items():
            if _sjis_len(text) > 254:
                raise DataError(f"slot {s['id']}: greeting[{lang}] longer than 254 Shift-JIS bytes")
        for lang, lines in s.get("idle", {}).items():
            for text in lines:
                if _sjis_len(text) > 254:
                    raise DataError(f"slot {s['id']}: idle[{lang}] line longer than 254 Shift-JIS bytes: {text[:30]!r}")
    for key, texts in station.get("dialogue", {}).items():
        for lang, text in texts.items():
            if key == "welcome" and _sjis_len(text) > 99:
                raise DataError(f"dialogue.welcome[{lang}] longer than 99 Shift-JIS bytes")
            # shop souvenir fields (bsx item record: name 20, description 36, usage 70 bytes)
            limit = {"item": 20, "desc": 36, "usage": 70}.get(key.rsplit("_", 1)[-1]) if key.startswith("shop_") else None
            if limit and _sjis_len(text) > limit:
                raise DataError(f"dialogue.{key}[{lang}] longer than {limit} Shift-JIS bytes")
    dps = {d["id"]: d for d in station.get("dayparts", [])}
    groups = {d.get("group") or d["id"] for d in dps.values()}
    for d in dps.values():
        if d["from"] >= d["to"]:
            raise DataError(f"daypart {d['id']}: from must be before to (windows cannot cross midnight)")
    spans = sorted((d["from"], d["to"], d["id"]) for d in dps.values())
    for a, b in zip(spans, spans[1:]):
        if b[0] < a[1]:
            raise DataError(f"dayparts {a[2]} and {b[2]} overlap")
    for m in catalog.values():
        dp = m.get("scheduling", {}).get("daypart")
        if dp and dp not in groups:
            raise DataError(f"{m['id']}: unknown daypart {dp!r}")
        sl = m.get("scheduling", {}).get("slot")
        if sl and slots and sl not in slots:
            raise DataError(f"{m['id']}: unknown slot {sl!r}")


def load_seasonal(root: Path) -> list[dict]:
    p = root / "station" / "seasonal.yml"
    if not p.exists():
        return []
    rules = _read(p) or []
    validate(rules, "seasonal", "seasonal.yml")
    ids = [r["id"] for r in rules]
    if len(set(ids)) != len(ids):
        raise DataError("duplicate seasonal rule ids")
    return rules


def series_parts(catalog: dict[str, dict]) -> dict[str, list[dict]]:
    """series id -> manifests ordered by part (must be contiguous 1..N)."""
    groups: dict[str, dict[int, dict]] = {}
    for m in catalog.values():
        sr = m.get("scheduling", {}).get("series")
        if sr:
            if sr["part"] in groups.setdefault(sr["id"], {}):
                raise DataError(f"series {sr['id']!r}: part {sr['part']} defined twice")
            groups[sr["id"]][sr["part"]] = m
    out = {}
    for sid, parts in groups.items():
        if sorted(parts) != list(range(1, len(parts) + 1)) or len(parts) < 2:
            raise DataError(f"series {sid!r} needs contiguous parts 1..N (N>=2), got {sorted(parts)}")
        out[sid] = [parts[i] for i in sorted(parts)]
    return out


def check_references(station: dict, catalog: dict[str, dict], events: list[dict]) -> None:
    check_station(station, catalog)
    series_parts(catalog)
    for e in events:
        if e.get("slot") and station.get("slots") and e["slot"] not in [s["id"] for s in station["slots"]]:
            raise DataError(f"event {e['id']}: unknown slot {e['slot']!r}")
    if station["filler_content"] not in catalog:
        raise DataError(f"filler_content {station['filler_content']!r} not in catalog")
    for e in events:
        for cid in e["content"]:
            if cid not in catalog:
                raise DataError(f"event {e['id']}: unknown content {cid!r}")
    for m in catalog.values():
        orig = m.get("translation_of")
        if not orig:
            continue
        if orig not in catalog or orig == m["id"]:
            raise DataError(f"{m['id']}: translation_of {orig!r} is not another catalog item")
        if catalog[orig].get("translation_of"):
            raise DataError(f"{m['id']}: translation_of {orig!r} is itself a translation")
        if set(m.get("languages", ["ja"])) <= set(catalog[orig].get("languages", ["ja"])):
            raise DataError(f"{m['id']}: a translation must add a language the original does not have")
    seen: dict[tuple[str, int, int], str] = {}
    for m in catalog.values():
        for f in m.get("files", []):
            # Identity is the ROM. Companion files (MSU-1 audio, data) are legitimately shared between packs, and one
            # combined Memory Pack dump backs one manifest per programme, told apart by program_header/program_blocks.
            if f.get("role", "rom") != "rom":
                continue
            key = (f["sha256"], f.get("program_header", 0), f.get("program_blocks", 0))
            if key in seen and seen[key] != m["id"]:
                raise DataError(f"same file hash in {seen[key]!r} and {m['id']!r}")
            seen[key] = m["id"]
    series: dict[str, list[int]] = {}
    for m in catalog.values():
        ep = m.get("scheduling", {}).get("episodic")
        if ep:
            series.setdefault(ep["series"], []).append(ep["episode"])
    for name, eps in series.items():
        if sorted(eps) != list(range(1, len(eps) + 1)):
            raise DataError(f"episodic series {name!r} must have contiguous episodes 1..N, got {sorted(eps)}")


def catalog_version(catalog: dict[str, dict]) -> str:
    return canonical_hash([catalog[k] for k in sorted(catalog)])
