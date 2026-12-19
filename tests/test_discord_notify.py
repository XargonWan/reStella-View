import importlib.util
from datetime import datetime, timedelta, timezone
from pathlib import Path

spec = importlib.util.spec_from_file_location("dn", Path(__file__).resolve().parents[1] / "scripts" / "discord_notify.py")
dn = importlib.util.module_from_spec(spec); spec.loader.exec_module(dn)

NOW = datetime(2026, 12, 24, 17, 30, tzinfo=timezone.utc)
E = [{"id": "a", "start": "2026-12-24T18:00:00Z", "announcement": True},
     {"id": "b", "start": "2026-12-24T18:30:00Z"},
     {"id": "c", "start": "2026-12-24T20:00:00Z", "announcement": True}]


def test_reminders_window_and_dedup():
    assert [e["id"] for e in dn.select_reminders(E, NOW, timedelta(hours=1), set())] == ["a"]
    assert dn.select_reminders(E, NOW, timedelta(hours=1), {"a"}) == []


def test_weekly_dedup():
    assert dn.select_weekly({"2026-W52": {}, "2026-W53": {}}, {"week:2026-W52"}) == ["2026-W53"]
