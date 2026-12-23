# Scheduler

`scheduler/` (Python 3.11+, `uv`) turns the station data into static JSON. Commands (`uv run restella <cmd>`):

| Command | Does |
|---|---|
| `validate` | checks station config, manifests (schema + references + duplicate hashes + series continuity), events, seasonal rules and every published schedule (no overlap inside a slot, known content ids) |
| `generate [--week ID]` | generates the current week and the upcoming ones that are due; **never rewrites a published week** |
| `apply-overrides [--week ID]` | splices explicit `override: true` events into published weeks and bumps their `revision` |
| `build --out DIR` | writes the website and the API under `DIR/api/v1/` (refuses to wipe a directory that is not a previous build) |

## Determinism
`seed = sha256(week | catalog_version | config_hash)`; each slot derives its own RNG from the seed. The same inputs always produce the same schedule, so a regenerated week is byte-identical.
`catalog_version` and `config_hash` are hashes of the catalog and station config and are written into every schedule.

## Publishing late, every week
The workflow `schedule.yml` runs on Saturday and Sunday (03:17 UTC). A week is generated only when it starts within `publish_lead_days` (3) days. Nobody can see the programme more than a few days ahead.
Published weeks are immutable. The only way to change one is an event with `override: true`, which leaves the other entries untouched except where it must cut into them.

## How a slot is filled (in this order)
1. **Events** (`station/events/`, seasonal rules expanded): highest `priority` wins on conflict.
2. **Premieres** (new catalog items), then **replays** of earlier programmes at `replay_offsets_hours`.
3. **Series blocks**: parts of a multi-part series (`scheduling.series`) always air in order and back to back as one block; a series runs `ceil(N/2)` parts per week for two weeks, then rests, so the story continues the next week.
4. **Weighted filler**: candidates for the slot, honouring `weight`, `min_repeat_hours` (default 2 h; data broadcasts were a carousel), same-category penalty, seasons and anniversaries, and the daypart.
5. The station interlude (`filler_content`) when nothing fits; filler may be `truncated` to end exactly at a boundary.

## Slots and dayparts
* A **slot** is a BS-X building (`building_id` and `mugshot` follow SatellaWave's lists). Slots run in parallel; entries never overlap inside one slot.
* **Dayparts** are UTC windows modelled on the original layout (see [history](https://github.com/XargonWan/reStella-View/blob/main/docs/history.md)):
  a radio hour, two SoundLink encore windows (`rebroadcast: true`, same `group`) and the live SoundLink hour (`soundlink`, 09:00-10:00 UTC = 18-19 JST).
  `exclusive: true` windows air only content bound to them plus interludes; SoundLink content never airs outside its windows.
* Pacing: games and data are 20-minute units, magazines 10 minutes (the 1995 "20 + 10" half-hour).

## Fallback
`fallback.json` is a looping 7-day schedule built from items marked `fallback_eligible`, so clients keep working if the pipeline ever fails.

## Tests
`uv run pytest -q` uses fixed fixtures in `scheduler/tests/fixtures/station` (not the real catalog) so tests do not depend on the content.

## Variants (World and Japan)
The generator builds **one** complete timeline (the `jp` variant, original language). Every other variant is that
timeline *localised* (`scheduler/restella_scheduler/variants.py`):

- A programme the variant can play stays. One it cannot (a Japanese-only game in `world`) is replaced, entry by entry, by
  a block of a playable programme; same slot, same start and end.
- The replacement is drawn by an RNG seeded with `seed | variant | slot` from the pool minus the programmes the slot aired
  most recently (half the pool, at least one). It varies from slot to slot and day to day, never repeats back to back
  unless the pool has one title, and is identical on every run.
- A published base week is **never rewritten**: `generate` derives missing variant files from it. `validate` re-derives
  every variant file and fails when it differs (a hand edit or a changed catalog without republishing).
- A programme with a **translation** (`translation_of` in the translation's manifest) is replaced by it, not by a random
  block: same slot, times, series part and daypart; `localized_from` names the original. Translations are kept out of the
  base timeline (`scheduling.auto: false`): they exist to be aired by World. If a week is already published and the
  catalog later gains translations, `generate` re-derives the variant files of weeks that are not over, with `revision + 1`
  (clients take the higher revision); a finished week is left as published.
- A programme with no translation gets a block from the English pool: the catalog items with `languages` containing `en`
  (native English content and translations alike). Importing the user's fan-translation set (`scripts/import_translations.py`) took it from 4 to 26 programmes.
- Overrides are spliced into the base week; every other variant is then re-derived from that spliced base week. In
  World the override is cut into the finished rotation (it is not a fixed event of the rotation, and its pool blocks
  use their own RNG stream), so an override changes only its own window and building in every variant.

- **Magazine repeat cap (World only)**: in the World rotation a `magazine` item may air again in its slot only 8 h
  after its last airing (`WORLD_MAGAZINE_GAP` in `generator.py`, so at most three times a day). Unlike
  `min_repeat_hours` this is never relaxed: when every magazine of the slot is held, the slot airs the station filler
  until the first one is released, so the building is empty and shows its `idle` text (News Wall: the news stand).
  Events, replays and overrides keep their editorial times. Japan keeps the relaxed repeat. Changing this re-derives
  the World weeks that are not over (revision + 1); finished weeks stay as published.
- **Small-pool rule (World only)**: a building whose World rotation has fewer than `WORLD_SMALL_POOL` (8) titles
  (interludes and series parts not counted) would loop them every 10-20 minutes all week (2026-W52 before the rule:
  Calculator Building 1008 entries of one title, Police Box and Bagpotamia Temple 504 entries of two). There every
  programme airs for at least `WORLD_MIN_PROGRAMME` (60 min; the BS-X download window is longer, the game is the
  same) and obeys the magazine gap above (8 h between airings of a title in its building, so at most three a day);
  the rest of the day is station filler and the building shows its `idle` text. Deterministic (same seed, same file);
  buildings with 8+ titles and Japan keep native lengths. More English content in a building lifts it out of the rule
  with no code change.

Files: `station/schedules/jp/` (base) and `station/schedules/world/` (derived).
