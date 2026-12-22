# Native BS-X economy research: shops and items

This page covers the BS-X town shops and items. How players earned the
currency is covered in [GIGA earning feasibility](GIGA-earning-feasibility).

Labels used on this page:

- **Verified**: checked in this repository (source code, ROM bytes, a real run). The check is named.
- **Sourced**: stated by an external source, not checked here.
- **Unknown**: no source and no check.
- **Custom**: a reStella extension that did not exist in the original service.

The in-town currency is called ギガ ("GIGA", shown as `G`) (sourced: ja.wikipedia "サテラビュー",
BS-X town section: the player owns money called ギガ and items).

## Upstream capabilities (sourced)

- SatellaWave supports directory items, script expansions and Event Plaza expansions: https://github.com/LuigiBlood/sat_wave/blob/master/SatellaWave/SatellaWave/readme.txt
- AmberELEC documents that sprint shoes require active SatData: https://amberelec.org/systems/nintendo-sfc.html
- BIOS memory map: https://wiki.superfamicom.org/bs-x-memory-map ; BIOS vectors: https://wiki.superfamicom.org/bs-x-bios-functions

## Built-in (ROM) items

The BIOS ships 25 item records in ROM (pointers `88C229`-`88CF91`, sourced:
[BS-X SRAM map](https://wiki.superfamicom.org/bs-x-sram-map)). Names, descriptions and prices are
sourced from [project.satellaview.org BS-X items](https://project.satellaview.org/games/bsx-items.html)
and mirrored in `station/town/items.json` (`status: research_only`, every `broadcast_id: null`).

| Seller (sourced) | Item | Price | Where it is used (in-game text) |
|---|---|---|---|
| Dr. Hiroshi's shop | Sprint Shoes ダッシュシューズ | 3000G | "?????" in this BIOS, "Hold B to dash a while." with our [BIOS patch](BIOS-patches) (B-button dash, timed: SRAM `$095A` remaining time) |
| Dr. Hiroshi's shop | Soap Shoes | 3000G | "?????" in this BIOS, "Keeps your feet fresh." with our [BIOS patch](BIOS-patches) |
| Convenience Center | Transfer Device 転送装置 | 5000G | X button in town |
| Convenience Center | Telephone Card テレホンカード | 1000G | telephone booth (5 calls; one ROM record per remaining count) |
| Convenience Center | Fishing Rod 釣りざお | 3000G | the pond |
| Convenience Center | Express / Regular Ticket | 3000G / 1000G | the station |
| Convenience Center | Bus / Taxi / Rental Car Ticket | 1000G / 2000G / 2000G | in front of the Onion fountain |
| Beach shop | Whale / Dolphin / Ricefish Bait | 3000G / 2000G / 1000G | the beach |
| Sewerage (verified: BIOS list `$88:C17D`) | Genderbender セイテン缶, Male / Female Symbol | 10000G, 100000G each | "wonder what will happen" |
| Sewerage (verified: BIOS list `$88:C17D`) | Select Club Card 入館証 | 50000G | "where can that be used?" |
| (no shop list in the BIOS) | Name / Frame / Color / Arrow Frog | free | name, window frame, colours, cursor |

The seller column is now confirmed by the BIOS shop lists (see below). Unknown: how the frogs were
obtained; the Soap Shoes effect; which shops any given historical day opened.

## Save layout of money and inventory

Sourced (SRAM map), partly verified:

- `$001E`, 6 bytes: money. **Verified by ROM disassembly** (see the GIGA page): a 48-bit
  little-endian binary integer, not BCD; games clamp it at `0x00E8D4A50FFF` = 999,999,999,999,
  matching the 12-digit price field of broadcast items.
- `$0024` item count (max 17), `$0026` 17 entries of 4 bytes `TT AAAAAA` (`TT` 00 = ROM item,
  01 = RAM item, `AAAAAA` 24-bit pointer), `$006A` 0x8F0 bytes of custom (RAM) item data.
- `$095A-$0967` counters (sprint time, shoes, calls, cards, transfer devices, rods, club cards).
- `$0970-$0972` flags "got 500/1000/5000G from Mr. Money" (**verified**: set by the BIOS right
  after his gift, cleared again whenever a town status arrives without that NPC flag, so they guard
  one gift per appearance, not one per save; see the GIGA page), `$0973` "got Red Ball".
- `$0002/$0004` checksum of banks `$10-$12`; banks `$13-$15` back up `$10-$12`.

`scripts/inspect_bsx_sram.py` reads these fields from a copy of a 32 KiB SRAM; it never writes.

## Broadcast shop items (RAM items)

**Verified by code reading** (SatellaWave `Program.cs` channel export, around line 1884, and the
port `client/internal/bsx/export.go` `itemEntry`, test `shop_test.go`):

- A folder whose type byte has bit 0 set (`purpose = 1`) is a shop; its entries are items, not files.
- An item record is the common entry header (ID, check byte, 20+1 byte name), size byte `0x79`,
  description (36+1), activation message (70+1, shown on use), price as 12 ASCII digits, one byte
  "NOT one-use" (inverted), 26 zero bytes: 171 bytes.
- There is **no field naming a ROM item pointer or an effect**: a broadcast item carries only text,
  price and the one-use flag.

## How ROM items are put on sale (verified, December 2026)

BIOS `BS-X (En) (DRM-Free).bin` (SHA-256 `35a2a862...a88e`), traced by disassembly and checked in
the real BIOS with `client/cmd/probe -shop` (core retroxr-snes9x `1.63 dd3c80a`, disposable SRAM/pack).

**ROM items are never broadcast.** The BIOS adds them itself when the player opens a broadcast
shop folder whose kind and ID name one of the four ROM sellers. The ROM records have the same layout
as a broadcast item without the ID/check header and the 26 trailing zeros (name 20+1, `0x79`,
description, activation message, 12 price digits, not-one-use byte: 143 = `0x8F` bytes), so the shop
screen treats both alike.

Code path (addresses in the BIOS):
- `$99:DE08` (talking to an NPC / entering a building with a folder): `$077C` = folder entry count,
  `$077E` = folder type byte (bit 0 shop, bit 1 NPC), `$0780` = folder pointer, `$077A` = `$19AE`
  (the ID of the building or person). A shop with **0 entries opens nothing**, except Dr. Hiroshi:
  `$99:DF24` turns an empty folder for him (unless it is a plain NPC dialogue folder, type byte 2)
  into a built-in shop (text at `$99:DF61`), so an empty shop folder is enough for his shoes.
- `$88:BB23` picks the ROM list: NPC folder with ID 1 (Dr. Hiroshi) -> `$88:C176`; building folder
  with ID 6 -> `$88:C16C`, ID 8 -> `$88:C153`, ID 20 -> `$88:C17D`; any other ID -> none.
  Each list is a count byte plus 24-bit pointers:

| List | Seller (SatellaWave id) | Items |
|---|---|---|
| `$88:C153` | building 8 Convenience Center | Transfer Device, Telephone Card (5), Fishing Rod, Express / Regular / Bus / Taxi / Rental Car Ticket |
| `$88:C16C` | building 6 Beach House | Whale, Dolphin, Ricefish Bait |
| `$88:C176` | NPC 1 Dr. Hiroshi | Sprint Shoes, Soap Shoes |
| `$88:C17D` | building 20 Sewerage | Genderbender, Male Symbol, Female Symbol, Select Club Card |

- `$88:BE99` copies the ROM list into the menu table `$7E:865E` (4 bytes: `00` + pointer);
  `$88:BECA` appends the folder's broadcast items as `01` + pointer, up to **10 entries in total**
  (so a Convenience Center folder has room for 2 broadcast items, Beach House 7, Sewerage 6,
  Dr. Hiroshi 8: the same limits SatellaWave's editor enforces).
- `$88:BF7F` (purchase): a broadcast item (`TT = 01`) is copied (0x8E bytes) into the first free
  0x8F slot of the custom item area `$10:506A-$595A` and the inventory entry points there. A ROM
  item (`TT = 00`) stores its ROM pointer and then, by **pointer comparison**, bumps the counters:
  Transfer Device `$0962`, Telephone Card `$0960` (+ calls `$095E` = 4 when it was 0), Fishing Rod
  `$0964`, Sprint Shoes `$095C` and dash time `$095A` = 250, Select Club Card `$0966`. The use/discard
  routine (`$88:DD4A`) makes the same pointer comparisons only for `TT = 00`.

Consequences:
- A broadcast item **cannot** carry a ROM effect: the effect is selected by the ROM pointer and only
  for `TT = 00`; name, ID and text of a broadcast item are ignored (verified below).
- The 1995-2000 service sold the rod, shoes, tickets and cards simply by airing a shop folder for
  the seller (the 4 sellers are the SatellaWave buildings marked "(Shop)" plus Dr. Hiroshi). Which
  days each shop was open historically is unknown.
- New in this trace: the Genderbender, the symbols and the Select Club Card were sold in the
  **Sewerage** (building 20), previously "no shop known".

Real-BIOS runs (save "AAA", 5000G; recipe: A every 120 to 1900, `2600:RIGHT/400`, `3050:A` talks to
Otakuman, `3350:A` opens the shop, `3750:A`, `3950:A` buys the first entry; `-watch` prints money,
item count, entries and counters `$095A-$0967`):

| Run | Setup | Result |
|---|---|---|
| broadcast item named like a ROM item | `-npcs 6 -shop "npc:6:Fishing Rod=100"` | menu lists only "Fishing Rod 100G"; buying: 5000 -> 4900, item entry `01 6a 50 10` (RAM copy at `$10:506A`), rod counter `$0964` stays 0. **The name does not select the ROM item.** |
| ROM list | same folder, `-poke 3250:19AE=1` (the ID of the person being talked to set to Dr. Hiroshi's while the shop message is shown: a test shortcut instead of walking to him; the folder is still a real broadcast NPC shop) | menu: Sprint Shoes 3000G, Soap Shoes 3000G, then the broadcast item; buying the first: 5000 -> 2000, entry `00 dd c8 88` (ROM `$88:C8DD`), `$095A` = `0xFA`, `$095C` = 1 |
| persistence | second session from that SRAM/pack | boots into town without an error; money 2000 and the shoes entry kept |

Not run: the building shops (6/8/20: no scripted walk reaches them; same code path, by reading),
Dr. Hiroshi's empty-folder shop, the dash effect itself, buying a Telephone Card / Fishing Rod
(counters by reading only), the Japanese BIOS (only the English DRM-free dump was traced).

## Experiments (disposable copies only)

Locally supplied BIOS, a COPY of the save and pack; record the BIOS SHA-256 and core commit. Never
distribute BIOS or ROM data. Fast loop: `client/cmd/probe -town DIR -pack COPY`.

1. Baseline: export a town with no shop folder, save, keep the `.srm` copy.
2. Export one shop folder with one broadcast item via `tools/sw-harness` (SatellaWave), then the same
   from the reStella exporter; compare byte for byte.
3. Buy it in town; record the price shown and the money change; save; diff the SRAM with
   `scripts/inspect_bsx_sram.py before after`.
4. Expect money minus the price, item count + 1, a `TT = 01` entry pointing into `$006A`. Use it:
   activation message; one-use removes it.
5. Reload in a second session: item and money persist, no checksum error.
6. Repeat on the Japanese and the English-patched BIOS separately.
7. ~~Trace a ROM item sale~~ done (section above); still to run: a building shop reached by walking,
   a Telephone Card and a Fishing Rod purchase, the dash effect.

## Shop export (implemented, December 2026)

`town.Build` (Go, `town.Shops`) and `town.build` (Python, `SHOPS`) export a shop folder (purpose 1) for each ROM
seller while it is open, and both write the same directory bytes (`client/internal/town/shop_test.go` and
`launcher/tests/test_shops.py` share one SHA-256). Open hours are **ours** (editorial, JST, like the residents) and
apply to the **Japan** schedule only: World players live in every timezone (World ignores the residents' JST windows
too), so in World every shop, Dr. Hiroshi included, is always open (`TestShopWindowsApplyToJapanOnly`). Verified in
the real BIOS: a World town at 18:47 UTC (03:47 JST) opens the Convenience Center shop with the BIOS's ROM items
(Transfer Device 5000G, Telephone Card (5) 1000G, Fishing Rod 3000G, ...).

| Seller | Folder | Open (JST) | Souvenir (custom, 100G, text only) |
|---|---|---|---|
| Convenience Center | building 8 | 00-24 (a convenience store) | Town Postcard / 街の絵はがき |
| Beach House | building 6 | 09-19 | Seashell Charm / 貝がらのお守り |
| Sewerage | building 20 | 21-03 | Rusty Antenna / さびたアンテナ |
| Dr. Hiroshi | person 1 (flag 1 raised, replaces the last resident if five are up; no plain dialogue folder) | 13-18 | Lab Notes / 研究ノート |

Texts live in `station/station.yml` dialogue `shop_<key>_{greeting,item,desc,usage}` (validated against 20/36/70
Shift-JIS bytes; `restella validate` also checks that greetings fit the 32x3 door box and descriptions one 25-column line). ROM items are never broadcast and the client never writes SRAM. The BIOS wraps an item
description at 25 columns mid-word, so souvenir descriptions stay on one line. The shops are not part of the
schedule protocol (no new field): a RetroXR port must copy the table and the window rule.

Real-BIOS runs (`client/cmd/probe -base build/site/api/v1`, English BIOS, core v0.18.0 `1.63 dd3c80a`, disposable
save "AAA" 5000G, Transfer Device poked `1990:s962=1`, `X` map, `A` go, `UP` enter):

| Seller | Route | Result |
|---|---|---|
| Convenience Center (`-at 2026-12-22T05:00`) | map RIGHT x3, DOWN x2 | folder greeting shown at the door; list: Transfer Device 5000G, Telephone Card (5) 1000G, Fishing Rod 3000G, ... Rental Car Ticket 2000G, **Town Postcard 100G**; bought the Telephone Card: 5000 -> 4000, entry `00 b8 c2 88`, cards counter 1, calls 4 |
| Beach House (same time) | map DOWN x3, RIGHT | list Whale / Dolphin / Ricefish Bait, **Seashell Charm 100G**; bought Dolphin Bait: 5000 -> 3000, entry `00 8a ca 88` |
| Beach House at 01:00 JST | same | "We are closed at the moment." (window respected) |
| Dr. Hiroshi (`-npcs 39`, 14:00 JST) | map DOWN x2, LEFT (Robot Tower), `RIGHT/2`, `A`: he stands beside the tower | our greeting, then list Sprint Shoes 3000G, Soap Shoes 3000G, **Lab Notes 100G**; bought Sprint Shoes: 5000 -> 2000, entry `00 dd c8 88`, dash time `$095A` = `0xFA` |
| Sewerage | not reached | building 20 is not on the Transfer Device map (the map index 20 is the Train Station cursor, whose text is the BIOS's own) and no walk to it was found; folder bytes covered by the parity test only. **Unverified in the BIOS.** |

## Original proposal (kept for reference)

- Add the ROM sellers to the town data (e.g. `station/town/shops.json`, or a `shops` list in the
  town state): `{kind: building, id: 8}` Convenience Center, `{building, 6}` Beach House,
  `{building, 20}` Sewerage, `{npc, 1}` Dr. Hiroshi, each with a time window like the resident
  NPCs.
- `town.Build`: for each seller open now, append a `bsx.Folder{Type: kind, ID: id, Purpose: 1,
  Name, Message, Items}`. Building shops need **at least one** broadcast item or the BIOS opens
  nothing: export one custom text-only souvenir (labelled custom), staying within the free slots
  (Convenience 2, Beach 7, Sewerage 6, Dr. Hiroshi 8). Dr. Hiroshi works with zero items, but his
  folder is an NPC folder, so also raise his town-status NPC flag (1) or nobody can talk to him.
- Never export ROM items as broadcast items (they would be inert copies), and never write SRAM.
- Tests: a Go test that a scheduled seller produces a folder with `Purpose 1`, the right type/ID and
  at most 10 minus the ROM-list size items; a probe run per seller (Dr. Hiroshi first, recipe above).

## Acceptance criteria

- A shop goes into the published broadcast only after steps 3-5 pass on a real BIOS, with the run
  named in the commit or here. (Steps 3-5 passed for an NPC shop on the English BIOS.)
- Broadcast items are labelled **custom** in the station data unless name, price and text come from a
  documented historical broadcast (none is known today).
- ROM items are sold only through their seller's shop folder; `broadcast_id` stays `null` because no
  broadcast item can become a ROM item.
- The production client never writes the SRAM. Script expansions are a separate research track: no
  invented opcodes, no unverified bytecode.

## Sources

- https://project.satellaview.org/games/bsx-items.html (items, prices, texts)
- https://wiki.superfamicom.org/bs-x-sram-map (SRAM layout, ROM item pointers, BIOS hooks)
- https://project.satellaview.org/games/bsx-npcs.html (Fisher Take, Mr. Money)
- https://ja.wikipedia.org/wiki/サテラビュー (currency name ギガ)
- https://bsx.seesaa.net/article/47956451.html returned 403 when checked; not used.
