"""Every station text fits the real BS-X BIOS box that shows it (restella validate, textbox.problems)."""
from pathlib import Path

from restella_scheduler import loader as L
from restella_scheduler import textbox

ROOT = Path(__file__).resolve().parents[2]


def test_live_station_texts_fit_their_boxes():
    assert textbox.problems(L.load_station(ROOT)) == []


def test_overflowing_texts_are_reported():
    station = {"slots": [{"id": "s", "greeting": {"en": "word " * 30},
                          "idle": {"ja": ["とても長いお知らせ" * 6 + "放送中：{on_air}。"], "en": ["Short. On air: {on_air}."]}}],
               "dialogue": {"program_start": {"en": "Now on air: {title}!"}, "radio_hour": {"en": "x " * 60},
                            "shop_b8_desc": {"ja": "よみがえった街の絵はがき"}, "npc_6_1": {"en": "long " * 60}}}
    where = sorted(p.split(":")[0] for p in textbox.problems(station))
    assert where == ["dialogue/radio_hour/en", "dialogue/shop_b8_desc/ja", "slots/s/greeting/en", "slots/s/idle/ja[0]"]
