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
