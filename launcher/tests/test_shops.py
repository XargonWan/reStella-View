"""Shop folders (mirror of client/internal/town/shop_test.go): same input, same directory bytes as the Go client."""
import hashlib
from datetime import datetime, timezone

from restella_launcher import bsx_export as bx
from restella_launcher import town

# ShopDirectorySHA in client/internal/town/shop_test.go
GO_DIRECTORY_SHA = "f19e25da8dd426d7345096061068eedd4a287b5b0b19f919c9b882e6a26df30e"


def _station():
    dl = {"welcome": {"en": "W"}}
    for k in ("b8", "b6", "b20", "p1"):
        dl[f"shop_{k}_greeting"] = {"en": f"Hello from {k}"}
        dl[f"shop_{k}_item"] = {"en": f"Souvenir {k}"}
        dl[f"shop_{k}_desc"] = {"en": f"Desc {k}"}
        dl[f"shop_{k}_usage"] = {"en": f"Usage {k}"}
    return {"slots": [{"id": "main", "name": "Main", "building_id": 2, "mugshot": 16}], "dialogue": dl}


def _build(now):
    state = {"start": "2026-12-22T04:00:00Z", "end": "2026-12-22T06:00:00Z", "npcs": [6, 11, 17, 27, 35]}
    return town.build(_station(), {}, [], "en", tz=timezone.utc, town_state=state, now=now)


def test_shops_match_the_go_client(tmp_path):
    chans = _build(datetime(2026, 12, 22, 5, 0, tzinfo=timezone.utc))
    _, status, directory, *_ = chans
    shops = {(f.type, f.id): f for f in directory.folders if f.purpose == 1}
    assert sorted(shops) == [(0, 6), (0, 8), (1, 1)]
    assert all(len(f.items) == 1 and not f.files and f.items[0].price == town.SOUVENIR_PRICE for f in shops.values())
    assert status.npc[1] and not status.npc[35] and status.npc[6]
    assert not any(f.type == 1 and f.id == 35 for f in directory.folders)
    night = _build(datetime(2026, 12, 22, 16, 0, tzinfo=timezone.utc))[2]
    assert [f.id for f in night.folders if f.purpose == 1] == [20]
    bx.export(chans, tmp_path, export_id=1)
    raw = (tmp_path / f"BSX{directory.lci:04X}-0.bin").read_bytes()
    assert hashlib.sha256(raw).hexdigest() == GO_DIRECTORY_SHA
