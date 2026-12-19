# reStella Protocol v1

Transport: static JSON over HTTPS. Base path `/api/v1/`. All timestamps are UTC, `YYYY-MM-DDTHH:MM:SSZ`.

| Resource | Path | Schema |
|---|---|---|
| Station config | `station.json` | `schemas/station.schema.json` |
| Catalog | `catalog.json` (`items[]` are manifests) | `schemas/manifest.schema.json` |
| Schedule index | `schedules/index.json` | `{protocol_version, weeks[], fallback}` |
| Weekly schedule | `schedules/<YYYY-Www>.json` | `schemas/schedule.schema.json` |
| Fallback | `schedules/fallback.json` (`loop: true`) | same |

## Client rules

1. Fetch `index.json`, then the schedule for the current and next ISO week; cache them for offline use.
2. Current program = entry with `start <= now < end` using the synchronised UTC clock; show local time in the UI.
3. If the weekly file is unavailable and no cache covers `now`, play the fallback: offset = `(now - fallback.start) mod 7 days`.
4. A schedule with a higher `revision` supersedes the cached one (explicit overrides only).
5. Treat unknown `protocol_version` as unsupported. Ignore unknown *optional* fields.
6. Manifests are data only. Never execute anything from a manifest. Verify every download against its SHA-256.
   `user_provided` files have no URL by schema and must be matched locally by hash; never upload local file info.

## Slots, host and dialogue
`station.json` lists `slots` (parallel timelines, BS-X buildings), `characters` and `dialogue` templates. A schedule has `slots: [...]`;
every entry has `slot`, `host` (character) and `say` (template key). Entries of different slots overlap in time, entries of one slot never do.
Clients render `dialogue[say][lang]` (fallback `en`), replacing `{title}` and `{event_title}`.

## Schedule entry sources
`auto`, `event`, `replay` (with `replay_of`), `premiere`, `series` (with `series: {id, part, parts}`; parts of one block are back to back and in order), `filler` (may be `truncated`).

## Manifest example (user-provided commercial game; hashes are placeholders)
```json
{"protocol_version":1,"id":"example_game","title":"Example","category":"commercial_snes","duration_minutes":30,
 "region":"NTSC-J","revision":"1.0","license":"user-owned","provenance":"User's own cartridge dump",
 "files":[{"role":"rom","name":"Example (J).sfc","sha256":"<64 hex>","source":"user_provided"}]}
```
