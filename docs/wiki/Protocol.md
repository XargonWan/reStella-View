# Protocol v1

The whole service is static JSON over HTTPS. Base URL of the official station:

```
https://xargonwan.github.io/reStella-View/api/v1/
```

All timestamps are UTC in the form `YYYY-MM-DDTHH:MM:SSZ` (no fractions, no offsets). Clients convert to local time for display only.
The machine-readable contract is in [`protocol/schemas/`](https://github.com/XargonWan/reStella-View/tree/main/protocol/schemas) (JSON Schema draft 2020-12); the same schemas are served under `api/v1/schemas/`.

## Resources
| Resource | Path | Notes |
|---|---|---|
| Station config | `station.json` | name, characters, dialogue templates, slots (buildings), dayparts |
| Catalog | `catalog.json` | `{ "items": [ manifest, ... ] }` |
| Accepted files | `accepted-files.json` | every hash the station can use (also rendered on the website) |
| Schedule index | `schedules/index.json` | `{ "protocol_version": 1, "weeks": ["2026-W51", ...], "fallback": "fallback.json" }` |
| Weekly schedule | `schedules/<YYYY-Www>.json` | ISO 8601 week, e.g. `2026-W51` (Monday 00:00 UTC to next Monday) |
| Fallback | `schedules/fallback.json` | `kind: "fallback"`, `loop: true`, 7 days, repeated forever |

Only weeks that are close enough to start are published (`publish_lead_days`, default 3): the index never lists the far future.

## Schedule file
```json
{
  "protocol_version": 1, "station_id": "restella", "kind": "weekly", "week": "2026-W51",
  "slots": ["broadcast_station", "news_wall", "game_factory", "stadium", "game_museum", "event_plaza"],
  "start": "2026-12-14T00:00:00Z", "end": "2026-12-21T00:00:00Z",
  "seed": "<sha256>", "catalog_version": "<hash>", "config_hash": "<hash>", "revision": 1,
  "overrides": [],
  "entries": [
    { "id": "20261214T0000-broadcast_station-bs_kikikai_kai_nazo_no_kuro_manteau",
      "start": "2026-12-14T00:00:00Z", "end": "2026-12-14T00:20:00Z",
      "slot": "broadcast_station", "content_id": "bs_kikikai_kai_nazo_no_kuro_manteau",
      "title": "Kikikai-kai - Nazo no Kuro Manteau", "category": "satellaview_original",
      "source": "auto", "say": "program_start", "host": "stella" }
  ]
}
```
Entry fields: `id`, `start`, `end`, `content_id`, `title`, `category`, `source` are required.
`source` is one of `auto`, `event`, `replay` (with `replay_of`), `premiere`, `series` (with `series: {id, part, parts}`), `filler` (may be `truncated`).
Optional: `slot`, `host`, `say`, `event_id`, `event_title`, `announcement`, `daypart`.
Entries of different slots overlap in time (they are different buildings on air together); entries of one slot never overlap.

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

## Client rules (normative)
1. Fetch `schedules/index.json`. Treat an unknown `protocol_version` as unsupported. Ignore unknown *optional* fields.
2. Fetch the schedule of the current ISO week (by UTC) and the next one; cache every response for offline use (write atomically).
3. The current programme of a slot is the entry with `start <= now < end` on the UTC clock.
4. If no cached or fetched schedule covers `now`, use the fallback: `offset = (now - fallback.start) mod 7 days`; shift all entries to the current loop.
5. A schedule with a higher `revision` replaces the cached one (only explicit overrides change published weeks).
6. Manifests are data. Never execute anything from a manifest. Verify every download against its SHA-256. Files with `source: user_provided` have no URL and must be matched locally by hash.
7. Never send information about the user's files (names, paths, hashes) to any server.
8. Use HTTPS only (plain HTTP is acceptable for `localhost` development). Apply timeouts and a small retry with backoff; cap response sizes.

## Dialogue
`station.json` has `characters` (`id`, `name`, `mugshot`) and `dialogue`: `{ "<key>": { "en": "...", "it": "...", "ja": "..." } }`.
A schedule entry carries `host` (character id) and `say` (a dialogue key). Render `dialogue[say][lang]`, falling back to `en`, replacing `{title}`, `{event_title}`, and for series entries `{part}` / `{parts}`.
A manifest may define its own `dialogue: { character, text: { en: ... } }`, which wins over the template.

## Reference implementation
[`docs/examples/minimal_client.py`](https://github.com/XargonWan/reStella-View/blob/main/docs/examples/minimal_client.py) is a ~130 line stdlib client implementing all of the above. See [Build your own client](Build-your-own-client).

## Event Plaza buildings
`plaza/index.json` lists reconstructed Event Plaza buildings with their on-air windows; `plaza/<id>.xml` is the
building (a SatellaWave `<eventplaza>` element). Verify the SHA-256, export it only inside its window. Full rules,
evidence and the porting list: [Event Plaza upstream plan](Event-Plaza-upstream-plan).

## Changelog
- **2026-12 - Event Plaza.** New optional `plaza/index.json`, `plaza/<id>.xml` and a `plaza` reference
  (`{id, sha256, reconstructed: true, credit}`) on events and seasonal rules. `protocol_version` stays 1 (additive,
  optional). Downstream: the Go client and the launcher implement it; **RetroXR must port** the encoder
  (goldens in `client/internal/bsx/testdata/plaza/`), the hash-checked fetch and the window rule.
