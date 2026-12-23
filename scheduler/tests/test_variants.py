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
    assert (w["start"], w["end"], w["slots"]) == (doc["start"], doc["end"], doc["slots"])
    assert w["entries"] != doc["entries"]
    assert all(len(t["npcs"]) == 5 for t in w["town"])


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


def test_world_independent_rotation_uses_accepted_programmes(data):
    st, cat, ev = _setup(data)
    doc, _ = g.generate_week(st, cat, ev, WEEK)
    w = V.localize(doc, cat, st, WORLD)
    assert all(V.accepts(WORLD, cat[e["content_id"]]) for e in w["entries"])
    assert g.check_schedule(w, cat) == []
    assert w["entries"] != doc["entries"]


def _magazine_setup(data):
    st, cat, ev = _setup(data)
    for cid in ("demo_orbit_racer", "demo_comet_quest"):
        cat[cid]["category"] = "magazine"
    return st, cat, ev


def test_world_caps_magazine_repeats_and_leaves_the_rest_to_the_idle_text(data):
    from datetime import timedelta
    st, cat, ev = _magazine_setup(data)
    doc, _ = g.generate_week(st, cat, ev, WEEK)
    w = V.localize(doc, cat, st, WORLD)
    assert g.check_schedule(w, cat) == []
    for cid in ("demo_orbit_racer", "demo_comet_quest"):
        per_slot: dict = {}
        for e in w["entries"]:
            if e["content_id"] == cid:
                per_slot.setdefault(e.get("slot"), []).append(e)
        assert per_slot, cid
        for rows in per_slot.values():
            rows = [r for r in rows if r["source"] == "auto"]  # events/overrides are editorial and keep their time
            for a, b in zip(rows, rows[1:]):
                assert L.parse_utc(b["start"]) - L.parse_utc(a["end"]) >= timedelta(hours=8)
            days: dict = {}
            for e in rows:
                days[e["start"][:10]] = days.get(e["start"][:10], 0) + 1
            assert max(days.values()) <= 3
    assert any(e["source"] == "filler" for e in w["entries"]), "the gaps must be filler (idle text in the town)"
    assert json.dumps(w, sort_keys=True) == json.dumps(V.localize(doc, cat, st, WORLD), sort_keys=True)


def test_japan_keeps_the_relaxed_repeat_for_magazines(data):
    from datetime import timedelta
    st, cat, ev = _magazine_setup(data)
    doc, _ = g.generate_week(st, cat, ev, WEEK)
    assert V.localize(doc, cat, st, JP)["entries"] == [dict(e) for e in doc["entries"]]
    last: dict = {}
    close = 0
    for e in doc["entries"]:
        if e["content_id"] in ("demo_orbit_racer", "demo_comet_quest"):
            k = (e["content_id"], e.get("slot"))
            if k in last and L.parse_utc(e["start"]) - last[k] < timedelta(hours=8):
                close += 1
            last[k] = L.parse_utc(e["end"])
    assert close > 0, "the cap is World-only: Japan may repeat a magazine within 8 h"


def _airings(w, cid):
    return [e for e in w["entries"] if e["content_id"] == cid and e["source"] == "auto"]


def test_world_small_pool_gets_long_programmes_a_daily_cap_and_idle_filler(data):
    """Two English titles in the only building: without the rule World loops them every 20 min all week."""
    from datetime import timedelta
    st, cat, ev = _setup(data)
    doc, _ = g.generate_week(st, cat, ev, WEEK)
    w = V.localize(doc, cat, st, WORLD)
    assert g.check_schedule(w, cat) == []
    for cid in ("demo_orbit_racer", "demo_comet_quest"):
        rows = _airings(w, cid)
        assert rows, cid
        for e in rows:
            assert L.parse_utc(e["end"]) - L.parse_utc(e["start"]) >= g.WORLD_MIN_PROGRAMME
        for a, b in zip(rows, rows[1:]):
            assert L.parse_utc(b["start"]) - L.parse_utc(a["end"]) >= timedelta(hours=8)
        days: dict = {}
        for e in rows:
            days[e["start"][:10]] = days.get(e["start"][:10], 0) + 1
        assert max(days.values()) <= 3
    assert any(e["source"] == "filler" for e in w["entries"])
    assert json.dumps(w, sort_keys=True) == json.dumps(V.localize(doc, cat, st, WORLD), sort_keys=True)


