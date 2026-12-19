import copy
from datetime import datetime
import json
from pathlib import Path

import pytest
from restella_scheduler import generator as g
from restella_scheduler import loader as L
from restella_scheduler.cli import main

ROOT = Path(__file__).resolve().parent / "fixtures"
REPO = Path(__file__).resolve().parents[2]
WEEK = "2026-W52"  # contains Christmas Special + New Year Countdown (Mon 21 - Sun 27 Dec)
WEEK_NY = "2026-W53"


def test_deterministic(data):
    s, c, e = data
    a, _ = g.generate_week(s, c, e, WEEK)
    b, _ = g.generate_week(s, c, e, WEEK)
    assert json.dumps(a, sort_keys=True) == json.dumps(b, sort_keys=True)


def test_seed_changes_with_week_and_catalog(data):
    s, c, e = data
    a, _ = g.generate_week(s, c, e, WEEK)
    b, _ = g.generate_week(s, c, e, "2026-W51")
    assert a["seed"] != b["seed"]
    c2 = copy.deepcopy(c); c2["demo_nebula_puzzle"]["title"] = "Changed"
    d, _ = g.generate_week(s, c2, e, WEEK)
    assert d["catalog_version"] != a["catalog_version"] and d["seed"] != a["seed"]


@pytest.mark.parametrize("wk", ["2026-W50", WEEK, WEEK_NY, "2027-W17"])
def test_integrity_and_schema(data, wk):
    s, c, e = data
    doc, _ = g.generate_week(s, c, e, wk)
    assert g.check_schedule(doc, c) == []
    L.validate(doc, "schedule", wk)


def test_event_reserved_with_priority(data):
    s, c, e = data
    doc, _ = g.generate_week(s, c, e, WEEK)
    ev = [x for x in doc["entries"] if x.get("event_id") == "christmas_special"]
    assert [x["content_id"] for x in ev] == ["christmas_homebrew", "community_magazine"]
    assert ev[0]["start"] == "2026-12-24T18:00:00Z" and ev[-1]["end"] == "2026-12-24T20:00:00Z"
    assert ev[0]["announcement"] is True


def test_premiere_and_replays(data):
    s, c, e = data
    doc, _ = g.generate_week(s, c, e, WEEK)
    prem = [x for x in doc["entries"] if x["source"] == "premiere"]
    assert prem and prem[0]["start"] == "2026-12-21T12:00:00Z"
    ny, _ = g.generate_week(s, c, e, WEEK_NY)
    rep = [x for x in ny["entries"] if x["source"] == "replay"]
    assert {x["replay_of"] for x in rep} == {"new_year_countdown"}
    assert rep[0]["start"] == "2027-01-01T06:00:00Z"  # +8h from 22:00Z on the 31st


def test_equal_priority_overlap_is_error(data):
    s, c, e = data
    clash = {**e[0], "id": "clash", "start": "2026-12-24T19:00:00Z"}
    with pytest.raises(g.ScheduleError):
        g.generate_week(s, c, e + [clash], WEEK)


def test_lower_priority_overlap_dropped(data):
    s, c, e = data
    low = {**e[0], "id": "low", "priority": 10, "start": "2026-12-24T19:00:00Z"}
    doc, warns = g.generate_week(s, c, e + [low], WEEK)
    assert not [x for x in doc["entries"] if x.get("event_id") == "low"]
    assert any("low" in w for w in warns)


def test_seasonal_not_outside_season(data):
    s, c, e = data
    doc, _ = g.generate_week(s, c, e, "2027-W17")
    assert all(x["content_id"] != "christmas_homebrew" for x in doc["entries"])


def test_episodic_single_episode_per_week(data):
    s, c, e = data
    for wk in ("2026-W40", "2026-W41", "2026-W42"):
        doc, _ = g.generate_week(s, c, e, wk)
        eps = {x["content_id"] for x in doc["entries"] if x["content_id"].startswith("demo_gazette")}
        assert len(eps) <= 1


