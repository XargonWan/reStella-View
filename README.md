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
| Launcher CLI (`launcher/`) | **working** (schedule, hash matching, JSON `prepare`, RetroArch command), Linux tested |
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

Status: schedule, matching and command generation are tested; actually running a broadcast in RetroArch has not been verified
end to end (no `BS-X.bin` was available in the test environment).

## Layout

```
station/      catalog/ events/ schedules/ station.yml   (all data, reviewed via PR)
scheduler/    Python generator, validator, publisher
protocol/     public spec + JSON Schemas (v1)
website/      static site (GitHub Pages)
launcher/     restella-launcher: schedule screen, local matching, starts the frontend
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
