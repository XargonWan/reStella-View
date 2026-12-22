# Native reception acceptance (handoff 5.6)

Acceptance run of native BS-X reception in the **real BS-X BIOS**, scripted with `client/cmd/probe` and
`client/cmd/liveswap` (December 2026). Nothing here was played by hand.

Setup for every run: RetroXR snes9x core v0.22.1 (`~/.local/share/restella-view/cores`, window title `1.63 dd3c80a`),
the user's BS-X BIOS, the local Satellaview set (203 zips), station data built from `origin/main`
(`restella build --out build/site`, World variant), `RESTELLA_DATA_DIR` in a scratch folder. `-at` is UTC; the BIOS
lists local times (CET, UTC+1). Every session starts from a **disposable** SRAM + Memory Pack made once by the probe
(name entry finished, `-keep`), copied in with `-srm/-pack`.

## Results

| # | Check | Result |
| --- | --- | --- |
| 1 | Two buildings offer different native games at once, listed separately | **pass** |
| 2 | Reception and launch | **pass** (Dr. Mario from the Police Box, Super Volley II from the Stadium); one title fails, see below |
| 3a | A broadcast whose window is over is no longer offered (cold boot across the boundary) | **pass** |
| 3b | Same across the boundary without a reset (live update, walk out of the home and back in) | **pass** |
| 4 | Client restart keeps pack + SRAM; the received game still launches when it is no longer on air | **pass** |
| 5 | A scheduled title with no local ROM is not exported and causes no crash | **pass** |

### 1. Several buildings at once

`-at 2026-12-22T10:05`: the probe's export list (one line per exported file) shows seven buildings, each with its own
native game, all `athome=true`: Game Factory *Tamori no Picross (8-13)*, Stadium *Super Volley II*, Game Museum
*Cu-On-Pa SFC*, Bagpotamia Temple *Wario no Mori*, Police Box *Dr. Mario*, Calculator Building *Undake 30 Same Game*
(11:00-11:10), Girls School *Kid Klown no Crazy Chase*. The home menu *Receive Program* list in the BIOS shows all
seven as separate rows (`11:00~11:20`, Undake `11:00~11:10`), scrolled to the end.

### 2. Reception and launch

Home menu -> *Receive Program* -> entry -> A: the BIOS warns "This program will overwrite the contents of this Memory
Pack" (1 MiB files go to destination 2, `bsx.Destination`), shows "[Dr. Mario 11:00~11:20] is TRANSMITTING", then
"transmission is complete". *Load Stored Data* lists "Dr.マリオBS 12/22"; A -> "Now loading program..." -> Dr. Mario
title screen -> 1P game running. Same flow for the Stadium's *Super Volley II* ("スーパーバレーII 12/22" -> Video System
logo -> title screen).

Not passing: *Tamori no Picross (8-13)* (Game Factory) is received ("transmission is complete", stored as
"タモリのピクロス 8/13 12/22") but *Load Stored Data* stops at **Error 09** "could not be loaded, and was erased",
in the same session. The two other titles in the same flow work, so this looks title-specific (the local file is a
1 MiB combined dump, `Tamori no Picross (8-13) + Bakushow Mondai no Houkago Ousama - Kayoubi`); not investigated
further. A rerun with `~/gits/snes9x` (branch `fix/bsx-memory-pack`) was inconclusive (the scripted keys left the home).