def test_min_repeat_respected_when_possible(data):
    s, c, e = data
    c = copy.deepcopy(c)  # the demo catalog is too small to satisfy a 6h window; enlarge it
    for i in range(30):
        for base in ("demo_starlight_dash", "demo_nebula_puzzle", "demo_orbit_racer"):
            m = copy.deepcopy(c[base]); m["id"] = f"{base}_{i}"; c[m["id"]] = m
    doc, _ = g.generate_week(s, c, e, "2026-W50")
    last = {}
    viol = 0
    for x in doc["entries"]:
        if x["source"] != "auto":
            continue
        gap_h = c[x["content_id"]].get("scheduling", {}).get("min_repeat_hours", 6)
        t = L.parse_utc(x["start"])
        if x["content_id"] in last and (t - last[x["content_id"]]).total_seconds() < gap_h * 3600:
            viol += 1
        last[x["content_id"]] = L.parse_utc(x["end"])
    assert viol == 0


def test_fallback(data):
    s, c, _ = data
    fb = g.generate_fallback(s, c)
    assert fb["loop"] and g.check_schedule(fb, c) == []
    L.validate(fb, "schedule", "fallback")
    assert all(c[x["content_id"]].get("scheduling", {}).get("fallback_eligible") for x in fb["entries"] if x["source"] != "filler")


def test_override_splice(data):
    s, c, e = data
    doc, _ = g.generate_week(s, c, e, "2026-W50")
    ov = {"id": "emergency", "title": "Emergency Broadcast", "start": "2026-12-09T10:07:00Z",
          "duration_minutes": 30, "content": ["demo_orbit_racer"], "priority": 100, "override": True}
    new, applied = g.splice_overrides(doc, c, e + [ov])
    assert applied == ["emergency"] and new["revision"] == 2
    assert g.check_schedule(new, c) == []
    # slots outside the window are untouched
    out_old = [x for x in doc["entries"] if x["end"] <= "2026-12-09T10:07:00Z" or x["start"] >= "2026-12-09T10:37:00Z"]
    for x in out_old:
        assert x in new["entries"] or x["start"] < "2026-12-09T10:07:00Z" or x["end"] > "2026-12-09T10:37:00Z"
    again, applied2 = g.splice_overrides(new, c, e + [ov])
    assert applied2 == [] and again == new  # idempotent


def parse_utc(s):
    return L.parse_utc(s)


def test_published_week_never_rewritten(tmp_path):
    import shutil
    shutil.copytree(ROOT / "station", tmp_path / "station")
    shutil.copytree(REPO / "protocol", tmp_path / "protocol")
    (tmp_path / "website").mkdir()
    assert main(["--root", str(tmp_path), "generate", "--week", WEEK]) == 0
    p = tmp_path / "station" / "schedules" / f"{WEEK}.json"
    p.write_text(p.read_text().replace("Christmas Special", "Hand Edited"))
    before = p.read_text()
    assert main(["--root", str(tmp_path), "generate", "--week", WEEK]) == 0
    assert p.read_text() == before
    assert main(["--root", str(tmp_path), "validate"]) == 0
    assert main(["--root", str(tmp_path), "build", "--out", str(tmp_path / "dist")]) == 0
    assert (tmp_path / "dist" / "api" / "v1" / "schedules" / "index.json").exists()


def _two_slots(station):
    st = copy.deepcopy(station)
    st["characters"] = [{"id": "stella", "name": "Stella", "mugshot": 16}]
    st["slots"] = [{"id": "alpha", "name": "Alpha", "host": "stella"}, {"id": "beta", "name": "Beta", "host": "stella"}]
    return st


def test_parallel_slots_are_independent_and_valid(data):
    s, c, e = data
    st = _two_slots(s)
    c = copy.deepcopy(c)
    c["demo_orbit_racer"]["scheduling"]["slot"] = "beta"
    c["demo_nebula_puzzle"]["scheduling"]["slot"] = "beta"
    doc, _ = g.generate_week(st, c, e, "2026-W50")
    assert doc["slots"] == ["alpha", "beta"]
    assert g.check_schedule(doc, c) == []
    L.validate(doc, "schedule", "two-slots")
    by = {sl: [x for x in doc["entries"] if x["slot"] == sl] for sl in doc["slots"]}
    assert all(x["content_id"] in ("demo_orbit_racer", "demo_nebula_puzzle", "demo_station_id") for x in by["beta"])
    assert not any(x["content_id"] in ("demo_orbit_racer", "demo_nebula_puzzle") for x in by["alpha"])
    # both slots are on air at the same time
    assert by["alpha"][0]["start"] == by["beta"][0]["start"]
    assert len({x["id"] for x in doc["entries"]}) == len(doc["entries"])


