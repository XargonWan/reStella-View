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


def test_translation_patches_list_checks_ids_and_forbids_patch_bytes(tmp_path):
    import shutil
    from pathlib import Path
    import pytest
    from restella_scheduler import loader as L
    root = tmp_path
    shutil.copytree(Path(__file__).parent / "fixtures" / "station", root / "station")
    catalog = L.load_catalog(root)
    some = sorted(catalog)[0]
    patch = {"id": "p1", "targets": [some], "name": "n", "authors": ["a"], "url": "https://example.com/p",
             "format": "bps", "base": "bs_dump", "source_rom": {"sha1": "a" * 40}, "source_matches_catalog": "no",
             "licence": "none", "redistribution": "not_stated", "msu1": False, "completeness": "complete",
             "checked": "2026-12-23"}
    f = root / "station" / "translation-patches.yml"
    write = lambda doc: f.write_text(__import__("json").dumps(doc))
    write({"version": 1, "patches": [patch], "untranslated": {}})
    assert L.load_translation_patches(root, catalog)["patches"][0]["id"] == "p1"
    bad = [
        {"version": 1, "patches": [{**patch, "targets": ["no_such_title"]}], "untranslated": {}},
        {"version": 1, "patches": [patch], "untranslated": {some: {"text": "heavy"}}},
        {"version": 1, "patches": [{**patch, "data": "deadbeef"}], "untranslated": {}},
        {"version": 1, "patches": [{**patch, "url": "http://insecure/p"}], "untranslated": {}},
    ]
    for doc in bad:
        write(doc)
        with pytest.raises(L.DataError):
            L.load_translation_patches(root, catalog)
