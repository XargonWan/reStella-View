# Contributing

* Commits: semantic, e.g. `feat(scheduler): ...`, `fix(station): ...`, `docs(protocol): ...`.
* Code, comments, commits and technical docs in English.
* `uv run pytest -q && uv run restella validate` must pass.

## Proposing an event

Open a PR adding `station/events/<id>.yml` (see `station/events/christmas_special.yml`). Quote the
UTC `start`. Content ids must exist in `station/catalog/`. Equal-priority overlaps are rejected by CI.

## Recurring events

Add a rule to `station/seasonal.yml` (month_day, time in UTC, and `series`, `content` or `pool`+`count`). `restella validate` expands it for the whole year and rejects unknown content.

## Proposing content

Add `station/catalog/<id>.json` conforming to `protocol/schemas/manifest.schema.json`.

Hard rules, enforced in review and CI:

1. No commercial ROMs, BIOS, Memory Packs, original audio, or patches containing protected material.
2. `license` and `provenance` must be accurate; you must be able to show you may distribute it.
3. Files from the user's own collection are `source: user_provided` and carry **hashes only, no URL**.
4. Only `station_hosted` files may have a `url` (HTTPS), and only for authorised content.
5. An IPS/BPS patch is not automatically distributable: state its license and what it was made from.
6. No links to ROM sites, no scrapers.
