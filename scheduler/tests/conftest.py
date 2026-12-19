from pathlib import Path
import pytest
from restella_scheduler import loader as L

ROOT = Path(__file__).resolve().parents[2]


@pytest.fixture(scope="session")
def data():
    station = L.load_station(ROOT)
    catalog = L.load_catalog(ROOT)
    events = L.load_events(ROOT)
    L.check_references(station, catalog, events)
    return station, catalog, events
