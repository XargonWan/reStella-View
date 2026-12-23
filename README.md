# reStella View Broadcast Service (レステラビュー)

> **Bringing the stars back on air.**
> One station. One sky. One community.

An open source, serverless revival of the Nintendo Satellaview broadcast experience for the
SNES. One global station, one shared UTC schedule; every client prepares the content locally
and tunes in at the same time.

reStella View is independent from Nintendo. It distributes **metadata, manifests, lawful patches and
explicitly authorised content only** - never commercial ROMs, BIOS files or Memory Packs.
See [docs/copyright.md](docs/copyright.md).

**Live schedule: https://xargonwan.github.io/reStella-View/**

## Status

| Component | State |
|---|---|
| Station data (catalog, events, config) | **working** (217 catalog items incl. translations, hashes only) |
| Scheduler (`scheduler/`) | **working**, tested, deterministic, published weekly by GitHub Actions |
| Protocol v1 JSON Schemas (`protocol/`) | **working** |
| GitHub Actions (CI, weekly publish, Pages, automatic releases) | **working** |
| Website (`website/`) | working (en/it/ja), download section |
| Launcher CLI (`launcher/`) | **working** (schedule, hash matching, JSON `prepare`, BS-X town export), Linux tested |
| Standalone client (`client/`, Go) | **working** on Linux (tested), Windows (built and unit-tested in CI), Android (built in CI, not tried on a device); in-app updates |
| libreStella (C API) | draft header only - [libreStella/](libreStella/) |
| BS-X town via SatellaWave format | **working**: native reception (list, download, run) verified in the real BIOS; SatellaWave load/save byte-identical; gaps listed on the wiki |
| Satellaview hardware emulation (level 2) | not started, see [docs/emulation-notes.md](docs/emulation-notes.md) |

