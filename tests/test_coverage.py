from restella_scheduler.generator import coverage_problems

def test_coverage():
    start, end = "2026-12-21T00:00:00Z", "2026-12-21T01:00:00Z"
    catalog = {"game": {"category": "game", "files": [{"role": "rom"}]}}
    entry = {"content_id": "game", "slot": "game_factory", "start": start, "end": end}
    doc = {"start": start, "end": end, "entries": [entry]}
    assert coverage_problems(doc, catalog, 1) == []
    assert coverage_problems(doc, catalog, 2)
    doc["entries"].append({**entry, "slot": "game_museum"})
    assert coverage_problems(doc, catalog, 2) == []
    doc["entries"][1]["source"] = "filler"
    assert coverage_problems(doc, catalog, 2)
