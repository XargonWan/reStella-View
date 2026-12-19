# reStella View Broadcast Service (レステラビュー)

> **Bringing the stars back on air.**
> One station. One sky. One community.

An open source, serverless revival of the Nintendo Satellaview broadcast experience for the
SNES. One global station, one shared UTC schedule; every client prepares the content locally
and tunes in at the same time.

reStella View is independent from Nintendo. It distributes **metadata, manifests, lawful patches and
explicitly authorised content only** - never commercial ROMs, BIOS files or Memory Packs.
See [docs/copyright.md](docs/copyright.md).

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