**Feature-by-feature status** (original vs verified vs editorial vs unverified): wiki page [Status](https://github.com/XargonWan/reStella-View/wiki/Status).

**Technical documentation:** the [project wiki](https://github.com/XargonWan/reStella-View/wiki) (protocol, data formats, scheduler, SatellaWave, building your own client, releases). Its source is `docs/wiki/`.

## Help run the station

Want to become a broadcast scheduler? No coding experience is required. Help curate programmes, plan special events and prototype broadcasts with SatellaWave. Read the [manual scheduling guide](https://xargonwan.github.io/reStella-View/satellastory/community/manual-scheduling/) ([GitHub Wiki](https://github.com/XargonWan/reStella-View/wiki/Manual-scheduling)).

## Quick start

```sh
uv sync
uv run pytest -q
uv run restella validate                  # schemas, references, schedule integrity
uv run restella generate                  # current week + weeks_ahead; never rewrites a published week
uv run restella apply-overrides           # splice explicit `override: true` events into published weeks
uv run restella build --out build/site     # static site + JSON API under build/site/api/v1/
python3 -m http.server -d build/site 8000
```

## User guide: tuning in with RetroArch

You need: [RetroArch](https://www.retroarch.com/) with the **Snes9x** core, your own `BS-X.bin` BIOS, and your own copies of the
programs you want to watch (see [Accepted files](https://xargonwan.github.io/reStella-View/files.html) for the exact hashes;
file names do not matter and ZIPs are fine). reStella View does not provide any of these.

**With the launcher (recommended)**: [download `restella-launcher.pyz`](https://github.com/XargonWan/reStella-View/releases/latest/download/restella-launcher.pyz) (needs Python 3.11+, run `python3 restella-launcher.pyz --help`), or from a checkout:

```sh
uv sync                                   # once, from a checkout of this repo
uv run restella-launcher config --rom-dir /path/to/your/roms \
        --system-dir /path/to/retroarch/system \
        --core /path/to/retroarch/cores/snes9x_libretro.so
uv run restella-launcher watch            # schedule screen; Ready shows can be started with `launch now`
uv run restella-launcher launch now       # starts RetroArch with the current show
```

`Missing ROM` tells you the exact title, region, revision and hashes required; `Missing BIOS` means `BS-X.bin` is not in the system directory.
`town --launch` enters the BS-X town with the generated broadcast (Broadcast Station / News Wall buildings, host dialogue; see [docs/satellawave.md](docs/satellawave.md)). Details, JSON mode and integration with other frontends: [launcher/README.md](launcher/README.md).

**By hand**: look at the schedule on the website (your local time), then in RetroArch load the Snes9x core and *Load Content* with the
matching file. The core loads `BS-X.bin` from the system directory for BS-X ROMs (checked in the core source, see
[docs/emulation-notes.md](docs/emulation-notes.md)). Keep saves/Memory Pack data in RetroArch's saves directory.

Status: the BS-X town broadcast was run in RetroArch with the maintainer's own BIOS (listing, download and launch of
native programmes). Stock Snes9x does not keep the Memory Pack across sessions; the standalone client uses the RetroXR/snes9x
fork, which does. Details and open points: wiki [Status](https://github.com/XargonWan/reStella-View/wiki/Status).

## Layout

```
station/      catalog/ events/ schedules/ station.yml   (all data, reviewed via PR)
scheduler/    Python generator, validator, publisher
protocol/     public spec + JSON Schemas (v1)
website/      static site (GitHub Pages)
launcher/     restella-launcher: schedule screen, local matching, starts the frontend
libreStella/  C/C++ core library (planned; draft C API header)
client/       standalone Go client (Windows, Linux, Android)
docs/         architecture, ADRs, copyright policy, emulation notes, wiki source (docs/wiki), examples (docs/examples)
scripts/      Discord notifier, repository compliance check
```

## How the schedule works

* **Published late, every week.** The pipeline runs on Saturday and Sunday (GitHub Actions). A week is generated only when it starts
  within `publish_lead_days` (3), so nobody can see the programme more than a few days ahead: each week is a surprise. Published weeks are
  immutable; only explicit `override: true` events can be spliced in afterwards.
* Weekly schedule per ISO week, UTC, deterministic: seed = `sha256(week | catalog_version | config_hash)`.
* **Seasonal events** (`station/seasonal.yml`) recur every year: Christmas Eve, New Year's Eve and Day, Valentine, the Satellaview anniversary,
  a summer special. They can air a whole series back to back, an ordered list, or a pool pick that changes every year. Community events
  still go in `station/events/` by pull request.
* **Series progression.** Multi-part programs (`scheduling.series`, e.g. *Zelda no Densetsu - Inishie no Sekiban* parts 1-4) air in
  order, one episode per week, Tuesday through Sunday, with daily repeat opportunities, then rest after the series ends.
* **Slots** are the BS-X buildings (Broadcast Station, News Wall, Game Factory, Stadium, Game Museum, Event Plaza and ten more, see the wiki page Town buildings): parallel timelines, each with its own programme, paced like the original (20-min games, 10-min magazines, one-hour live SoundLink window; see [docs/history.md](docs/history.md)). Entries carry a host
  character and a dialogue template ([docs/satellawave.md](docs/satellawave.md)).
* Order inside a slot: events (priority wins) -> premieres -> replays -> series blocks -> weighted filler honouring seasons, anniversaries,
  and minimum repeat intervals.
* `fallback.json` is a looping 7-day schedule for when the pipeline fails.

## Translation patches and credits

Third-party English translation patches (patch files only, never ROMs) are kept in
[station/translation-patches](station/translation-patches), each with its author's readme and a `LICENSE-NOTICE.md`.
The clients apply the matching ones to the user's own dumps, verified by hash (details, hashes and the excluded list:
wiki page *Translation-patches*).

| title | patch | author(s) | URL | licence |
|---|---|---|---|---|
| BS Tantei Club - Yuki ni Kieta Kako | BS Detective Club ~Memories Lost in the Snow~ English Patch 1.0.0 | MoonlightAegis | https://github.com/MoonlightAegis/BS-Detective-Club-Memories-Lost-in-the-Snow---English-Patch | No licence found |
| Waiwai Check 3-21 + Yuki no Waiwai Kids 3-16 | WaiWai Check 3-21 + WaiWai Kids 3-16 - English 1.0 | Krokodyl | https://github.com/Krokodyl/waiwai-check | No licence found |
| Dokapon Gaiden (cartridge) | Dokapon Gaiden: Fiery Audition 1.0 | Krokodyl | https://github.com/Krokodyl/dokapon-gaiden | No licence found |
| Kessen! Dokapon Oukoku IV (cartridge) | Kessen! Dokapon Kingdom IV - English 1.0 | Krokodyl | https://github.com/Krokodyl/kessen-english | No licence found |
| Super Famicom Wars (cartridge) | Super Famicom Wars English translation 1.1 | Optiroc, Sky Yoshi | https://github.com/Optiroc/SuperFamicomWars-Translation | No licence found |
| Albert Odyssey (cartridge) | Albert Odyssey Japanese To English Translation | krom (Peter Lemon) | https://github.com/PeterLemon/SNES/tree/master/Translate/Albert%20Odyssey | No licence found |
| Lord Monarch (cartridge) | Lord Monarch (English Translation) 1.0 | Gan | https://romhackplaza.org/translations/lord-monarch-english-translation-super-nintendo | No licence found |
| Wizardry V (cartridge) | Wizardry V: Heart of the Maelstrom, English uncensored 1.1 | darkmoon2321 | https://romhackplaza.org/translations/wizardry-v-heart-of-the-maelstrom-english-translation-super-nintendo/ | No licence found |
| BS-X BIOS | BS-X BIOS English Patch 2016 v1.3 (English + Anti-DRM) | LuigiBlood | https://project.satellaview.org/downloads.htm | No licence found |

**Notice to authors:** anyone who can prove authorship of one of these patches may open a GitHub issue to confirm the
inclusion, set the terms it is offered under, or have the file withdrawn. We will comply.

Excluded: Super Ninja-kun (withdrawn by its author), Dragon Slayer: The Legend of Heroes (its page forbids
re-uploads), the BS Zelda restoration (its IPS carries restored game data) and KONAE's Penguin Family Frenzy (only a
pre-patched ROM is published). Those titles are on our own to-translate list.

## License

MIT for original code and data ([LICENSE](LICENSE)). Third-party components keep their own licenses
([THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)).
