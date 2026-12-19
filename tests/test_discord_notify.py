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


def test_import_series_detection():
    spec = importlib.util.spec_from_file_location("imp", Path(__file__).resolve().parents[1] / "scripts" / "import_romset.py")
    imp = importlib.util.module_from_spec(spec); spec.loader.exec_module(imp)
    assert imp.series_key("BS Zelda no Densetsu - Inishie no Sekiban - Dai-3-wa") == ("BS Zelda no Densetsu - Inishie no Sekiban", 3)
    assert imp.series_key("BS Fire Emblem - Akaneia Senki Hen - Dai-1-wa - Palace Kanra") == ("BS Fire Emblem - Akaneia Senki Hen", 1)
    assert imp.series_key("Kodomo Chousadan Mighty Pockets - Chousa 2 - Hanzai Toshi") == ("Kodomo Chousadan Mighty Pockets", 2)
    assert imp.series_key("BS Tantei Club - Yuki ni Kieta Kako - Kouhen") == ("BS Tantei Club - Yuki ni Kieta Kako", 3)
    assert imp.series_key("Excitebike - Bunbun Mario Battle - Stadium 4") == ("Excitebike - Bunbun Mario Battle", 4)
    assert imp.series_key("Dr. Mario") is None and imp.series_key("Satespo DX - Dai-4-gou") == ("Satespo DX", 4)