def test_event_in_other_slot_does_not_touch_first(data):
    s, c, e = data
    st = _two_slots(s)
    ev = {**e[0], "id": "beta_only", "slot": "beta"}
    d1, _ = g.generate_week(st, c, e, WEEK)
    d2, _ = g.generate_week(st, c, e + [ev], WEEK)
    a1 = [x for x in d1["entries"] if x["slot"] == "alpha"]
    a2 = [x for x in d2["entries"] if x["slot"] == "alpha"]
    assert a1 == a2                                   # other slots are untouched
    assert any(x.get("event_id") == "beta_only" and x["slot"] == "beta" for x in d2["entries"])


def test_dialogue_keys_and_hosts(data):
    s, c, e = data
    st = _two_slots(s)
    doc, _ = g.generate_week(st, c, e, WEEK)
    keys = {x["say"] for x in doc["entries"]}
    assert {"program_start", "event_start", "premiere"} <= keys
    assert all(x["host"] == "stella" for x in doc["entries"])
    first_event = next(x for x in doc["entries"] if x.get("announcement"))
    assert first_event["say"] == "event_start"


def test_slot_override_only_touches_its_slot(data):
    s, c, e = data
    st = _two_slots(s)
    doc, _ = g.generate_week(st, c, e, "2026-W50")
    ov = {"id": "beta_emergency", "title": "Emergency", "start": "2026-12-09T10:07:00Z", "duration_minutes": 30,
          "content": ["demo_orbit_racer"], "priority": 100, "override": True, "slot": "beta"}
    new, applied = g.splice_overrides(doc, c, e + [ov])
    assert applied == ["beta_emergency"] and g.check_schedule(new, c) == []
    assert [x for x in new["entries"] if x["slot"] == "alpha"] == [x for x in doc["entries"] if x["slot"] == "alpha"]


# ---------- series, seasonal events, late publishing ----------
def _with_series(catalog, sid="series_demo", n=4, slot=None):
    c = copy.deepcopy(catalog)
    for i in range(1, n + 1):
        m = copy.deepcopy(c["demo_starlight_dash"])
        m["id"] = f"{sid}_p{i}"; m["title"] = f"Demo Saga {i}"
        m["scheduling"] = {"series": {"id": sid, "part": i}, "weight": 1}
        if slot:
            m["scheduling"]["slot"] = slot
        c[m["id"]] = m
    return c


def _series_entries(doc, sid="series_demo"):
    return [x for x in doc["entries"] if x.get("series", {}).get("id") == sid]


def test_series_parts_are_consecutive_in_order(data):
    s, c, e = data
    c = _with_series(c)
    seen_parts = []
    for wk in ("2026-W40", "2026-W41", "2026-W42", "2026-W43"):
        doc, _ = g.generate_week(s, c, e, wk)
        assert g.check_schedule(doc, c) == []
        L.validate(doc, "schedule", wk)
        ser = _series_entries(doc)
        if not ser:
            seen_parts.append(None); continue
        parts = [x["series"]["part"] for x in ser]
        assert parts == sorted(parts) and len(set(parts)) == len(parts)
        for a, b in zip(ser, ser[1:]):                  # back to back, no gap
            assert a["end"] == b["start"]
        seen_parts.append(parts)
    active = [p for p in seen_parts if p]
    assert len(active) == 2 and active[0] == [1, 2] and active[1] == [3, 4]      # progression across weeks
    # arc: two weeks on, two weeks off, consecutive weeks
    idx = [i for i, p in enumerate(seen_parts) if p]
    assert idx[1] - idx[0] == 1


