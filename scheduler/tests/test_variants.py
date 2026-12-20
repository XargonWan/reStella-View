import copy
import json

import pytest
from restella_scheduler import generator as g
from restella_scheduler import variants as V
from restella_scheduler.cli import main
from restella_scheduler import loader as L

WEEK = "2026-W52"
WORLD = {"id": "world", "name": "World", "languages": ["en"], "default": True}
JP = {"id": "jp", "name": "Japan", "languages": ["ja", "en"], "legacy": True}


def _setup(data, english=("demo_orbit_racer", "demo_comet_quest")):
    station, catalog, events = data
    st = copy.deepcopy(station)
    st["variants"] = [WORLD, JP]
    cat = copy.deepcopy(catalog)
    for cid, m in cat.items():
        m["languages"] = ["en"] if cid in english else (["any"] if cid == st["filler_content"] else ["ja"])
    return st, cat, events


def test_languages_default_to_japanese_and_any_matches_everything():
    assert V.languages_of({}) == ["ja"]
    assert V.accepts(WORLD, {"languages": ["any"]})
    assert not V.accepts(WORLD, {})
    assert V.accepts(JP, {})
    assert V.accepts(WORLD, {"languages": ["ja", "en"]})


def test_japan_is_the_identity_and_world_has_no_japanese_only_content(data):
    st, cat, ev = _setup(data)
    doc, _ = g.generate_week(st, cat, ev, WEEK)
    jp = V.localize(doc, cat, st, JP)
    assert [e["content_id"] for e in jp["entries"]] == [e["content_id"] for e in doc["entries"]]
    assert jp["variant"] == "jp"
    w = V.localize(doc, cat, st, WORLD)
    assert w["variant"] == "world"
    assert all(V.accepts(WORLD, cat[e["content_id"]]) for e in w["entries"])
    assert any("localized_from" in e for e in w["entries"])
    assert all(cat[e["localized_from"]]["languages"] == ["ja"] for e in w["entries"] if "localized_from" in e)


def test_world_keeps_every_slot_gapless_and_valid(data):
    st, cat, ev = _setup(data)
    doc, _ = g.generate_week(st, cat, ev, WEEK)
    w = V.localize(doc, cat, st, WORLD)
    assert g.check_schedule(w, cat) == []
    L.validate(w, "schedule", "world")
    assert [(e["start"], e["end"], e.get("slot")) for e in w["entries"]] == [(e["start"], e["end"], e.get("slot")) for e in doc["entries"]]


def test_localisation_is_deterministic_and_does_not_touch_the_base(data):
    st, cat, ev = _setup(data)
    doc, _ = g.generate_week(st, cat, ev, WEEK)
    before = json.dumps(doc, sort_keys=True)
    a, b = V.localize(doc, cat, st, WORLD), V.localize(doc, cat, st, WORLD)
    assert json.dumps(a, sort_keys=True) == json.dumps(b, sort_keys=True)
    assert json.dumps(doc, sort_keys=True) == before


def test_replacements_vary_and_do_not_repeat_back_to_back(data):
    st, cat, ev = _setup(data, english=("demo_orbit_racer", "demo_comet_quest", "demo_nebula_puzzle", "demo_starlight_dash"))
    doc, _ = g.generate_week(st, cat, ev, WEEK)
    w = V.localize(doc, cat, st, WORLD)
    by_slot: dict = {}
    for e in w["entries"]:
        if "localized_from" in e:
            by_slot.setdefault(e.get("slot"), []).append(e["content_id"])
    used = {c for seq in by_slot.values() for c in seq}
    assert len(used) >= 3, "the English blocks must not always be the same programme"
    for seq in by_slot.values():
        assert all(a != b for a, b in zip(seq, seq[1:]))


