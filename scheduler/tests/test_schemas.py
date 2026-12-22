import copy
import pytest
from restella_scheduler import loader as L

GOOD_FILE = {"role": "rom", "name": "x.sfc", "sha256": "a" * 64, "source": "user_provided"}


def test_all_catalog_valid(data):
    assert len(data[1]) >= 10


def _m(data, **kw):
    m = copy.deepcopy(data[1]["demo_starlight_dash"]); m.update(kw); return m


def test_user_provided_file_cannot_have_url(data):
    L.validate(_m(data, files=[GOOD_FILE]), "manifest", "t")
    with pytest.raises(L.DataError):
        L.validate(_m(data, files=[{**GOOD_FILE, "url": "https://example.com/rom.sfc"}]), "manifest", "t")


def test_station_hosted_needs_https_url(data):
    f = {**GOOD_FILE, "source": "station_hosted"}
    with pytest.raises(L.DataError):
        L.validate(_m(data, files=[f]), "manifest", "t")
    with pytest.raises(L.DataError):
        L.validate(_m(data, files=[{**f, "url": "http://insecure/x"}]), "manifest", "t")
    L.validate(_m(data, files=[{**f, "url": "https://example.com/x.bin"}]), "manifest", "t")


def test_bad_hash_and_unknown_field_rejected(data):
    with pytest.raises(L.DataError):
        L.validate(_m(data, files=[{**GOOD_FILE, "sha256": "zz"}]), "manifest", "t")
    with pytest.raises(L.DataError):
        L.validate(_m(data, shell_command="rm -rf /"), "manifest", "t")


def test_event_schema():
    with pytest.raises(L.DataError):
        L.validate({"id": "x1", "title": "t", "start": "2026-01-01", "duration_minutes": 5, "content": ["a1"]}, "event", "t")


def test_buildings_map_moves_titles_and_rejects_unknown_ids(tmp_path):
    import shutil
    from pathlib import Path
    import pytest
    from restella_scheduler import loader as L
    root = tmp_path
    shutil.copytree(Path(__file__).parent / "fixtures" / "station", root / "station")
    some = sorted(L.load_catalog(root))[0]
    (root / "station" / "buildings.yml").write_text(f"assign:\n  {some}: elsewhere\n")
    assert L.load_catalog(root)[some]["scheduling"]["slot"] == "elsewhere"
    (root / "station" / "buildings.yml").write_text("assign:\n  no_such_title: elsewhere\n")
    with pytest.raises(L.DataError):
        L.load_catalog(root)
