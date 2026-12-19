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
| Station data (catalog, events, config) | **working** (demo placeholder catalog) |
| Scheduler (`scheduler/`) | **working**, tested, deterministic |
| Protocol v1 JSON Schemas (`protocol/`) | **working** |
| GitHub Actions (CI, weekly publish, Pages, Discord) | written, **not yet run on GitHub** |
| Website (`website/`) | working static MVP (en/it/ja) |
| libreStella (C API) | draft header only - [libreStella/](libreStella/) |
| Client (Libretro frontend) | not started - [client/](client/) |
| Satellaview hardware emulation (level 2) | not started, see [docs/emulation-notes.md](docs/emulation-notes.md) |

## Quick start

```sh
uv sync
uv run pytest -q
uv run restella validate                  # schemas, references, schedule integrity
uv run restella generate                  # current week + weeks_ahead; never rewrites a published week
uv run restella apply-overrides           # splice explicit `override: true` events into published weeks
uv run restella build --out dist          # static site + JSON API under dist/api/v1/
python3 -m http.server -d dist 8000
```

## User guide: tuning in with RetroArch

> The reStella Client and libreStella are **not implemented yet**, so RetroArch cannot connect to the
> service by itself. Until then you can follow the schedule by hand and launch the content yourself.
> The steps below only use features of the unmodified Snes9x core that were checked in its source
> (see [docs/emulation-notes.md](docs/emulation-notes.md)); they have not been tested end to end here.

1. **Check what is on air.** Open the website (https://xargonwan.github.io/reStella-View/) or fetch
   `api/v1/schedules/<YYYY-Www>.json`. Times are UTC; the site shows them in your local time zone.
2. **Install a SNES core** in RetroArch: *Load Core -> Download a Core -> Nintendo - SNES / SFC (Snes9x)*.
3. **Provide the BS-X BIOS yourself.** Put your own dump named `BS-X.bin` in RetroArch's *system* directory
   (Settings -> Directories -> System/BIOS). reStella View does not distribute it and will not tell you where to find it.
4. **Get the content for the program.** Each entry's `content_id` matches a manifest in `api/v1/catalog.json`.
   It lists the exact name, region, revision and hashes. Use only files you own or that the manifest marks as
   `station_hosted` (authorised). Check your file against the listed SHA-256.
5. **Launch it at broadcast time.** *Load Content* with the Snes9x core and pick the file. BS-X ROMs
   are detected by header and run on top of the BIOS from step 3.
6. **Saves.** Keep Memory Pack / save data in RetroArch's saves directory, separate from any temporary or patched files.

If the live schedule is unreachable, use `api/v1/schedules/fallback.json` (a looping 7-day schedule).
The planned client will automate steps 1-5 (schedule, local scan, patching, countdown, launch).

## Layout

```
station/      catalog/ events/ schedules/ station.yml   (all data, reviewed via PR)
scheduler/    Python generator, validator, publisher
protocol/     public spec + JSON Schemas (v1)
website/      static site (GitHub Pages)
libreStella/  C/C++ core library (planned; draft C API header)
client/       standalone Libretro client (planned)
docs/         architecture, ADRs, copyright policy, emulation notes
scripts/      Discord notifier, repository compliance check
```

## How the schedule works

* Weekly schedule per ISO week, UTC. Seed = `sha256(week | catalog_version | config_hash)`, so the
  same inputs always produce the same file.
* Order: manual events (priority wins) -> premieres -> replays at `replay_offsets_hours` -> weighted
  filler honouring seasons, anniversaries, episodic order, and minimum repeat intervals.
* Published weeks are immutable; only events flagged `override: true` can be spliced in afterwards,
  touching only the overlapped slots.
* `fallback.json` is a looping 7-day schedule from `fallback_eligible` items for when the pipeline fails.

## License

MIT for original code and data ([LICENSE](LICENSE)). Third-party components keep their own licenses
([THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)).
