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

### One programme of a Memory Pack dump (optional `files[]` fields)
`program_header` (byte offset of a programme's BS header in the content, copier header stripped) selects one
programme of a combined dump; `program_blocks` (1-255, bit i = 128 KiB block i) overrides a stale header bitmap. A
client hands the BS-X that programme alone: the blocks of `program_blocks`, else of the header's bitmap, in pack
order; the lowest block must hold the header, otherwise the file counts as missing. Several manifests may share a ROM
hash when these selectors differ. Clients that ignore the fields keep their old behaviour (the first header found).

## Schedule variants (World, Japan)
`schedules/index.json` lists variants: `{"default": "world", "variants": {"world": {"name", "languages", "weeks", "fallback"}, "jp": {...}}}`.
A variant's files are `schedules/<variant>/<week>.json` and `schedules/<variant>/fallback.json`. The unprefixed
`schedules/<week>.json`, `schedules/fallback.json` and the top-level `weeks`/`fallback` keys are the **legacy** variant
(`jp`, the complete original-language timeline) so clients written before variants keep working unchanged.
A station without `variants` in the index has a single schedule at the unprefixed paths.

Both variants have the same slots and the same start/end times. In `world`, an entry whose content has no playable
language (manifest `languages`, default `["ja"]`, `any` matches everything) is replaced by a programme the variant can
play; the entry then carries `localized_from` (the content it replaced) and its `series`/`premiere` marks are dropped.
With no playable programme at all the station filler (`languages: ["any"]`) airs, so there is never a hole.

### Choosing a variant (normative for clients)
1. A setting of `world` or `jp` is final (manual override).
2. Otherwise (`auto`): **jp** when the user's language is Japanese **or** the BS-X BIOS found is a known non-English
   one; in every other case **world**.
3. A BIOS is classified only by hash against `station.json` `bios[]` (`language`: `ja` | `en`, optional `drm_free`). A BIOS
   with an unknown hash gives no language information and must not be guessed from its name.
4. If the chosen variant is not in the index, use `default`.

## Event Plaza (added 2026-12, protocol_version stays 1: additive, optional)
| Resource | Path | Schema |
|---|---|---|
| Plaza index | `plaza/index.json` | `schemas/plaza-index.schema.json` |
| Plaza building | `plaza/<id>.xml` | one SatellaWave `<eventplaza>` element |

1. The index may be missing (older stations): no plaza.
2. Keep a plaza file only if its SHA-256 equals the index `sha256`.
3. Export it as the directory's Event Plaza expansion (chunk 1, byte-identical to SatellaWave; goldens in
   `client/internal/bsx/testdata/plaza/`) only while `start <= now < end`; outside the window the directory carries
   none. While one is on air, list the `event_plaza` slot's folder (building 15) even with no file.
4. `reconstructed` is always `true`: plazas are original reStella art, never the lost broadcast data.
Events and seasonal rules reference a plaza with `plaza: {id, sha256, reconstructed: true, credit?}`.

## Changelog
- 2026-12: Event Plaza buildings (`plaza/index.json`, `plaza/<id>.xml`, `plaza` on events/seasonal rules).
  Clients to update: Go client and launcher (done), RetroXR (to port, see the wiki page Event-Plaza-upstream-plan).
