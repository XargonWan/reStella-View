"""Generate local programme detail pages from the station catalogue."""
import json
import sys
from pathlib import Path
from html import escape
from urllib.parse import quote

def main():
    out = Path(sys.argv[1])
    root = Path(__file__).resolve().parents[1]
    for path in sorted((root / "station/catalog").glob("*.json")):
        m = json.loads(path.read_text())
        ident = m["id"]
        title = escape(m["title"])
        description = escape(m.get("description", ""))
        rows = []
        for label, value in [("Category", m.get("category")), ("Region", m.get("region")), ("Revision", m.get("revision")), ("Broadcast duration", str(m["duration_minutes"])+" min" if "duration_minutes" in m else None), ("Building", m.get("scheduling", {}).get("slot")), ("Availability", m.get("availability"))]:
            if value:
                rows.append(f"<dt>{label}</dt><dd>{escape(str(value).replace('_',' '))}</dd>")
        files = "".join("<li>"+escape(f.get("name",""))+"</li>" for f in m.get("files",[]) if f.get("name"))
        requirements = f"<h2>Required files</h2><ul>{files}</ul>" if files else ""
        provenance = escape(m.get("provenance",""))
        wiki = "../../satellastory/?q="+quote(m["title"])
        dest = out / "games" / ident
        dest.mkdir(parents=True, exist_ok=True)
        dest.joinpath("index.html").write_text(f"""<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>{title} | reStella View</title><link rel="stylesheet" href="../../style.css"><link rel="icon" href="../../favicon.png"></head><body><header class="site-header"><a class="brand" href="../../"><img class="logo" src="../../logo.png" alt="reStella View"></a><nav class="main-nav"><a href="../../">Broadcast</a><a href="../../satellastory/">SatellaStory</a></nav></header><main><article class="panel game-detail"><p class="eyebrow">PROGRAMME CATALOGUE</p><h1>{title}</h1><p>{description}</p><dl>{''.join(rows)}</dl>{requirements}<p class="muted">{provenance}</p><div class="hero-actions"><a class="button" href="{escape(wiki)}">Search SatellaStory</a><a class="button secondary" href="../../#program">Back to schedule</a></div></article></main></body></html>""", encoding="utf-8")

if __name__ == "__main__":
    main()
