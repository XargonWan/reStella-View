# BS-X town, slots (buildings), dialogue and SatellaWave

## Why launching a "BS" ROM said there was no content
A Satellaview ROM started directly is only a memory-pack image. The **BS-X BIOS** (the town) shows programs that arrive as
*broadcast data*, and with no data it has nothing to list. In the libretro Snes9x core that data is read from files named
`BSX<LCI>-<n>.bin` (checked in `bsx.c`, `S9xBSXSetStream1/2`) located in the **directory of the loaded content**
(`S9xGetDirectory(SAT_DIR)` falls through to `g_rom_dir` in `libretro.cpp`). The BIOS itself comes from the frontend system
directory (`BS-X.bin`).

## What reStella View generates
`restella-launcher town` builds the broadcast from the live schedule and *only from files you own* (status Ready):

| BS-X channel | Content |
|---|---|
| 1.1.0.4 Welcome message | `dialogue.welcome` (<= 99 Shift-JIS bytes) |
| 1.1.0.5 Town status | audio/radio setup, NPC flags (none by default) |
| 1.1.0.6 Directory | one **folder per slot** (a building: Broadcast Station, News Wall, ...) with greeting text, mugshot and up to 10 files |
| 1.3.x.y files | the BS programs on air now/next in that building, with title (<= 20 bytes), time window and a **description = the host's dialogue line** |
| 1.1.0.8 / 1.2.0.48 | time channels |
| BSX0124-0 | channel map |

Then it copies your `BS-X.bin` next to the files as content and starts the core, so the town lists the schedule.

## Buildings
Six buildings are broadcast (Broadcast Station, News Wall, Game Factory, Stadium, Game Museum, Event Plaza), chosen from the documented town and their roles; see [history.md](history.md) for sources and what is editorial.

## Slots, characters and dialogue in the schedule
* `station.yml` `slots` = parallel timelines = BS-X buildings (`building_id`, `mugshot` as in SatellaWave's lists). Entries never overlap
  *inside* a slot; different slots are on air together. Manifests choose a slot with `scheduling.slot`, events with `slot`.
* `characters` (Stella is the host) and `dialogue` templates (en/it/ja, no external AI). Each schedule entry carries `host` and `say`
  (template key); clients render the text with `dialogue.<say>[lang]` and `{title}` / `{event_title}`. A manifest may override the line with `dialogue.text`.

## SatellaWave interoperability
SatellaWave (<https://github.com/LuigiBlood/sat_wave>, MIT) is the reference BS-X server manager. The exporter here
(`launcher/restella_launcher/bsx_export.py`) is a port of its `ExportBSX` / `SaveChannelFile` for the subset above, and
`restella-launcher town --xml repo.xml` writes a **SatellaWave Repository XML v0.1** (same channels/folders/files, local file paths)
that SatellaWave can open, edit and export (`File > Export`). Not ported: shop items, include files, Event Plaza and script
expansions, patch channels. The XML is checked in tests against the loader rules of SatellaWave's source, but it has **not** been
opened in SatellaWave itself (a Windows WinForms tool).

## Verified, and not
Verified here on Linux with RetroArch + libretro Snes9x 1.63 and the user's own BS-X BIOS and ROMs: the BS-X title screen,
the welcome message from the generated broadcast, and the Broadcast Station building listing programs with their time windows and the
dialogue line ("Now on air: ...").
Not verified: downloading a program from the town and running it, Memory Pack writes, time-window behaviour across midnight/time zones
(the exporter uses local time and clips windows at midnight), the News Wall building, Windows/macOS.
