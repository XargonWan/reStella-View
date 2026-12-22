import hashlib
import shutil
from pathlib import Path

import pytest

from restella_scheduler import loader as L
from restella_scheduler import plaza as P

REPO = Path(__file__).resolve().parents[2]
ART = REPO / "station" / "plazas" / "restella_fest.xml"


def ref(sha=None):
    return {"id": "restella_fest", "sha256": sha or hashlib.sha256(ART.read_bytes()).hexdigest(), "reconstructed": True}


def make_root(tmp_path, text=None):
    d = tmp_path / "station" / "plazas"
    d.mkdir(parents=True)
    if text is None:
        shutil.copy(ART, d / "restella_fest.xml")
    else:
        (d / "restella_fest.xml").write_text(text)
    return tmp_path


def test_checked_by_hash_and_structure(tmp_path):
    root = make_root(tmp_path)
    assert P.check_plazas(root, [{"id": "ev", "plaza": ref()}], []) == 1
    with pytest.raises(L.DataError, match="sha256"):
        P.check_plaza(root, ref("0" * 64), "event ev")
    with pytest.raises(L.DataError, match="missing"):
        P.check_plaza(root, {**ref(), "id": "other"}, "event ev")


def test_rejects_broken_plaza(tmp_path):
    text = ART.read_text().replace("<door>", "<door>1")
    root = make_root(tmp_path, text)
    with pytest.raises(L.DataError, match="Invalid Event Plaza"):
        P.check_plaza(root, ref(hashlib.sha256(text.encode()).hexdigest()), "event ev")


def test_rejects_long_name(tmp_path):
    text = ART.read_text().replace('name="reStella Fest"', 'name="reStella Fest Ultra Deluxe"')
    root = make_root(tmp_path, text)
    with pytest.raises(L.DataError, match="16 Shift-JIS"):
        P.check_plaza(root, ref(hashlib.sha256(text.encode()).hexdigest()), "event ev")


def test_window_is_the_event_entries_only():
    docs = [{"entries": [
        {"start": "2026-12-24T18:00:00Z", "end": "2026-12-24T19:00:00Z", "source": "event", "event_id": "xmas_2026"},
        {"start": "2026-12-24T19:00:00Z", "end": "2026-12-24T20:30:00Z", "source": "event", "event_id": "xmas_2026"},
        {"start": "2026-12-25T18:00:00Z", "end": "2026-12-25T19:00:00Z", "source": "replay", "event_id": "xmas_2026"},
        {"start": "2026-12-24T18:00:00Z", "end": "2026-12-24T19:00:00Z", "source": "event", "event_id": "other"},
    ]}]
    refs = P.event_refs([], [{"id": "xmas", "title": "Xmas", "plaza": ref()}], {2026})
    [w] = P.plaza_windows(docs, refs)
    assert (w["start"], w["end"], w["event_id"]) == ("2026-12-24T18:00:00Z", "2026-12-24T20:30:00Z", "xmas_2026")
    assert w["url"] == "plaza/restella_fest.xml" and w["reconstructed"] is True
    L.validate({"protocol_version": 1, "plazas": [w]}, "plaza-index", "index")


def test_schema_requires_reconstructed_label():
    rule = {"id": "xmas", "title": "X", "month_day": "12-24", "time": "18:00", "content": ["a"], "plaza": ref()}
    L.validate([rule], "seasonal", "seasonal.yml")
    with pytest.raises(L.DataError):
        L.validate([{**rule, "plaza": {**ref(), "reconstructed": False}}], "seasonal", "seasonal.yml")


def test_airing_windows_merge_and_yield_to_event_plazas():
    e = lambda s, t, slot="game_museum", cid="bs_zelda_x": {"start": s, "end": t, "slot": slot, "content_id": cid,
                                                            "source": "auto"}
    docs = [{"entries": [
        e("2026-12-24T17:00:00Z", "2026-12-24T17:20:00Z"), e("2026-12-24T17:20:00Z", "2026-12-24T18:30:00Z",
                                                            "broadcast_station", "tr_bs_zelda_y"),
        e("2026-12-24T21:00:00Z", "2026-12-24T23:00:00Z"),
        e("2026-12-25T10:00:00Z", "2026-12-25T11:00:00Z", "stadium"),           # slot not in the rule
        e("2026-12-25T12:00:00Z", "2026-12-25T13:00:00Z", cid="bs_f_zero"),      # other programme
        {"start": "2026-12-24T18:00:00Z", "end": "2026-12-24T22:00:00Z", "slot": "event_plaza",
         "content_id": "bs_bs_zelda_1", "source": "event", "event_id": "xmas_2026"},
    ]}]
    rule = {"id": "tent", "title": "Tent", "content_prefixes": ["bs_zelda", "tr_bs_zelda"],
            "slots": ["game_museum", "broadcast_station"], "message": {"en": "Next: {next}."},
            "plaza": {**ref(), "id": "tent"}}
    ws = P.all_windows(docs, [], [{"id": "xmas", "title": "Xmas", "plaza": ref()}], [rule], {2026})
    got = [(w["id"], w["start"][11:16], w["end"][11:16], w.get("next", "")[11:16]) for w in ws]
    assert got == [("tent", "17:00", "18:00", "22:00"), ("restella_fest", "18:00", "22:00", ""),
                   ("tent", "22:00", "23:00", "")]
    L.validate({"protocol_version": 1, "plazas": ws}, "plaza-index", "index")


def test_published_airings_reference_a_valid_plaza():
    rules = P.load_airings(REPO)
    assert [r["id"] for r in rules] == ["bs_zelda_tent"]
    for r in rules:
        P.check_plaza(REPO, r["plaza"], r["id"])
        assert r["plaza"]["reconstructed"] is True and "Spriters Resource" in r["plaza"]["credit"]


def test_airing_runs_split_on_long_gaps_and_carry_phase_lines():
    e = lambda s, t: {"start": s, "end": t, "slot": "game_museum", "content_id": "bs_zelda_x", "source": "auto"}
    docs = [{"entries": [e("2026-12-01T10:00:00Z", "2026-12-01T11:00:00Z"), e("2026-12-03T10:00:00Z", "2026-12-03T11:00:00Z"),
                         e("2026-12-10T10:00:00Z", "2026-12-10T11:00:00Z")]}]  # 2-day gap = same run, 7-day gap = new run
    rule = {"id": "tent", "title": "Tent", "content_prefixes": ["bs_zelda"], "slots": ["game_museum"],
            "message": {"en": "Next: {next}."}, "construction": {"en": "Soon: {next}."}, "after": {"en": "Thanks!"},
            "plaza": {**ref(), "id": "tent"}}
    ws = P.all_windows(docs, [], [], [rule], {2026})
    assert [(w["run_start"][5:10], w["run_end"][5:10]) for w in ws] == [("12-01", "12-03"), ("12-01", "12-03"), ("12-10", "12-10")]
    assert ws[0]["construction"] == {"en": "Soon: {next}."} and ws[2]["after"] == {"en": "Thanks!"}
    L.validate({"protocol_version": 1, "plazas": ws}, "plaza-index", "index")


def test_published_airing_lines_fit_the_door_box():
    from restella_scheduler import textbox as T
    assert T.airing_problems(P.load_airings(REPO)) == []
    long = {"id": "x", "message": {"en": "word " * 30 + "{next}"}}
    assert T.airing_problems([long])
