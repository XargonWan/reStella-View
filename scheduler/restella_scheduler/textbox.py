"""Every text the town shows must fit the BS-X BIOS box that shows it (`restella validate`).

Box geometry is measured with the real BIOS and lives in the exporters (launcher bsx_export / Go bsx): a building's
greeting, idle line and a shop greeting go to the door box on the town map, 32 columns x 3 lines with NO paging; a
programme description (dialogue templates with {title}) goes to the 25 x 3 box beside the mugshot inside a building;
a shop souvenir description is one line of that box. Placeholders are checked at their shortest runtime form: the
clients shorten {on_air}/{title} with an ellipsis until the text fits, so the fixed words around them must fit with a
minimal value. Person dialogue (npc_*) pages with A and has no line limit.
"""
from __future__ import annotations

import re

from restella_launcher import bsx_export as bx
from restella_launcher import town

LANGUAGES = ("en", "ja")
# Dialogue keys that are not programme descriptions.
NOT_DESC = ("welcome", "missing_files")
# Shortest runtime value of each placeholder (an elided title is at least one word plus an ellipsis).
SHORTEST = {"on_air": "A...", "title": "A...", "event_title": "A...", "part": "9", "parts": "9"}


def _minimal(text: str) -> str:
    return re.sub(r"\{(\w+)\}", lambda m: SHORTEST.get(m.group(1), m.group(0)), text)


def problems(station: dict) -> list[str]:
    out = []

    def check(where: str, text: str, width: int, lines: int) -> None:
        if text and not bx.fits(_minimal(text), width, lines):
            shown = bx.margin_box(_minimal(text), 254, width, lines).replace("\n", " / ")
            out.append(f"{where}: does not fit the {width}x{lines} BIOS box, it would show: {shown!r}")

    for sl in station.get("slots") or []:
        for lang in LANGUAGES:
            check(f"slots/{sl['id']}/greeting/{lang}", (sl.get("greeting") or {}).get(lang, ""), bx.LINE_WIDTH, bx.BOX_LINES)
            # {on_air} at its shortest runtime forms: one elided title at the longest building name, or nothing on air.
            names = [town.short_name(o, lang) for o in station["slots"] if o["id"] != sl["id"]] or ["A"]
            longest = max(names, key=len)
            lang_on = lang if lang in town.ON_AIR else "en"
            forms = (town.on_air_text(lang_on, ["A..."], [longest]), town.on_air_text(lang_on, [], []))
            for i, line in enumerate((sl.get("idle") or {}).get(lang) or []):
                for on in forms:  # report a line once even when both forms overflow
                    n = len(out)
                    check(f"slots/{sl['id']}/idle/{lang}[{i}]", line.replace("{on_air}", on), bx.LINE_WIDTH, bx.BOX_LINES)
                    if len(out) > n:
                        break
    for key, texts in (station.get("dialogue") or {}).items():
        for lang in LANGUAGES:
            text = (texts or {}).get(lang, "")
            if key.startswith("npc_") or key in NOT_DESC:
                continue
            if key.startswith("shop_"):
                if key.endswith("_greeting"):
                    check(f"dialogue/{key}/{lang}", text, bx.LINE_WIDTH, bx.BOX_LINES)
                elif key.endswith("_desc"):
                    check(f"dialogue/{key}/{lang}", text, bx.DESC_WIDTH, 1)
                continue
            check(f"dialogue/{key}/{lang}", text, bx.DESC_WIDTH, bx.BOX_LINES)
    return out


# Longest form of the {next} time the clients write (town.NextClock / next_clock).
LONGEST_NEXT = {"en": "Dec 31 23:59", "ja": "12/31 23:59"}


def airing_problems(rules: list[dict]) -> list[str]:
    """The organiser, construction and after-run lines of station/plazas/airings.yml go to the Event Plaza door box."""
    out = []
    for r in rules:
        for k in ("message", "construction", "after"):
            for lang, text in (r.get(k) or {}).items():
                t = text.replace("{next}", LONGEST_NEXT.get(lang, LONGEST_NEXT["en"]))
                if not bx.fits(t, bx.LINE_WIDTH, bx.BOX_LINES):
                    shown = bx.margin_box(t, 254, bx.LINE_WIDTH, bx.BOX_LINES).replace("\n", " / ")
                    out.append(f"plazas/airings/{r['id']}/{k}/{lang}: does not fit the door box, it would show: {shown!r}")
    return out