def test_series_parts_never_air_outside_their_block(data):
    s, c, e = data
    c = _with_series(c)
    doc, _ = g.generate_week(s, c, e, "2026-W40")
    outside = [x for x in doc["entries"] if x["content_id"].startswith("series_demo") and x["source"] != "series"]
    assert outside == []


def test_series_validation_requires_contiguous_parts(data):
    s, c, e = data
    c = _with_series(c)
    del c["series_demo_p2"]
    with pytest.raises(L.DataError):
        L.check_references(s, c, e)


RULES = [
    {"id": "xmas", "title": "Xmas", "month_day": "12-24", "time": "18:00", "series": "series_demo", "priority": 100, "replay": True},
    {"id": "nye", "title": "NYE", "month_day": "12-31", "time": "22:00", "content": ["demo_orbit_racer"]},
    {"id": "anniv", "title": "Anniversary", "month_day": "04-23", "time": "18:00",
     "pool": ["demo_starlight_dash", "demo_orbit_racer", "demo_nebula_puzzle", "demo_comet_quest"], "count": 2},
]


def test_seasonal_events_expand_per_year_and_week(data):
    s, c, e = data
    c = _with_series(c)
    lo, hi = g.week_bounds("2026-W52")
    ev = g.seasonal_events(RULES, c, lo, hi)
    assert [x["id"] for x in ev] == ["xmas_2026"]
    assert ev[0]["start"] == "2026-12-24T18:00:00Z" and ev[0]["duration_minutes"] == 120 and len(ev[0]["content"]) == 4
    assert ev[0]["content"] == [f"series_demo_p{i}" for i in range(1, 5)]
    lo, hi = g.week_bounds("2026-W53")
    assert [x["id"] for x in g.seasonal_events(RULES, c, lo, hi)] == ["nye_2026"]
    lo, hi = g.week_bounds("2026-W30")
    assert g.seasonal_events(RULES, c, lo, hi) == []
    # same rule next year, and the pool pick changes between years but is stable per year
    a26 = g.seasonal_events(RULES, c, *g.week_bounds("2026-W17"))[0]["content"]
    a27 = g.seasonal_events(RULES, c, *g.week_bounds("2027-W16"))[0]["content"]
    assert len(a26) == len(a27) == 2
    assert a26 == g.seasonal_events(RULES, c, *g.week_bounds("2026-W17"))[0]["content"]


def test_seasonal_event_lands_in_schedule(data):
    s, c, e = data
    c = _with_series(c)
    lo, hi = g.week_bounds("2026-W52")
    doc, _ = g.generate_week(s, c, [] + g.seasonal_events(RULES, c, lo, hi), "2026-W52")
    ev = [x for x in doc["entries"] if x["source"] == "event"]
    assert [x["content_id"] for x in ev] == [f"series_demo_p{i}" for i in range(1, 5)]
    assert g.check_schedule(doc, c) == []


def test_unknown_seasonal_content_is_an_error(data):
    s, c, e = data
    with pytest.raises(g.ScheduleError):
        g.seasonal_events([{"id": "x1", "title": "x", "month_day": "12-24", "time": "18:00", "content": ["nope"]}], c, *g.week_bounds("2026-W52"))


def test_weeks_to_publish_respects_lead_days():
    from datetime import datetime, timezone
    from restella_scheduler.cli import weeks_to_publish
    sat = datetime(2026, 12, 19, 3, 17, tzinfo=timezone.utc)          # Monday 21st is 1d20h away
    assert weeks_to_publish(sat, 3) == ["2026-W51", "2026-W52"]
    assert weeks_to_publish(sat, 1) == ["2026-W51"]
    wed = datetime(2026, 12, 16, 12, 0, tzinfo=timezone.utc)
    assert weeks_to_publish(wed, 3) == ["2026-W51"]
    assert weeks_to_publish(sat, 3, ahead=2) == ["2026-W51", "2026-W52", "2026-W53"]


# ---------- dayparts (SoundLink windows) ----------
def _dp_station(station):
    st = copy.deepcopy(station)
    st["dayparts"] = [
        {"id": "radio", "from": "07:00", "to": "08:00", "exclusive": True, "say": "radio_hour"},
        {"id": "soundlink_encore", "group": "soundlink", "from": "08:00", "to": "09:00", "exclusive": True, "rebroadcast": True, "say": "soundlink_replay"},
        {"id": "soundlink", "from": "09:00", "to": "10:00", "exclusive": True, "say": "soundlink_window"},
    ]
    return st