**Cause and fix.** The local file is a dump of a whole Memory Pack holding two programmes in the blocks the BIOS had
allocated: the Picross header (HiROM, 0xFFC0) lists blocks `0x87` = 0, 1, 2, 7 at 0x7FD0 (0xFFD0), Bakushow sits in
blocks 3-6 (`0x78`). The exporters, like SatellaWave (`Program.cs`: seek to the header's 64 KiB bank, read
`0x20000 * BitCount`), read 512 KiB linearly and sent Bakushow's block 3 as Picross's fourth block; the BIOS stored it
and refused it at launch. Reassembling blocks 0, 1, 2, 7 gives the standalone `(8-13) [b]` dump except 18 bytes
(save area and header). Both exporters now gather a non-contiguous bitmap's blocks in pack order
(`bsx.programBlocks` / `bsx_export.program_blocks`, parity test with a shared SHA-256); contiguous bitmaps and
extracted files whose bitmap still names their old position (`0xF0` on a 512 KiB file) keep the linear read.
SatellaWave's export of the same file (`tools/sw-harness`) is byte-identical to the old one, so here we deliberately
differ from it. Real BIOS, same keys (`rx.sh`, `-at 2026-12-22T10:05`, disposable SRAM/pack): old exporter Error 09,
new exporter -> Picross's own backup-RAM prompt ("タモリのピクロスでは、バックアップRAMをすべて使用します").

Other local dumps with a non-contiguous bitmap (header scan of 203 zips: 154 contiguous, 38 with a non-simple bitmap,
7 without a header): *Gekkan Coin Toss - Deck 1* (`0x21`), *Waiwai Check - 3-7 Gou* (`0xC3`), *Waiwai Check 3-21
Saihousou + Yuki no Waiwai Kids 3-16 Ban* (`0x47`). Real BIOS, same keys, each programme first in the home list:
Waiwai Check 3-21 runs (title screen). Gekkan Coin Toss gives Error 09 with the gathered blocks 0+5 AND with the old
linear blocks 0-1; its whole 1 MiB file runs (title screen), so its bitmap is stale and its manifest carries
`program_blocks: 255`. Waiwai Check 3-7 gives Error 09 with every layout tried (gathered 0,1,6,7, linear 0-3, blocks
0,1,4,5, the whole file); the dump looks like a 512 KiB pack mirrored twice and stays unresolved.

The second programme of a combined dump now airs on its own: manifest `files[].program_header` = byte offset of its
BS header, and the resolver hands out that programme's blocks as a file of its own (spec and tests:
[RetroXR porting](RetroXR-porting) section 13). Real BIOS: *Bakushow Mondai no Houkago Ousama - Kayoubi* (Picross
8-13 dump, header 0x67FB0, bitmap 0x78) and *Yuki no Waiwai Kids 3-16 Ban* (Waiwai Check 3-21 dump, header 0x67FB0,
bitmap 0xB8) are received and run (in-game menu / title screen). The Waiwai 3-7 dump's second header (*Waiwai Check
3/14*, 0x27FB0, bitmap 0x3C) lies in a block its own bitmap does not name: refused by the resolver, no manifest.

### 3. Expired broadcasts leave, new ones appear

Boundary 10:20 UTC (11:20 CET). Export at `10:19`: Picross, Super Volley II, Cu-On-Pa, Wario, Dr. Mario, Undake
(11:10-11:20), Kid Klown. Export at `10:21`: Shanghai - Banri no Choujou, Kirby no Omochabako, Panel de Pon - Event,
Yoshi no Panepon, Undake (11:20-11:30). Nothing of the first window is exported after its end.

- **Cold boot** at `10:21`: the BIOS list starts "Shanghai - Banri no 11:20~11:40, Kirby no Omochabako, Panel de Pon -
  Event, Yoshi no Panepon"; no Picross / Dr. Mario.
- **Live update** (`liveswap -at1 ...T10:19 -at2 ...T10:21`, `livetown.Swap` at frame 4400 while the list is open,
  revision 1 -> 2): the player leaves the list and the home, walks out (`DOWN`) and back in (`UP`), opens *Receive
  Program* again: the list is the 10:21 one (Shanghai first). Control run, same keys, no swap (`-swap -1`): the list
  stays the 10:19 one (Picross first). Keys (after the home-list recipe): `4500:B/10,4800:B/10,5400:DOWN/20,
  5700:UP/40`, A every 60 frames 5760-6300, `6600:B/10,6900:DOWN/10,7000:DOWN/10,7100:A/10`, shot at 7600.

### 4. Restart keeps pack and SRAM

