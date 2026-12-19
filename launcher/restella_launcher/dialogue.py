"""Template based dialogue (no external services). Texts come from station.json `dialogue`."""
from __future__ import annotations


def render(station: dict, key: str, entry: dict | None = None, lang: str = "en", **extra) -> str:
    tpl = station.get("dialogue", {}).get(key, {})
    text = tpl.get(lang) or tpl.get("en") or ""
    vals = {"title": (entry or {}).get("title", ""), "event_title": (entry or {}).get("event_title", (entry or {}).get("title", ""))}
    sr = (entry or {}).get("series") or {}
    vals.update({"part": sr.get("part", ""), "parts": sr.get("parts", "")})
    vals.update(extra)
    for k, v in vals.items():                 # plain replace: titles may contain braces
        text = text.replace("{" + k + "}", str(v))
    return text


def entry_line(station: dict, entry: dict, manifest: dict | None, lang: str = "en") -> dict:
    """Who says what for one schedule entry. A manifest-level custom line wins over the template."""
    custom = (manifest or {}).get("dialogue")
    if custom:
        return {"character": custom.get("character") or entry.get("host"), "text": custom["text"].get(lang) or custom["text"]["en"]}
    return {"character": entry.get("host"), "text": render(station, entry.get("say", "program_start"), entry, lang)}