def test_slots_do_not_follow_the_same_sequence(data):
    st, cat, _ = _setup(data, english=("demo_orbit_racer", "demo_comet_quest", "demo_nebula_puzzle", "demo_starlight_dash"))
    jp_only = next(c for c, m in cat.items() if m["languages"] == ["ja"])
    entries = []
    for slot in ("a", "b"):
        for i in range(40):
            entries.append({"id": f"{i:02d}-{slot}", "start": f"2026-12-21T{i // 2:02d}:{(i % 2) * 30:02d}:00Z",
                            "end": f"2026-12-21T{(i + 1) // 2:02d}:{((i + 1) % 2) * 30:02d}:00Z", "content_id": jp_only,
                            "title": "x", "category": "satellaview_original", "source": "auto", "slot": slot})
    w = V.localize({"seed": "ab" * 32, "entries": entries}, cat, st, WORLD)
    seqs = {s: [e["content_id"] for e in w["entries"] if e["slot"] == s] for s in ("a", "b")}
    assert all(len(x) == 40 for x in seqs.values())
    assert seqs["a"] != seqs["b"]


def test_empty_english_pool_falls_back_to_the_station_filler(data):
    st, cat, ev = _setup(data, english=())
    doc, _ = g.generate_week(st, cat, ev, WEEK)
    w = V.localize(doc, cat, st, WORLD)
    assert g.check_schedule(w, cat) == []
    assert {e["content_id"] for e in w["entries"] if "localized_from" in e} == {st["filler_content"]}


def test_series_and_premiere_marks_are_dropped_on_replacement(data):
    st, cat, ev = _setup(data)
    doc, _ = g.generate_week(st, cat, ev, WEEK)
    w = V.localize(doc, cat, st, WORLD)
    for e in w["entries"]:
        if "localized_from" in e:
            assert "series" not in e and "premiere" not in e and e["source"] != "series"


def test_a_programme_native_to_the_variant_is_never_replaced(data):
    st, cat, ev = _setup(data)
    doc, _ = g.generate_week(st, cat, ev, WEEK)
    w = V.localize(doc, cat, st, WORLD)
    native = {e["id"] for e in doc["entries"] if V.accepts(WORLD, cat[e["content_id"]])}
    assert native <= {e["id"] for e in w["entries"]}


def test_live_catalog_languages_and_bios_table():
    station = L.load_station(L.__file__ and __import__("pathlib").Path(__file__).resolve().parents[2])
    ids = {b["id"] for b in station["bios"]}
    assert {"bsx_jp", "bsx_en", "bsx_en_drm_free"} <= ids
    assert {v["id"] for v in station["variants"]} == {"world", "jp"}
    assert len([v for v in station["variants"] if v.get("default")]) == 1
    assert all(len(b["sha256"]) == 64 and len(b["sha1"]) == 40 for b in station["bios"])


def test_cli_derives_world_from_a_published_jp_week_without_rewriting_it(tmp_path, data):
    import shutil, yaml
    from pathlib import Path
    root = Path(__file__).resolve().parent / "fixtures"
    shutil.copytree(root / "station", tmp_path / "station")
    shutil.copytree(root.parents[2] / "protocol", tmp_path / "protocol")
    sp = tmp_path / "station" / "station.yml"
    doc = yaml.safe_load(sp.read_text())
    doc["variants"] = [WORLD, JP]
    sp.write_text(yaml.safe_dump(doc))
    for f in (tmp_path / "station" / "catalog").glob("*.json"):
        m = json.loads(f.read_text()); m["languages"] = ["en"] if "orbit" in f.stem else ["ja"]; f.write_text(json.dumps(m))
    assert main(["--root", str(tmp_path), "generate", "--week", WEEK]) == 0
    jp = tmp_path / "station" / "schedules" / "jp" / f"{WEEK}.json"
    wd = tmp_path / "station" / "schedules" / "world" / f"{WEEK}.json"
    assert jp.exists() and wd.exists()
    before = jp.read_bytes()
    wd.unlink()
    assert main(["--root", str(tmp_path), "generate", "--week", WEEK]) == 0
    assert jp.read_bytes() == before, "the published base week must never be rewritten"
    assert wd.exists()
    assert main(["--root", str(tmp_path), "validate"]) == 0
    d = json.loads(wd.read_text()); d["entries"][0]["title"] = "hand edited"; d["entries"][0]["content_id"] = d["entries"][1]["content_id"]
    wd.write_text(json.dumps(d))
    assert main(["--root", str(tmp_path), "validate"]) == 1
