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
* **Buildings** = `slots`: `building_id` and `mugshot` are SatellaWave's indices (1 News Wall, 2 Broadcast Station, 7 Stadium, 10 Game Factory, 12 Game Museum, 15 Event Plaza; mugshots 0-16, 16 = BS-X logo). Add or change a slot there and give manifests `scheduling.slot`.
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
| SatellaWave feature | reStella status |
|---|---|
| Message channel | exported and verified in the town |
| Town status: APU, radio, NPC flags, fountain, season | Python exporter writes all of them; the Go client writes APU and radio only (NPC flags, fountain and season stay empty); none is configurable from `station.yml` yet |
| Directory, folders (building id, mugshot, message, purpose, type) | exported and verified (building listing with time windows and dialogue) |
| Download files with autostart, destination, time window | exported and verified up to the listing |
| Shop folders / items (usage, price, one-use) | **not supported** |
| Include files per file | **not supported** (the entry is written with no includes) |
| Patch channels (`patchType`, `fileType`, `filePath`) | **not supported** |
| Generic data channels | **not supported** |
| Event Plaza (palette, map, animations, tiles, tileset, collisions, doors) and Event Plaza scripts | **not supported** |
| Loading an arbitrary SatellaWave repository XML and exporting it | **not supported** (only the XML we generate) |
| Reading back an XML edited in SatellaWave into the schedule | **not supported** |

## Not verified
* The generated XML has **not** been opened in SatellaWave itself.
* Downloading a programme from the town and running it, Memory Pack writes, time zones (windows crossing midnight keep their real end time, verified in the BIOS list: see Midnight-reception-window), the News Wall building, Windows/macOS.
* Verified on Linux with RetroArch + libretro Snes9x 1.63 and the maintainer's own BS-X BIOS and ROMs: the title screen, the welcome message from the generated broadcast, and the Broadcast Station building listing programmes with their time windows and dialogue.

## Goal
The project goal is that the BS-X part of the service is fully editable in SatellaWave and supports everything SatellaWave supports. The matrix above is the gap list; closing it means porting SatellaWave's repository loader/saver and the rest of `ExportBSX` and making a SatellaWave repository a first-class input of the pipeline. It is not done.
