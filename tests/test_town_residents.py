"""The town residents are one roster for the scheduler, the Go client and the Python launcher."""
import re
from datetime import datetime, timezone
from pathlib import Path

import yaml

from restella_launcher.town import EVENTS, RESIDENTS
from restella_scheduler import generator as g

ROOT = Path(__file__).resolve().parents[1]
GUIDES = {1, 6, 17, 18}


def test_go_and_python_name_the_same_residents():
    go = (ROOT / "client/internal/town/town.go").read_text()
    body = go[go.index("var Residents = map[int]string{"):]
    body = body[:body.index("\n}\n")]
    assert {int(k): v for k, v in re.findall(r'(\d+): "([^"]+)"', body)} == RESIDENTS


def test_every_scheduled_person_has_a_name_and_lines_that_fit():
    dialogue = yaml.safe_load((ROOT / "station/station.yml").read_text())["dialogue"]
    ids = set(g.RESIDENT_HOURS) | GUIDES
    assert ids <= set(RESIDENTS)
    assert not ids & {0, 3, 4, 44, 45} and max(ids) < 44
    for i in ids:
        assert f"npc_{i}_1" in dialogue, i
        n = 1
        while (line := dialogue.get(f"npc_{i}_{n}")):
            for lang in ("en", "ja"):
                # Message limit 254 Shift-JIS bytes, with room for a seasonal greeting line in front.
                assert len((("あけましておめでとう！" if lang == "ja" else "Happy New Year!") + "\r" + line[lang]).encode("shift_jis")) <= 254, (i, n, lang)
            n += 1


def test_residents_keep_their_hours_in_japan_and_mio_dresses_for_school():
    tue_noon, tue_night = datetime(2026, 12, 22, 12), datetime(2026, 12, 22, 23)
    assert 5 not in g.residents_at(tue_noon) and 5 in g.residents_at(tue_night)
    assert 14 not in g.residents_at(tue_night) and 14 in g.residents_at(datetime(2026, 12, 22, 7))
    assert set(g.residents_at(tue_night, world=True)) == set(g.RESIDENT_HOURS)
    assert g.mio_at(tue_noon) == 18 and g.mio_at(tue_night) == 17 and g.mio_at(datetime(2026, 12, 26, 12)) == 17


def test_generated_town_respects_the_hours():
    station = yaml.safe_load((ROOT / "station/station.yml").read_text())
    from datetime import timedelta
    from restella_scheduler.loader import parse_utc
    start = datetime(2026, 12, 21, tzinfo=timezone.utc)
    doc = g._base_doc(station, "week", None, start, start + timedelta(days=7), "ab" * 32, "v", "h", [])
    for block in doc["town"]:
        local = parse_utc(block["start"]) + timedelta(hours=9)
        guide, *rest = block["npcs"]
        assert guide in GUIDES and len(block["npcs"]) <= 5
        assert all(i in g.residents_at(local.replace(tzinfo=None)) for i in rest if i not in EVENTS), block


def test_go_and_python_name_the_same_event_people():
    go = (ROOT / "client/internal/town/town.go").read_text()
    line = go[go.index("var Events = map[int]string{"):].split("\n")[0]
    assert {int(k): v for k, v in re.findall(r'(\d+): "([^"]+)"', line)} == EVENTS == g.EVENT_PEOPLE
    assert not set(EVENTS) & {44, 45} and not set(EVENTS) & set(RESIDENTS)


def test_mr_money_pays_each_amount_once_a_week_and_fisher_keeps_his_hours():
    station = yaml.safe_load((ROOT / "station/station.yml").read_text())
    from datetime import timedelta
    from restella_scheduler.loader import parse_utc
    start = datetime(2026, 12, 21, tzinfo=timezone.utc)
    for world in (False, True):
        st = {**station, "_world": world}
        doc = g._base_doc(st, "week", None, start, start + timedelta(days=7), "cd" * 32, "v", "h", [])
        seen = {i: [] for i in EVENTS}
        for block in doc["town"]:
            assert len(block["npcs"]) <= 5 and len(set(block["npcs"])) == len(block["npcs"])
            assert sum(i in EVENTS for i in block["npcs"]) <= 1
            for i in block["npcs"]:
                if i in EVENTS:
                    seen[i].append((parse_utc(block["start"]) + timedelta(hours=9)).hour)
        assert all(len(seen[i]) == 1 for i in (56, 57, 58)) and len(seen[46]) == g.FISHER_PER_WEEK
        if not world:
            assert all(10 <= seen[i][0] < 22 for i in (56, 57, 58))
            assert all(4 <= h < 8 or 16 <= h < 20 for h in seen[46])
        assert doc["town"] == g._base_doc(st, "week", None, start, start + timedelta(days=7), "cd" * 32, "v", "h", [])["town"]
