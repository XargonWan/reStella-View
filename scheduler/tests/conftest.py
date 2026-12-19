from pathlib import Path
import pytest
from restella_scheduler import loader as L

REPO = Path(__file__).resolve().parents[2]
ROOT = Path(__file__).resolve().parent / "fixtures"  # fixed demo station, independent of live data


@pytest.fixture(scope="session")
def data():
    station = L.load_station(ROOT)
    catalog = L.load_catalog(ROOT)
    events = L.load_events(ROOT)
    L.check_references(station, catalog, events)
    return station, catalog, events
