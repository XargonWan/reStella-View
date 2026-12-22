# Become a broadcast scheduler

Help shape reStella View's programming! You do not need to be a developer. We welcome volunteers who enjoy Satellaview history, planning programmes, themed events and selecting suitable games for our community.

## 1. Plan your broadcast

Choose a title, date, start time, duration, building and ordered list of programmes from the [catalog](https://github.com/XargonWan/reStella-View/tree/main/station/catalog). Check the [live schedule](https://xargonwan.github.io/reStella-View/) for conflicts. World targets English-playable content and international audiences; Japan includes Japanese programmes. Use UTC for submissions (JST is UTC+9). Ordinary episodic programming uses one episode per week, Tuesday through Sunday; propose exceptions explicitly as special events.

Buildings: Broadcast Station (2), News Wall (1), Stadium (7), Game Factory (10), Game Museum (12), Event Plaza (15), and the ten more listed in [Town buildings](Town-buildings) (`slots` in `station/station.yml`). Use the building appropriate to the content.

## 2. Prototype with SatellaWave (optional)

Download [SatellaWave](https://github.com/LuigiBlood/sat_wave), the Windows BS-X broadcast editor. On Linux you may try Wine, but this is not a verified setup.

To start from an existing reStella broadcast, configure the launcher with your own local BIOS and ROM directories as described in the [README](https://github.com/XargonWan/reStella-View#quick-start), then run:

```sh
uv sync
uv run restella-launcher town --xml preview.xml --out build/town
```

Open preview.xml as a repository in SatellaWave. It is a snapshot of the current broadcast, not a weekly calendar. Inspect the welcome, town status, directory folders, file channels and reception windows. Edit the appropriate building, programme title, description and local file reference. Keep titles within 20 Shift-JIS bytes, descriptions within 254 bytes, and welcome text within 99 bytes. Use File > Export to generate local BSX channel files. Test locally with your own BS-X BIOS and Snes9x; do not overwrite your regular saves.

Next to preview.xml the launcher writes preview.xml.restella.json: a local sidecar that maps each file back to its schedule entry. It contains your local paths, so never share or commit it. After saving your edits in SatellaWave, turn them into event files:

```sh
uv run restella sw-import preview.xml           # preview: what changed, what it does to the published weeks
uv run restella sw-import preview.xml --apply   # type "apply" to write station/events/sw_*.yml
```

The preview writes nothing. It shows every field you changed, the override events it proposes (new or moved files, changed reception windows, a different file matched by its hash against the catalog), what would leave and enter the published weeks, and the edits that the schedule cannot carry (descriptions, folder text, NPC flags, shop items, welcome text, patches, scripts, removed files). Those are reported, never silently dropped, and nothing is written for them. A file whose hash is not in the catalog, or matches more than one entry, blocks `--apply`. Review the generated YAML like a hand-written event (section 3).

What SatellaWave keeps when it saves the file was checked by running SatellaWave's own load/save code headless (a real station snapshot came back byte-identical); the Windows GUI itself and reception in the BIOS of an imported edit are not verified. Patch channels and scripts are kept in the XML but not exported by reStella. Details: [SatellaWave interoperability](SatellaWave-interoperability), [SatellaWave gaps](SatellaWave-gaps). SatellaWave's binary exports are not the submission format.

## 3. Submit the actual event

Fork the repository and create one YAML file per event in station/events/. For example, station/events/actraiser_special.yml:

```yaml
id: actraiser_special
title: ActRaiser Special
start: "2027-01-16T10:00:00Z"
duration_minutes: 60
slot: event_plaza
priority: 50
content:
  - bs_actraiser
announcement: true
replay: true
override: false
```

This is an illustrative date, not an announced event. Use catalog IDs, not filenames. Multiple content IDs are aired in order, dividing the total duration equally (the final item receives any remainder). Use separate events for unequal durations. Higher priority wins conflicts within a building; equal-priority overlaps are errors. Set override to true only when explicitly requesting a change to an already published week. Replay requests are subject to available space. The event schema does not currently offer a per-variant selector; explain any World/Japan preference in your pull request.

## 4. Preview and validate

In your local fork, run:

```sh
uv sync
uv run pytest -q
uv run restella generate --week 2027-W02 --regenerate --refresh-fallback
uv run restella apply-overrides --week 2027-W02
uv run restella validate
uv run restella build --out build/site
python3 -m http.server -d build/site 8000
```

Open http://localhost:8000 and review both variants. Replace the example ISO week with your event's week. Regeneration is for local development; do not submit generated schedules or state files. Check for conflicts, missing translations and coverage errors. If validation fails, include the error in your proposal rather than bypassing it.

## 5. Join the team

Open a [pull request](https://github.com/XargonWan/reStella-View/pulls) with the event YAML, your editorial rationale, historical references if relevant, and any testing notes. If you prefer not to use Git, open an [issue](https://github.com/XargonWan/reStella-View/issues) with the same information. Maintainers review proposals before publication.

Never attach ROMs, BIOS files, Memory Packs, copyrighted audio, generated broadcast binaries or XML containing private local paths. Share metadata and hashes only, or explicitly authorised material under its applicable licence. See the [copyright policy](https://github.com/XargonWan/reStella-View/blob/main/docs/copyright.md).

You can also volunteer to curate regular programming, research historical schedules, review translations and design seasonal events. Tell us which role interests you!

## Event Plaza building
An event or seasonal rule can show a reconstructed Event Plaza building while it airs:

```yaml
plaza:
  id: restella_fest          # station/plazas/restella_fest.xml (original art only)
  sha256: "<sha256 of the file>"
  reconstructed: true
  credit: Who drew it
```
`restella validate` checks the hash and that it encodes like SatellaWave; see
[Event Plaza upstream plan](Event-Plaza-upstream-plan).
