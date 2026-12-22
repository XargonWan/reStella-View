# SatellaWave and the BS-X town

[SatellaWave](https://github.com/LuigiBlood/sat_wave) (LuigiBlood, MIT) is the reference tool to author and export BS-X broadcast data. reStella View uses the same file format, so the schedule can be shown by the original BS-X town.

## Why this exists
A Satellaview ROM started directly is only a memory-pack image: the **BS-X BIOS** (the town) lists programmes that arrive as *broadcast data* and has nothing to show without it.
In the libretro Snes9x core that data is read from files named `BSX<LCI>-<n>.bin` in the **directory of the loaded content** (`S9xBSXSetStream1/2` in `bsx.c`; `S9xGetDirectory(SAT_DIR)` falls through to the ROM directory in `libretro.cpp`).
The BIOS (`BS-X.bin`, 1 MiB, header `Satellaview BS-X` at 0x7FC0) comes from the frontend's system directory. Booting the BIOS as the *content* next to generated `BSX*.bin` files enters the town with the schedule.

## What reStella generates
`restella-launcher town` and the client's **Enter the BS-X town** build, from the live schedule and **only from files you own** (status Ready):

| BS-X channel | Content |
|---|---|
| 1.1.0.4 Welcome message | `dialogue.welcome` (<= 99 Shift-JIS bytes) |
| 1.1.0.5 Town status | APU/radio setup, NPC flags (none by default), fountain, season |
| 1.1.0.6 Directory | one **folder per slot** (a building) with greeting, mugshot and up to 10 files |
| 1.3.x.y files | programmes on air now/next in that building: title (<= 20 bytes), time window, and as description the host's dialogue line |
| 1.1.0.8 / 1.2.0.48 | time channels |
| `BSX0124-0` | channel map |

Limits enforced (same as SatellaWave): 10 files per folder, directory <= 0x4000 bytes, Town Status <= 256 bytes, per-destination size limits for downloadable files (0x80000 or 0x100000 bytes depending on the destination), channel map <= 1485 bytes.
Files are split into 32 KiB fragments with the BS-X channel-file header; titles and texts are converted to Shift-JIS with CR newlines. LCI numbers follow SatellaWave's `GetNextLCI()` sequence (0x124 is reserved for the channel map).

The Python exporter (`launcher/restella_launcher/bsx_export.py`) is a port of SatellaWave's `ExportBSX` / `SaveChannelFile` for the subset above; the Go client (`client/internal/bsx`) is a second implementation checked **byte for byte against the Python one** with golden hashes (`client/internal/bsx/testdata/golden.json`).

## Configuring the broadcast
All of it comes from `station/station.yml`:
* **Buildings** = `slots`: `building_id` and `mugshot` are SatellaWave's indices (e.g. 1 News Wall, 2 Broadcast Station, 7 Stadium, 10 Game Factory, 12 Game Museum, 15 Event Plaza, plus the ten buildings in [Town buildings](Town-buildings); mugshots 0-16, 16 = BS-X logo). Add or change a slot there and give manifests `scheduling.slot`.
* **Greeting** per slot and language (`greeting.en/it/ja`, <= 254 Shift-JIS bytes) is the folder message shown in the building.
* **Host and dialogue**: `characters`, `dialogue` templates; each entry's description in the building is the rendered `say` line.
* **Welcome message**: `dialogue.welcome`.
* **Language of the town**: `--lang ja|en|it` (launcher) or `lang` in the client config. Japanese text is rendered by the BS-X BIOS itself.

## Round trip with SatellaWave (editing by hand)
```sh
python3 restella-launcher.pyz town --xml repo.xml --lang ja     # writes a SatellaWave repository XML + the BSX*.bin files
```
1. Open `repo.xml` in SatellaWave (Windows; `File > Open`), edit channels, folders, files, times, text.
2. `File > Export` to a folder: you get `BSX*-*.bin`.
3. Load the BS-X BIOS as content from that same folder in Snes9x (BIOS also in the system directory as `BS-X.bin`).

The XML written is *SatellaWave Repository XML v0.1* (`<bsx version="0.1">` with `<channel>` elements of type message, town, directory with `<folder>` / `<file>` children), generated according to SatellaWave's own `SaveBSXRepository` and checked in tests against the rules of its `LoadBSXRepository`.

## Support matrix (honest)
The cross-feature summary is on [Status](Status); this table covers SatellaWave features only.

| SatellaWave feature | reStella status |
|---|---|
| Message channel | exported and verified in the town |
| Town status: APU, radio, NPC flags, fountain, season | both exporters write them; NPC flags come from the schedule's town roster (residents verified in the real BIOS, see [Original town story](Original-town-story)) |
| Directory, folders (building id, mugshot, message, purpose, type) | exported and verified in the real BIOS (listing, windows, folder texts on the Transfer Device map) |
| Download files with autostart, destination, time window | exported; native programmes downloaded and run by hand in the town |
| Shop folders / items (usage, price, one-use) | read, written and exported by the Python exporter (goldens); the Go exporter does not yet list shop items in the channel map ([gaps](SatellaWave-gaps)) |
| Include files per file | exported (Python and Go, goldens) |
| Patch channels and script expansions | parsed, validated and written back byte for byte, **not exported** |
| Event Plaza (palette, map, animations, tiles, tileset, collisions, doors) | exported byte-identical to SatellaWave (goldens) and verified in probe; scripts are kept, not run |
| Loading an arbitrary SatellaWave repository XML and saving it | supported: load + save byte-identical to SatellaWave's own `SaveBSXRepository` ([interoperability](SatellaWave-interoperability)) |
| Reading back an XML edited in SatellaWave into the schedule | `restella sw-import` (preview, `--apply` writes override events); snapshot-only fields are reported, not imported |

## Not verified
* The SatellaWave Windows GUI itself: only its load/save/export code ran, headless (`tools/sw-harness`).
* BIOS reception of a schedule imported from an edited XML.
* A clean download-close-reopen cycle of the Memory Pack, Windows/macOS hosts.

## Goal
The goal is that the BS-X part of the service is fully editable in SatellaWave and supports everything SatellaWave
supports. It is not fully met: patch channels and scripts are not exported, the Go exporter lacks shop items in the
channel map, and snapshot-only edits have no field in the schedule ([SatellaWave gaps](SatellaWave-gaps)).
