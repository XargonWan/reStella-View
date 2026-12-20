# Data formats

All station data lives under `station/` and is validated by `uv run restella validate` against the schemas in `protocol/schemas/`.

## `station/station.yml` (published as `station.json`)
| Key | Meaning |
|---|---|
| `id`, `name`, `slogan` | identity |
| `filler_content` | manifest id used when nothing else fits (an interlude) |
| `default_min_repeat_hours`, `same_category_penalty` | repetition control |
| `replay_offsets_hours` | replays air this many hours after the original (UTC based) |
| `publish_lead_days` | a week is generated only when it starts within this many days |
| `characters[]` | `{id, name, mugshot}`; `mugshot` is the BS-X mugshot index (SatellaWave list, 0-16) |
| `dayparts[]` | UTC windows: `id`, `from`, `to`, `exclusive`, `group`, `rebroadcast`, `say`, `description` |
| `slots[]` | parallel timelines = BS-X buildings: `id`, `name`, `kind`, `building_id`, `mugshot`, `host`, `greeting{en,it,ja}` |
| `dialogue{}` | template key -> text per language (`welcome` must be <= 99 Shift-JIS bytes in the language used in the BS-X town) |

Slot greetings are checked to be at most 254 Shift-JIS bytes (BS-X folder message limit).

## Manifest (`station/catalog/<id>.json`, published inside `catalog.json`)
Required: `protocol_version`, `id`, `title`, `category`, `duration_minutes`, `license`, `provenance`.

| Field | Values / notes |
|---|---|
| `category` | `commercial_snes`, `satellaview_original`, `memory_pack`, `rom_hack`, `patch`, `homebrew`, `open_source_game`, `demo`, `magazine`, `episodic`, `soundlink`, `special_event`, `interlude`, `data_broadcast` |
| `region` | `NTSC-J`, `NTSC-U`, `PAL`, `any` |
| `revision` | free text, shown to the user when a different revision is required |
| `availability` | `placeholder`, `user_provided`, `station_hosted`, `mixed` |
| `files[]` | `{role, name, size, sha256, sha1, crc32, source}`; `source: user_provided` has **no URL** |
| `bios_required` | `{name, region, sha256?, sha1?, crc32?}` (e.g. `BS-X.bin`) |
| `core` | `{id: "snes9x", min_version?}` |
| `load_mode` | `placeholder`, `rom`, `rom_patched`, `bsx_rom`, `bsx_memory_pack`, `audio`, `document` |
| `patches[]`, `expected_result_sha256` | for lawful patches applied locally (hashes verified before and after) |
| `scheduling` | `slot`, `weight`, `min_repeat_hours`, `fallback_eligible`, `series {id, part}`, seasonal hints |
| `dialogue` | optional custom line, see [Protocol](Protocol) |

Hashes are computed over the ROM **after stripping a 512-byte copier header** (when `size % 1024 == 512`), so headered and headerless dumps match the same manifest.
The loader rejects duplicate hashes and series with non-contiguous parts.

Example (user-provided commercial game; the hash is a placeholder):
```json
{"protocol_version":1,"id":"example_game","title":"Example","category":"commercial_snes","duration_minutes":30,
 "region":"NTSC-J","revision":"1.0","license":"user-owned","provenance":"User's own cartridge dump",
 "files":[{"role":"rom","name":"Example (J).sfc","sha256":"<64 hex>","source":"user_provided"}]}
```

### `variants` and `bios` in `station.yml`
```yaml
variants:                       # at least one; `legacy: true` marks the one served at the unprefixed paths
  - {id: world, name: World, languages: [en], default: true}
  - {id: jp,    name: Japan, languages: [ja, en], legacy: true}
bios:                           # BS-X BIOS dumps recognised by hash; never a URL
  - {id: bsx_en_drm_free, name: "BS-X (En) (DRM-Free).bin", language: en, drm_free: true, size: 1048576, sha1: ..., sha256: ..., crc32: ...}
```
Manifests gain `languages: ["ja"]` (default), `["en"]`, `["en","ja"]` or `["any"]` (interludes). The importer reads the
No-Intro `(En)` / `(En,Ja)` tag. BIOS metadata comes from the RetroBIOS project (https://abdess.github.io/retrobios/).

### Translations and MSU-1 packs
`translation_of: <catalog id>` marks a manifest as the translation of another programme (`languages` must add one the
original lacks). `station/translations.yml` is the reviewable map the importer reads. An MSU-1 pack is one manifest whose
`files` are the ROM (`role: rom`, the programme's identity), the `.msu` data file (`role: data`) and the `.pcm` tracks
(`role: audio`); companions may be shared between packs. A client must put them next to the ROM under their own names
(Snes9x looks for `<rom name>-<track>.pcm`). `load_mode: rom` is a game that runs by itself; `bsx_rom` is BS data received
through the BS-X town.

## Events (`station/events/*.yml`)
```yaml
id: christmas_special
title: Christmas Special
start: "2026-12-24T18:00:00Z"
duration_minutes: 120
priority: 100          # higher wins; manual events beat automatic programming
slot: event_plaza
content: [bs_zelda_..., bs_...]     # manifest ids, aired in order
announcement: true
replay: false
override: false        # true = may be spliced into an already published week
```

## Seasonal rules (`station/seasonal.yml`)
Recurring rules expanded for the matching week every year (times UTC): `id`, `title`, `month_day: "MM-DD"`, `time`, `duration_minutes?`, `priority`, `slot`, and **one** of
`content` (explicit ordered list), `series` (all parts back to back) or `pool` + `count` (deterministic pick that changes every year); plus `announcement`, `replay`.

## Published state
`station/schedules/*.json` (immutable once published), `station/state/` (generator state). Never edit these by hand; use `override: true` events.
