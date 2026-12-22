"""Town seasons: December is winter (snow) in Japan/north, summer in the south, never winter in the tropics."""
from datetime import datetime, timezone
from types import SimpleNamespace

from restella_launcher import season as S
from restella_launcher.data import Station


def test_season_for_northern_winter_is_dec_to_feb():
    assert [S.season_for(m, "northern") for m in range(1, 13)] == [4, 4, 1, 1, 1, 2, 2, 2, 3, 3, 3, 4]


def test_season_for_southern_and_tropical():
    assert S.season_for(12, "southern") == S.SUMMER and S.season_for(7, "southern") == S.WINTER
    assert all(S.season_for(m, "tropical") in (S.SPRING, S.SUMMER) for m in range(1, 13))


def test_resolve_climate():
    assert S.resolve_climate("auto", "world", "Australia/Sydney") == "southern"
    assert S.resolve_climate("auto", "world", "America/Sao_Paulo") == "southern"
    assert S.resolve_climate("auto", "world", "Pacific/Honolulu") == "tropical"
    assert S.resolve_climate("auto", "world", "Europe/Rome") == "northern"
    assert S.resolve_climate("auto", "world", "") == "northern"
    assert S.resolve_climate("southern", "world", "Europe/Rome") == "southern"
    assert S.resolve_climate("southern", "jp", "Australia/Sydney") == "northern"


def _station(variant, climate, town):
    st = Station.__new__(Station)
    st.now = datetime(2026, 12, 22, 3, 0, tzinfo=timezone.utc)
    st.variant, st.climate, st.town = variant, climate, town
    return st


def test_current_town_is_winter_on_22_december():
    town = [{"start": "2026-12-22T02:00:00Z", "end": "2026-12-22T04:00:00Z", "fountain": 12, "season": 1, "npcs": [1]}]
    assert _station("jp", "northern", town).current_town()["season"] == S.WINTER
    assert _station("jp", "northern", []).current_town()["season"] == S.WINTER
    assert _station("world", "southern", town).current_town()["season"] == S.SUMMER