def test_world_large_pool_and_japan_keep_native_lengths(data, monkeypatch):
    st, cat, ev = _setup(data)
    doc, _ = g.generate_week(st, cat, ev, WEEK)
    assert V.localize(doc, cat, st, JP)["entries"] == [dict(e) for e in doc["entries"]]
    short = [e for e in doc["entries"] if e["content_id"] == "demo_orbit_racer" and e["source"] == "auto"]
    assert short and all(L.parse_utc(e["end"]) - L.parse_utc(e["start"]) == timedelta_min(20) for e in short)
    monkeypatch.setattr(g, "WORLD_SMALL_POOL", 2)
    w = V.localize(doc, cat, st, WORLD)
    assert all(L.parse_utc(e["end"]) - L.parse_utc(e["start"]) == timedelta_min(20)
               for e in _airings(w, "demo_orbit_racer"))


def timedelta_min(n):
    from datetime import timedelta
    return timedelta(minutes=n)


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


# ---- translations: the English version of a programme replaces it in World ----

def _tr_catalog(data):
    st, cat, _ = _setup(data, english=("demo_orbit_racer",))
    ja = [c for c, m in cat.items() if m["languages"] == ["ja"]][:2]
    a, b = ja
    tr = {**copy.deepcopy(cat[a]), "id": "tr_a", "title": "A (English)", "languages": ["en"], "translation_of": a,
          "scheduling": {**cat[a].get("scheduling", {}), "auto": False}}
    cat["tr_a"] = tr
    return st, cat, a, b


def _doc(a, b, series=False):
    ea = {"id": "20261221T0000-main-a", "start": "2026-12-21T00:00:00Z", "end": "2026-12-21T00:20:00Z", "content_id": a,
          "title": "A", "category": "satellaview_original", "source": "series" if series else "auto", "slot": "main"}
    if series:
        ea["series"] = {"id": "s", "part": 2, "parts": 4}
    eb = {**ea, "id": "20261221T0020-main-b", "start": "2026-12-21T00:20:00Z", "end": "2026-12-21T00:40:00Z", "content_id": b,
          "title": "B", "source": "auto"}
    eb.pop("series", None)
    return {"seed": "cd" * 32, "entries": [ea, eb]}


def test_a_translation_replaces_its_original_in_world(data):
    st, cat, a, b = _tr_catalog(data)
    w = V.localize(_doc(a, b), cat, st, WORLD)
    first = w["entries"][0]
    assert first["content_id"] == "tr_a" and first["localized_from"] == a
    assert first["title"] == "A (English)"
    other = w["entries"][1]
    assert other["content_id"] == "demo_orbit_racer" and other["localized_from"] == b, "no translation: a pool block"


def test_a_translation_is_the_same_programme_so_it_keeps_its_series_part(data):
    st, cat, a, b = _tr_catalog(data)
    first = V.localize(_doc(a, b, series=True), cat, st, WORLD)["entries"][0]
    assert first["series"] == {"id": "s", "part": 2, "parts": 4} and first["source"] == "series"


def test_japan_airs_the_original_and_never_the_translation(data):
    st, cat, a, b = _tr_catalog(data)
    jp = V.localize(_doc(a, b), cat, st, JP)
    assert [e["content_id"] for e in jp["entries"]] == [a, b]


def test_translations_are_never_scheduled_as_programmes_of_their_own(data):
    st, cat, a, b = _tr_catalog(data)
    doc, _ = g.generate_week(st, cat, [], WEEK)
    assert "tr_a" not in {e["content_id"] for e in doc["entries"]}
    assert "tr_a" in V._pool(WORLD, cat), "but it is available to World"


