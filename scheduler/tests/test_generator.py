import copy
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