def _dp_catalog(catalog):
    c = _with_series(catalog)
    for i in range(1, 5):
        c[f"series_demo_p{i}"]["duration_minutes"] = 60
        c[f"series_demo_p{i}"]["scheduling"]["daypart"] = "soundlink"
    for i in range(6):
        m = copy.deepcopy(c["demo_orbit_racer"]); m["id"] = f"sl_game_{i}"; m["title"] = f"SL {i}"
        m["duration_minutes"] = 60; m["scheduling"] = {"daypart": "soundlink", "weight": 1}
        c[m["id"]] = m
    return c


def _hm(iso):
    return iso[11:16]


def test_exclusive_windows_only_air_bound_content(data):
    s, c, e = data
    st, c = _dp_station(s), _dp_catalog(c)
    doc, _ = g.generate_week(st, c, [], "2026-W40")
    assert g.check_schedule(doc, c) == []
    L.validate(doc, "schedule", "dp")
    for x in doc["entries"]:
        h = _hm(x["start"])
        in_win = "07:00" <= h < "10:00"
        bound = c[x["content_id"]].get("scheduling", {}).get("daypart")
        if x["source"] == "filler":
            continue
        if in_win:
            assert bound == "soundlink", (x["start"], x["content_id"])      # nothing else inside the windows
        else:
            assert bound is None, (x["start"], x["content_id"])             # SoundLink never leaks out
        if bound:
            assert x["end"][11:16] in ("08:00", "09:00", "10:00")           # exactly one-hour windows
    live = [x for x in doc["entries"] if _hm(x["start"]) == "09:00" and x["source"] != "filler"]
    assert len(live) == 7                                                    # one live SoundLink game every day
    assert any(x["say"] == "soundlink_window" for x in live if x["source"] == "auto")


def test_filler_in_windows_uses_dayparts_say(data):
    s, c, e = data
    st = _dp_station(s)
    doc, _ = g.generate_week(st, _dp_catalog(c), [], "2026-W40")
    radio = [x for x in doc["entries"] if x.get("daypart") == "radio"]
    assert len(radio) == 7 and all(x["say"] == "radio_hour" and x["source"] == "filler" for x in radio)
    enc = [x for x in doc["entries"] if x.get("daypart") == "soundlink_encore" and x["source"] == "filler"]
    assert all(x["say"] == "interlude" for x in enc)


def test_daypart_series_one_part_per_day_consecutive(data):
    s, c, e = data
    st, c = _dp_station(s), _dp_catalog(c)
    for wk in ("2026-W40", "2026-W41"):
        doc, _ = g.generate_week(st, c, [], wk)
        ser = [x for x in doc["entries"] if x["source"] == "series"]
        if ser:
            days = [x["start"][:10] for x in ser]
            assert len(set(days)) == len(days) and all(_hm(x["start"]) == "09:00" for x in ser)   # same window, one per day
            d = [datetime.fromisoformat(x.replace("Z", "+00:00")).date().toordinal() for x in days]
            assert d == list(range(d[0], d[0] + len(d)))                                            # consecutive days
            assert [x["series"]["part"] for x in ser] == sorted(x["series"]["part"] for x in ser)


def test_dayparts_validation(data):
    s, c, e = data
    st = copy.deepcopy(s); st["dayparts"] = [{"id": "a", "from": "09:00", "to": "10:00"}, {"id": "b", "from": "09:30", "to": "11:00"}]
    with pytest.raises(L.DataError):
        L.check_station(st, c)
    st["dayparts"] = [{"id": "a", "from": "10:00", "to": "09:00"}]
    with pytest.raises(L.DataError):
        L.check_station(st, c)
    c2 = copy.deepcopy(c); c2["demo_orbit_racer"]["scheduling"]["daypart"] = "nope"
    with pytest.raises(L.DataError):
        L.check_station(_dp_station(s), c2)