def test_world_with_a_full_week_still_has_no_holes_and_prefers_translations(data):
    st, cat, a, b = _tr_catalog(data)
    doc, _ = g.generate_week(st, cat, [], WEEK)
    w = V.localize(doc, cat, st, WORLD)
    assert g.check_schedule(w, cat) == []
    for e in w["entries"]:
        if e.get("localized_from") == a:
            assert e["content_id"] == "tr_a"


def test_loader_rejects_bad_translation_links(data):
    st, cat, ev = data
    cat = copy.deepcopy(cat)
    ids = [c for c in cat][:3]
    base = copy.deepcopy(cat[ids[0]])
    for bad, why in [({"translation_of": "nope"}, "not another"), ({"translation_of": "tr_x"}, "not another"),
                     ({"translation_of": ids[1], "languages": ["ja"]}, "add a language")]:
        c2 = copy.deepcopy(cat)
        c2["tr_x"] = {**base, "id": "tr_x", "languages": ["en"], **bad, "files": []}
        if bad.get("translation_of") == ids[1]:
            c2[ids[1]]["languages"] = ["ja"]
        with pytest.raises(L.DataError, match=why):
            L.check_references(st, c2, ev)
    c3 = copy.deepcopy(cat)
    c3[ids[1]]["translation_of"] = ids[2]
    c3[ids[1]]["languages"], c3[ids[2]]["languages"] = ["en"], ["ja"]
    c3["tr_y"] = {**base, "id": "tr_y", "languages": ["en"], "translation_of": ids[1], "files": []}
    with pytest.raises(L.DataError, match="itself a translation"):
        L.check_references(st, c3, ev)


def test_apply_overrides_changes_only_its_own_window_in_every_variant(tmp_path):
    """An override must not reshuffle the rest of an already derived variant week (World was re-localised whole)."""
    import shutil, yaml
    from pathlib import Path
    from restella_scheduler.loader import parse_utc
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
    sched = tmp_path / "station" / "schedules"
    before = {v: json.loads((sched / v / f"{WEEK}.json").read_text()) for v in ("jp", "world")}
    slot = before["jp"]["entries"][0].get("slot")
    ov = {"id": "emergency", "title": "Emergency", "start": "2026-12-23T10:07:00Z", "duration_minutes": 30,
          "content": ["demo_comet_quest"], "priority": 100, "override": True, "replay": False}
    if slot:
        ov["slot"] = slot
    (tmp_path / "station" / "events" / "emergency.yml").write_text(yaml.safe_dump(ov))
    assert main(["--root", str(tmp_path), "apply-overrides", "--week", WEEK]) == 0
    s, t = parse_utc(ov["start"]), parse_utc("2026-12-23T10:37:00Z")

    def outside(d):
        return [e for e in d["entries"] if e.get("slot") != slot or parse_utc(e["end"]) <= s or parse_utc(e["start"]) >= t]

    for v in ("jp", "world"):
        after = json.loads((sched / v / f"{WEEK}.json").read_text())
        assert after["revision"] == before[v]["revision"] + 1
        pieces = [e for e in after["entries"] if e.get("truncated") and e not in before[v]["entries"]]
        assert len(pieces) <= 2, f"{v}: only the two neighbours of the window may be cut"
        assert [e for e in outside(after) if e not in pieces] == outside(before[v]), f"{v}: entries outside the window changed"
        inside = [e for e in after["entries"] if e.get("slot") == slot and parse_utc(e["start"]) >= s and parse_utc(e["end"]) <= t]
        assert inside and all(e.get("event_id") == "emergency" or e.get("localized_from") == "demo_comet_quest" for e in inside)
        assert after.get("town") == before[v].get("town")
    assert main(["--root", str(tmp_path), "validate"]) == 0
    # A second run is a no-op.
    snap = (sched / "world" / f"{WEEK}.json").read_bytes()
    assert main(["--root", str(tmp_path), "apply-overrides", "--week", WEEK]) == 0
    assert (sched / "world" / f"{WEEK}.json").read_bytes() == snap
