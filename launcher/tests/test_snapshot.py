"""The cache is the last good snapshot: a half-done deploy or a dead network never yields an empty town."""
import json
from datetime import datetime, timedelta, timezone

from restella_launcher.config import Config
from restella_launcher.data import Station, week_id

NOW = datetime(2026, 12, 19, 10, 30, tzinfo=timezone.utc)


def _api(root):
    def put(rel, doc):
        p = root / rel
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(json.dumps(doc))
    put("catalog.json", {"items": [{"id": "a", "title": "Alpha"}, {"id": "b", "title": "Beta"}]})
    put("station.json", {"slots": [{"id": "one"}, {"id": "two"}]})
    put("schedules/index.json", {"default": "world", "variants": {"world": {"weeks": [week_id(NOW)]}}})
    put(f"schedules/world/{week_id(NOW)}.json", {"entries": [
        {"id": "1", "start": "2026-12-19T10:00:00Z", "end": "2026-12-19T11:00:00Z", "slot": "one", "content_id": "a"},
        {"id": "2", "start": "2026-12-19T10:00:00Z", "end": "2026-12-19T11:00:00Z", "slot": "two", "content_id": "b"}]})
    put("schedules/world/fallback.json", {"start": "2001-01-01T00:00:00Z", "entries": []})
    return put


def _setup(tmp_path, monkeypatch):
    api = tmp_path / "api"
    put = _api(api)
    monkeypatch.setenv("RESTELLA_BASE_URL", str(api))
    monkeypatch.setenv("RESTELLA_CONFIG_DIR", str(tmp_path / "cfg"))
    monkeypatch.setenv("RESTELLA_CACHE_DIR", str(tmp_path / "cache"))
    monkeypatch.setenv("RESTELLA_VARIANT", "world")
    st = Station(Config.load(), NOW, refresh=True)
    assert not st.offline and len(st.currents()) == 2
    return api, put


def test_half_deployed_station_loads_the_last_good_snapshot(tmp_path, monkeypatch):
    api, put = _setup(tmp_path, monkeypatch)
    put("catalog.json", {"items": [{"id": "c", "title": "Gamma"}]})          # new generation already served
    (api / f"schedules/world/{week_id(NOW)}.json").unlink()                  # its week not deployed yet (404)
    st = Station(Config.load(), NOW, refresh=True)
    assert st.offline and not st.fallback and {e["content_id"] for e in st.currents()} == {"a", "b"}
    assert set(st.catalog) == {"a", "b"}
    cached = json.loads((tmp_path / "cache/api/catalog.json").read_text())
    assert [m["id"] for m in cached["items"]] == ["a", "b"], "a half-deployed catalog replaced the cached one"


def test_mismatched_catalog_is_not_a_good_snapshot(tmp_path, monkeypatch):
    api, put = _setup(tmp_path, monkeypatch)
    put("catalog.json", {"items": [{"id": "a", "title": "Alpha"}]})          # does not know "b", on air now
    st = Station(Config.load(), NOW, refresh=True)
    assert st.offline and len(st.currents()) == 2 and "b" in st.catalog


def test_dead_network_uses_the_snapshot(tmp_path, monkeypatch):
    _setup(tmp_path, monkeypatch)
    monkeypatch.setenv("RESTELLA_BASE_URL", str(tmp_path / "gone"))
    st = Station(Config.load(), NOW, refresh=True)
    assert st.offline and len(st.currents()) == 2


def test_week_not_listed_is_not_a_failure(tmp_path, monkeypatch):
    _setup(tmp_path, monkeypatch)                                            # next week absent and unlisted
    st = Station(Config.load(), NOW + timedelta(minutes=1), refresh=True)
    assert not st.offline
