# SatellaWave interoperability

SatellaWave is a supported editorial workflow, not merely a preview tool. Automation must remain optional.
Upstream tested: LuigiBlood/sat_wave at 52910801677b4c9a370989187adf763df2a4b8cf (submodule `tools/satellawave`),
driven headless by `tools/sw-harness` (the real `Program.cs`/`ChannelClass.cs` compiled against WinForms stubs).
The Windows GUI itself was not run.

SatellaWave XML is a broadcast snapshot, not a weekly calendar. The reStella sidecar (`<xml>.restella.json`, written
next to the XML, local only) carries what the snapshot cannot: variant, export instant and UTC offset, and for each
download file (by LCI) its catalog id, SHA-256, building and UTC window. It is not an upstream extension. Recurrence is
never inferred from a snapshot.

## Workflow for a human scheduler

```sh
uv run restella-launcher town --xml snap.xml --out build/town   # snapshot of what is on air now
#   -> snap.xml (SatellaWave repository) + snap.xml.restella.json (local sidecar, private paths: never share it)
# open snap.xml in SatellaWave, edit, File > Save
uv run restella sw-import snap.xml             # preview only: validation, field diff, schedule diff; writes nothing
uv run restella sw-import snap.xml --apply     # asks you to type "apply", then writes station/events/sw_*.yml
uv run restella validate && uv run restella apply-overrides
```

`sw-import` never writes without `--apply` and a typed confirmation (`--yes` skips the prompt for scripts that have
already shown the preview; with no terminal and no `--yes` it refuses). It never overwrites an existing event file,
never executes a patch or script, and reads a referenced file only to hash it. Local paths are printed as
`<local:name>`, and a write is refused if any local path would reach station data. Nothing is published by the
import: the events go through review, `validate` and `apply-overrides` like any other submission.

What it maps to the schedule (as `override: true` events, priority 60):

| Edit in SatellaWave | Result |
| --- | --- |
| new download file in a building folder | event for the catalog entry whose SHA-256 matches the file (ZIP members decompressed, copier header stripped, as the scanner does) |
| changed file path | same, by hash; an unknown or ambiguous hash blocks `--apply` |
| changed reception window (month/day/start/end) | event at that time; local time converted with the UTC offset in the sidecar, year = the one closest to the export |
| file moved to another building folder | event in the new building; the old entry stays (events add or replace, they cannot delete) |
| file name | the event title |
| anything else (descriptions, autostart, At home, streamed, destination, LCI/broadcast numbers, folder text, mugshots, NPC flags, shop items, welcome text, town status, Event Plaza, patches, scripts) | listed as "snapshot-only": reported, nothing written |
| removed file | reported: an event cannot delete a published entry |

The preview runs the real `splice_overrides` (and the World localisation, as `apply-overrides` does) on every
published week and lists the entries that go out and come in, so conflicts show before anything is written.

## Repository model

`restella_launcher.satellawave`:

- `parse_repository(xml)` keeps the complete XML tree: message, town, directory folders, download files with include
  files, shop items (with their broadcast/LCI/autostart/destination), Event Plaza, script expansions, patch channels,
  time channels, and anything unknown. DTDs and entities are rejected. It validates with SatellaWave's own load rules
  plus the ranges its `Convert.ToByte/ToUInt16` calls enforce: broadcast octets 0..255, LCI four hex digits, unique,
  not 0124 (the channel map), timeout 0..65535, file/item id 0..255, price 12 digits, autostart/destination 0..3,
  month 1..12, day 1..31, HH:MM times, apu/radio 0..3, fountain 0..12, season 0..4, 64 NPC flags, folder purpose/type
  0..1, folder id and mugshot 0..255, patchType 0/1 (1 needs fileType 1 + filePath), base64/hex Event Plaza fields.
  Warnings (accepted): duplicate broadcast numbers, program number 0 (never listed by the BIOS), names over
  20 Shift-JIS bytes.
- Every element or attribute SatellaWave would ignore or drop (unknown attributes, unknown channel bodies, unknown
  directory entries, comments) is reported as `unsupported` and kept in our files.
- `write_repository` writes exactly what SatellaWave's `SaveBSXRepository` writes (byte for byte; SatellaWave adds a
  BOM and no final newline, `upstream_bytes=True` reproduces that too). `to_xml` for the reStella town matches as
  well: a real station snapshot loaded and saved by SatellaWave came back identical.
- `to_channels` gives the native subset to `bsx_export`; patch and script channels make it fail and name them
  (preserved, not exported). `redact_paths`/`local_paths` strip paths for anything shared.

## Fixtures and tests

`tools/sw-harness/make_fixtures.py` writes `tests/fixtures/satellawave/{full,native}` from synthetic content (no ROM,
no BIOS): `repo.xml` (input), `saved.xml` (SatellaWave's load + save) and, for `native`, SatellaWave's export as
`BSX*.bin.golden`. `tests/test_satellawave_interop.py` checks the byte-exact save, every structure kept, the
include-file save quirk, range/id validation, unsupported-field reporting, redaction, and that the Python exporter
reproduces every golden byte for byte (directory with shop items, include file, Event Plaza, town, message, channel
map, a two-part file). `tests/test_sw_import.py` covers preview, refusal without approval, the typed confirmation,
hash resolution, unknown hashes, removed files and invalid XML on a copy of the test station.

## Still open

See [SatellaWave gaps](SatellaWave-gaps): patch and script channels are preserved but not exported; recurring rules
cannot come from one snapshot; snapshot-only edits have no schedule field; the Go exporter has not picked up the
shop-item channel-map entries; the GUI round trip and BIOS reception of imported edits are unverified.
