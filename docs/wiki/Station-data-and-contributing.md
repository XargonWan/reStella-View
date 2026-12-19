# Station data and contributing

Everything that defines the station is a file in `station/`, reviewed through pull requests. No ROM, BIOS, archive or Memory Pack may ever enter the repository: `scripts/check_no_roms.py` runs in CI and fails on tracked `.sfc/.smc/.zip/.rar/...` files, and `.gitignore` blocks them.

## Propose an event
1. Fork the repository, add `station/events/<id>.yml` (see [Data formats](Data-formats#events-stationeventsyml)). Use ids that exist in `station/catalog/`.
2. `uv sync && uv run restella validate && uv run pytest -q`.
3. Open a pull request. Conventional commit titles are used everywhere (`feat(events): christmas marathon`).
A future event is picked up when its week is generated. To change a **published** week add `override: true`.

## Add or change catalog content
Each programme is one manifest, `station/catalog/<id>.json`:
* Commercial or original Satellaview content: `availability: user_provided`, files with `sha256` (and `sha1`, `crc32`, `size`) and **no URL**. The hashes describe what a user must own; they are never accompanied by a download location.
* Station-hosted content (homebrew, open source, demos) needs `license`, `provenance` and a hash-verified HTTPS URL; contributions are reviewed for redistribution rights. A patch format (IPS/BPS) does not imply that a patch may be distributed.
* Choose the building with `scheduling.slot`; multi-part content uses `scheduling.series: {id, part}` (parts must be contiguous from 1).

`scripts/import_romset.py <dir>` builds manifests from a local set of Satellaview dumps (hashes only; bad dumps marked `[b]` are skipped) and is how the initial catalog was made; it never copies the files.

## Local development
```sh
uv sync
uv run pytest -q
uv run restella validate
uv run restella generate && uv run restella build --out build/site
python3 -m http.server -d build/site 8000     # then point a client at http://localhost:8000/api/v1
```
Clients honour `RESTELLA_BASE_URL` (the standalone client and the launcher both accept `http://localhost...` or a local directory).

## Commit style
Semantic commits: `feat(client): ...`, `fix(scheduler): ...`, `ci(release): ...`. On `main`, the release pipeline derives the next version number from them (see [Releases and CI](Releases-and-CI)).
