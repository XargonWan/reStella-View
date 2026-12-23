"""Builds the BS-X "town" broadcast (welcome message, town status, directory with one folder per slot)
from the current schedule, using only files the user owns. Output: Channel objects for bsx_export
and for the SatellaWave repository XML.
"""
from __future__ import annotations

from datetime import datetime, timedelta, timezone

from . import bsx_export as bx
from .data import parse_utc
from .dialogue import entry_line, render
from .resolve import READY, materialize

MAX_FILES_PER_FOLDER = 10        # SatellaWave: "Reached the file limit for this folder"
FIRST_PROGRAM = 1                 # program number 0 is never listed by the BS-X BIOS (SatellaWave starts at 0)


def _soundlink(m: dict) -> bool:
    """A SoundLink game: its audio came over the radio during its hour and it could not be kept in a Memory Pack, so the
    BS-X home menu must not offer it for booking (At home off). Same rule as client/internal/station."""
    return "SoundLink" in m.get("description", "") or any("SoundLink" in f.get("name", "") for f in m.get("files", []))


def _cut(text: str, nbytes: int) -> str:
    out = ""
    for ch in text:
        if len(bx.sjis(out + ch)) > nbytes:
            break
        out += ch
    return out


# BS-X person ids the town may raise (SatellaWave's people list); keep equal to town.Residents in the Go client.
RESIDENTS = {
    1: "Dr. Hiroshi", 2: "Dororin", 5: "Ghost", 6: "Otakuman", 7: "Gorou", 8: "Samson", 9: "Gozen Reiji",
    10: "Tamotsu Sekishita", 11: "Mr. Arai", 12: "Rinzo Charikawa", 13: "Star Rarawo", 14: "Manbei", 15: "Kenichi",
    16: "Youta", 17: "MIO", 18: "MIO", 19: "Reiko", 20: "Marina", 21: "Akane", 22: "Mako", 23: "Midori",
    24: "Suzu Charikawa", 25: "Ms. Sera", 26: "Secretary Akiko", 27: "Tomoko Shirase", 28: "Yuka Tsutsumi",
    29: "Ina Sanda", 30: "Miki", 31: "Asaji Kayo", 32: "Kimono Girl", 33: "Ikebe", 34: "Ms. Ochiyo", 35: "Old Woman",
    36: "Tell", 37: "Sachiko", 38: "Akiko", 39: "Rocky", 40: "Jitsu Hyoue", 41: "Quack", 42: "TeeVee", 43: "Wide TeeVee",
}

# Event people raised without a folder (the BIOS runs them); keep equal to town.Events in the Go client.
EVENTS = {46: "Fisher Take", 56: "Mr. Money", 57: "Mr. Money", 58: "Mr. Money"}

# ROM item sellers (keep equal to town.Shops in the Go client): key for the shop_<key>_* dialogue, NPC (folder type 1,
# flag raised) or building, SatellaWave id, name, open hours JST [from, to) wrapping past midnight (editorial, ours).
# The hours apply to the Japan schedule only: in World (players in every timezone) every shop is always open.
SHOPS = [
    ("b8", False, 8, "Convenience Center", 0, 24),  # a convenience store: open around the clock
    ("b6", False, 6, "Beach House", 9, 19),
    ("b20", False, 20, "Sewerage", 21, 3),
    ("p1", True, 1, "Dr. Hiroshi", 13, 18),
]
SOUVENIR_PRICE = 100


def shop_open(frm: int, to: int, now: datetime) -> bool:
    from datetime import timedelta
    h = (now.astimezone(timezone.utc) + timedelta(hours=9)).hour
    return frm <= h < to if frm < to else h >= frm or h < to


def shop_folders(dialogue: dict, language: str, now: datetime, next_id: int) -> tuple[list, int]:
    """Shop folders open now, each with one text-only souvenir (ours); the BIOS adds the ROM items itself."""
    def text(key, part):
        v = dialogue.get(f"shop_{key}_{part}", {})
        return v.get(language) or v.get("en", "")
    out = []
    for key, npc, sid, name, frm, to in SHOPS:
        if (language == "ja" and not shop_open(frm, to, now)) or not text(key, "item"):
            continue
        item = bx.Item(next_id, _cut(text(key, "item"), 20), _cut(text(key, "desc"), 36), text(key, "usage"), SOUVENIR_PRICE)
        next_id += 1
        out.append(bx.Folder(name=name, message=_cut(text(key, "greeting"), 254), type=1 if npc else 0, id=sid, purpose=1,
                             items=[item]))
    return out, next_id


def _tm(iso: str, tz) -> datetime:
    return parse_utc(iso).astimezone(tz)