The session of check 2 kept its SRAM and Memory Pack (`-keep`). A new session (new core instance, new town export
at `-at 2026-12-22T11:05`, when Dr. Mario is **not** on air: Arkanoid, BS F-Zero, Super Ninja-kun, Panel de Pon,
Yoshi no Panepon, Undake) booted from those files: no name prompt, *Load Stored Data* -> Dr. Mario loads and a game
starts (title screen, level select, falling capsules, game over). This uses the same `libretro.LoadBSX` path as the
client; the client's own save folder was not used.

### 5. Missing local asset

Same time as check 1 with a ROM folder lacking `Dr. Mario (Japan) (BS).zip` (symlinks to the other 202 zips): the
export has six files and **no Police Box file**; the run exits 0; the BIOS list shows Picross, Super Volley II,
Cu-On-Pa, Wario, Undake, Kid Klown and no Dr. Mario.

## Directory revision wraparound (255 -> 0)

Where the byte comes from: `town.PrepareBroadcastWith` writes `previous + 1` (byte arithmetic, 255 -> 0) into
`cache/town-revision`; `livetown.Swap` does the same and skips only the revision the running folder already holds.
The byte goes into the directory header and the town status (`bsx.Export`) and into each Extended Broadcast marker.

Real-BIOS runs (`liveswap`, new `-rev1` flag; list open, swap, walk out and back in, list again):

| Town A revision | Town B revision | Swap | List after re-entry |
| --- | --- | --- | --- |
| 255 | 0 (computed by `livetown.Swap`) | client path | **new** (Shanghai) |
| 255 | 0 | `-raw` renames | **new** |
| 5 | 3 (lower) | `-raw` | **new** |
| 0 | 1 | `-raw` | **new** |
| 1 | 1 (same, earlier run in Live-broadcast-updates) | `-raw` | old |

Findings:

- The BIOS takes a directory whose revision **differs** from the one it holds; order does not matter, so 255 -> 0 and
  even a lower number are accepted. Revision 0 at boot is listed normally. The only value that must never be sent
  for a changed list is the held one, which `livetown.Swap` already avoids (`TestSwapNeverReusesTheHeldRevision`;
  new `TestSwapWrapsTheRevisionFrom255To0`).
- The BIOS does not keep the revision across a restart: checks 3a/4 booted SRAM saved under revision 1 with a new
  revision-1 directory and listed the new programmes.
- Extended Broadcast: `town.Selection` needs the marker's revision to equal the current one **and** its token to be
  a marker of the current generation. After a wrap, a marker stored in the pack 256 generations ago can pass the
  revision test, but the token (content id + airing start) must also be on offer now, so it can only select the same
  airing that the directory lists anyway. No wrong launch is possible.

Proposed change: **none required**. Optional hardening for the owner of `town.go`/`marker.go`, only if a stricter
marker check is ever wanted: put a 16-bit generation counter in the reserved marker byte
(`bsx.MarkerSignature` byte 14) instead of widening the BIOS revision, which is one byte in the format.

## Reproduce

```sh
probe -core <core> -system <dir with BS-X.bin> -roms <local-content> -base build/site/api/v1 -at 2026-12-22T10:05 \
  -srm save/probe.srm -pack save/probe.bs -keys @keys.txt -shots 4200 -frames 4300
```

- Save once: A every 120 frames to 1080, `1200:UP,1260:LEFT,1320:A`, A every 120 frames 1500-4500, `-keep save`.
- Home list from that save: A every 120 to 1900, `UP` at 2000/2100/2200/2300, A every 60 frames 2360-2900,
  `3200:B/10,3500:DOWN/10,3600:DOWN/10,3700:A/10`; list at ~4200 (`DOWN` x N scrolls).
- Receive and run: then A every 300 frames from 4400 (`DOWN` before it picks a row); the game runs at ~9000.
- Load stored data after a restart: home recipe up to `3200:B/10`, then `3700:A,4000:A,4300:A,4600:A`.
