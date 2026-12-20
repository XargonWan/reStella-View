#!/usr/bin/env python3
"""Optional Discord announcements. No-op unless DISCORD_WEBHOOK_URL is set.

Usage: discord_notify.py {weekly|reminder} [--dry-run]

Duplicate protection: ids of already announced items are stored in
station/state/notified.json (committed by the workflow). The webhook URL is
read only from the environment and never written anywhere.
"""
from __future__ import annotations

import argparse
import json
import os
import sys
import urllib.request
from datetime import datetime, timedelta, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
STATE = ROOT / "station" / "state" / "notified.json"
FMT = "%Y-%m-%dT%H:%M:%SZ"


def _p(s: str) -> datetime:
    return datetime.strptime(s, FMT).replace(tzinfo=timezone.utc)


def select_reminders(entries: list[dict], now: datetime, window: timedelta, done: set[str]) -> list[dict]:
    """Announced event entries starting within `window` and not yet notified."""
    return [e for e in entries
            if e.get("announcement") and e["id"] not in done and now <= _p(e["start"]) <= now + window]


def select_weekly(schedules: dict[str, dict], done: set[str]) -> list[str]:
    return [wk for wk in sorted(schedules) if f"week:{wk}" not in done]


def _post(url: str, content: str) -> None:
    req = urllib.request.Request(url, data=json.dumps({"content": content}).encode(),
                                 headers={"Content-Type": "application/json", "User-Agent": "restella-view"})
    urllib.request.urlopen(req, timeout=15).read()


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("mode", choices=["weekly", "reminder"])
    ap.add_argument("--dry-run", action="store_true")
    args = ap.parse_args()
    url = os.environ.get("DISCORD_WEBHOOK_URL")
    if not url and not args.dry_run:
        print("DISCORD_WEBHOOK_URL not set; skipping.")
        return 0
    state = json.loads(STATE.read_text()) if STATE.exists() else {"notified": []}
    done = set(state["notified"])
    sd = ROOT / "station" / "schedules"
    if (sd / "jp").is_dir():  # variants layout: the jp files are the full timeline
        sd = sd / "jp"
    schedules = {p.stem: json.loads(p.read_text()) for p in sd.glob("????-W??.json")}
    now = datetime.now(timezone.utc)
    msgs: list[tuple[str, str]] = []
    if args.mode == "weekly":
        for wk in select_weekly(schedules, done):
            specials = [e for e in schedules[wk]["entries"] if e["source"] in ("event", "premiere") and e.get("announcement", e["source"] == "premiere")]
            lines = [f"**reStella View - schedule {wk} is published!**"] + [f"- {e['start']} UTC: {e.get('event_title', e['title'])}" for e in specials]
            msgs.append((f"week:{wk}", "\n".join(lines)))
    else:
        entries = [e for s in schedules.values() for e in s["entries"]]
        for e in select_reminders(entries, now, timedelta(hours=1), done):
            msgs.append((e["id"], f"**Starting soon:** {e.get('event_title', e['title'])} at {e['start']} UTC"))
    for key, text in msgs:
        if args.dry_run:
            print(text); continue
        _post(url, text); done.add(key)
    if not args.dry_run and msgs:
        STATE.parent.mkdir(parents=True, exist_ok=True)
        STATE.write_text(json.dumps({"notified": sorted(done)}, indent=2) + "\n")
    print(f"{len(msgs)} message(s)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