# {on_air} pointer sentences: one title, two titles (each with the building airing it), nothing on air anywhere.
# Same strings as onAirText in the Go client; restella validate checks the idle lines with them.
ON_AIR = {
    "en": ("Try {t1} at the {b1}.", "Try {t1} at the {b1} or {t2} at the {b2}.", "Nothing is on air anywhere now."),
    "ja": ("{t1}は{b1}で放送中！", "{t1}は{b1}、{t2}は{b2}で放送中！", "いまはどこも放送していません。"),
}


def short_name(slot: dict, lang: str) -> str:
    """The name the {on_air} pointer gives a building: its `short` name in lang, else its full name."""
    return (slot.get("short") or {}).get(lang) or slot.get("name", "")


def on_air_text(lang: str, titles: list[str], places: list[str]) -> str:
    if not titles:
        return ON_AIR[lang][2]
    out = ON_AIR[lang][len(titles) - 1].replace("{t1}", titles[0]).replace("{b1}", places[0])
    if len(titles) > 1:
        out = out.replace("{t2}", titles[1]).replace("{b2}", places[1])
    return out


def idle_message(slot: dict, rows: list[dict], lang: str, default_slot: str, now=None, slots=None) -> str:
    """The text a building shows while nothing is on air in it (same rule as idleMessage in the Go client):
    one of the slot's `idle` lines, rotated every 2 hours (each first says this building has no programme now),
    {on_air} = a pointer naming up to two titles other buildings air now and where, or saying nothing airs anywhere.
    slots = the station's slots (for the building names); without it only the slot itself is known."""
    idle = slot.get("idle") or {}
    lines = idle.get(lang) or idle.get("en") or []
    if not idle.get(lang):
        lang = "en"
    if not lines:
        return ""
    if lang not in ON_AIR:
        lang = "en"
    now = now or datetime.now(timezone.utc)
    line = lines[int(now.timestamp() // 7200) % len(lines)]
    if "{on_air}" not in line:
        return line
    known = {s["id"]: s for s in (slots or [slot])}
    titles: list[str] = []
    places: list[str] = []
    used: set[str] = set()
    for r in rows:  # at most one title per building, in schedule order
        sid = r.get("slot") or default_slot
        if r.get("source") == "filler" or sid == slot["id"] or sid not in known or not r.get("on_air", True):
            continue
        if r["title"] in titles or sid in used:
            continue
        used.add(sid)
        titles.append(r["title"])
        places.append(short_name(known[sid], lang))
        if len(titles) == 2:
            break

    def ok(on):  # the door box shows 3 lines and never pages
        return bx.fits(line.replace("{on_air}", on), bx.LINE_WIDTH, bx.BOX_LINES)
    if len(titles) == 2 and not ok(on_air_text(lang, titles, places)):
        titles, places = titles[:1], places[:1]
    on = on_air_text(lang, titles, places)
    if len(titles) == 1 and not ok(on):
        t = bx.elide(titles[0], lambda t: ok(on_air_text(lang, [t], places)))
        if t:
            on = on_air_text(lang, [t], places)
    return line.replace("{on_air}", on)


def fit_desc(line: str, title: str) -> str:
    """Shorten the title inside a description until it fits the 25x3 box beside the mugshot (Go town.FitDesc)."""
    if not title or title not in line:
        return line
    t = bx.elide(title, lambda v: bx.fits(line.replace(title, v, 1), bx.DESC_WIDTH, bx.BOX_LINES))
    return line.replace(title, t, 1) if t else line

JST = timezone(timedelta(hours=9), "JST")
_MONTHS = "Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov Dec".split()


def next_clock(t: datetime, tz, language: str) -> str:
    """{next} in the door box: "Dec 15 14:40" (en), "12/15 14:40" (ja). Mirror of Go town.NextClock."""
    t = t.astimezone(tz)
    if language == "ja":
        return f"{t.month}/{t.day} {t:%H:%M}"
    return f"{_MONTHS[t.month - 1]} {t.day} {t:%H:%M}"


def plaza_line(plazas: list[dict], now: datetime, language: str, tz) -> str:
    """Event Plaza folder message of an airing plaza, or "" (mirror of Go town.PlazaLine): the organiser line with the
    next episode while a plaza with a message is on air, the construction line in the 2 days before a run's first
    airing, the after-run line for one day after its last. A line that does not fit the 32x3 door box is dropped."""
    def pick(m, nxt):
        s = (m or {}).get(language) or (m or {}).get("en") or ""
        if not s or ("{next}" in s and nxt is None):
            return ""
        s = s.replace("{next}", next_clock(nxt, tz, language)) if nxt else s
        return s if bx.fits(s, bx.LINE_WIDTH, bx.BOX_LINES) else ""

    on = next((p for p in plazas if p.get("xml") and p["_start"] <= now < p["_end"]), None)
    if on:
        return pick(on.get("message"), parse_utc(on["next"]) if on.get("next") else None)
    for p in plazas:
        if not p.get("run_start"):
            continue
        rs, re_ = parse_utc(p["run_start"]), parse_utc(p["run_end"])
        if rs - timedelta(days=2) <= now < rs and (s := pick(p.get("construction"), rs)):
            return s
        if re_ <= now < re_ + timedelta(days=1) and (s := pick(p.get("after"), None)):
            return s
    return ""


def end_clock(s: datetime, e: datetime) -> tuple:
    """End time written in a file's window (mirror of Go town.EndClock). A window crossing local midnight keeps its real
    end clock time: the real BIOS lists "23:30~ 0:30" and downloads the file (verified with client/cmd/probe). Only a
    window of a day or more is clipped to 23:59."""
    if (e - s).total_seconds() >= 86400:
        return (23, 59)
    return (e.hour, e.minute)


def build(station: dict, catalog: dict, rows: list[dict], lang: str = "en", tz=None, town_state=None, variant=None,
          plaza: str | None = None, now: datetime | None = None, plaza_message: str = "") -> list[bx.Channel]:
    """plaza: the verified <eventplaza> XML of the event on air now (Station.plaza_on_air), or None.
    plaza_message: the Event Plaza organiser line (plaza_line), or ""."""
    """`rows` come from cli._rows (entries + requirements). Only READY entries become downloadable files."""
    used: set[int] = set()

    def lci() -> int:
        v = bx.next_lci(used); used.add(v); return v

    welcome = bx.Message(0x0101, 0x0004, "Welcome Message", lci(), text=_cut(render(station, "welcome", None, lang), 99))
    town = bx.Town(0x0101, 0x0005, "Town Status", lci())
    state = town_state or {}
    town.fountain = state.get("fountain", 0)
    town.season = state.get("season", 0)
    for npc in state.get("npcs", []):
        if npc in RESIDENTS or npc in EVENTS:  # never raise a flag the town has no person for (44/45 are script triggers)
            town.npc[npc] = True
    directory = bx.Directory(0x0101, 0x0006, "Directory", lci())
    time_bsx = bx.Channel(0x0101, 0x0008, "Time Channel [BS-X]", 0x0000)
    time_game = bx.Channel(0x0102, 0x0030, "Time Channel [Game]", 0x0000)

    # Program number 0 is never listed by the BS-X BIOS (verified with the real BIOS, see FIRST_PROGRAM in the Go client).
    next_program, next_id = FIRST_PROGRAM, 0
    slots = station.get("slots") or [{"id": "main", "name": "Main", "building_id": 2, "mugshot": 16}]
    default_slot = slots[0]["id"]
    for sl in slots:
        greeting = (sl.get("greeting") or {})
        folder = bx.Folder(name=_cut(sl["name"], 20), message=_cut(greeting.get(lang) or greeting.get("en", ""), 254),
                           type=0 if sl.get("kind", "building") == "building" else 1,
                           id=sl.get("building_id", 2), mugshot=sl.get("mugshot", 16))
        for r in rows:
            if (r.get("slot") or default_slot) != sl["id"] or r["requirements"]["status"] != READY:
                continue
            if not r.get("on_air", True):
                continue      # the BS-X BIOS does not enforce a file's time window: only what is on air may be offered
            if len(folder.files) >= MAX_FILES_PER_FOLDER:
                break
            m = catalog.get(r["content_id"])
            if not m or m.get("load_mode") == "rom":
                continue
            try:
                path = str(materialize(r["requirements"]["files"][0]))
            except (OSError, ValueError):
                continue      # e.g. a translation whose patch result did not verify: offer nothing rather than crash
            s, e = _tm(r["start"], tz), _tm(r["end"], tz)
            end = end_clock(s, e)
            size = len(open(path, "rb").read())
            line = entry_line(station, r, m, lang)["text"]
            portrait = m.get("mugshot")
            if not folder.files and type(portrait) is int and 0 <= portrait <= 16:
                folder.mugshot = portrait
            folder.files.append(bx.File(
                0x0103, next_program << 8, _cut(r["title"], 20), lci(), file_id=next_id, desc=_cut(fit_desc(line, r["title"]), 254), path=path,
                autostart=1, at_home=not _soundlink(m), dest=bx.destination(size), month=s.month, day=s.day, start=(s.hour, s.minute), end=end))
            next_program += 1; next_id += 1
        # Match the Go client: advertise the Event Plaza only with a download, a reconstructed building or an
        # organiser line (plaza_line) on air.
        if sl["id"] == "event_plaza" and not folder.files and not plaza and not plaza_message:
            continue
        if sl["id"] == "event_plaza" and not folder.files and plaza_message:
            folder.message = plaza_message
        elif not folder.files and (idle := idle_message(sl, rows, lang, default_slot, slots=slots)):
            folder.message = _cut(idle, 254)
        directory.folders.append(folder)
    if plaza and directory.folders:
        directory.plazas.append(plaza.strip())
    jp = variant == "jp" if variant else lang == "ja"
    welcome.text = _cut("reStella Viewに接続しました！みんなで復活させるサテラビューだよ！" if jp else "You are connected to reStella View: the community Satellaview revival.", 99)
    shift = int(parse_utc(state["start"]).timestamp() // 7200) if state.get("start") else 0
    dialogue = station.get("dialogue") or {}
    language = "ja" if jp else "en"
    shops, next_id = shop_folders(dialogue, language, now or datetime.now(timezone.utc), next_id)
    shop_npc = {fo.id for fo in shops if fo.type == 1}
    for sid in shop_npc:
        if not town.npc[sid]:
            # SatellaWave allows five ordinary flags at once: the shopkeeper replaces the last resident.
            if sum(town.npc) >= 5:
                for npc in reversed(state.get("npcs", [])):
                    if npc in RESIDENTS and town.npc[npc]:
                        town.npc[npc] = False
                        break
            town.npc[sid] = True
    directory.folders.extend(shops)
    for npc in state.get("npcs", []):
        if npc not in RESIDENTS or not town.npc[npc] or npc in shop_npc:
            continue
        # Lines live in the station's dialogue (npc_<id>_<n>), shared with the Go client; one per 2 hours.
        lines = []
        while value := dialogue.get(f"npc_{npc}_{len(lines) + 1}", {}).get(language):
            lines.append(value)
        line = lines[shift % len(lines)] if lines else (
            dialogue.get(f"npc_{npc}", {}).get(language) or ("こんにちは！" if jp else "Hello!"))
        directory.folders.append(bx.Folder(name=RESIDENTS[npc], message=_cut(_festive_line(line, npc, state, jp), 254), type=1, id=npc))
    _apply_margin(welcome, directory)
    return [welcome, town, directory, time_bsx, time_game]


def _apply_margin(welcome, directory) -> None:
    """Mirror of Go town.applyMargin: pre-wrap and indent every text so it does not touch the BIOS box border."""
    welcome.text = bx.margin(welcome.text, 99)
    for fo in directory.folders:
        if fo.type == 0:
            fo.name = bx.center_name(fo.name)
            fo.message = bx.margin_box(fo.message, 254, bx.LINE_WIDTH, bx.BOX_LINES)
        else:
            fo.message = bx.margin(fo.message, 254)
        for f in fo.files:
            f.desc = bx.margin_box(f.desc, 254, bx.DESC_WIDTH, bx.BOX_LINES)
        for it in fo.items:
            if it.desc:
                ind = bx.margin_indent(it.desc)
                it.desc = ind + _cut(it.desc, bx.DESC_WIDTH - len(bx.sjis(ind)))


def _festive_line(line, npc, state, jp):
    """Community-written seasonal greetings, not historical quotations."""
    from datetime import timedelta
    if npc == 5 or npc >= 39 or not state.get("start"):
        return line
    day = (parse_utc(state["start"]) + timedelta(hours=9)).strftime("%m-%d")
    if day == "12-13" and npc == 32:
        return ("今日は聖ルチアの日！イタリアのヴェローナなどでは、子どもたちが聖ルチアとロバに食べ物を用意するよ。夜にお菓子やプレゼントを届けてくれるんだ。" if jp else "Today is Saint Lucy's Day! In Verona and other parts of Italy, children leave treats for Saint Lucy and her donkey. During the night, she brings sweets and presents. Happy Saint Lucy's Day!")
    greetings = {
        "12-24": ("Merry Christmas!", "メリークリスマス！"),
        "12-25": ("Merry Christmas!", "メリークリスマス！"),
        "10-31": ("Happy Halloween!", "ハッピーハロウィン！"),
        "12-31": ("See you next year!", "よいお年を！"),
        "07-07": ("Happy Tanabata!", "七夕だね！"),
    }
    for d in ("01-01", "01-02", "01-03"):
        greetings[d] = ("Happy New Year!", "あけましておめでとう！")
    greeting = greetings.get(day)
    return greeting[int(jp)] + "\n" + line if greeting else line
