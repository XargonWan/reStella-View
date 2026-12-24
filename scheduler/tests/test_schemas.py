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
        {"version": 1, "patches": [{**patch, "origin": "ai"}], "untranslated": {}},
    ]
    for doc in bad:
        write(doc)
        with pytest.raises(L.DataError):
            L.load_translation_patches(root, catalog)
    # origin is optional; a manifest's translation_origin must agree with the patch it names
    write({"version": 1, "patches": [{**patch, "origin": "restella"}], "untranslated": {}})
    assert L.load_translation_patches(root, catalog)
    catalog[some] = {**catalog[some], "translation_origin": {"origin": "restella", "credits": "reStella View", "patch": "p1"}}
    assert L.load_translation_patches(root, catalog)
    for to in ({"origin": "third_party", "credits": "x", "patch": "p1"}, {"origin": "restella", "credits": "x", "patch": "nope"}):
        catalog[some] = {**catalog[some], "translation_origin": to}
        with pytest.raises(L.DataError):
            L.load_translation_patches(root, catalog)


def test_translation_patch_bundles_are_checked_against_the_files_and_excluded_ones_become_ours(tmp_path):
    import hashlib
    import json
    import shutil
    from pathlib import Path
    import pytest
    from restella_scheduler import loader as L
    root = tmp_path
    shutil.copytree(Path(__file__).parent / "fixtures" / "station", root / "station")
    catalog = L.load_catalog(root)
    a, b = sorted(catalog)[:2]
    d = root / "station" / "translation-patches" / "p1"
    d.mkdir(parents=True)
    data = b"BPS1" + bytes(20)
    (d / "x.bps").write_bytes(data)
    (d / "LICENSE-NOTICE.md").write_text("No licence found")
    base = {"targets": [a], "name": "n", "authors": ["a"], "url": "https://example.com/p", "format": "bps",
            "base": "bs_dump", "source_rom": {}, "source_matches_catalog": "yes", "licence": "none",
            "redistribution": "not_stated", "msu1": False, "completeness": "complete", "checked": "2026-12-23"}
    files = [{"name": "x.bps", "format": "bps", "size": len(data), "sha256": hashlib.sha256(data).hexdigest()}]
    inc = {**base, "id": "p1", "bundle": {"status": "included", "dir": "station/translation-patches/p1",
                                          "licence": "No licence found", "files": files}}
    exc = {**base, "id": "p2", "targets": [b], "redistribution": "withdrawn",
           "bundle": {"status": "excluded", "reason": "withdrawn by the author"}}
    ours = {b: {"text": "heavy", "status": "to_translate_ours", "excluded_patch": "p2"}}
    f = root / "station" / "translation-patches.yml"
    write = lambda doc: f.write_text(json.dumps(doc))
    write({"version": 1, "patches": [inc, exc], "untranslated": ours})
    assert L.load_translation_patches(root, catalog)
    wrong_sha = {**inc, "bundle": {**inc["bundle"], "files": [{**files[0], "sha256": "0" * 64}]}}
    unlisted = {**inc, "bundle": {**inc["bundle"], "files": []}}
    bad = [
        {"version": 1, "patches": [wrong_sha, exc], "untranslated": ours},                  # file changed on disk
        {"version": 1, "patches": [unlisted, exc], "untranslated": ours},                   # a patch file nobody listed
        {"version": 1, "patches": [inc, {**exc, "bundle": {"status": "included"}}], "untranslated": ours},
        {"version": 1, "patches": [inc, exc], "untranslated": {a: {"text": "heavy", "status": "to_translate_ours",
                                                                  "excluded_patch": "p1"}}},   # p1 is not excluded
    ]
    for doc in bad:
        write(doc)
        with pytest.raises(L.DataError):
            L.load_translation_patches(root, catalog)
    (d / "LICENSE-NOTICE.md").unlink()
    write({"version": 1, "patches": [inc, exc], "untranslated": ours})
    with pytest.raises(L.DataError):
        L.load_translation_patches(root, catalog)
